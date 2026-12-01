package controllers

import (
	"errors"
	"net/http"
	"strings"

	"beego-shop/internal/models"
	"beego-shop/internal/service"
)

// AdminOrderController manages order inspection and status transitions under /admin/orders.
type AdminOrderController struct {
	AdminBaseController
}

func (c *AdminOrderController) List() {
	ctx, cancel := c.reqContext()
	defer cancel()

	store := GetStore()
	status := strings.TrimSpace(c.GetString("status"))
	search := strings.TrimSpace(c.GetString("q"))

	orders, err := store.ListOrdersFiltered(ctx, models.OrderFilter{
		Status: status,
		Search: search,
		Limit:  100,
	})
	if err != nil {
		c.renderAdminError(http.StatusBadGateway, "加载订单列表失败", err.Error())
		return
	}

	c.Data["PageTitle"] = "订单管理 · 管理后台"
	c.Data["SectionTitle"] = "订单管理"
	c.Data["Orders"] = orders
	c.Data["FilterStatus"] = status
	c.Data["FilterSearch"] = search
	c.TplName = "admin/orders.tpl"
}

func (c *AdminOrderController) Detail() {
	ctx, cancel := c.reqContext()
	defer cancel()

	orderNo := strings.TrimSpace(c.Ctx.Input.Param(":order_no"))
	order, err := GetStore().GetOrderByNumber(ctx, orderNo)
	if err != nil {
		if errors.Is(err, service.ErrNotFound) {
			c.renderAdminError(http.StatusNotFound, "订单不存在", "未找到订单号「"+orderNo+"」。")
			return
		}
		c.renderAdminError(http.StatusBadGateway, "加载订单详情失败", err.Error())
		return
	}

	c.Data["PageTitle"] = "订单详情 " + order.OrderNo + " · 管理后台"
	c.Data["SectionTitle"] = "订单详情"
	c.Data["Order"] = order
	c.TplName = "admin/order_detail.tpl"
}

func (c *AdminOrderController) UpdateStatus() {
	ctx, cancel := c.reqContext()
	defer cancel()

	orderNo := strings.TrimSpace(c.Ctx.Input.Param(":order_no"))
	status := strings.TrimSpace(c.GetString("status"))

	updated, err := GetStore().UpdateOrderStatus(ctx, orderNo, status)
	if err != nil {
		c.setFlashError("更新订单状态失败：" + err.Error())
	} else {
		c.setFlashNotice("订单 " + updated.OrderNo + " 状态已更新")
	}

	c.Redirect(c.safeReturnTo("/admin/orders/"+orderNo), http.StatusSeeOther)
}
