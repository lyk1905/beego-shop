package routers

import (
	"fmt"
	"html/template"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/beego/beego/v2/server/web"

	"beego-shop/controllers"
)

var registerOnce sync.Once

// RegisterTemplateFuncs binds custom Go template functions for Beego views.
func RegisterTemplateFuncs() {
	_ = web.AddFuncMap("formatPrice", func(v float64) string {
		return fmt.Sprintf("¥%.2f", v)
	})
	_ = web.AddFuncMap("formatTime", func(t time.Time) string {
		if t.IsZero() {
			return "-"
		}
		return t.Local().Format("2006-01-02 15:04")
	})
	_ = web.AddFuncMap("paymentLabel", func(method string) string {
		switch method {
		case "alipay":
			return "支付宝"
		case "wechat":
			return "微信支付"
		case "cod":
			return "货到付款"
		default:
			return "在线支付"
		}
	})
	_ = web.AddFuncMap("orderStatusLabel", func(status string) string {
		switch status {
		case "pending":
			return "待处理"
		case "confirmed":
			return "已确认"
		case "paid":
			return "已支付"
		case "shipped":
			return "已发货"
		case "completed":
			return "已完成"
		case "cancelled":
			return "已取消"
		default:
			return "待处理"
		}
	})
	_ = web.AddFuncMap("productStatusLabel", func(status string) string {
		switch status {
		case "published":
			return "在售"
		case "draft":
			return "已下架"
		case "archived":
			return "已归档"
		default:
			return status
		}
	})
	_ = web.AddFuncMap("categoryStatusLabel", func(status string) string {
		switch status {
		case "published":
			return "显示中"
		case "draft":
			return "已隐藏"
		default:
			return status
		}
	})
	_ = web.AddFuncMap("statusBadgeClass", func(status string) string {
		switch status {
		case "published", "completed", "paid":
			return "badge-success"
		case "shipped", "confirmed":
			return "badge-info"
		case "pending", "draft":
			return "badge-warn"
		case "cancelled", "archived":
			return "badge-muted"
		default:
			return "badge-muted"
		}
	})
	_ = web.AddFuncMap("accentToneLabel", func(tone string) string {
		switch tone {
		case "celadon":
			return "青瓷绿 (celadon)"
		case "porcelain":
			return "素白瓷 (porcelain)"
		case "clay":
			return "朱泥棕 (clay)"
		case "linen":
			return "原苎麻 (linen)"
		case "amber":
			return "琥珀暖 (amber)"
		case "ink":
			return "墨青灰 (ink)"
		default:
			return "素石灰 (stone)"
		}
	})
	_ = web.AddFuncMap("hasPrefix", strings.HasPrefix)
	_ = web.AddFuncMap("add", func(a, b int) int { return a + b })
	_ = web.AddFuncMap("sub", func(a, b int) int { return a - b })
	_ = web.AddFuncMap("seq", func(n int) []int {
		if n <= 0 {
			return nil
		}
		out := make([]int, n)
		for i := range out {
			out[i] = i + 1
		}
		return out
	})
	_ = web.AddFuncMap("productArtwork", func(name, tone string) template.HTML {
		bg, ring, accent := tonePalette(tone)
		r, _ := utf8.DecodeRuneInString(name)
		glyph := "器"
		if r != utf8.RuneError && r != 0 {
			glyph = string(r)
		}
		svg := fmt.Sprintf(
			`<svg viewBox="0 0 320 240" xmlns="http://www.w3.org/2000/svg" role="img" aria-label="%s">`+
				`<rect width="320" height="240" fill="%s"/>`+
				`<circle cx="160" cy="120" r="76" fill="%s" opacity="0.55"/>`+
				`<circle cx="160" cy="120" r="54" fill="none" stroke="%s" stroke-width="1.5" opacity="0.7"/>`+
				`<text x="160" y="136" text-anchor="middle" font-size="44" font-family="Georgia, 'Songti SC', serif" fill="%s">%s</text>`+
				`</svg>`,
			template.HTMLEscapeString(name), bg, ring, accent, accent, template.HTMLEscapeString(glyph),
		)
		return template.HTML(svg)
	})
}

func tonePalette(tone string) (bg, ring, accent string) {
	switch tone {
	case "celadon":
		return "#e3ebe6", "#c6d8ce", "#2d5244"
	case "porcelain":
		return "#eff1f3", "#dde2e7", "#384752"
	case "clay":
		return "#efe4dc", "#dcc4b4", "#7b432b"
	case "linen":
		return "#f2ece1", "#e2d6c1", "#6c5838"
	case "amber":
		return "#f4eadb", "#e6d0b0", "#7d511f"
	case "ink":
		return "#e6e7eb", "#cfd3dc", "#27303f"
	default:
		return "#eceae4", "#d9d4c9", "#4f4a40"
	}
}

// Register wires all Beego HTML routes, JSON API routes, and static assets.
func Register() {
	registerOnce.Do(func() {
		RegisterTemplateFuncs()
		web.SetStaticPath("/static", "static")

		// Storefront HTML routes
		web.Router("/", &controllers.HomeController{})
		web.Router("/products", &controllers.ProductController{}, "get:List")
		web.Router("/products/:slug", &controllers.ProductController{}, "get:Detail")
		web.Router("/categories/:slug", &controllers.ProductController{}, "get:List")

		// Shopping cart routes
		web.Router("/cart", &controllers.CartController{}, "get:Index")
		web.Router("/cart/add", &controllers.CartController{}, "post:Add")
		web.Router("/cart/update", &controllers.CartController{}, "post:Update")
		web.Router("/cart/remove", &controllers.CartController{}, "post:Remove")
		web.Router("/cart/clear", &controllers.CartController{}, "post:Clear")

		// Checkout & Order routes
		web.Router("/checkout", &controllers.CheckoutController{})
		web.Router("/orders", &controllers.OrderController{}, "get:Index")
		web.Router("/orders/:order_no", &controllers.OrderController{}, "get:Detail")

		// RESTful JSON API v1
		web.Router("/api/v1/health", &controllers.APIController{}, "get:Health")
		web.Router("/api/v1/categories", &controllers.APIController{}, "get:Categories")
		web.Router("/api/v1/products", &controllers.APIController{}, "get:Products")
		web.Router("/api/v1/products/:slug", &controllers.APIController{}, "get:ProductDetail")
		web.Router("/api/v1/cart", &controllers.APIController{}, "get:GetCart")
		web.Router("/api/v1/cart/items", &controllers.APIController{}, "post:AddCartItem")
		web.Router("/api/v1/cart/items/:product_id", &controllers.APIController{}, "put:UpdateCartItem;delete:RemoveCartItem")
		web.Router("/api/v1/orders", &controllers.APIController{}, "post:CreateOrder")
		web.Router("/api/v1/orders/:order_no", &controllers.APIController{}, "get:OrderDetail")

		// Global security headers and CSRF protection
		web.InsertFilter("*", web.BeforeRouter, controllers.SecurityHeadersFilter)
		web.InsertFilter("*", web.BeforeRouter, controllers.CSRFProtectFilter)

		// Admin session authentication middleware & routes
		web.InsertFilter("/admin", web.BeforeRouter, controllers.AdminAuthFilter)
		web.InsertFilter("/admin/*", web.BeforeRouter, controllers.AdminAuthFilter)

		web.Router("/admin/login", &controllers.AdminAuthController{}, "get:LoginPage;post:LoginSubmit")
		web.Router("/admin/logout", &controllers.AdminAuthController{}, "post:Logout")
		web.Router("/admin", &controllers.AdminDashboardController{}, "get:Index")

		web.Router("/admin/products", &controllers.AdminProductController{}, "get:List;post:Create")
		web.Router("/admin/products/new", &controllers.AdminProductController{}, "get:NewForm")
		web.Router("/admin/products/:id/edit", &controllers.AdminProductController{}, "get:EditForm")
		web.Router("/admin/products/:id/status", &controllers.AdminProductController{}, "post:UpdateStatus")
		web.Router("/admin/products/:id/stock", &controllers.AdminProductController{}, "post:UpdateStock")
		web.Router("/admin/products/:id/featured", &controllers.AdminProductController{}, "post:ToggleFeatured")
		web.Router("/admin/products/:id/delete", &controllers.AdminProductController{}, "post:Delete")
		web.Router("/admin/products/:id", &controllers.AdminProductController{}, "post:Update")

		web.Router("/admin/categories", &controllers.AdminCategoryController{}, "get:List;post:Create")
		web.Router("/admin/categories/new", &controllers.AdminCategoryController{}, "get:NewForm")
		web.Router("/admin/categories/:id/edit", &controllers.AdminCategoryController{}, "get:EditForm")
		web.Router("/admin/categories/:id/sort", &controllers.AdminCategoryController{}, "post:UpdateSort")
		web.Router("/admin/categories/:id/delete", &controllers.AdminCategoryController{}, "post:Delete")
		web.Router("/admin/categories/:id", &controllers.AdminCategoryController{}, "post:Update")

		web.Router("/admin/orders", &controllers.AdminOrderController{}, "get:List")
		web.Router("/admin/orders/:order_no/status", &controllers.AdminOrderController{}, "post:UpdateStatus")
		web.Router("/admin/orders/:order_no", &controllers.AdminOrderController{}, "get:Detail")
	})
}
