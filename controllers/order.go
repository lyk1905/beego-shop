package controllers

import (
	"errors"
	"net/http"
	"strings"

	"beego-shop/internal/service"
)

// OrderController handles order lookup and confirmation pages.
type OrderController struct {
	BaseController
}

func (c *OrderController) Index() {
	ctx, cancel := c.reqContext()
	defer cancel()

	queryOrderNo := strings.TrimSpace(c.GetString("order_no"))
	if queryOrderNo != "" {
		c.Redirect("/orders/"+queryOrderNo, http.StatusSeeOther)
		return
	}

	orders, err := GetStore().ListOrders(ctx, 20)
	if err != nil {
		c.renderError(http.StatusBadGateway, "查询订单列表失败", publicErrorMessage(err))
		return
	}

	c.Data["PageTitle"] = "订单中心 · 南巷市集"
	c.Data["Orders"] = orders
	c.TplName = "orders.tpl"
}

func (c *OrderController) Detail() {
	ctx, cancel := c.reqContext()
	defer cancel()

	orderNo := strings.TrimSpace(c.Ctx.Input.Param(":order_no"))
	order, err := GetStore().GetOrderByNumber(ctx, orderNo)
	if err != nil {
		if errors.Is(err, service.ErrNotFound) {
			c.renderError(http.StatusNotFound, "未找到订单", "请核对订单号「"+orderNo+"」是否正确。")
			return
		}
		c.renderError(http.StatusBadGateway, "查询订单失败", publicErrorMessage(err))
		return
	}

	c.Data["PageTitle"] = "订单 " + order.OrderNo + " · 南巷市集"
	c.Data["Order"] = order
	c.TplName = "order_detail.tpl"
}
