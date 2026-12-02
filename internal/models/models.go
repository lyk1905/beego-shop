package models

import "time"

// Category represents a product category in the storefront and Directus.
type Category struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	Slug         string `json:"slug"`
	Description  string `json:"description"`
	Sort         int    `json:"sort"`
	Status       string `json:"status"`
	ProductCount int    `json:"product_count,omitempty"`
}

// CategoryInput captures admin form/API fields for creating or updating a category.
type CategoryInput struct {
	Name        string `json:"name"`
	Slug        string `json:"slug"`
	Description string `json:"description"`
	Sort        int    `json:"sort"`
	Status      string `json:"status"`
}

// ProductInput captures admin form/API fields for creating or updating a product.
type ProductInput struct {
	Name         string  `json:"name"`
	Slug         string  `json:"slug"`
	SKU          string  `json:"sku"`
	CategoryID   string  `json:"category_id"`
	Price        float64 `json:"price"`
	ComparePrice float64 `json:"compare_price"`
	Stock        int     `json:"stock"`
	Summary      string  `json:"summary"`
	Description  string  `json:"description"`
	Material     string  `json:"material"`
	Origin       string  `json:"origin"`
	ImageURL     string  `json:"image_url"`
	Featured     bool    `json:"featured"`
	Status       string  `json:"status"`
	AccentTone   string  `json:"accent_tone"`
}

// Product represents an e-commerce product.
type Product struct {
	ID           string    `json:"id"`
	Name         string    `json:"name"`
	Slug         string    `json:"slug"`
	SKU          string    `json:"sku"`
	CategoryID   string    `json:"category_id"`
	CategoryName string    `json:"category_name"`
	CategorySlug string    `json:"category_slug"`
	Price        float64   `json:"price"`
	ComparePrice float64   `json:"compare_price,omitempty"`
	Stock        int       `json:"stock"`
	Summary      string    `json:"summary"`
	Description  string    `json:"description"`
	Material     string    `json:"material,omitempty"`
	Origin       string    `json:"origin,omitempty"`
	ImageURL     string    `json:"image_url,omitempty"`
	ImageID      string    `json:"image_id,omitempty"`
	Featured     bool      `json:"featured"`
	Status       string    `json:"status"`
	AccentTone   string    `json:"accent_tone,omitempty"`
	CreatedAt    time.Time `json:"created_at,omitempty"`
}

// InStock returns true if at least one unit is available.
func (p Product) InStock() bool {
	return p.Stock > 0
}

// HasDiscount returns true if ComparePrice is strictly greater than Price.
func (p Product) HasDiscount() bool {
	return p.ComparePrice > p.Price && p.Price > 0
}

// ProductFilter describes list filtering, search, sorting, and pagination.
type ProductFilter struct {
	CategorySlug       string
	Search             string
	Sort               string // "default", "price_asc", "price_desc", "newest", "stock_asc"
	FeaturedOnly       bool
	IncludeAllStatuses bool
	Status             string // "", "published", "draft", "archived" (used when IncludeAllStatuses is true)
	LowStockOnly       bool
	LowStockThreshold  int
	Page               int
	Limit              int
}

// OrderFilter describes filtering options for admin order listing.
type OrderFilter struct {
	Status string
	Search string
	Limit  int
}

// DashboardStats summarizes key operational KPIs for the admin console.
type DashboardStats struct {
	TotalProducts     int       `json:"total_products"`
	PublishedProducts int       `json:"published_products"`
	DraftProducts     int       `json:"draft_products"`
	TotalCategories   int       `json:"total_categories"`
	LowStockThreshold int       `json:"low_stock_threshold"`
	LowStockCount     int       `json:"low_stock_count"`
	OutOfStockCount   int       `json:"out_of_stock_count"`
	LowStockProducts  []Product `json:"low_stock_products"`
	TotalOrders       int       `json:"total_orders"`
	ValidOrders       int       `json:"valid_orders"`
	PendingOrders     int       `json:"pending_orders"`
	PaidOrders        int       `json:"paid_orders"`
	ShippedOrders     int       `json:"shipped_orders"`
	CompletedOrders   int       `json:"completed_orders"`
	CancelledOrders   int       `json:"cancelled_orders"`
	TotalRevenue      float64   `json:"total_revenue"`
	RecentOrders      []Order   `json:"recent_orders"`
}

// ProductListResult holds a paginated list of products.
type ProductListResult struct {
	Items      []Product `json:"items"`
	Total      int       `json:"total"`
	Page       int       `json:"page"`
	Limit      int       `json:"limit"`
	TotalPages int       `json:"total_pages"`
}

// CartItem represents a single product line stored in the shopping cart.
type CartItem struct {
	ProductID   string  `json:"product_id"`
	ProductSlug string  `json:"product_slug"`
	ProductName string  `json:"product_name"`
	ImageURL    string  `json:"image_url,omitempty"`
	AccentTone  string  `json:"accent_tone,omitempty"`
	UnitPrice   float64 `json:"unit_price"`
	Quantity    int     `json:"quantity"`
	Subtotal    float64 `json:"subtotal"`
	Stock       int     `json:"stock"`
}

// Cart summarizes the current user's shopping cart.
type Cart struct {
	Items                 []CartItem `json:"items"`
	TotalQuantity         int        `json:"total_quantity"`
	Subtotal              float64    `json:"subtotal"`
	ShippingFee           float64    `json:"shipping_fee"`
	FreeShippingThreshold float64    `json:"free_shipping_threshold"`
	TotalAmount           float64    `json:"total_amount"`
}

// OrderItem represents a line item inside an order.
type OrderItem struct {
	ID          string  `json:"id,omitempty"`
	OrderID     string  `json:"order_id,omitempty"`
	ProductID   string  `json:"product_id"`
	ProductSlug string  `json:"product_slug,omitempty"`
	ProductName string  `json:"product_name"`
	UnitPrice   float64 `json:"unit_price"`
	Quantity    int     `json:"quantity"`
	Subtotal    float64 `json:"subtotal"`
}

// Order represents a submitted customer order.
type Order struct {
	ID              string      `json:"id"`
	OrderNo         string      `json:"order_no"`
	CustomerName    string      `json:"customer_name"`
	CustomerEmail   string      `json:"customer_email"`
	CustomerPhone   string      `json:"customer_phone"`
	ShippingAddress string      `json:"shipping_address"`
	PaymentMethod   string      `json:"payment_method"`
	Note            string      `json:"note,omitempty"`
	Status          string      `json:"status"`
	Subtotal        float64     `json:"subtotal"`
	ShippingFee     float64     `json:"shipping_fee"`
	TotalAmount     float64     `json:"total_amount"`
	Items           []OrderItem `json:"items"`
	CreatedAt       time.Time   `json:"created_at"`
}

// CreateOrderInput captures checkout form or API fields.
type CreateOrderInput struct {
	CustomerName    string            `json:"customer_name"`
	CustomerEmail   string            `json:"customer_email"`
	CustomerPhone   string            `json:"customer_phone"`
	ShippingAddress string            `json:"shipping_address"`
	PaymentMethod   string            `json:"payment_method"`
	Note            string            `json:"note"`
	Items           []OrderItemInput  `json:"items"`
}

// OrderItemInput specifies a product and desired quantity when creating an order.
type OrderItemInput struct {
	ProductID string `json:"product_id"`
	Quantity  int    `json:"quantity"`
}

// HealthStatus reports backend storage and Directus connectivity state.
type HealthStatus struct {
	Status        string `json:"status"`
	DataSource    string `json:"data_source"`
	DirectusURL   string `json:"directus_url,omitempty"`
	DirectusAlive bool   `json:"directus_alive"`
	Message       string `json:"message,omitempty"`
}
