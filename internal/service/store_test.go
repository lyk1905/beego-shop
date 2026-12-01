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
