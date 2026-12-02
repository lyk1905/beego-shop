package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/beego/beego/v2/server/web"
	"golang.org/x/crypto/bcrypt"

	"beego-shop/controllers"
	"beego-shop/internal/service"
	"beego-shop/routers"
)

var csrfInputRe = regexp.MustCompile(`name="_csrf"\s+value="([^"]+)"`)

func setupBeegoForTest(t *testing.T) {
	t.Helper()
	wd, err := os.Getwd()
	if err != nil {
		t.Fatalf("getwd: %v", err)
	}
	routers.Register()
	web.TestBeegoInit(wd)
	controllers.SetStore(service.NewMemoryStore())
	controllers.ResetLoginRateLimiter()
	controllers.ConfigureLoginRateLimit(5, 15*time.Minute)
}

func performRequest(req *http.Request) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	handler := controllers.CookieSecurityMiddleware(false)(web.BeeApp.Handlers)
	handler.ServeHTTP(rec, req)
	return rec
}

func extractCSRFToken(t *testing.T, html string) string {
	t.Helper()
	m := csrfInputRe.FindStringSubmatch(html)
	if len(m) < 2 || m[1] == "" {
		t.Fatalf("CSRF token input not found in HTML response")
	}
	return m[1]
}

func mergeCookies(existing []*http.Cookie, added []*http.Cookie) []*http.Cookie {
	byName := make(map[string]*http.Cookie, len(existing)+len(added))
	for _, c := range existing {
		byName[c.Name] = c
	}
	for _, c := range added {
		byName[c.Name] = c
	}
	out := make([]*http.Cookie, 0, len(byName))
	for _, c := range byName {
		out = append(out, c)
	}
	return out
}

func TestStorefrontPagesAndCheckoutFlow(t *testing.T) {
	setupBeegoForTest(t)

	// 1. Home page: verify production copy (no demo/Directus debug leaks) & security headers.
	rec := performRequest(httptest.NewRequest(http.MethodGet, "/", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET / expected 200, got %d", rec.Code)
	}
	homeBody := rec.Body.String()
	if !strings.Contains(homeBody, "南巷市集") || !strings.Contains(homeBody, "青瓷盖碗") {
		t.Fatalf("GET / missing expected storefront content")
	}
	for _, forbidden := range []string{"演示", "Directus", "Beego", "admin123", "默认账号"} {
		if strings.Contains(homeBody, forbidden) {
			t.Fatalf("GET / should not expose internal/demo string %q", forbidden)
		}
	}
	if rec.Header().Get("X-Content-Type-Options") != "nosniff" || rec.Header().Get("X-Frame-Options") != "DENY" {
		t.Fatalf("missing security headers on GET /: %+v", rec.Header())
	}

	cookies := rec.Result().Cookies()
	csrfToken := extractCSRFToken(t, homeBody)

	// 2. Category & product pages
	rec = performRequest(httptest.NewRequest(http.MethodGet, "/categories/tea-ware?sort=price_asc", nil))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "茶器") {
		t.Fatalf("GET /categories/tea-ware failed: code=%d", rec.Code)
	}

	rec = performRequest(httptest.NewRequest(http.MethodGet, "/products/celadon-gaiwan", nil))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "浙江龙泉") {
		t.Fatalf("GET /products/celadon-gaiwan failed: code=%d", rec.Code)
	}

	// 3. POST /cart/add without CSRF token must be rejected with 403.
	badAdd := httptest.NewRequest(http.MethodPost, "/cart/add", strings.NewReader("product_id=101&quantity=1"))
	badAdd.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	for _, ck := range cookies {
		badAdd.AddCookie(ck)
	}
	rec = performRequest(badAdd)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("POST /cart/add without CSRF expected 403, got %d", rec.Code)
	}

	// 4. Add item to cart with valid CSRF token.
	form := url.Values{
		"_csrf":      {csrfToken},
		"product_id": {"101"},
		"quantity":   {"2"},
		"return_to":  {"/cart"},
	}
	addReq := httptest.NewRequest(http.MethodPost, "/cart/add", strings.NewReader(form.Encode()))
	addReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	for _, ck := range cookies {
		addReq.AddCookie(ck)
	}
	rec = performRequest(addReq)
	if rec.Code != http.StatusSeeOther {
		t.Fatalf("POST /cart/add expected 303, got %d body=%s", rec.Code, rec.Body.String())
	}
	cookies = mergeCookies(cookies, rec.Result().Cookies())

	// 5. View cart with session cookie
	cartReq := httptest.NewRequest(http.MethodGet, "/cart", nil)
	for _, ck := range cookies {
		cartReq.AddCookie(ck)
	}
	rec = performRequest(cartReq)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "¥536.00") {
		t.Fatalf("GET /cart expected 200 with ¥536.00, got code=%d", rec.Code)
	}

	// 6. Submit checkout form with CSRF token
	checkoutForm := url.Values{
		"_csrf":            {csrfToken},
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

	// 7. Visit order detail page
	orderReq := httptest.NewRequest(http.MethodGet, orderPath, nil)
	rec = performRequest(orderReq)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "沈明") || !strings.Contains(rec.Body.String(), "¥536.00") {
		t.Fatalf("GET %s failed: code=%d", orderPath, rec.Code)
	}
}

func TestJSONAPIFlowAndHealthSanitization(t *testing.T) {
	setupBeegoForTest(t)

	// Health check returns minimal status only (no internal directus_url / data_source / message)
	rec := performRequest(httptest.NewRequest(http.MethodGet, "/api/v1/health", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/v1/health expected 200, got %d", rec.Code)
	}
	var health map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &health); err != nil {
		t.Fatalf("unmarshal health: %v", err)
	}
	if len(health) != 1 || health["status"] != "ok" {
		t.Fatalf("expected minimal health payload {\"status\":\"ok\"}, got: %+v", health)
	}

	// Non-JSON Content-Type rejected on write API endpoint.
	badAPI := httptest.NewRequest(http.MethodPost, "/api/v1/cart/items", strings.NewReader("product_id=101"))
	badAPI.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec = performRequest(badAPI)
	if rec.Code != http.StatusUnsupportedMediaType {
		t.Fatalf("non-JSON POST /api/v1/cart/items expected 415, got %d", rec.Code)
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

func TestAdminAuthSecurityAndFullWorkflow(t *testing.T) {
	setupBeegoForTest(t)

	// Configure bcrypt hash authentication.
	passHash, err := bcrypt.GenerateFromPassword([]byte("Prod#AdminPass2026!"), bcrypt.MinCost)
	if err != nil {
		t.Fatalf("bcrypt hash: %v", err)
	}
	controllers.SetAdminAuth(controllers.AdminAuthConfig{
		Username:     "opsadmin",
		PasswordHash: string(passHash),
	})

	// 1. Unauthenticated requests to /admin and /admin/* must redirect to /admin/login.
	rec := performRequest(httptest.NewRequest(http.MethodGet, "/admin", nil))
	if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/admin/login" {
		t.Fatalf("GET /admin without session expected 303 -> /admin/login, got %d -> %q", rec.Code, rec.Header().Get("Location"))
	}

	// Verify Secure + HSTS headers when behind HTTPS reverse proxy.
	httpsReq := httptest.NewRequest(http.MethodGet, "/admin/login", nil)
	httpsReq.Header.Set("X-Forwarded-Proto", "https")
	rec = performRequest(httpsReq)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /admin/login expected 200, got %d", rec.Code)
	}
	if rec.Header().Get("Strict-Transport-Security") == "" {
		t.Fatalf("expected HSTS header on HTTPS request")
	}
	setCookies := strings.Join(rec.Header().Values("Set-Cookie"), "; ")
	if !strings.Contains(setCookies, "HttpOnly") || !strings.Contains(setCookies, "SameSite=Lax") || !strings.Contains(setCookies, "Secure") {
		t.Fatalf("expected hardened cookie flags on HTTPS request, got: %q", setCookies)
	}

	loginHTML := rec.Body.String()
	for _, forbidden := range []string{"默认账号", "admin123", "演示", "Directus"} {
		if strings.Contains(loginHTML, forbidden) {
			t.Fatalf("GET /admin/login must not contain %q", forbidden)
		}
	}

	sessionCookies := rec.Result().Cookies()
	csrfToken := extractCSRFToken(t, loginHTML)

	// 2. Login rate limiting: 3 failures when configured with limit=3 triggers 429 on 4th try.
	controllers.ConfigureLoginRateLimit(3, 15*time.Minute)
	for i := 0; i < 3; i++ {
		badForm := url.Values{"_csrf": {csrfToken}, "username": {"opsadmin"}, "password": {"wrong-pass"}}
		req := httptest.NewRequest(http.MethodPost, "/admin/login", strings.NewReader(badForm.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		req.RemoteAddr = "10.0.0.9:12345"
		for _, ck := range sessionCookies {
			req.AddCookie(ck)
		}
		rec = performRequest(req)
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("attempt %d expected 401, got %d", i+1, rec.Code)
		}
	}
	blockedForm := url.Values{"_csrf": {csrfToken}, "username": {"opsadmin"}, "password": {"Prod#AdminPass2026!"}}
	blockedReq := httptest.NewRequest(http.MethodPost, "/admin/login", strings.NewReader(blockedForm.Encode()))
	blockedReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	blockedReq.RemoteAddr = "10.0.0.9:12345"
	for _, ck := range sessionCookies {
		blockedReq.AddCookie(ck)
	}
	rec = performRequest(blockedReq)
	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("expected 429 Too Many Requests after rate limit exceeded, got %d", rec.Code)
	}
	controllers.ResetLoginRateLimiter()

	// 3. Valid login via bcrypt hash succeeds, regenerates session, and redirects to /admin.
	loginForm := url.Values{"_csrf": {csrfToken}, "username": {"opsadmin"}, "password": {"Prod#AdminPass2026!"}, "next": {"/admin"}}
	loginReq := httptest.NewRequest(http.MethodPost, "/admin/login", strings.NewReader(loginForm.Encode()))
	loginReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	for _, ck := range sessionCookies {
		loginReq.AddCookie(ck)
	}
	rec = performRequest(loginReq)
	if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/admin" {
		t.Fatalf("POST /admin/login expected 303 -> /admin, got %d -> %q", rec.Code, rec.Header().Get("Location"))
	}
	adminCookies := mergeCookies(sessionCookies, rec.Result().Cookies())

	// Fetch dashboard to get the post-login rotated CSRF token.
	dashReq := httptest.NewRequest(http.MethodGet, "/admin", nil)
	for _, ck := range adminCookies {
		dashReq.AddCookie(ck)
	}
	rec = performRequest(dashReq)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "有效总销售额") || !strings.Contains(rec.Body.String(), "低库存预警") {
		t.Fatalf("GET /admin dashboard failed: code=%d", rec.Code)
	}
	if strings.Contains(rec.Body.String(), "演示") {
		t.Fatalf("GET /admin dashboard must not contain demo copy")
	}
	adminCSRF := extractCSRFToken(t, rec.Body.String())

	doAdmin := func(method, target string, form url.Values) *httptest.ResponseRecorder {
		var req *http.Request
		if form != nil {
			if form.Get("_csrf") == "" {
				form.Set("_csrf", adminCSRF)
			}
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

	// 4. Category management: create, sort, update.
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
	rec = doAdmin(http.MethodPost, "/admin/categories/5/sort", url.Values{"sort": {"1"}})
	if rec.Code != http.StatusSeeOther {
		t.Fatalf("POST /admin/categories/5/sort failed: code=%d", rec.Code)
	}

	// 5. Product management: create, unpublish, stock, featured, delete.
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
		t.Fatalf("POST /admin/products failed: code=%d loc=%q", rec.Code, rec.Header().Get("Location"))
	}
	rec = doAdmin(http.MethodPost, "/admin/products/501/status", url.Values{"status": {"draft"}})
	if rec.Code != http.StatusSeeOther {
		t.Fatalf("POST /admin/products/501/status failed: code=%d", rec.Code)
	}
	rec = performRequest(httptest.NewRequest(http.MethodGet, "/products/lacquer-tea-caddy", nil))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected unpublished product hidden on storefront (404), got %d", rec.Code)
	}
	rec = doAdmin(http.MethodPost, "/admin/products/501/stock", url.Values{"stock": {"25"}})
	if rec.Code != http.StatusSeeOther {
		t.Fatalf("POST /admin/products/501/stock failed: code=%d", rec.Code)
	}
	rec = doAdmin(http.MethodPost, "/admin/products/501/featured", url.Values{"featured": {"false"}})
	if rec.Code != http.StatusSeeOther {
		t.Fatalf("POST /admin/products/501/featured failed: code=%d", rec.Code)
	}
	rec = doAdmin(http.MethodPost, "/admin/products/501/delete", url.Values{})
	if rec.Code != http.StatusSeeOther {
		t.Fatalf("POST /admin/products/501/delete failed: code=%d", rec.Code)
	}
	rec = doAdmin(http.MethodPost, "/admin/categories/5/delete", url.Values{})
	if rec.Code != http.StatusSeeOther {
		t.Fatalf("POST /admin/categories/5/delete failed: code=%d", rec.Code)
	}

	// 6. Order management: filter + update status.
	rec = doAdmin(http.MethodGet, "/admin/orders?status=pending", nil)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "NX-20261201-F7A8B9") {
		t.Fatalf("GET /admin/orders?status=pending failed: code=%d", rec.Code)
	}
	rec = doAdmin(http.MethodPost, "/admin/orders/NX-20261201-F7A8B9/status", url.Values{
		"status":    {"shipped"},
		"return_to": {"/admin/orders/NX-20261201-F7A8B9"},
	})
	if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/admin/orders/NX-20261201-F7A8B9" {
		t.Fatalf("POST /admin/orders/.../status failed: code=%d", rec.Code)
	}

	// 7. Logout requires POST + CSRF; GET /admin/logout is rejected and does not clear session.
	rec = doAdmin(http.MethodGet, "/admin/logout", nil)
	if rec.Code != http.StatusNotFound && rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("GET /admin/logout expected 404/405, got %d", rec.Code)
	}
	rec = doAdmin(http.MethodGet, "/admin", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /admin should still be authenticated after rejected GET /admin/logout, got %d", rec.Code)
	}
	rec = doAdmin(http.MethodPost, "/admin/logout", url.Values{})
	if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/admin/login" {
		t.Fatalf("POST /admin/logout expected 303 -> /admin/login, got %d -> %q", rec.Code, rec.Header().Get("Location"))
	}
	rec = doAdmin(http.MethodGet, "/admin", nil)
	if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/admin/login" {
		t.Fatalf("GET /admin after logout should redirect to /admin/login, got %d -> %q", rec.Code, rec.Header().Get("Location"))
	}
}
