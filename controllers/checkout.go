package controllers

import (
	"net/http"
	"strings"

	"beego-shop/internal/models"
)

// CheckoutController renders the checkout page and creates orders from the active cart.
type CheckoutController struct {
	BaseController
}

func (c *CheckoutController) Get() {
	ctx, cancel := c.reqContext()
	defer cancel()

	cart := c.loadCart(ctx)
	if len(cart.Items) == 0 {
		c.setFlashError("购物车还是空的，先挑选几件喜欢的器物吧。")
		c.Redirect("/products", http.StatusSeeOther)
		return
	}

	c.Data["PageTitle"] = "确认订单与结账 · 南巷市集"
	c.Data["Cart"] = cart
	c.Data["Form"] = models.CreateOrderInput{PaymentMethod: "online"}
	c.TplName = "checkout.tpl"
}

func (c *CheckoutController) Post() {
	ctx, cancel := c.reqContext()
	defer cancel()

	cart := c.loadCart(ctx)
	if len(cart.Items) == 0 {
		c.setFlashError("购物车为空，无法提交订单。")
		c.Redirect("/cart", http.StatusSeeOther)
		return
	}

	input := models.CreateOrderInput{
		CustomerName:    strings.TrimSpace(c.GetString("customer_name")),
		CustomerEmail:   strings.TrimSpace(c.GetString("customer_email")),
		CustomerPhone:   strings.TrimSpace(c.GetString("customer_phone")),
		ShippingAddress: strings.TrimSpace(c.GetString("shipping_address")),
		PaymentMethod:   strings.TrimSpace(c.GetString("payment_method")),
		Note:            strings.TrimSpace(c.GetString("note")),
		Items:           make([]models.OrderItemInput, 0, len(cart.Items)),
	}
	for _, item := range cart.Items {
		input.Items = append(input.Items, models.OrderItemInput{
			ProductID: item.ProductID,
			Quantity:  item.Quantity,
		})
	}

	order, err := GetStore().CreateOrder(ctx, input)
	if err != nil {
		c.Ctx.Output.SetStatus(httpStatusForError(err))
		c.Data["PageTitle"] = "确认订单与结账 · 南巷市集"
		c.Data["Cart"] = cart
		c.Data["Form"] = input
		c.Data["FormError"] = publicErrorMessage(err)
		c.TplName = "checkout.tpl"
		return
	}

	c.clearCart()
	c.setFlashNotice("订单已创建成功！订单号：" + order.OrderNo)
	c.Redirect("/orders/"+order.OrderNo, http.StatusSeeOther)
}
