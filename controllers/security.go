package controllers

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/beego/beego/v2/server/web"
	beecontext "github.com/beego/beego/v2/server/web/context"
)

const (
	csrfSessionKey = "beego_shop_csrf_v1"
	csrfFieldName  = "_csrf"
	csrfHeaderName = "X-CSRF-Token"
)

var (
	securityMu    sync.RWMutex
	sessionSecret string
	cookieSecure  bool
)

// SetSecurityConfig configures runtime web security parameters.
func SetSecurityConfig(secret string, forceSecureCookie bool) {
	securityMu.Lock()
	defer securityMu.Unlock()
	sessionSecret = strings.TrimSpace(secret)
	cookieSecure = forceSecureCookie
}

// SecurityHeadersFilter adds production HTTP security headers to every response.
func SecurityHeadersFilter(ctx *beecontext.Context) {
	ctx.Output.Header("X-Content-Type-Options", "nosniff")
	ctx.Output.Header("X-Frame-Options", "DENY")
	ctx.Output.Header("Referrer-Policy", "strict-origin-when-cross-origin")
	ctx.Output.Header("Permissions-Policy", "camera=(), microphone=(), geolocation=()")
	ctx.Output.Header("Content-Security-Policy",
		"default-src 'self'; img-src 'self' https: http: data:; style-src 'self' 'unsafe-inline'; script-src 'self' 'unsafe-inline'; frame-ancestors 'none'; base-uri 'self'; form-action 'self'")

	if isHTTPSRequest(ctx.Request) {
		ctx.Output.Header("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
	}
}

// EnsureCSRFToken returns the active session's CSRF token, generating a new CSPRNG token if absent.
func EnsureCSRFToken(ctx *beecontext.Context) string {
	if ctx == nil || ctx.Input == nil || ctx.Input.CruSession == nil {
		return ""
	}
	if tok, ok := ctx.Input.Session(csrfSessionKey).(string); ok && len(tok) >= 32 {
		return tok
	}
	tok := generateRandomToken(32)
	_ = ctx.Input.CruSession.Set(ctx.Request.Context(), csrfSessionKey, tok)
	return tok
}

// CSRFProtectFilter validates synchronizer CSRF tokens on state-changing web form requests.
func CSRFProtectFilter(ctx *beecontext.Context) {
	method := ctx.Request.Method
	if method == http.MethodGet || method == http.MethodHead || method == http.MethodOptions || method == http.MethodTrace {
		return
	}

	reqPath := ctx.Input.URL()
	// JSON API endpoints enforce application/json Content-Type rather than HTML form CSRF tokens.
	if strings.HasPrefix(reqPath, "/api/") {
		if ctx.Request.ContentLength > 0 {
			ct := strings.ToLower(ctx.Input.Header("Content-Type"))
			if !strings.Contains(ct, "application/json") {
				ctx.Output.SetStatus(http.StatusUnsupportedMediaType)
				_ = ctx.Output.JSON(map[string]any{"error": "Content-Type must be application/json"}, false, false)
			}
		}
		return
	}

	expected, _ := ctx.Input.Session(csrfSessionKey).(string)
	submitted := strings.TrimSpace(ctx.Input.Header(csrfHeaderName))
	if submitted == "" {
		submitted = strings.TrimSpace(ctx.Request.FormValue(csrfFieldName))
	}

	if expected == "" || submitted == "" || subtle.ConstantTimeCompare([]byte(expected), []byte(submitted)) != 1 {
		ctx.Output.SetStatus(http.StatusForbidden)
		accept := ctx.Input.Header("Accept")
		xrw := ctx.Input.Header("X-Requested-With")
		if strings.Contains(accept, "application/json") || strings.EqualFold(xrw, "XMLHttpRequest") {
			_ = ctx.Output.JSON(map[string]any{
				"ok":    false,
				"error": "安全校验失败，请刷新页面后重试",
			}, false, false)
			return
		}
		ctx.Output.Header("Content-Type", "text/html; charset=utf-8")
		_ = ctx.Output.Body([]byte(`<!DOCTYPE html><html lang="zh-CN"><head><meta charset="UTF-8"><title>请求校验失败</title></head><body style="font-family:sans-serif;max-width:520px;margin:80px auto;padding:24px;"><h1>403 请求校验失败</h1><p>表单安全令牌已过期或无效，请返回并刷新页面后重试。</p><p><a href="javascript:history.back()">返回上一页</a></p></body></html>`))
		return
	}
}

// CookieSecurityMiddleware ensures session cookies carry HttpOnly, SameSite=Lax, and Secure when over HTTPS.
func CookieSecurityMiddleware(forceSecure bool) web.MiddleWare {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			needSecure := forceSecure || isHTTPSRequest(r)
			sw := &secureCookieWriter{
				ResponseWriter: w,
				needSecure:     needSecure,
			}
			next.ServeHTTP(sw, r)
		})
	}
}

type secureCookieWriter struct {
	http.ResponseWriter
	needSecure  bool
	wroteHeader bool
}

func (w *secureCookieWriter) WriteHeader(statusCode int) {
	if !w.wroteHeader {
		w.hardenCookies()
		w.wroteHeader = true
	}
	w.ResponseWriter.WriteHeader(statusCode)
}

func (w *secureCookieWriter) Write(b []byte) (int, error) {
	if !w.wroteHeader {
		w.hardenCookies()
		w.wroteHeader = true
	}
	return w.ResponseWriter.Write(b)
}

func (w *secureCookieWriter) hardenCookies() {
	cookies := w.Header().Values("Set-Cookie")
	if len(cookies) == 0 {
		return
	}
	w.Header().Del("Set-Cookie")
	for _, raw := range cookies {
		lower := strings.ToLower(raw)
		if !strings.Contains(lower, "httponly") {
			raw += "; HttpOnly"
		}
		if !strings.Contains(lower, "samesite=") {
			raw += "; SameSite=Lax"
		}
		if w.needSecure && !strings.Contains(lower, "; secure") && !strings.HasSuffix(lower, "secure") {
			raw += "; Secure"
		}
		w.Header().Add("Set-Cookie", raw)
	}
}

func isHTTPSRequest(r *http.Request) bool {
	if r == nil {
		return false
	}
	if r.TLS != nil {
		return true
	}
	proto := strings.TrimSpace(strings.Split(r.Header.Get("X-Forwarded-Proto"), ",")[0])
	return strings.EqualFold(proto, "https")
}

func generateRandomToken(numBytes int) string {
	b := make([]byte, numBytes)
	if _, err := rand.Read(b); err != nil {
		return hex.EncodeToString([]byte(time.Now().Format(time.RFC3339Nano)))
	}
	return hex.EncodeToString(b)
}

// clientIP extracts the client IP address from reverse proxy headers or RemoteAddr.
func clientIP(r *http.Request) string {
	if r == nil {
		return "unknown"
	}
	if xff := strings.TrimSpace(r.Header.Get("X-Forwarded-For")); xff != "" {
		first := strings.TrimSpace(strings.Split(xff, ",")[0])
		if first != "" {
			return first
		}
	}
	if xri := strings.TrimSpace(r.Header.Get("X-Real-IP")); xri != "" {
		return xri
	}
	host, _, err := net.SplitHostPort(strings.TrimSpace(r.RemoteAddr))
	if err == nil && host != "" {
		return host
	}
	if r.RemoteAddr != "" {
		return r.RemoteAddr
	}
	return "unknown"
}

// LoginRateLimiter tracks failed login attempts within a sliding time window.
type LoginRateLimiter struct {
	mu          sync.Mutex
	maxAttempts int
	window      time.Duration
	attempts    map[string][]time.Time
}

// NewLoginRateLimiter constructs a LoginRateLimiter with the given threshold and window.
func NewLoginRateLimiter(maxAttempts int, window time.Duration) *LoginRateLimiter {
	if maxAttempts <= 0 {
		maxAttempts = 5
	}
	if window <= 0 {
		window = 15 * time.Minute
	}
	return &LoginRateLimiter{
		maxAttempts: maxAttempts,
		window:      window,
		attempts:    make(map[string][]time.Time),
	}
}

func (l *LoginRateLimiter) Configure(maxAttempts int, window time.Duration) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if maxAttempts > 0 {
		l.maxAttempts = maxAttempts
	}
	if window > 0 {
		l.window = window
	}
}

func (l *LoginRateLimiter) Allow(ip, username string) (bool, time.Duration) {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := time.Now()

	accountKey := ip + "|" + strings.ToLower(strings.TrimSpace(username))
	ipKey := "ip|" + ip

	if blocked, retry := l.checkKeyLocked(accountKey, l.maxAttempts, now); blocked {
		return false, retry
	}
	if blocked, retry := l.checkKeyLocked(ipKey, l.maxAttempts*3, now); blocked {
		return false, retry
	}
	return true, 0
}

func (l *LoginRateLimiter) RecordFailure(ip, username string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := time.Now()
	accountKey := ip + "|" + strings.ToLower(strings.TrimSpace(username))
	ipKey := "ip|" + ip
	l.appendLocked(accountKey, now)
	l.appendLocked(ipKey, now)
}

func (l *LoginRateLimiter) Reset(ip, username string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	accountKey := ip + "|" + strings.ToLower(strings.TrimSpace(username))
	delete(l.attempts, accountKey)
}

func (l *LoginRateLimiter) ResetAll() {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.attempts = make(map[string][]time.Time)
}

func (l *LoginRateLimiter) checkKeyLocked(key string, limit int, now time.Time) (bool, time.Duration) {
	cutoff := now.Add(-l.window)
	list := pruneTimestamps(l.attempts[key], cutoff)
	if len(list) == 0 {
		delete(l.attempts, key)
		return false, 0
	}
	l.attempts[key] = list
	if len(list) >= limit {
		retryAfter := list[0].Add(l.window).Sub(now)
		if retryAfter < time.Second {
			retryAfter = time.Second
		}
		return true, retryAfter
	}
	return false, 0
}

func (l *LoginRateLimiter) appendLocked(key string, now time.Time) {
	cutoff := now.Add(-l.window)
	list := pruneTimestamps(l.attempts[key], cutoff)
	l.attempts[key] = append(list, now)
}

func pruneTimestamps(list []time.Time, cutoff time.Time) []time.Time {
	idx := 0
	for idx < len(list) && list[idx].Before(cutoff) {
		idx++
	}
	if idx == 0 {
		return list
	}
	return append([]time.Time(nil), list[idx:]...)
}
