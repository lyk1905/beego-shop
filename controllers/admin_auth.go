package controllers

import (
	"context"
	"crypto/subtle"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/beego/beego/v2/server/web"
	beecontext "github.com/beego/beego/v2/server/web/context"

	"beego-shop/internal/service"
)

const adminSessionUserKey = "beego_shop_admin_user_v1"

var (
	adminCredMu   sync.RWMutex
	adminUsername = "admin"
	adminPassword = "admin123"
)

// SetAdminCredentials configures the admin login credentials used by /admin/login.
func SetAdminCredentials(username, password string) {
	adminCredMu.Lock()
	defer adminCredMu.Unlock()
	if u := strings.TrimSpace(username); u != "" {
		adminUsername = u
	}
	if p := strings.TrimSpace(password); p != "" {
		adminPassword = p
	}
}

// GetAdminCredentials returns the configured admin username and password.
func GetAdminCredentials() (string, string) {
	adminCredMu.RLock()
	defer adminCredMu.RUnlock()
	return adminUsername, adminPassword
}

// VerifyAdminCredentials checks submitted login credentials in constant time.
func VerifyAdminCredentials(username, password string) bool {
	expectedUser, expectedPass := GetAdminCredentials()
	userOK := subtle.ConstantTimeCompare([]byte(strings.TrimSpace(username)), []byte(expectedUser)) == 1
	passOK := subtle.ConstantTimeCompare([]byte(password), []byte(expectedPass)) == 1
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

// AdminBaseController provides shared admin layout, session info, flash messages, and helpers.
type AdminBaseController struct {
	web.Controller
}

func (c *AdminBaseController) Prepare() {
	c.Layout = "admin/layout.tpl"
	store := GetStore()

	storeMu.RLock()
	title := appTitle
	storeMu.RUnlock()

	adminUser, _ := c.GetSession(adminSessionUserKey).(string)
	flash := web.ReadFromRequest(&c.Controller)

	c.Data["AppName"] = title
	c.Data["PageTitle"] = "管理后台 · " + title
	c.Data["SectionTitle"] = "管理后台"
	c.Data["DataSource"] = store.DataSource()
	c.Data["AdminUser"] = adminUser
	c.Data["CurrentPath"] = c.Ctx.Input.URL()
	c.Data["CurrentURI"] = c.Ctx.Request.URL.RequestURI()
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
	if user, ok := c.GetSession(adminSessionUserKey).(string); ok && strings.TrimSpace(user) != "" {
		c.Redirect(sanitizeAdminRedirect(c.GetString("next"), "/admin"), http.StatusSeeOther)
		return
	}

	c.renderLoginForm("", "", sanitizeAdminRedirect(c.GetString("next"), "/admin"))
}

func (c *AdminAuthController) LoginSubmit() {
	username := strings.TrimSpace(c.GetString("username"))
	password := c.GetString("password")
	next := sanitizeAdminRedirect(c.GetString("next"), "/admin")

	if !VerifyAdminCredentials(username, password) {
		c.Ctx.Output.SetStatus(http.StatusUnauthorized)
		c.renderLoginForm(username, "账号或密码不正确，请重试。", next)
		return
	}

	_ = c.SetSession(adminSessionUserKey, username)
	flash := web.NewFlash()
	flash.Notice("欢迎回来，%s！", username)
	flash.Store(&c.Controller)
	c.Redirect(next, http.StatusSeeOther)
}

func (c *AdminAuthController) Logout() {
	_ = c.DelSession(adminSessionUserKey)
	flash := web.NewFlash()
	flash.Notice("已安全退出管理后台。")
	flash.Store(&c.Controller)
	c.Redirect("/admin/login", http.StatusSeeOther)
}

func (c *AdminAuthController) renderLoginForm(username, formErr, next string) {
	store := GetStore()
	storeMu.RLock()
	title := appTitle
	storeMu.RUnlock()

	flash := web.ReadFromRequest(&c.Controller)
	expectedUser, expectedPass := GetAdminCredentials()
	showDevHint := store.DataSource() == "demo" || (expectedUser == "admin" && expectedPass == "admin123")

	c.Layout = ""
	c.Data["AppName"] = title
	c.Data["PageTitle"] = "管理员登录 · " + title
	c.Data["DataSource"] = store.DataSource()
	c.Data["Username"] = username
	c.Data["Next"] = next
	c.Data["FormError"] = formErr
	c.Data["FlashNotice"] = flash.Data["notice"]
	c.Data["FlashError"] = flash.Data["error"]
	c.Data["ShowDevHint"] = showDevHint
	c.TplName = "admin/login.tpl"
}
