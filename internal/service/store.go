package service

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"math"
	"net/mail"
	"net/url"
	"sort"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"beego-shop/internal/config"
	"beego-shop/internal/directus"
	"beego-shop/internal/models"
)

const (
	// FreeShippingThreshold is the order subtotal (in CNY) eligible for free shipping.
	FreeShippingThreshold = 199.0
	// StandardShippingFee is the flat shipping fee when subtotal is below the free threshold.
	StandardShippingFee = 12.0
	// LowStockThreshold marks products that require restocking attention in the admin console.
	LowStockThreshold = 5
	// MaxOrderItemQuantity caps quantity per line item to prevent abusive payloads.
	MaxOrderItemQuantity = 99
	// MaxOrderLineItems caps distinct line items per order.
	MaxOrderLineItems = 50
	// MaxProductPrice caps product price to reasonable commercial bounds.
	MaxProductPrice = 999999.99
	// MaxProductStock caps product stock count.
	MaxProductStock = 999999
)

var (
	ErrNotFound          = errors.New("resource not found")
	ErrInsufficientStock = errors.New("insufficient stock")
	ErrInvalidOrder      = errors.New("invalid order input")
	ErrInvalidInput      = errors.New("invalid input")
	ErrConflict          = errors.New("resource conflict")
	ErrCategoryInUse     = errors.New("category still has products")
)

// Store defines the e-commerce backend operations supported by both Directus and Demo implementations.
type Store interface {
	DataSource() string
	Health(ctx context.Context) models.HealthStatus

	// Storefront catalog & order operations
	ListCategories(ctx context.Context) ([]models.Category, error)
	GetCategoryBySlug(ctx context.Context, slug string) (*models.Category, error)
	ListProducts(ctx context.Context, filter models.ProductFilter) (*models.ProductListResult, error)
	GetProduct(ctx context.Context, slugOrID string) (*models.Product, error)
	CreateOrder(ctx context.Context, input models.CreateOrderInput) (*models.Order, error)
	GetOrderByNumber(ctx context.Context, orderNo string) (*models.Order, error)
	ListOrders(ctx context.Context, limit int) ([]models.Order, error)

	// Admin dashboard & management operations
	GetDashboardStats(ctx context.Context) (*models.DashboardStats, error)

	ListAllCategories(ctx context.Context) ([]models.Category, error)
	GetCategoryByID(ctx context.Context, id string) (*models.Category, error)
	CreateCategory(ctx context.Context, input models.CategoryInput) (*models.Category, error)
	UpdateCategory(ctx context.Context, id string, input models.CategoryInput) (*models.Category, error)
	UpdateCategorySort(ctx context.Context, id string, sortOrder int) error
	DeleteCategory(ctx context.Context, id string) error

	GetProductByID(ctx context.Context, id string) (*models.Product, error)
	CreateProduct(ctx context.Context, input models.ProductInput) (*models.Product, error)
	UpdateProduct(ctx context.Context, id string, input models.ProductInput) (*models.Product, error)
	UpdateProductStock(ctx context.Context, id string, stock int) error
	UpdateProductStatus(ctx context.Context, id string, status string) error
	SetProductFeatured(ctx context.Context, id string, featured bool) error
	DeleteProduct(ctx context.Context, id string) error

	ListOrdersFiltered(ctx context.Context, filter models.OrderFilter) ([]models.Order, error)
	UpdateOrderStatus(ctx context.Context, orderNo string, status string) (*models.Order, error)
}

// NewStore builds the configured Store implementation.
// MemoryStore is only selected when cfg.DataSource == "memory"; otherwise DirectusStore is used.
func NewStore(cfg config.Config) Store {
	if cfg.DataSource == "memory" {
		return NewMemoryStore()
	}
	client := directus.NewClient(directus.Options{
		BaseURL:   cfg.DirectusURL,
		PublicURL: cfg.DirectusPublicURL,
		Token:     cfg.DirectusToken,
		Email:     cfg.DirectusEmail,
		Password:  cfg.DirectusPassword,
		Timeout:   cfg.DirectusTimeout,
	})
	return NewDirectusStore(client)
}

// CalculateShipping returns 0 for empty carts or subtotals meeting the free-shipping threshold.
func CalculateShipping(subtotal float64) float64 {
	if subtotal <= 0 || subtotal >= FreeShippingThreshold {
		return 0
	}
	return StandardShippingFee
}

// RoundCurrency rounds a float64 amount to 2 decimal places.
func RoundCurrency(v float64) float64 {
	return math.Round(v*100) / 100
}

// GenerateOrderNo produces a unique human-readable order number like NX-20261201-A3F9B2.
func GenerateOrderNo(now time.Time) string {
	var b [3]byte
	if _, err := rand.Read(b[:]); err != nil {
		return fmt.Sprintf("NX-%s-%06d", now.Format("20060102"), now.UnixNano()%1000000)
	}
	return fmt.Sprintf("NX-%s-%s", now.Format("20060102"), strings.ToUpper(hex.EncodeToString(b[:])))
}

// ValidateOrderInput checks required customer & item fields before order creation.
func ValidateOrderInput(input models.CreateOrderInput) error {
	name := strings.TrimSpace(input.CustomerName)
	if name == "" {
		return fmt.Errorf("%w: 请填写收货人姓名", ErrInvalidOrder)
	}
	if utf8.RuneCountInString(name) > 80 {
		return fmt.Errorf("%w: 收货人姓名不能超过 80 个字符", ErrInvalidOrder)
	}

	phone := strings.TrimSpace(input.CustomerPhone)
	if phone == "" {
		return fmt.Errorf("%w: 请填写联系电话", ErrInvalidOrder)
	}
	if !isValidPhone(phone) {
		return fmt.Errorf("%w: 联系电话格式不正确", ErrInvalidOrder)
	}

	if email := strings.TrimSpace(input.CustomerEmail); email != "" {
		if utf8.RuneCountInString(email) > 180 {
			return fmt.Errorf("%w: 电子邮箱长度超出限制", ErrInvalidOrder)
		}
		if _, err := mail.ParseAddress(email); err != nil {
			return fmt.Errorf("%w: 电子邮箱格式不正确", ErrInvalidOrder)
		}
	}

	addr := strings.TrimSpace(input.ShippingAddress)
	if addr == "" {
		return fmt.Errorf("%w: 请填写收货地址", ErrInvalidOrder)
	}
	if utf8.RuneCountInString(addr) > 500 {
		return fmt.Errorf("%w: 收货地址不能超过 500 个字符", ErrInvalidOrder)
	}

	if utf8.RuneCountInString(strings.TrimSpace(input.Note)) > 300 {
		return fmt.Errorf("%w: 订单备注不能超过 300 个字符", ErrInvalidOrder)
	}

	if len(input.Items) == 0 {
		return fmt.Errorf("%w: 购物车为空，无法下单", ErrInvalidOrder)
	}
	if len(input.Items) > MaxOrderLineItems {
		return fmt.Errorf("%w: 单笔订单最多包含 %d 种商品", ErrInvalidOrder, MaxOrderLineItems)
	}
	for _, item := range input.Items {
		if strings.TrimSpace(item.ProductID) == "" || item.Quantity <= 0 {
			return fmt.Errorf("%w: 商品数量必须大于 0", ErrInvalidOrder)
		}
		if item.Quantity > MaxOrderItemQuantity {
			return fmt.Errorf("%w: 单件商品购买数量不能超过 %d 件", ErrInvalidOrder, MaxOrderItemQuantity)
		}
	}
	return nil
}

func isValidPhone(phone string) bool {
	if len(phone) < 6 || len(phone) > 24 {
		return false
	}
	digits := 0
	for _, r := range phone {
		switch {
		case r >= '0' && r <= '9':
			digits++
		case r == '+' || r == '-' || r == ' ' || r == '(' || r == ')':
		default:
			return false
		}
	}
	return digits >= 6
}

func isSafeImageURL(raw string) bool {
	if raw == "" {
		return true
	}
	if strings.HasPrefix(raw, "/") && !strings.HasPrefix(raw, "//") {
		return true
	}
	u, err := url.Parse(raw)
	if err != nil {
		return false
	}
	return (u.Scheme == "http" || u.Scheme == "https") && u.Host != ""
}

// NormalizePaymentMethod ensures a valid payment method label is stored.
func NormalizePaymentMethod(method string) string {
	switch strings.ToLower(strings.TrimSpace(method)) {
	case "cod", "cash_on_delivery":
		return "cod"
	case "alipay":
		return "alipay"
	case "wechat":
		return "wechat"
	default:
		return "online"
	}
}

// BuildCartSummary computes totals and shipping fee from a slice of CartItem.
func BuildCartSummary(items []models.CartItem) models.Cart {
	cart := models.Cart{
		Items:                 items,
		FreeShippingThreshold: FreeShippingThreshold,
	}
	var subtotal float64
	for i := range cart.Items {
		cart.Items[i].Subtotal = RoundCurrency(cart.Items[i].UnitPrice * float64(cart.Items[i].Quantity))
		cart.TotalQuantity += cart.Items[i].Quantity
		subtotal += cart.Items[i].Subtotal
	}
	cart.Subtotal = RoundCurrency(subtotal)
	cart.ShippingFee = CalculateShipping(cart.Subtotal)
	cart.TotalAmount = RoundCurrency(cart.Subtotal + cart.ShippingFee)
	return cart
}

// ValidOrderStatuses lists supported order workflow statuses in display order.
var ValidOrderStatuses = []string{"pending", "confirmed", "paid", "shipped", "completed", "cancelled"}

// ValidProductStatuses lists supported product lifecycle statuses.
var ValidProductStatuses = []string{"published", "draft", "archived"}

// ValidCategoryStatuses lists supported category visibility statuses.
var ValidCategoryStatuses = []string{"published", "draft"}

// ValidAccentTones lists supported SVG placeholder color palettes.
var ValidAccentTones = []string{"celadon", "porcelain", "clay", "linen", "amber", "ink", "stone"}

// NormalizeProductStatus validates and normalizes a product status string.
func NormalizeProductStatus(status string) (string, error) {
	s := strings.ToLower(strings.TrimSpace(status))
	if s == "" {
		return "published", nil
	}
	for _, valid := range ValidProductStatuses {
		if s == valid {
			return s, nil
		}
	}
	return "", fmt.Errorf("%w: 无效的商品状态 %q", ErrInvalidInput, status)
}

// NormalizeCategoryStatus validates and normalizes a category status string.
func NormalizeCategoryStatus(status string) (string, error) {
	s := strings.ToLower(strings.TrimSpace(status))
	if s == "" {
		return "published", nil
	}
	for _, valid := range ValidCategoryStatuses {
		if s == valid {
			return s, nil
		}
	}
	return "", fmt.Errorf("%w: 无效的分类状态 %q", ErrInvalidInput, status)
}

// NormalizeOrderStatus validates and normalizes an order status string.
func NormalizeOrderStatus(status string) (string, error) {
	s := strings.ToLower(strings.TrimSpace(status))
	for _, valid := range ValidOrderStatuses {
		if s == valid {
			return s, nil
		}
	}
	return "", fmt.Errorf("%w: 无效的订单状态 %q", ErrInvalidInput, status)
}

// NormalizeAccentTone normalizes an accent tone with fallback to "stone".
func NormalizeAccentTone(tone string) string {
	t := strings.ToLower(strings.TrimSpace(tone))
	for _, valid := range ValidAccentTones {
		if t == valid {
			return t
		}
	}
	return "stone"
}

// Slugify converts a raw string into an ASCII URL-safe slug; falls back to prefix + random hex if empty.
func Slugify(raw, fallbackPrefix string) string {
	var b strings.Builder
	prevDash := false
	for _, r := range strings.ToLower(strings.TrimSpace(raw)) {
		switch {
		case (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9'):
			b.WriteRune(r)
			prevDash = false
		case r == '-' || r == '_' || unicode.IsSpace(r):
			if b.Len() > 0 && !prevDash {
				b.WriteByte('-')
				prevDash = true
			}
		}
	}
	slug := strings.Trim(b.String(), "-")
	if slug != "" {
		return slug
	}
	var rnd [3]byte
	if _, err := rand.Read(rnd[:]); err != nil {
		return fmt.Sprintf("%s-%d", fallbackPrefix, time.Now().Unix()%100000)
	}
	return fmt.Sprintf("%s-%s", fallbackPrefix, hex.EncodeToString(rnd[:]))
}

// ValidateCategoryInput checks and normalizes admin category input fields.
func ValidateCategoryInput(input models.CategoryInput) (models.CategoryInput, error) {
	out := models.CategoryInput{
		Name:        strings.TrimSpace(input.Name),
		Slug:        strings.TrimSpace(input.Slug),
		Description: strings.TrimSpace(input.Description),
		Sort:        input.Sort,
		Status:      input.Status,
	}
	if out.Name == "" {
		return out, fmt.Errorf("%w: 请填写分类名称", ErrInvalidInput)
	}
	if utf8.RuneCountInString(out.Name) > 80 {
		return out, fmt.Errorf("%w: 分类名称不能超过 80 个字符", ErrInvalidInput)
	}
	if utf8.RuneCountInString(out.Description) > 500 {
		return out, fmt.Errorf("%w: 分类描述不能超过 500 个字符", ErrInvalidInput)
	}
	if out.Slug == "" {
		out.Slug = Slugify(out.Name, "cat")
	} else {
		out.Slug = Slugify(out.Slug, "cat")
	}
	st, err := NormalizeCategoryStatus(out.Status)
	if err != nil {
		return out, err
	}
	out.Status = st
	return out, nil
}

// ValidateProductInput checks and normalizes admin product input fields.
func ValidateProductInput(input models.ProductInput) (models.ProductInput, error) {
	out := models.ProductInput{
		Name:         strings.TrimSpace(input.Name),
		Slug:         strings.TrimSpace(input.Slug),
		SKU:          strings.ToUpper(strings.TrimSpace(input.SKU)),
		CategoryID:   strings.TrimSpace(input.CategoryID),
		Price:        RoundCurrency(input.Price),
		ComparePrice: RoundCurrency(input.ComparePrice),
		Stock:        input.Stock,
		Summary:      strings.TrimSpace(input.Summary),
		Description:  strings.TrimSpace(input.Description),
		Material:     strings.TrimSpace(input.Material),
		Origin:       strings.TrimSpace(input.Origin),
		ImageURL:     strings.TrimSpace(input.ImageURL),
		Featured:     input.Featured,
		Status:       input.Status,
		AccentTone:   NormalizeAccentTone(input.AccentTone),
	}
	if out.Name == "" {
		return out, fmt.Errorf("%w: 请填写商品名称", ErrInvalidInput)
	}
	if utf8.RuneCountInString(out.Name) > 120 {
		return out, fmt.Errorf("%w: 商品名称不能超过 120 个字符", ErrInvalidInput)
	}
	if out.Price <= 0 || out.Price > MaxProductPrice || math.IsNaN(out.Price) || math.IsInf(out.Price, 0) {
		return out, fmt.Errorf("%w: 商品售价必须在 0.01 至 %.2f 元之间", ErrInvalidInput, MaxProductPrice)
	}
	if out.ComparePrice < 0 || out.ComparePrice > MaxProductPrice || math.IsNaN(out.ComparePrice) || math.IsInf(out.ComparePrice, 0) {
		return out, fmt.Errorf("%w: 划线原价范围无效", ErrInvalidInput)
	}
	if out.Stock < 0 || out.Stock > MaxProductStock {
		return out, fmt.Errorf("%w: 库存必须在 0 至 %d 之间", ErrInvalidInput, MaxProductStock)
	}
	if !isSafeImageURL(out.ImageURL) {
		return out, fmt.Errorf("%w: 商品图片链接仅支持 http/https 或站内相对路径", ErrInvalidInput)
	}
	if utf8.RuneCountInString(out.Summary) > 300 {
		return out, fmt.Errorf("%w: 商品简介不能超过 300 个字符", ErrInvalidInput)
	}
	if utf8.RuneCountInString(out.Description) > 4000 {
		return out, fmt.Errorf("%w: 商品描述不能超过 4000 个字符", ErrInvalidInput)
	}
	if out.Slug == "" {
		out.Slug = Slugify(out.Name, "item")
	} else {
		out.Slug = Slugify(out.Slug, "item")
	}
	if out.SKU == "" {
		var rnd [3]byte
		if _, err := rand.Read(rnd[:]); err != nil {
			out.SKU = fmt.Sprintf("NX-%06d", time.Now().UnixNano()%1000000)
		} else {
			out.SKU = "NX-" + strings.ToUpper(hex.EncodeToString(rnd[:]))
		}
	}
	st, err := NormalizeProductStatus(out.Status)
	if err != nil {
		return out, err
	}
	out.Status = st
	return out, nil
}

// ComputeDashboardStats aggregates catalog and order KPIs from raw collections.
func ComputeDashboardStats(categories []models.Category, products []models.Product, orders []models.Order, lowStockThreshold int) *models.DashboardStats {
	if lowStockThreshold <= 0 {
		lowStockThreshold = LowStockThreshold
	}
	stats := &models.DashboardStats{
		TotalProducts:     len(products),
		TotalCategories:   len(categories),
		LowStockThreshold: lowStockThreshold,
		LowStockProducts:  make([]models.Product, 0),
		TotalOrders:       len(orders),
		RecentOrders:      make([]models.Order, 0),
	}

	for _, p := range products {
		if p.Status == "published" {
			stats.PublishedProducts++
		} else {
			stats.DraftProducts++
		}
		if p.Stock <= 0 {
			stats.OutOfStockCount++
		}
		if p.Stock <= lowStockThreshold {
			stats.LowStockCount++
			stats.LowStockProducts = append(stats.LowStockProducts, p)
		}
	}
	sort.SliceStable(stats.LowStockProducts, func(i, j int) bool {
		if stats.LowStockProducts[i].Stock != stats.LowStockProducts[j].Stock {
			return stats.LowStockProducts[i].Stock < stats.LowStockProducts[j].Stock
		}
		return stats.LowStockProducts[i].ID < stats.LowStockProducts[j].ID
	})
	if len(stats.LowStockProducts) > 8 {
		stats.LowStockProducts = stats.LowStockProducts[:8]
	}

	var revenue float64
	for _, o := range orders {
		switch o.Status {
		case "cancelled":
			stats.CancelledOrders++
		case "paid":
			stats.PaidOrders++
			stats.ValidOrders++
			revenue += o.TotalAmount
		case "shipped":
			stats.ShippedOrders++
			stats.ValidOrders++
			revenue += o.TotalAmount
		case "completed":
			stats.CompletedOrders++
			stats.ValidOrders++
			revenue += o.TotalAmount
		default: // "pending", "confirmed", etc.
			stats.PendingOrders++
			stats.ValidOrders++
			revenue += o.TotalAmount
		}
	}
	stats.TotalRevenue = RoundCurrency(revenue)

	recentCount := len(orders)
	if recentCount > 6 {
		recentCount = 6
	}
	stats.RecentOrders = append(stats.RecentOrders, orders[:recentCount]...)

	return stats
}
