package service

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"

	"beego-shop/internal/config"
	"beego-shop/internal/directus"
	"beego-shop/internal/models"
)

const (
	// FreeShippingThreshold is the order subtotal (in CNY) eligible for free shipping.
	FreeShippingThreshold = 199.0
	// StandardShippingFee is the flat shipping fee when subtotal is below the free threshold.
	StandardShippingFee = 12.0
)

var (
	ErrNotFound          = errors.New("resource not found")
	ErrInsufficientStock = errors.New("insufficient stock")
	ErrInvalidOrder      = errors.New("invalid order input")
)

// Store defines the e-commerce backend operations supported by both Directus and Demo implementations.
type Store interface {
	DataSource() string
	Health(ctx context.Context) models.HealthStatus
	ListCategories(ctx context.Context) ([]models.Category, error)
	GetCategoryBySlug(ctx context.Context, slug string) (*models.Category, error)
	ListProducts(ctx context.Context, filter models.ProductFilter) (*models.ProductListResult, error)
	GetProduct(ctx context.Context, slugOrID string) (*models.Product, error)
	CreateOrder(ctx context.Context, input models.CreateOrderInput) (*models.Order, error)
	GetOrderByNumber(ctx context.Context, orderNo string) (*models.Order, error)
	ListOrders(ctx context.Context, limit int) ([]models.Order, error)
}

// NewStore builds the appropriate Store implementation based on runtime configuration.
func NewStore(cfg config.Config) Store {
	useDirectus := false
	switch cfg.DataSource {
	case "directus":
		useDirectus = true
	case "demo":
		useDirectus = false
	default: // "auto"
		useDirectus = cfg.DirectusURL != ""
	}

	if useDirectus {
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
	return NewDemoStore()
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
	if strings.TrimSpace(input.CustomerName) == "" {
		return fmt.Errorf("%w: 请填写收货人姓名", ErrInvalidOrder)
	}
	if strings.TrimSpace(input.CustomerPhone) == "" {
		return fmt.Errorf("%w: 请填写联系电话", ErrInvalidOrder)
	}
	if strings.TrimSpace(input.ShippingAddress) == "" {
		return fmt.Errorf("%w: 请填写收货地址", ErrInvalidOrder)
	}
	if len(input.Items) == 0 {
		return fmt.Errorf("%w: 购物车为空，无法下单", ErrInvalidOrder)
	}
	for _, item := range input.Items {
		if strings.TrimSpace(item.ProductID) == "" || item.Quantity <= 0 {
			return fmt.Errorf("%w: 商品数量必须大于 0", ErrInvalidOrder)
		}
	}
	return nil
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
