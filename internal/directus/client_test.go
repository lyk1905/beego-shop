package directus

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
)

func TestClientAuthAndRefresh(t *testing.T) {
	var loginCalls atomic.Int32
	var catCalls atomic.Int32

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/server/ping":
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte("pong"))
		case "/auth/login":
			n := loginCalls.Add(1)
			token := "token-1"
			if n > 1 {
				token = "token-2"
			}
			_ = json.NewEncoder(w).Encode(map[string]any{
				"data": map[string]any{"access_token": token},
			})
		case "/items/categories":
			call := catCalls.Add(1)
			auth := r.Header.Get("Authorization")
			if call == 1 && auth == "Bearer token-1" {
				// Simulate expired token on first request to verify auto-refresh.
				w.WriteHeader(http.StatusUnauthorized)
				_ = json.NewEncoder(w).Encode(map[string]any{
					"errors": []map[string]any{
						{"message": "Token expired", "extensions": map[string]string{"code": "TOKEN_EXPIRED"}},
					},
				})
				return
			}
			if auth != "Bearer token-2" {
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]any{
				"data": []map[string]any{
					{"id": 1, "name": "茶器", "slug": "tea-ware", "sort": 1, "status": "published"},
				},
			})
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	client := NewClient(Options{
		BaseURL:  srv.URL,
		Email:    "admin@example.com",
		Password: "secret",
	})

	if err := client.Ping(context.Background()); err != nil {
		t.Fatalf("Ping failed: %v", err)
	}

	cats, err := client.ListCategories(context.Background())
	if err != nil {
		t.Fatalf("ListCategories failed: %v", err)
	}
	if len(cats) != 1 || cats[0].Slug != "tea-ware" {
		t.Fatalf("unexpected categories: %+v", cats)
	}
	if loginCalls.Load() != 2 {
		t.Fatalf("expected 2 login calls (initial + refresh), got %d", loginCalls.Load())
	}
}

func TestClientProductsAndFlexTypes(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("Authorization"); got != "Bearer static-tok" {
			t.Errorf("unexpected Authorization header: %q", got)
		}
		switch r.URL.Path {
		case "/items/products":
			q := r.URL.Query()
			if q.Get("filter[category][slug][_eq]") != "tea-ware" {
				t.Errorf("expected category slug filter tea-ware, got %q", q.Get("filter[category][slug][_eq]"))
			}
			if q.Get("search") != "青瓷" {
				t.Errorf("expected search=青瓷, got %q", q.Get("search"))
			}
			if q.Get("sort") != "price" {
				t.Errorf("expected sort=price, got %q", q.Get("sort"))
			}
			// Simulate MySQL DECIMAL string prices and tinyint featured=1
			_ = json.NewEncoder(w).Encode(map[string]any{
				"data": []map[string]any{
					{
						"id":            101,
						"name":          "青瓷盖碗",
						"slug":          "celadon-gaiwan",
						"sku":           "NX-001",
						"category":      map[string]any{"id": 1, "name": "茶器", "slug": "tea-ware"},
						"price":         "268.50",
						"compare_price": "318.00",
						"stock":         8,
						"image":         "file-uuid-1234",
						"featured":      1,
						"status":        "published",
					},
				},
				"meta": map[string]any{"filter_count": 5, "total_count": 12},
			})
		case "/items/products/999":
			w.WriteHeader(http.StatusNotFound)
			_ = json.NewEncoder(w).Encode(map[string]any{
				"errors": []map[string]any{
					{"message": "Not found", "extensions": map[string]string{"code": "FORBIDDEN"}},
				},
			})
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	client := NewClient(Options{
		BaseURL:   srv.URL,
		PublicURL: "https://cdn.example.com",
		Token:     "static-tok",
	})

	products, total, err := client.ListProducts(context.Background(), ProductQuery{
		CategorySlug: "tea-ware",
		Search:       "青瓷",
		Sort:         "price_asc",
		Page:         1,
		Limit:        10,
	})
	if err != nil {
		t.Fatalf("ListProducts failed: %v", err)
	}
	if total != 5 || len(products) != 1 {
		t.Fatalf("expected total=5 len=1, got total=%d len=%d", total, len(products))
	}
	p := products[0]
	if string(p.ID) != "101" || float64(p.Price) != 268.50 || !bool(p.Featured) {
		t.Fatalf("unexpected parsed product: %+v", p)
	}
	if p.Category.Slug != "tea-ware" || p.Category.Name != "茶器" {
		t.Fatalf("unexpected category ref: %+v", p.Category)
	}
	if got := client.AssetURL(string(p.Image)); got != "https://cdn.example.com/assets/file-uuid-1234" {
		t.Fatalf("unexpected AssetURL: %q", got)
	}

	_, err = client.GetProductByID(context.Background(), "999")
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}

func TestClientOrdersCRUD(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/items/orders":
			var body CreateOrderPayload
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Fatalf("decode order payload: %v", err)
			}
			_ = json.NewEncoder(w).Encode(map[string]any{
				"data": map[string]any{
					"id":               42,
					"order_no":         body.OrderNo,
					"customer_name":    body.CustomerName,
					"customer_phone":   body.CustomerPhone,
					"shipping_address": body.ShippingAddress,
					"payment_method":   body.PaymentMethod,
					"status":           body.Status,
					"subtotal":         body.Subtotal,
					"shipping_fee":     body.ShippingFee,
					"total_amount":     body.TotalAmount,
				},
			})
		case r.Method == http.MethodPost && r.URL.Path == "/items/order_items":
			var body []CreateOrderItemPayload
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Fatalf("decode order_items payload: %v", err)
			}
			_ = json.NewEncoder(w).Encode(map[string]any{
				"data": []map[string]any{
					{
						"id":           7,
						"order":        42,
						"product":      101,
						"product_slug": body[0].ProductSlug,
						"product_name": body[0].ProductName,
						"unit_price":   body[0].UnitPrice,
						"quantity":     body[0].Quantity,
						"subtotal":     body[0].Subtotal,
					},
				},
			})
		case r.Method == http.MethodPatch && r.URL.Path == "/items/products/101":
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"data":{"id":101,"stock":6}}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	client := NewClient(Options{BaseURL: srv.URL, Token: "tok"})
	order, err := client.CreateOrder(context.Background(), CreateOrderPayload{
		OrderNo:         "NX-20261201-ABCDEF",
		CustomerName:    "林清和",
		CustomerPhone:   "13800138000",
		ShippingAddress: "杭州市西湖区南山路 1 号",
		PaymentMethod:   "online",
		Status:          "confirmed",
		Subtotal:        536.00,
		ShippingFee:     0,
		TotalAmount:     536.00,
	})
	if err != nil {
		t.Fatalf("CreateOrder failed: %v", err)
	}
	if string(order.ID) != "42" {
		t.Fatalf("expected order ID 42, got %q", order.ID)
	}

	items, err := client.CreateOrderItems(context.Background(), []CreateOrderItemPayload{
		{
			Order:       42,
			Product:     101,
			ProductSlug: "celadon-gaiwan",
			ProductName: "青瓷盖碗",
			UnitPrice:   268.00,
			Quantity:    2,
			Subtotal:    536.00,
		},
	})
	if err != nil {
		t.Fatalf("CreateOrderItems failed: %v", err)
	}
	if len(items) != 1 || items[0].Quantity != 2 {
		t.Fatalf("unexpected created items: %+v", items)
	}

	if err := client.UpdateProductStock(context.Background(), "101", 6); err != nil {
		t.Fatalf("UpdateProductStock failed: %v", err)
	}
}
