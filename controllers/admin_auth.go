package controllers

import (
	"context"
	"crypto/subtle"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/beego/beego/v2/server/web"
	beecontext "github.com/beego/beego/v2/server/web/context"
	"golang.org/x/crypto/bcrypt"

	"beego-shop/internal/service"
)

const adminSessionUserKey = "beego_shop_admin_user_v1"

// AdminAuthConfig holds administrator login credentials (plaintext or bcrypt hash).
type AdminAuthConfig struct {
	Username     string
	Password     string
	PasswordHash string
}

var (
	adminCredMu      sync.RWMutex
	adminAuthCfg     AdminAuthConfig
	loginRateLimiter = NewLoginRateLimiter(5, 15*time.Minute)
)

// SetAdminAuth configures administrator authentication using either a bcrypt hash or password.
func SetAdminAuth(cfg AdminAuthConfig) {
	adminCredMu.Lock()
	defer adminCredMu.Unlock()
	adminAuthCfg = AdminAuthConfig{
		Username:     strings.TrimSpace(cfg.Username),
		Password:     cfg.Password,
		PasswordHash: strings.TrimSpace(cfg.PasswordHash),
	}
}

// SetAdminCredentials is a convenience helper configuring username + password (primarily for tests).
func SetAdminCredentials(username, password string) {
	SetAdminAuth(AdminAuthConfig{
		Username: username,
		Password: password,
	})
}

// ConfigureLoginRateLimit sets the max failed attempts and sliding window for /admin/login.
func ConfigureLoginRateLimit(maxAttempts int, window time.Duration) {
	loginRateLimiter.Configure(maxAttempts, window)
}

// ResetLoginRateLimiter clears all tracked failed login attempts (useful for tests).
func ResetLoginRateLimiter() {
	loginRateLimiter.ResetAll()
}

// VerifyAdminCredentials validates submitted admin credentials in constant time.
// Fails closed when no credentials have been configured.
func VerifyAdminCredentials(username, password string) bool {
	adminCredMu.RLock()
	cfg := adminAuthCfg
	adminCredMu.RUnlock()

	if cfg.Username == "" || (cfg.PasswordHash == "" && cfg.Password == "") {
		return false
	}

	userOK := subtle.ConstantTimeCompare([]byte(strings.TrimSpace(username)), []byte(cfg.Username)) == 1
	if cfg.PasswordHash != "" {
		passErr := bcrypt.CompareHashAndPassword([]byte(cfg.PasswordHash), []byte(password))
		return userOK && passErr == nil
	}

	passOK := subtle.ConstantTimeCompare([]byte(password), []byte(cfg.Password)) == 1
	return userOK && passOK
}

// AdminAuthFilter is a Beego BeforeRouter middleware protecting /admin and /admin/* routes.
func AdminAuthFilter(ctx *beecontext.Context) {
	reqPath := ctx.Input.URL()
	if reqPath == "/admin/login" || reqPath == "/admin/logout" {
		return
	}

	ctx.Output.Header("Cache-Control", "no-store")

	if user, ok := ctx.Input.Session(adminSessionUserKey).(string); ok && strings.TrimSpace(user) != "" {
		return
	}

	accept := ctx.Input.Header("Accept")
	if strings.Contains(accept, "application/json") && !strings.Contains(accept, "text/html") {
		ctx.Output.SetStatus(http.StatusUnauthorized)
		_ = ctx.Output.JSON(map[string]any{"error": "admin authentication required"}, false, false)
		return
	}

	next := sanitizeAdminRedirect(ctx.Request.URL.RequestURI(), "/admin")
	target := "/admin/login"
	if next != "" && next != "/admin" {
		target += "?next=" + url.QueryEscape(next)
	}
	ctx.Redirect(http.StatusSeeOther, target)
}

func sanitizeAdminRedirect(raw, fallback string) string {
	ret := strings.TrimSpace(raw)
	if strings.HasPrefix(ret, "/admin") && !strings.HasPrefix(ret, "//") {
		if ret == "/admin/login" || ret == "/admin/logout" {
			return fallback
		}
		return ret
	}
	return fallback
}

// AdminBaseController provides shared admin layout, session info, CSRF token, flash messages, and helpers.
type AdminBaseController struct {
	web.Controller
}

func (c *AdminBaseController) Prepare() {
	c.Layout = "admin/layout.tpl"

	storeMu.RLock()
	title := appTitle
	storeMu.RUnlock()

	adminUser, _ := c.GetSession(adminSessionUserKey).(string)
	flash := web.ReadFromRequest(&c.Controller)

	c.Data["AppName"] = title
	c.Data["PageTitle"] = "管理后台 · " + title
	c.Data["SectionTitle"] = "管理后台"
	c.Data["AdminUser"] = adminUser
	c.Data["CurrentPath"] = c.Ctx.Input.URL()
	c.Data["CurrentURI"] = c.Ctx.Request.URL.RequestURI()
	c.Data["CSRFToken"] = EnsureCSRFToken(c.Ctx)
	c.Data["FlashNotice"] = flash.Data["notice"]
	c.Data["FlashError"] = flash.Data["error"]
	c.Data["LowStockThreshold"] = service.LowStockThreshold
	c.Data["OrderStatuses"] = service.ValidOrderStatuses
	c.Data["ProductStatuses"] = service.ValidProductStatuses
	c.Data["CategoryStatuses"] = service.ValidCategoryStatuses
	c.Data["AccentTones"] = service.ValidAccentTones
}

func (c *AdminBaseController) reqContext() (context.Context, context.CancelFunc) {
	return context.WithTimeout(c.Ctx.Request.Context(), 10*time.Second)
}

func (c *AdminBaseController) setFlashNotice(msg string) {
	flash := web.NewFlash()
	flash.Notice("%s", msg)
	flash.Store(&c.Controller)
}

func (c *AdminBaseController) setFlashError(msg string) {
	flash := web.NewFlash()
	flash.Error("%s", msg)
	flash.Store(&c.Controller)
}

func (c *AdminBaseController) safeReturnTo(fallback string) string {
	return sanitizeAdminRedirect(c.GetString("return_to"), fallback)
}

func (c *AdminBaseController) renderAdminError(status int, title, message string) {
	c.Ctx.Output.SetStatus(status)
	c.Data["PageTitle"] = title + " · 管理后台"
	c.Data["SectionTitle"] = title
	c.Data["ErrorCode"] = status
	c.Data["ErrorTitle"] = title
	c.Data["ErrorMessage"] = message
	c.TplName = "admin/error.tpl"
}

// AdminAuthController handles administrator login and logout.
type AdminAuthController struct {
	web.Controller
}

func (c *AdminAuthController) LoginPage() {
	c.Ctx.Output.Header("Cache-Control", "no-store")
	if user, ok := c.GetSession(adminSessionUserKey).(string); ok && strings.TrimSpace(user) != "" {
		c.Redirect(sanitizeAdminRedirect(c.GetString("next"), "/admin"), http.StatusSeeOther)
		return
	}

	c.renderLoginForm("", "", sanitizeAdminRedirect(c.GetString("next"), "/admin"))
}

func (c *AdminAuthController) LoginSubmit() {
	c.Ctx.Output.Header("Cache-Control", "no-store")
	username := strings.TrimSpace(c.GetString("username"))
	password := c.GetString("password")
	next := sanitizeAdminRedirect(c.GetString("next"), "/admin")
	ip := clientIP(c.Ctx.Request)

	if allowed, retryAfter := loginRateLimiter.Allow(ip, username); !allowed {
		minutes := int(retryAfter.Minutes()) + 1
		c.Ctx.Output.Header("Retry-After", fmt.Sprintf("%d", int(retryAfter.Seconds())))
		c.Ctx.Output.SetStatus(http.StatusTooManyRequests)
		c.renderLoginForm(username, fmt.Sprintf("登录尝试过于频繁，请约 %d 分钟后再试。", minutes), next)
		return
	}

	if !VerifyAdminCredentials(username, password) {
		loginRateLimiter.RecordFailure(ip, username)
		log.Printf("[beego-shop] failed admin login attempt user=%q ip=%s", username, ip)
		c.Ctx.Output.SetStatus(http.StatusUnauthorized)
		c.renderLoginForm(username, "账号或密码不正确，请重试。", next)
		return
	}

	loginRateLimiter.Reset(ip, username)
	if web.GlobalSessions != nil {
		if regenerated, err := web.GlobalSessions.SessionRegenerateID(c.Ctx.ResponseWriter, c.Ctx.Request); err == nil && regenerated != nil {
			c.Ctx.Input.CruSession = regenerated
			c.CruSession = regenerated
		}
	}
	_ = c.SetSession(adminSessionUserKey, username)
	_ = c.SetSession(csrfSessionKey, generateRandomToken(32))

	flash := web.NewFlash()
	flash.Notice("欢迎回来，%s。", username)
	flash.Store(&c.Controller)
	c.Redirect(next, http.StatusSeeOther)
}

func (c *AdminAuthController) Logout() {
	c.Ctx.Output.Header("Cache-Control", "no-store")
	_ = c.DelSession(adminSessionUserKey)
	_ = c.DelSession(csrfSessionKey)
	if web.GlobalSessions != nil {
		web.GlobalSessions.SessionDestroy(c.Ctx.ResponseWriter, c.Ctx.Request)
	}
	flash := web.NewFlash()
	flash.Notice("已安全退出管理后台。")
	flash.Store(&c.Controller)
	c.Redirect("/admin/login", http.StatusSeeOther)
}

func (c *AdminAuthController) renderLoginForm(username, formErr, next string) {
	storeMu.RLock()
	title := appTitle
	storeMu.RUnlock()

	flash := web.ReadFromRequest(&c.Controller)

	c.Layout = ""
	c.Data["AppName"] = title
	c.Data["PageTitle"] = "管理员登录 · " + title
	c.Data["Username"] = username
	c.Data["Next"] = next
	c.Data["CSRFToken"] = EnsureCSRFToken(c.Ctx)
	c.Data["FormError"] = formErr
	c.Data["FlashNotice"] = flash.Data["notice"]
	c.Data["FlashError"] = flash.Data["error"]
	c.TplName = "admin/login.tpl"
}
