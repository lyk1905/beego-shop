package controllers

import (
	"encoding/json"
	"net/http"
	"strings"

	"beego-shop/internal/models"
	"beego-shop/internal/service"
)

// APIController exposes RESTful JSON endpoints under /api/v1/*.
type APIController struct {
	BaseController
}

func (c *APIController) Prepare() {
	// Skip HTML template layout setup for JSON API requests.
}

func (c *APIController) writeJSON(status int, payload any) {
	c.Ctx.Output.SetStatus(status)
	c.Data["json"] = payload
	_ = c.ServeJSON()
}

func (c *APIController) Health() {
	ctx, cancel := c.reqContext()
	defer cancel()
	health := GetStore().Health(ctx)
	if health.Status != "ok" {
		c.writeJSON(http.StatusServiceUnavailable, map[string]string{"status": "degraded"})
		return
	}
	c.writeJSON(http.StatusOK, map[string]string{"status": "ok"})
}

func (c *APIController) Categories() {
	ctx, cancel := c.reqContext()
	defer cancel()
	categories, err := GetStore().ListCategories(ctx)
	if err != nil {
		c.writeJSON(httpStatusForError(err), map[string]any{"error": publicErrorMessage(err)})
		return
	}
	c.writeJSON(http.StatusOK, map[string]any{"data": categories})
}

func (c *APIController) Products() {
	ctx, cancel := c.reqContext()
	defer cancel()

	page, _ := c.GetInt("page", 1)
	if page < 1 {
		page = 1
	}
	limit, _ := c.GetInt("limit", 12)
	if limit < 1 {
		limit = 12
	}
	if limit > 100 {
		limit = 100
	}
	featured := strings.EqualFold(c.GetString("featured"), "true")

	result, err := GetStore().ListProducts(ctx, models.ProductFilter{
		CategorySlug: strings.TrimSpace(c.GetString("category")),
		Search:       strings.TrimSpace(c.GetString("q")),
		Sort:         strings.TrimSpace(c.GetString("sort")),
		FeaturedOnly: featured,
		Page:         page,
		Limit:        limit,
	})
	if err != nil {
		c.writeJSON(httpStatusForError(err), map[string]any{"error": publicErrorMessage(err)})
		return
	}
	c.writeJSON(http.StatusOK, result)
}

func (c *APIController) ProductDetail() {
	ctx, cancel := c.reqContext()
	defer cancel()

	slugOrID := strings.TrimSpace(c.Ctx.Input.Param(":slug"))
	prod, err := GetStore().GetProduct(ctx, slugOrID)
	if err != nil {
		c.writeJSON(httpStatusForError(err), map[string]any{"error": publicErrorMessage(err)})
		return
	}
	c.writeJSON(http.StatusOK, map[string]any{"data": prod})
}

func (c *APIController) GetCart() {
	ctx, cancel := c.reqContext()
	defer cancel()
	c.writeJSON(http.StatusOK, map[string]any{"data": c.loadCart(ctx)})
}

func (c *APIController) AddCartItem() {
	ctx, cancel := c.reqContext()
	defer cancel()

	var body struct {
		ProductID string `json:"product_id"`
		Quantity  int    `json:"quantity"`
	}
	if err := json.Unmarshal(c.Ctx.Input.RequestBody, &body); err != nil {
		c.writeJSON(http.StatusBadRequest, map[string]any{"error": "invalid JSON request body"})
		return
	}
	if body.Quantity <= 0 {
		body.Quantity = 1
	}
	if body.Quantity > service.MaxOrderItemQuantity {
		c.writeJSON(http.StatusBadRequest, map[string]any{"error": "单件商品购买数量超出上限"})
		return
	}

	cart, _, err := c.addToCart(ctx, body.ProductID, body.Quantity)
	if err != nil {
		c.writeJSON(httpStatusForError(err), map[string]any{"error": publicErrorMessage(err)})
		return
	}
	c.writeJSON(http.StatusOK, map[string]any{"data": cart})
}

func (c *APIController) UpdateCartItem() {
	ctx, cancel := c.reqContext()
	defer cancel()

	productID := strings.TrimSpace(c.Ctx.Input.Param(":product_id"))
	var body struct {
		Quantity int `json:"quantity"`
	}
	if err := json.Unmarshal(c.Ctx.Input.RequestBody, &body); err != nil {
		c.writeJSON(http.StatusBadRequest, map[string]any{"error": "invalid JSON request body"})
		return
	}
	if body.Quantity > service.MaxOrderItemQuantity {
		c.writeJSON(http.StatusBadRequest, map[string]any{"error": "单件商品购买数量超出上限"})
		return
	}

	cart, err := c.updateCartItem(ctx, productID, body.Quantity)
	if err != nil {
		c.writeJSON(httpStatusForError(err), map[string]any{"error": publicErrorMessage(err)})
		return
	}
	c.writeJSON(http.StatusOK, map[string]any{"data": cart})
}

func (c *APIController) RemoveCartItem() {
	ctx, cancel := c.reqContext()
	defer cancel()

	productID := strings.TrimSpace(c.Ctx.Input.Param(":product_id"))
	cart := c.removeCartItem(ctx, productID)
	c.writeJSON(http.StatusOK, map[string]any{"data": cart})
}

func (c *APIController) CreateOrder() {
	ctx, cancel := c.reqContext()
	defer cancel()

	var input models.CreateOrderInput
	if err := json.Unmarshal(c.Ctx.Input.RequestBody, &input); err != nil {
		c.writeJSON(http.StatusBadRequest, map[string]any{"error": "invalid JSON request body"})
		return
	}

	usedSessionCart := false
	if len(input.Items) == 0 {
		cart := c.loadCart(ctx)
		for _, item := range cart.Items {
			input.Items = append(input.Items, models.OrderItemInput{
				ProductID: item.ProductID,
				Quantity:  item.Quantity,
			})
		}
		usedSessionCart = len(input.Items) > 0
	}

	order, err := GetStore().CreateOrder(ctx, input)
	if err != nil {
		c.writeJSON(httpStatusForError(err), map[string]any{"error": publicErrorMessage(err)})
		return
	}
	if usedSessionCart {
		c.clearCart()
	}
	c.writeJSON(http.StatusCreated, map[string]any{"data": order})
}

func (c *APIController) OrderDetail() {
	ctx, cancel := c.reqContext()
	defer cancel()

	orderNo := strings.TrimSpace(c.Ctx.Input.Param(":order_no"))
	order, err := GetStore().GetOrderByNumber(ctx, orderNo)
	if err != nil {
		c.writeJSON(httpStatusForError(err), map[string]any{"error": publicErrorMessage(err)})
		return
	}
	c.writeJSON(http.StatusOK, map[string]any{"data": order})
}
