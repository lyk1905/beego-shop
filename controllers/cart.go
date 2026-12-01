package controllers

import (
	"errors"
	"net/http"
	"strings"

	"beego-shop/internal/service"
)

// CartController handles viewing and mutating the session shopping cart.
type CartController struct {
	BaseController
}

func (c *CartController) Index() {
	ctx, cancel := c.reqContext()
	defer cancel()

	cart := c.loadCart(ctx)
	c.Data["PageTitle"] = "购物车 · 南巷市集"
	c.Data["Cart"] = cart
	c.TplName = "cart.tpl"
}

func (c *CartController) Add() {
	ctx, cancel := c.reqContext()
	defer cancel()

	productID := strings.TrimSpace(c.GetString("product_id"))
	qty, err := c.GetInt("quantity", 1)
	if err != nil || qty < 1 {
		qty = 1
	}

	cart, prod, err := c.addToCart(ctx, productID, qty)
	if err != nil {
		msg := "加入购物车失败：" + err.Error()
		if errors.Is(err, service.ErrInsufficientStock) {
			msg = "该商品暂时缺货"
		} else if errors.Is(err, service.ErrNotFound) {
			msg = "商品不存在"
		}
		if c.wantsJSON() {
			c.Ctx.Output.SetStatus(httpStatusForError(err))
			c.Data["json"] = map[string]any{"ok": false, "error": msg}
			_ = c.ServeJSON()
			return
		}
		c.setFlashError(msg)
		c.Redirect(c.safeReturnURL("/products"), http.StatusSeeOther)
		return
	}

	notice := "已将「" + prod.Name + "」加入购物车"
	if c.wantsJSON() {
		c.Data["json"] = map[string]any{
			"ok":      true,
			"message": notice,
			"cart":    cart,
		}
		_ = c.ServeJSON()
		return
	}

	c.setFlashNotice(notice)
	c.Redirect(c.safeReturnURL("/cart"), http.StatusSeeOther)
}

func (c *CartController) Update() {
	ctx, cancel := c.reqContext()
	defer cancel()

	productID := strings.TrimSpace(c.GetString("product_id"))
	qty, err := c.GetInt("quantity", 1)
	if err != nil {
		qty = 1
	}

	cart, err := c.updateCartItem(ctx, productID, qty)
	if err != nil {
		msg := err.Error()
		if errors.Is(err, service.ErrInsufficientStock) {
			msg = "库存不足，已更新购物车"
		}
		if c.wantsJSON() {
			c.Ctx.Output.SetStatus(httpStatusForError(err))
			c.Data["json"] = map[string]any{"ok": false, "error": msg, "cart": cart}
			_ = c.ServeJSON()
			return
		}
		c.setFlashError(msg)
		c.Redirect("/cart", http.StatusSeeOther)
		return
	}

	if c.wantsJSON() {
		c.Data["json"] = map[string]any{"ok": true, "cart": cart}
		_ = c.ServeJSON()
		return
	}
	c.setFlashNotice("购物车数量已更新")
	c.Redirect("/cart", http.StatusSeeOther)
}

func (c *CartController) Remove() {
	ctx, cancel := c.reqContext()
	defer cancel()

	productID := strings.TrimSpace(c.GetString("product_id"))
	cart := c.removeCartItem(ctx, productID)
	if c.wantsJSON() {
		c.Data["json"] = map[string]any{"ok": true, "cart": cart}
		_ = c.ServeJSON()
		return
	}
	c.setFlashNotice("已从购物车移除商品")
	c.Redirect("/cart", http.StatusSeeOther)
}

func (c *CartController) Clear() {
	c.clearCart()
	if c.wantsJSON() {
		c.Data["json"] = map[string]any{
			"ok":   true,
			"cart": service.BuildCartSummary(nil),
		}
		_ = c.ServeJSON()
		return
	}
	c.setFlashNotice("购物车已清空")
	c.Redirect("/cart", http.StatusSeeOther)
}

func (c *CartController) safeReturnURL(fallback string) string {
	ret := strings.TrimSpace(c.GetString("return_to"))
	if strings.HasPrefix(ret, "/") && !strings.HasPrefix(ret, "//") {
		return ret
	}
	return fallback
}
