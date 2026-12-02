package service

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"beego-shop/internal/directus"
	"beego-shop/internal/models"
)

func TestDemoStoreCatalogAndOrders(t *testing.T) {
	ctx := context.Background()
	store := NewDemoStore()

	cats, err := store.ListCategories(ctx)
	if err != nil || len(cats) < 4 {
		t.Fatalf("expected >=4 categories, got %d, err=%v", len(cats), err)
	}

	list, err := store.ListProducts(ctx, models.ProductFilter{
		CategorySlug: "tea-ware",
		Sort:         "price_asc",
		Page:         1,
		Limit:        10,
	})
	if err != nil {
		t.Fatalf("ListProducts failed: %v", err)
	}
	if len(list.Items) < 2 {
		t.Fatalf("expected >=2 tea-ware products, got %d", len(list.Items))
	}
	if list.Items[0].Price > list.Items[1].Price {
		t.Fatalf("products not sorted ascending: %v > %v", list.Items[0].Price, list.Items[1].Price)
	}

	prodBefore, err := store.GetProduct(ctx, "celadon-gaiwan")
	if err != nil {
		t.Fatalf("GetProduct failed: %v", err)
	}
	origStock := prodBefore.Stock

	// Insufficient stock check
	_, err = store.CreateOrder(ctx, models.CreateOrderInput{
		CustomerName:    "测试用户",
		CustomerPhone:   "13900000000",
		ShippingAddress: "上海市静安区",
		Items:           []models.OrderItemInput{{ProductID: prodBefore.ID, Quantity: origStock + 5}},
	})
	if !errors.Is(err, ErrInsufficientStock) {
		t.Fatalf("expected ErrInsufficientStock, got %v", err)
	}

	// Valid order creation (subtotal 268 >= 199 => free shipping)
	order, err := store.CreateOrder(ctx, models.CreateOrderInput{
		CustomerName:    "林清和",
		CustomerEmail:   "lin@example.com",
		CustomerPhone:   "13800138000",
		ShippingAddress: "杭州市西湖区南山路 18 号",
		PaymentMethod:   "wechat",
		Items:           []models.OrderItemInput{{ProductID: prodBefore.ID, Quantity: 2}},
	})
	if err != nil {
		t.Fatalf("CreateOrder failed: %v", err)
	}
	if order.ShippingFee != 0 || order.Subtotal != 536.00 || order.TotalAmount != 536.00 {
		t.Fatalf("unexpected totals: subtotal=%.2f shipping=%.2f total=%.2f", order.Subtotal, order.ShippingFee, order.TotalAmount)
	}

	prodAfter, err := store.GetProduct(ctx, prodBefore.ID)
	if err != nil {
		t.Fatalf("GetProduct after order failed: %v", err)
	}
	if prodAfter.Stock != origStock-2 {
		t.Fatalf("expected stock %d, got %d", origStock-2, prodAfter.Stock)
	}

	fetched, err := store.GetOrderByNumber(ctx, order.OrderNo)
	if err != nil || fetched.OrderNo != order.OrderNo {
		t.Fatalf("GetOrderByNumber failed: %v, %+v", err, fetched)
	}
}

func TestDirectusStoreCreateOrderAndDeductStock(t *testing.T) {
	var mu sync.Mutex
	productStock := 10
	var savedOrder map[string]any
	var savedItems []directus.CreateOrderItemPayload

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/server/ping":
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte("pong"))
		case r.Method == http.MethodGet && r.URL.Path == "/items/products":
			slug := r.URL.Query().Get("filter[slug][_eq]")
			if slug == "celadon-gaiwan" {
				_ = json.NewEncoder(w).Encode(map[string]any{
					"data": []map[string]any{
						{
							"id": 101, "name": "青瓷盖碗", "slug": "celadon-gaiwan",
							"price": "100.00", "stock": productStock, "status": "published",
							"category": map[string]any{"id": 1, "name": "茶器", "slug": "tea-ware"},
						},
					},
				})
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"data": []any{}})
		case r.Method == http.MethodGet && r.URL.Path == "/items/products/101":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"data": map[string]any{
					"id": 101, "name": "青瓷盖碗", "slug": "celadon-gaiwan",
					"price": "100.00", "stock": productStock, "status": "published",
					"category": map[string]any{"id": 1, "name": "茶器", "slug": "tea-ware"},
				},
			})
		case r.Method == http.MethodPost && r.URL.Path == "/items/orders":
			var payload directus.CreateOrderPayload
			_ = json.NewDecoder(r.Body).Decode(&payload)
			savedOrder = map[string]any{
				"id":               99,
				"order_no":         payload.OrderNo,
				"customer_name":    payload.CustomerName,
				"customer_phone":   payload.CustomerPhone,
				"shipping_address": payload.ShippingAddress,
				"payment_method":   payload.PaymentMethod,
				"status":           payload.Status,
				"subtotal":         payload.Subtotal,
				"shipping_fee":     payload.ShippingFee,
				"total_amount":     payload.TotalAmount,
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"data": savedOrder})
		case r.Method == http.MethodPost && r.URL.Path == "/items/order_items":
			_ = json.NewDecoder(r.Body).Decode(&savedItems)
			_ = json.NewEncoder(w).Encode(map[string]any{"data": []any{}})
		case r.Method == http.MethodPatch && r.URL.Path == "/items/products/101":
			var body struct {
				Stock int `json:"stock"`
			}
			_ = json.NewDecoder(r.Body).Decode(&body)
			productStock = body.Stock
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"data":{"id":101}}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	client := directus.NewClient(directus.Options{BaseURL: srv.URL, Token: "test-token"})
	store := NewDirectusStore(client)
	ctx := context.Background()

	health := store.Health(ctx)
	if health.Status != "ok" || !health.DirectusAlive {
		t.Fatalf("expected healthy directus, got %+v", health)
	}

	// Subtotal 100 < 199 => shipping fee 12, total 112
	order, err := store.CreateOrder(ctx, models.CreateOrderInput{
		CustomerName:    "陈言",
		CustomerPhone:   "13600001111",
		ShippingAddress: "成都市锦江区",
		PaymentMethod:   "alipay",
		Items:           []models.OrderItemInput{{ProductID: "101", Quantity: 1}},
	})
	if err != nil {
		t.Fatalf("DirectusStore.CreateOrder failed: %v", err)
	}
	if order.Subtotal != 100.00 || order.ShippingFee != 12.00 || order.TotalAmount != 112.00 {
		t.Fatalf("unexpected totals: %+v", order)
	}
	if productStock != 9 {
		t.Fatalf("expected decremented stock=9, got %d", productStock)
	}
	if len(savedItems) != 1 || savedItems[0].ProductName != "青瓷盖碗" {
		t.Fatalf("unexpected savedItems: %+v", savedItems)
	}
}

func TestDemoStoreAdminCRUDAndDashboard(t *testing.T) {
	ctx := context.Background()
	store := NewDemoStore()

	// Dashboard initial stats reflect seeded published/draft products, low stock, and sample orders.
	stats, err := store.GetDashboardStats(ctx)
	if err != nil {
		t.Fatalf("GetDashboardStats failed: %v", err)
	}
	if stats.PublishedProducts != 12 || stats.DraftProducts != 1 || stats.TotalProducts != 13 {
		t.Fatalf("unexpected product counts: %+v", stats)
	}
	if stats.LowStockCount < 2 || stats.OutOfStockCount < 1 {
		t.Fatalf("expected low-stock & out-of-stock alerts, got %+v", stats)
	}
	if stats.TotalOrders != 3 || stats.TotalRevenue <= 0 {
		t.Fatalf("unexpected initial order stats: %+v", stats)
	}

	// Category CRUD + in-use delete protection
	if err := store.DeleteCategory(ctx, "1"); !errors.Is(err, ErrCategoryInUse) {
		t.Fatalf("expected ErrCategoryInUse when deleting category with products, got %v", err)
	}

	newCat, err := store.CreateCategory(ctx, models.CategoryInput{
		Name:        "木器",
		Slug:        "woodware",
		Description: "手工木作生活器皿",
		Sort:        5,
		Status:      "published",
	})
	if err != nil {
		t.Fatalf("CreateCategory failed: %v", err)
	}
	if _, err := store.CreateCategory(ctx, models.CategoryInput{Name: "重复", Slug: "woodware"}); !errors.Is(err, ErrConflict) {
		t.Fatalf("expected ErrConflict for duplicate category slug, got %v", err)
	}
	if err := store.UpdateCategorySort(ctx, newCat.ID, 0); err != nil {
		t.Fatalf("UpdateCategorySort failed: %v", err)
	}
	updatedCat, err := store.UpdateCategory(ctx, newCat.ID, models.CategoryInput{
		Name:   "手工木器",
		Slug:   "handcrafted-wood",
		Sort:   0,
		Status: "published",
	})
	if err != nil || updatedCat.Name != "手工木器" {
		t.Fatalf("UpdateCategory failed: %+v err=%v", updatedCat, err)
	}

	// Product CRUD + storefront visibility for draft products
	createdProd, err := store.CreateProduct(ctx, models.ProductInput{
		Name:       "樱桃木茶盘",
		Slug:       "cherry-wood-tray",
		CategoryID: newCat.ID,
		Price:      298.00,
		Stock:      6,
		Status:     "published",
		Featured:   false,
	})
	if err != nil {
		t.Fatalf("CreateProduct failed: %v", err)
	}
	if createdProd.CategorySlug != "handcrafted-wood" || createdProd.SKU == "" {
		t.Fatalf("unexpected created product: %+v", createdProd)
	}

	// Unpublish product -> hidden on storefront, visible in admin
	if err := store.UpdateProductStatus(ctx, createdProd.ID, "draft"); err != nil {
		t.Fatalf("UpdateProductStatus failed: %v", err)
	}
	if _, err := store.GetProduct(ctx, createdProd.Slug); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected draft product hidden from storefront GetProduct, got %v", err)
	}
	adminProd, err := store.GetProductByID(ctx, createdProd.ID)
	if err != nil || adminProd.Status != "draft" {
		t.Fatalf("expected GetProductByID to return draft product, got %+v err=%v", adminProd, err)
	}

	// Stock & featured adjustments
	if err := store.UpdateProductStock(ctx, createdProd.ID, -1); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("expected ErrInvalidInput for negative stock, got %v", err)
	}
	if err := store.UpdateProductStock(ctx, createdProd.ID, 20); err != nil {
		t.Fatalf("UpdateProductStock failed: %v", err)
	}
	if err := store.SetProductFeatured(ctx, createdProd.ID, true); err != nil {
		t.Fatalf("SetProductFeatured failed: %v", err)
	}

	// Delete product then delete now-empty category
	if err := store.DeleteProduct(ctx, createdProd.ID); err != nil {
		t.Fatalf("DeleteProduct failed: %v", err)
	}
	if err := store.DeleteCategory(ctx, newCat.ID); err != nil {
		t.Fatalf("DeleteCategory failed after removing products: %v", err)
	}

	// Order status filter & update + revenue recalculation when cancelled
	pendingOrders, err := store.ListOrdersFiltered(ctx, models.OrderFilter{Status: "pending"})
	if err != nil || len(pendingOrders) != 1 {
		t.Fatalf("expected 1 pending order, got len=%d err=%v", len(pendingOrders), err)
	}
	targetNo := pendingOrders[0].OrderNo
	if _, err := store.UpdateOrderStatus(ctx, targetNo, "invalid_status"); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("expected ErrInvalidInput for bad order status, got %v", err)
	}
	updatedOrd, err := store.UpdateOrderStatus(ctx, targetNo, "cancelled")
	if err != nil || updatedOrd.Status != "cancelled" {
		t.Fatalf("UpdateOrderStatus failed: %+v err=%v", updatedOrd, err)
	}
	afterStats, err := store.GetDashboardStats(ctx)
	if err != nil {
		t.Fatalf("GetDashboardStats after cancel failed: %v", err)
	}
	if afterStats.CancelledOrders != 1 || afterStats.TotalRevenue >= stats.TotalRevenue {
		t.Fatalf("expected cancelled order excluded from revenue: before=%.2f after=%.2f", stats.TotalRevenue, afterStats.TotalRevenue)
	}
}

func TestDirectusStoreAdminCRUD(t *testing.T) {
	var mu sync.Mutex
	orderStatus := "pending"
	deletedProdID := ""

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/items/categories":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"data": []map[string]any{
					{"id": 1, "name": "茶器", "slug": "tea-ware", "sort": 1, "status": "published"},
				},
			})
		case r.Method == http.MethodGet && r.URL.Path == "/items/categories/1":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"data": map[string]any{"id": 1, "name": "茶器", "slug": "tea-ware", "sort": 1, "status": "published"},
			})
		case r.Method == http.MethodPost && r.URL.Path == "/items/categories":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"data": map[string]any{"id": 9, "name": "漆器", "slug": "lacquer", "sort": 9, "status": "published"},
			})
		case r.Method == http.MethodGet && r.URL.Path == "/items/products":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"data": []map[string]any{
					{
						"id": 101, "name": "青瓷盖碗", "slug": "celadon-gaiwan", "sku": "NX-101",
						"price": "268.00", "stock": 3, "status": "published", "featured": 1,
						"category": map[string]any{"id": 1, "name": "茶器", "slug": "tea-ware"},
					},
				},
				"meta": map[string]any{"filter_count": 1, "total_count": 1},
			})
		case r.Method == http.MethodPost && r.URL.Path == "/items/products":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"data": map[string]any{
					"id": 202, "name": "新品茶杯", "slug": "new-cup", "sku": "NX-202",
					"price": "120.00", "stock": 10, "status": "published",
					"category": map[string]any{"id": 1, "name": "茶器", "slug": "tea-ware"},
				},
			})
		case r.Method == http.MethodPatch && r.URL.Path == "/items/products/202":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"data": map[string]any{"id": 202, "name": "新品茶杯", "slug": "new-cup", "status": "draft", "featured": true},
			})
		case r.Method == http.MethodDelete && r.URL.Path == "/items/products/202":
			deletedProdID = "202"
			w.WriteHeader(http.StatusNoContent)
		case r.Method == http.MethodGet && r.URL.Path == "/items/orders":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"data": []map[string]any{
					{"id": 77, "order_no": "NX-20261201-DIRECT", "customer_name": "沈明", "status": orderStatus, "total_amount": "268.00"},
				},
			})
		case r.Method == http.MethodGet && r.URL.Path == "/items/order_items":
			_ = json.NewEncoder(w).Encode(map[string]any{"data": []any{}})
		case r.Method == http.MethodPatch && r.URL.Path == "/items/orders/77":
			var body struct {
				Status string `json:"status"`
			}
			_ = json.NewDecoder(r.Body).Decode(&body)
			orderStatus = body.Status
			_ = json.NewEncoder(w).Encode(map[string]any{
				"data": map[string]any{"id": 77, "order_no": "NX-20261201-DIRECT", "customer_name": "沈明", "status": orderStatus, "total_amount": "268.00"},
			})
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	store := NewDirectusStore(directus.NewClient(directus.Options{BaseURL: srv.URL, Token: "tok"}))
	ctx := context.Background()

	// Deleting category 1 should fail because product 101 belongs to tea-ware.
	if err := store.DeleteCategory(ctx, "1"); !errors.Is(err, ErrCategoryInUse) {
		t.Fatalf("expected ErrCategoryInUse, got %v", err)
	}
	if cat, err := store.CreateCategory(ctx, models.CategoryInput{Name: "漆器", Slug: "lacquer", Sort: 9}); err != nil || cat.ID != "9" {
		t.Fatalf("CreateCategory failed: %+v err=%v", cat, err)
	}

	prod, err := store.CreateProduct(ctx, models.ProductInput{Name: "新品茶杯", Slug: "new-cup", SKU: "NX-202", CategoryID: "1", Price: 120, Stock: 10})
	if err != nil || prod.ID != "202" {
		t.Fatalf("CreateProduct failed: %+v err=%v", prod, err)
	}
	if err := store.UpdateProductStatus(ctx, "202", "draft"); err != nil {
		t.Fatalf("UpdateProductStatus failed: %v", err)
	}
	if err := store.SetProductFeatured(ctx, "202", true); err != nil {
		t.Fatalf("SetProductFeatured failed: %v", err)
	}
	if err := store.DeleteProduct(ctx, "202"); err != nil || deletedProdID != "202" {
		t.Fatalf("DeleteProduct failed: err=%v deleted=%q", err, deletedProdID)
	}

	updatedOrder, err := store.UpdateOrderStatus(ctx, "NX-20261201-DIRECT", "shipped")
	if err != nil || updatedOrder.Status != "shipped" {
		t.Fatalf("UpdateOrderStatus failed: %+v err=%v", updatedOrder, err)
	}

	stats, err := store.GetDashboardStats(ctx)
	if err != nil {
		t.Fatalf("GetDashboardStats failed: %v", err)
	}
	if stats.TotalProducts != 1 || stats.LowStockCount != 1 || stats.ShippedOrders != 1 || stats.TotalRevenue != 268.00 {
		t.Fatalf("unexpected directus dashboard stats: %+v", stats)
	}
}

func TestProductionInputValidation(t *testing.T) {
	// Reject invalid email, invalid phone, excessive quantity.
	if err := ValidateOrderInput(models.CreateOrderInput{
		CustomerName:    "林清和",
		CustomerPhone:   "13800138000",
		CustomerEmail:   "not-an-email",
		ShippingAddress: "杭州市西湖区",
		Items:           []models.OrderItemInput{{ProductID: "101", Quantity: 1}},
	}); !errors.Is(err, ErrInvalidOrder) {
		t.Fatalf("expected invalid email rejected, got %v", err)
	}

	if err := ValidateOrderInput(models.CreateOrderInput{
		CustomerName:    "林清和",
		CustomerPhone:   "abc",
		ShippingAddress: "杭州市西湖区",
		Items:           []models.OrderItemInput{{ProductID: "101", Quantity: 1}},
	}); !errors.Is(err, ErrInvalidOrder) {
		t.Fatalf("expected invalid phone rejected, got %v", err)
	}

	if err := ValidateOrderInput(models.CreateOrderInput{
		CustomerName:    "林清和",
		CustomerPhone:   "13800138000",
		ShippingAddress: "杭州市西湖区",
		Items:           []models.OrderItemInput{{ProductID: "101", Quantity: MaxOrderItemQuantity + 1}},
	}); !errors.Is(err, ErrInvalidOrder) {
		t.Fatalf("expected quantity over limit rejected, got %v", err)
	}

	// Reject javascript: image URL and out-of-range price.
	if _, err := ValidateProductInput(models.ProductInput{
		Name:     "青瓷杯",
		Price:    120,
		Stock:    5,
		ImageURL: "javascript:alert(1)",
	}); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("expected dangerous image URL rejected, got %v", err)
	}

	if _, err := ValidateProductInput(models.ProductInput{
		Name:  "青瓷杯",
		Price: MaxProductPrice + 100,
		Stock: 5,
	}); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("expected excessive product price rejected, got %v", err)
	}
}
