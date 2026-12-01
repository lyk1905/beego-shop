package service

import (
	"context"
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	"beego-shop/internal/directus"
	"beego-shop/internal/models"
)

// DirectusStore implements Store against a Directus REST API backend.
type DirectusStore struct {
	client *directus.Client
}

// NewDirectusStore wraps a Directus REST client as a storefront Store.
func NewDirectusStore(client *directus.Client) *DirectusStore {
	return &DirectusStore{client: client}
}

func (s *DirectusStore) DataSource() string {
	return "directus"
}

func (s *DirectusStore) Health(ctx context.Context) models.HealthStatus {
	status := models.HealthStatus{
		Status:      "ok",
		DataSource:  "directus",
		DirectusURL: s.client.BaseURL(),
	}
	if err := s.client.Ping(ctx); err != nil {
		status.Status = "degraded"
		status.DirectusAlive = false
		status.Message = err.Error()
		return status
	}
	status.DirectusAlive = true
	status.Message = "Directus REST API 已连接"
	return status
}

func (s *DirectusStore) ListCategories(ctx context.Context) ([]models.Category, error) {
	raw, err := s.client.ListCategories(ctx)
	if err != nil {
		return nil, err
	}
	result := make([]models.Category, 0, len(raw))
	for _, c := range raw {
		result = append(result, mapCategory(c))
	}
	return result, nil
}

func (s *DirectusStore) GetCategoryBySlug(ctx context.Context, slug string) (*models.Category, error) {
	raw, err := s.client.GetCategoryBySlug(ctx, slug)
	if err != nil {
		if errors.Is(err, directus.ErrNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	cat := mapCategory(*raw)
	return &cat, nil
}

func (s *DirectusStore) ListProducts(ctx context.Context, filter models.ProductFilter) (*models.ProductListResult, error) {
	page := filter.Page
	if page <= 0 {
		page = 1
	}
	limit := filter.Limit
	if limit <= 0 {
		limit = 12
	}

	raw, total, err := s.client.ListProducts(ctx, directus.ProductQuery{
		CategorySlug: filter.CategorySlug,
		Search:       filter.Search,
		Sort:         filter.Sort,
		FeaturedOnly: filter.FeaturedOnly,
		Page:         page,
		Limit:        limit,
	})
	if err != nil {
		return nil, err
	}

	items := make([]models.Product, 0, len(raw))
	for _, p := range raw {
		items = append(items, s.mapProduct(p))
	}

	totalPages := int(math.Ceil(float64(total) / float64(limit)))
	if totalPages < 1 {
		totalPages = 1
	}

	return &models.ProductListResult{
		Items:      items,
		Total:      total,
		Page:       page,
		Limit:      limit,
		TotalPages: totalPages,
	}, nil
}

func (s *DirectusStore) GetProduct(ctx context.Context, slugOrID string) (*models.Product, error) {
	key := strings.TrimSpace(slugOrID)
	if key == "" {
		return nil, ErrNotFound
	}

	raw, err := s.client.GetProductBySlug(ctx, key)
	if err == nil {
		p := s.mapProduct(*raw)
		return &p, nil
	}
	if !errors.Is(err, directus.ErrNotFound) {
		return nil, err
	}

	raw, err = s.client.GetProductByID(ctx, key)
	if err != nil {
		if errors.Is(err, directus.ErrNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	p := s.mapProduct(*raw)
	return &p, nil
}

func (s *DirectusStore) CreateOrder(ctx context.Context, input models.CreateOrderInput) (*models.Order, error) {
	if err := ValidateOrderInput(input); err != nil {
		return nil, err
	}

	type resolvedLine struct {
		product  *models.Product
		quantity int
		subtotal float64
	}

	lines := make([]resolvedLine, 0, len(input.Items))
	var subtotal float64

	for _, item := range input.Items {
		prod, err := s.GetProduct(ctx, item.ProductID)
		if err != nil {
			return nil, fmt.Errorf("product %q: %w", item.ProductID, err)
		}
		if prod.Stock < item.Quantity {
			return nil, fmt.Errorf("%w: %s 当前仅剩 %d 件", ErrInsufficientStock, prod.Name, prod.Stock)
		}
		lineSub := RoundCurrency(prod.Price * float64(item.Quantity))
		subtotal += lineSub
		lines = append(lines, resolvedLine{
			product:  prod,
			quantity: item.Quantity,
			subtotal: lineSub,
		})
	}

	subtotal = RoundCurrency(subtotal)
	shipping := CalculateShipping(subtotal)
	total := RoundCurrency(subtotal + shipping)
	now := time.Now().UTC()
	orderNo := GenerateOrderNo(now)
	paymentMethod := NormalizePaymentMethod(input.PaymentMethod)

	createdOrder, err := s.client.CreateOrder(ctx, directus.CreateOrderPayload{
		OrderNo:         orderNo,
		CustomerName:    strings.TrimSpace(input.CustomerName),
		CustomerEmail:   strings.TrimSpace(input.CustomerEmail),
		CustomerPhone:   strings.TrimSpace(input.CustomerPhone),
		ShippingAddress: strings.TrimSpace(input.ShippingAddress),
		PaymentMethod:   paymentMethod,
		Note:            strings.TrimSpace(input.Note),
		Status:          "confirmed",
		Subtotal:        subtotal,
		ShippingFee:     shipping,
		TotalAmount:     total,
	})
	if err != nil {
		return nil, fmt.Errorf("create directus order: %w", err)
	}

	itemPayloads := make([]directus.CreateOrderItemPayload, 0, len(lines))
	orderItems := make([]models.OrderItem, 0, len(lines))
	for _, line := range lines {
		itemPayloads = append(itemPayloads, directus.CreateOrderItemPayload{
			Order:       parseRelationID(string(createdOrder.ID)),
			Product:     parseRelationID(line.product.ID),
			ProductSlug: line.product.Slug,
			ProductName: line.product.Name,
			UnitPrice:   line.product.Price,
			Quantity:    line.quantity,
			Subtotal:    line.subtotal,
		})
		orderItems = append(orderItems, models.OrderItem{
			OrderID:     string(createdOrder.ID),
			ProductID:   line.product.ID,
			ProductSlug: line.product.Slug,
			ProductName: line.product.Name,
			UnitPrice:   line.product.Price,
			Quantity:    line.quantity,
			Subtotal:    line.subtotal,
		})
	}

	createdItems, err := s.client.CreateOrderItems(ctx, itemPayloads)
	if err != nil {
		return nil, fmt.Errorf("create directus order_items: %w", err)
	}
	if len(createdItems) > 0 {
		orderItems = mapOrderItems(createdItems)
	}

	// Best-effort stock decrement in Directus after order creation.
	for _, line := range lines {
		remaining := line.product.Stock - line.quantity
		if remaining < 0 {
			remaining = 0
		}
		_ = s.client.UpdateProductStock(ctx, line.product.ID, remaining)
	}

	order := mapOrder(*createdOrder)
	order.Items = orderItems
	if order.CreatedAt.IsZero() {
		order.CreatedAt = now
	}
	return &order, nil
}

func (s *DirectusStore) GetOrderByNumber(ctx context.Context, orderNo string) (*models.Order, error) {
	raw, err := s.client.GetOrderByNumber(ctx, strings.TrimSpace(orderNo))
	if err != nil {
		if errors.Is(err, directus.ErrNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	order := mapOrder(*raw)
	return &order, nil
}

func (s *DirectusStore) ListOrders(ctx context.Context, limit int) ([]models.Order, error) {
	raw, err := s.client.ListOrders(ctx, limit)
	if err != nil {
		return nil, err
	}
	orders := make([]models.Order, 0, len(raw))
	for _, o := range raw {
		orders = append(orders, mapOrder(o))
	}
	return orders, nil
}

func mapCategory(c directus.RawCategory) models.Category {
	return models.Category{
		ID:          string(c.ID),
		Name:        c.Name,
		Slug:        c.Slug,
		Description: c.Description,
		Sort:        c.Sort,
		Status:      c.Status,
	}
}

func (s *DirectusStore) mapProduct(p directus.RawProduct) models.Product {
	imageURL := strings.TrimSpace(p.ImageURL)
	if imageURL == "" && string(p.Image) != "" {
		imageURL = s.client.AssetURL(string(p.Image))
	}
	accent := strings.TrimSpace(p.AccentTone)
	if accent == "" {
		accent = defaultToneForCategory(p.Category.Slug)
	}
	return models.Product{
		ID:           string(p.ID),
		Name:         p.Name,
		Slug:         p.Slug,
		SKU:          p.SKU,
		CategoryID:   p.Category.ID,
		CategoryName: p.Category.Name,
		CategorySlug: p.Category.Slug,
		Price:        float64(p.Price),
		ComparePrice: float64(p.ComparePrice),
		Stock:        p.Stock,
		Summary:      p.Summary,
		Description:  p.Description,
		Material:     p.Material,
		Origin:       p.Origin,
		ImageURL:     imageURL,
		ImageID:      string(p.Image),
		Featured:     bool(p.Featured),
		Status:       p.Status,
		AccentTone:   accent,
		CreatedAt:    parseDirectusTime(p.DateCreated),
	}
}

func mapOrder(o directus.RawOrder) models.Order {
	return models.Order{
		ID:              string(o.ID),
		OrderNo:         o.OrderNo,
		CustomerName:    o.CustomerName,
		CustomerEmail:   o.CustomerEmail,
		CustomerPhone:   o.CustomerPhone,
		ShippingAddress: o.ShippingAddress,
		PaymentMethod:   o.PaymentMethod,
		Note:            o.Note,
		Status:          o.Status,
		Subtotal:        float64(o.Subtotal),
		ShippingFee:     float64(o.ShippingFee),
		TotalAmount:     float64(o.TotalAmount),
		Items:           mapOrderItems(o.Items),
		CreatedAt:       parseDirectusTime(o.DateCreated),
	}
}

func mapOrderItems(raw []directus.RawOrderItem) []models.OrderItem {
	items := make([]models.OrderItem, 0, len(raw))
	for _, it := range raw {
		items = append(items, models.OrderItem{
			ID:          string(it.ID),
			OrderID:     string(it.Order),
			ProductID:   string(it.Product),
			ProductSlug: it.ProductSlug,
			ProductName: it.ProductName,
			UnitPrice:   float64(it.UnitPrice),
			Quantity:    it.Quantity,
			Subtotal:    float64(it.Subtotal),
		})
	}
	return items
}

func parseRelationID(id string) any {
	if n, err := strconv.Atoi(id); err == nil {
		return n
	}
	return id
}

func parseDirectusTime(raw string) time.Time {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return time.Time{}
	}
	formats := []string{
		time.RFC3339Nano,
		time.RFC3339,
		"2006-01-02 15:04:05",
		"2006-01-02T15:04:05",
	}
	for _, layout := range formats {
		if t, err := time.Parse(layout, trimmed); err == nil {
			return t
		}
	}
	return time.Time{}
}

func defaultToneForCategory(slug string) string {
	switch slug {
	case "tea-ware":
		return "celadon"
	case "textiles":
		return "linen"
	case "incense":
		return "amber"
	case "stationery":
		return "ink"
	default:
		return "stone"
	}
}
