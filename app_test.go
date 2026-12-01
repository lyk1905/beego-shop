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

func TestAdminAuthAndFullWorkflow(t *testing.T) {
	setupBeegoForTest(t)
	controllers.SetAdminCredentials("admin", "secret-pass")
	defer controllers.SetAdminCredentials("admin", "admin123")

	// 1. Unauthenticated requests to /admin and /admin/* must redirect to /admin/login.
	rec := performRequest(httptest.NewRequest(http.MethodGet, "/admin", nil))
	if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/admin/login" {
		t.Fatalf("GET /admin without session expected 303 -> /admin/login, got %d -> %q", rec.Code, rec.Header().Get("Location"))
	}

	rec = performRequest(httptest.NewRequest(http.MethodGet, "/admin/orders?status=pending", nil))
	if rec.Code != http.StatusSeeOther || !strings.HasPrefix(rec.Header().Get("Location"), "/admin/login?next=") {
		t.Fatalf("GET /admin/orders without session expected 303 with next param, got %d -> %q", rec.Code, rec.Header().Get("Location"))
	}

	jsonReq := httptest.NewRequest(http.MethodGet, "/admin", nil)
	jsonReq.Header.Set("Accept", "application/json")
	rec = performRequest(jsonReq)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("JSON GET /admin without session expected 401, got %d", rec.Code)
	}

	// 2. Login page renders and rejects wrong credentials.
	rec = performRequest(httptest.NewRequest(http.MethodGet, "/admin/login", nil))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "管理员登录") {
		t.Fatalf("GET /admin/login failed: code=%d", rec.Code)
	}

	badForm := url.Values{"username": {"admin"}, "password": {"wrong"}}
	badReq := httptest.NewRequest(http.MethodPost, "/admin/login", strings.NewReader(badForm.Encode()))
	badReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec = performRequest(badReq)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("POST /admin/login with bad password expected 401, got %d", rec.Code)
	}

	// 3. Valid login succeeds and sets session cookie.
	loginForm := url.Values{"username": {"admin"}, "password": {"secret-pass"}, "next": {"/admin"}}
	loginReq := httptest.NewRequest(http.MethodPost, "/admin/login", strings.NewReader(loginForm.Encode()))
	loginReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec = performRequest(loginReq)
	if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/admin" {
		t.Fatalf("POST /admin/login expected 303 -> /admin, got %d -> %q", rec.Code, rec.Header().Get("Location"))
	}
	adminCookies := rec.Result().Cookies()
	if len(adminCookies) == 0 {
		t.Fatalf("expected session cookie after admin login")
	}

	doAdmin := func(method, target string, form url.Values) *httptest.ResponseRecorder {
		var req *http.Request
		if form != nil {
			req = httptest.NewRequest(method, target, strings.NewReader(form.Encode()))
			req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		} else {
			req = httptest.NewRequest(method, target, nil)
		}
		for _, ck := range adminCookies {
			req.AddCookie(ck)
		}
		return performRequest(req)
	}

	// 4. Dashboard page renders operational KPIs.
	rec = doAdmin(http.MethodGet, "/admin", nil)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "有效总销售额") || !strings.Contains(rec.Body.String(), "低库存预警") {
		t.Fatalf("GET /admin dashboard failed: code=%d", rec.Code)
	}

	// 5. Category management: list, create, update sort, edit, delete.
	rec = doAdmin(http.MethodGet, "/admin/categories", nil)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "茶器") {
		t.Fatalf("GET /admin/categories failed: code=%d", rec.Code)
	}
	rec = doAdmin(http.MethodPost, "/admin/categories", url.Values{
		"name":        {"漆器"},
		"slug":        {"lacquer-ware"},
		"description": {"大漆手工艺器物"},
		"sort":        {"5"},
		"status":      {"published"},
	})
	if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/admin/categories" {
		t.Fatalf("POST /admin/categories failed: code=%d loc=%q", rec.Code, rec.Header().Get("Location"))
	}
	rec = doAdmin(http.MethodGet, "/admin/categories", nil)
	if !strings.Contains(rec.Body.String(), "漆器") {
		t.Fatalf("created category not found in /admin/categories")
	}

	// Find newly created category ID ("5" in DemoStore).
	rec = doAdmin(http.MethodPost, "/admin/categories/5/sort", url.Values{"sort": {"1"}})
	if rec.Code != http.StatusSeeOther {
		t.Fatalf("POST /admin/categories/5/sort failed: code=%d", rec.Code)
	}
	rec = doAdmin(http.MethodPost, "/admin/categories/5", url.Values{
		"name":   {"大漆器物"},
		"slug":   {"lacquer-ware"},
		"sort":   {"1"},
		"status": {"published"},
	})
	if rec.Code != http.StatusSeeOther {
		t.Fatalf("POST /admin/categories/5 update failed: code=%d", rec.Code)
	}

	// 6. Product management: create, edit, stock update, unpublish (verify storefront hides it), featured toggle, delete.
	rec = doAdmin(http.MethodPost, "/admin/products", url.Values{
		"name":        {"犀皮漆茶罐"},
		"slug":        {"lacquer-tea-caddy"},
		"sku":         {"NX-LQ-001"},
		"category_id": {"5"},
		"price":       {"388.00"},
		"stock":       {"8"},
		"status":      {"published"},
		"featured":    {"true"},
		"summary":     {"传统大漆工艺茶罐"},
	})
	if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/admin/products" {
		t.Fatalf("POST /admin/products failed: code=%d loc=%q body=%s", rec.Code, rec.Header().Get("Location"), rec.Body.String())
	}

	// Verify newly published product appears on storefront.
	rec = performRequest(httptest.NewRequest(http.MethodGet, "/products/lacquer-tea-caddy", nil))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "犀皮漆茶罐") {
		t.Fatalf("expected published product on storefront, got code=%d", rec.Code)
	}

	// Unpublish product 501 -> hidden on storefront, visible in /admin/products?status=draft.
	rec = doAdmin(http.MethodPost, "/admin/products/501/status", url.Values{"status": {"draft"}})
	if rec.Code != http.StatusSeeOther {
		t.Fatalf("POST /admin/products/501/status failed: code=%d", rec.Code)
	}
	rec = performRequest(httptest.NewRequest(http.MethodGet, "/products/lacquer-tea-caddy", nil))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected unpublished product to return 404 on storefront, got %d", rec.Code)
	}
	rec = doAdmin(http.MethodGet, "/admin/products?status=draft&q=犀皮", nil)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "犀皮漆茶罐") {
		t.Fatalf("expected draft product in filtered admin list, got code=%d", rec.Code)
	}

	// Stock & featured quick actions + edit + delete.
	rec = doAdmin(http.MethodPost, "/admin/products/501/stock", url.Values{"stock": {"25"}})
	if rec.Code != http.StatusSeeOther {
		t.Fatalf("POST /admin/products/501/stock failed: code=%d", rec.Code)
	}
	rec = doAdmin(http.MethodPost, "/admin/products/501/featured", url.Values{"featured": {"false"}})
	if rec.Code != http.StatusSeeOther {
		t.Fatalf("POST /admin/products/501/featured failed: code=%d", rec.Code)
	}
	rec = doAdmin(http.MethodGet, "/admin/products/501/edit", nil)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "犀皮漆茶罐") {
		t.Fatalf("GET /admin/products/501/edit failed: code=%d", rec.Code)
	}
	rec = doAdmin(http.MethodPost, "/admin/products/501/delete", nil)
	if rec.Code != http.StatusSeeOther {
		t.Fatalf("POST /admin/products/501/delete failed: code=%d", rec.Code)
	}

	// Delete now-empty category 5.
	rec = doAdmin(http.MethodPost, "/admin/categories/5/delete", nil)
	if rec.Code != http.StatusSeeOther {
		t.Fatalf("POST /admin/categories/5/delete failed: code=%d", rec.Code)
	}

	// 7. Order management: list, filter, detail, update status.
	rec = doAdmin(http.MethodGet, "/admin/orders?status=pending", nil)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "NX-20261201-F7A8B9") {
		t.Fatalf("GET /admin/orders?status=pending failed: code=%d", rec.Code)
	}
	rec = doAdmin(http.MethodPost, "/admin/orders/NX-20261201-F7A8B9/status", url.Values{
		"status":    {"shipped"},
		"return_to": {"/admin/orders/NX-20261201-F7A8B9"},
	})
	if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/admin/orders/NX-20261201-F7A8B9" {
		t.Fatalf("POST /admin/orders/.../status failed: code=%d loc=%q", rec.Code, rec.Header().Get("Location"))
	}
	rec = doAdmin(http.MethodGet, "/admin/orders/NX-20261201-F7A8B9", nil)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "已发货") {
		t.Fatalf("GET /admin/orders/NX-20261201-F7A8B9 expected updated status 已发货, got code=%d", rec.Code)
	}

	// 8. Logout clears session and blocks subsequent /admin access.
	rec = doAdmin(http.MethodPost, "/admin/logout", nil)
	if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/admin/login" {
		t.Fatalf("POST /admin/logout failed: code=%d loc=%q", rec.Code, rec.Header().Get("Location"))
	}
	rec = doAdmin(http.MethodGet, "/admin", nil)
	if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/admin/login" {
		t.Fatalf("GET /admin after logout should redirect to /admin/login, got %d -> %q", rec.Code, rec.Header().Get("Location"))
	}
}
