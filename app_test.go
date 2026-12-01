package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"

	"github.com/beego/beego/v2/server/web"

	"beego-shop/controllers"
	"beego-shop/internal/service"
	"beego-shop/routers"
)

func setupBeegoForTest(t *testing.T) {
	t.Helper()
	wd, err := os.Getwd()
	if err != nil {
		t.Fatalf("getwd: %v", err)
	}
	routers.Register()
	web.TestBeegoInit(wd)
	controllers.SetStore(service.NewDemoStore())
}

func performRequest(req *http.Request) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	web.BeeApp.Handlers.ServeHTTP(rec, req)
	return rec
}

func TestStorefrontPagesAndCheckoutFlow(t *testing.T) {
	setupBeegoForTest(t)

	// 1. Home page
	rec := performRequest(httptest.NewRequest(http.MethodGet, "/", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET / expected 200, got %d", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "南巷市集") || !strings.Contains(rec.Body.String(), "青瓷盖碗") {
		t.Fatalf("GET / missing expected storefront content")
	}

	// 2. Category & product search pages
	rec = performRequest(httptest.NewRequest(http.MethodGet, "/categories/tea-ware?sort=price_asc", nil))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "茶器") {
		t.Fatalf("GET /categories/tea-ware failed: code=%d", rec.Code)
	}

	rec = performRequest(httptest.NewRequest(http.MethodGet, "/products/celadon-gaiwan", nil))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "浙江龙泉") {
		t.Fatalf("GET /products/celadon-gaiwan failed: code=%d", rec.Code)
	}

	// 3. Add item to cart via POST /cart/add (capture session cookie)
	form := url.Values{
		"product_id": {"101"},
		"quantity":   {"2"},
		"return_to":  {"/cart"},
	}
	addReq := httptest.NewRequest(http.MethodPost, "/cart/add", strings.NewReader(form.Encode()))
	addReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec = performRequest(addReq)
	if rec.Code != http.StatusSeeOther {
		t.Fatalf("POST /cart/add expected 303, got %d", rec.Code)
	}
	cookies := rec.Result().Cookies()
	if len(cookies) == 0 {
		t.Fatalf("expected session cookie after POST /cart/add")
	}

	// 4. View cart with session cookie
	cartReq := httptest.NewRequest(http.MethodGet, "/cart", nil)
	for _, ck := range cookies {
		cartReq.AddCookie(ck)
	}
	rec = performRequest(cartReq)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "¥536.00") {
		t.Fatalf("GET /cart expected 200 with ¥536.00, got code=%d", rec.Code)
	}

	// 5. Submit checkout form
	checkoutForm := url.Values{
		"customer_name":    {"沈明"},
		"customer_phone":   {"13800138000"},
		"customer_email":   {"shen@example.com"},
		"shipping_address": {"杭州市上城区南宋御街 88 号"},
		"payment_method":   {"wechat"},
		"note":             {"请加固包装"},
	}
	coReq := httptest.NewRequest(http.MethodPost, "/checkout", strings.NewReader(checkoutForm.Encode()))
	coReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	for _, ck := range cookies {
		coReq.AddCookie(ck)
	}
	rec = performRequest(coReq)
	if rec.Code != http.StatusSeeOther {
		t.Fatalf("POST /checkout expected 303, got %d body=%s", rec.Code, rec.Body.String())
	}
	orderPath := rec.Header().Get("Location")
	if !strings.HasPrefix(orderPath, "/orders/NX-") {
		t.Fatalf("unexpected redirect location after checkout: %q", orderPath)
	}

	// 6. Visit order detail page
	orderReq := httptest.NewRequest(http.MethodGet, orderPath, nil)
	rec = performRequest(orderReq)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "沈明") || !strings.Contains(rec.Body.String(), "¥536.00") {
		t.Fatalf("GET %s failed: code=%d", orderPath, rec.Code)
	}
}

func TestJSONAPIFlow(t *testing.T) {
	setupBeegoForTest(t)

	// Health check
	rec := performRequest(httptest.NewRequest(http.MethodGet, "/api/v1/health", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/v1/health expected 200, got %d", rec.Code)
	}

	// List products
	rec = performRequest(httptest.NewRequest(http.MethodGet, "/api/v1/products?category=tea-ware", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/v1/products expected 200, got %d", rec.Code)
	}
	var prodResp struct {
		Items []struct {
			ID   string `json:"id"`
			Slug string `json:"slug"`
		} `json:"items"`
		Total int `json:"total"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &prodResp); err != nil {
		t.Fatalf("unmarshal products: %v", err)
	}
	if prodResp.Total == 0 || len(prodResp.Items) == 0 {
		t.Fatalf("expected non-empty product list")
	}

	// Add to cart via JSON API
	addPayload := []byte(`{"product_id":"101","quantity":1}`)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/cart/items", bytes.NewReader(addPayload))
	req.Header.Set("Content-Type", "application/json")
	rec = performRequest(req)
	if rec.Code != http.StatusOK {
		t.Fatalf("POST /api/v1/cart/items expected 200, got %d body=%s", rec.Code, rec.Body.String())
	}
	cookies := rec.Result().Cookies()

	// Create order from session cart via JSON API
	orderPayload := []byte(`{
		"customer_name": "周宁",
		"customer_phone": "13900139000",
		"shipping_address": "北京市东城区"
	}`)
	orderReq := httptest.NewRequest(http.MethodPost, "/api/v1/orders", bytes.NewReader(orderPayload))
	orderReq.Header.Set("Content-Type", "application/json")
	for _, ck := range cookies {
		orderReq.AddCookie(ck)
	}
	rec = performRequest(orderReq)
	if rec.Code != http.StatusCreated {
		t.Fatalf("POST /api/v1/orders expected 201, got %d body=%s", rec.Code, rec.Body.String())
	}
	var orderResp struct {
		Data struct {
			OrderNo     string  `json:"order_no"`
			TotalAmount float64 `json:"total_amount"`
		} `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &orderResp); err != nil {
		t.Fatalf("unmarshal order: %v", err)
	}
	if !strings.HasPrefix(orderResp.Data.OrderNo, "NX-") || orderResp.Data.TotalAmount != 268.00 {
		t.Fatalf("unexpected order response: %+v", orderResp.Data)
	}

	// Retrieve order via JSON API
	rec = performRequest(httptest.NewRequest(http.MethodGet, "/api/v1/orders/"+orderResp.Data.OrderNo, nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/v1/orders/%s expected 200, got %d", orderResp.Data.OrderNo, rec.Code)
	}
}
