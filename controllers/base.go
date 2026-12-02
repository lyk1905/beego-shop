package controllers

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/beego/beego/v2/server/web"

	"beego-shop/internal/models"
	"beego-shop/internal/service"
)

const cartSessionKey = "beego_shop_cart_v1"

var (
	storeMu    sync.RWMutex
	storeInst  service.Store
	appTitle   = "南巷市集"
)

// SetStore registers the Store implementation used by all controllers.
func SetStore(s service.Store) {
	storeMu.Lock()
	defer storeMu.Unlock()
	storeInst = s
}

// GetStore returns the active Store implementation, defaulting to an in-memory store in tests if unset.
func GetStore() service.Store {
	storeMu.RLock()
	s := storeInst
	storeMu.RUnlock()
	if s != nil {
		return s
	}
	fallback := service.NewMemoryStore()
	SetStore(fallback)
	return fallback
}

// SetAppTitle sets the storefront title shown in templates.
func SetAppTitle(title string) {
	storeMu.Lock()
	defer storeMu.Unlock()
	if strings.TrimSpace(title) != "" {
		appTitle = strings.TrimSpace(title)
	}
}

type cartSessionEntry struct {
	ProductID string `json:"product_id"`
	Quantity  int    `json:"quantity"`
}

// BaseController provides shared storefront context, layout, session cart, and error rendering.
type BaseController struct {
	web.Controller
}

func (c *BaseController) Prepare() {
	c.Layout = "layout.tpl"
	store := GetStore()

	storeMu.RLock()
	title := appTitle
	storeMu.RUnlock()

	ctx, cancel := c.reqContext()
	defer cancel()

	categories, _ := store.ListCategories(ctx)
	cart := c.loadCart(ctx)
	flash := web.ReadFromRequest(&c.Controller)

	c.Data["AppName"] = title
	c.Data["PageTitle"] = title
	c.Data["NavCategories"] = categories
	c.Data["CartCount"] = cart.TotalQuantity
	c.Data["CurrentPath"] = c.Ctx.Input.URL()
	c.Data["SearchQuery"] = strings.TrimSpace(c.GetString("q"))
	c.Data["CSRFToken"] = EnsureCSRFToken(c.Ctx)
	c.Data["FlashNotice"] = flash.Data["notice"]
	c.Data["FlashError"] = flash.Data["error"]
	c.Data["FreeShippingThreshold"] = service.FreeShippingThreshold
}

func (c *BaseController) reqContext() (context.Context, context.CancelFunc) {
	return context.WithTimeout(c.Ctx.Request.Context(), 10*time.Second)
}

func (c *BaseController) readCartEntries() []cartSessionEntry {
	raw := c.GetSession(cartSessionKey)
	if raw == nil {
		return nil
	}
	encoded, ok := raw.(string)
	if !ok || strings.TrimSpace(encoded) == "" {
		return nil
	}
	var entries []cartSessionEntry
	if err := json.Unmarshal([]byte(encoded), &entries); err != nil {
		return nil
	}
	return entries
}

func (c *BaseController) saveCartEntries(entries []cartSessionEntry) {
	if len(entries) == 0 {
		_ = c.DelSession(cartSessionKey)
		return
	}
	encoded, err := json.Marshal(entries)
	if err != nil {
		return
	}
	_ = c.SetSession(cartSessionKey, string(encoded))
}

func (c *BaseController) loadCart(ctx context.Context) models.Cart {
	entries := c.readCartEntries()
	if len(entries) == 0 {
		return service.BuildCartSummary([]models.CartItem{})
	}
	store := GetStore()
	items := make([]models.CartItem, 0, len(entries))
	cleaned := make([]cartSessionEntry, 0, len(entries))

	for _, entry := range entries {
		if entry.Quantity <= 0 || strings.TrimSpace(entry.ProductID) == "" {
			continue
		}
		prod, err := store.GetProduct(ctx, entry.ProductID)
		if err != nil {
			continue
		}
		qty := entry.Quantity
		if prod.Stock > 0 && qty > prod.Stock {
			qty = prod.Stock
		}
		cleaned = append(cleaned, cartSessionEntry{ProductID: prod.ID, Quantity: qty})
		items = append(items, models.CartItem{
			ProductID:   prod.ID,
			ProductSlug: prod.Slug,
			ProductName: prod.Name,
			ImageURL:    prod.ImageURL,
			AccentTone:  prod.AccentTone,
			UnitPrice:   prod.Price,
			Quantity:    qty,
			Stock:       prod.Stock,
		})
	}
	if len(cleaned) != len(entries) {
		c.saveCartEntries(cleaned)
	}
	return service.BuildCartSummary(items)
}

func (c *BaseController) addToCart(ctx context.Context, productKey string, qty int) (models.Cart, *models.Product, error) {
	if qty <= 0 {
		qty = 1
	}
	if qty > service.MaxOrderItemQuantity {
		qty = service.MaxOrderItemQuantity
	}
	store := GetStore()
	prod, err := store.GetProduct(ctx, productKey)
	if err != nil {
		return models.Cart{}, nil, err
	}
	if prod.Stock <= 0 {
		return models.Cart{}, prod, service.ErrInsufficientStock
	}

	maxAllowed := prod.Stock
	if maxAllowed > service.MaxOrderItemQuantity {
		maxAllowed = service.MaxOrderItemQuantity
	}

	entries := c.readCartEntries()
	updated := false
	for i := range entries {
		if entries[i].ProductID == prod.ID || entries[i].ProductID == prod.Slug {
			newQty := entries[i].Quantity + qty
			if newQty > maxAllowed {
				newQty = maxAllowed
			}
			entries[i].ProductID = prod.ID
			entries[i].Quantity = newQty
			updated = true
			break
		}
	}
	if !updated {
		if qty > maxAllowed {
			qty = maxAllowed
		}
		entries = append(entries, cartSessionEntry{ProductID: prod.ID, Quantity: qty})
	}
	c.saveCartEntries(entries)
	return c.loadCart(ctx), prod, nil
}

func (c *BaseController) updateCartItem(ctx context.Context, productKey string, qty int) (models.Cart, error) {
	entries := c.readCartEntries()
	if qty <= 0 {
		return c.removeCartItem(ctx, productKey), nil
	}

	store := GetStore()
	prod, err := store.GetProduct(ctx, productKey)
	if err != nil {
		return c.loadCart(ctx), err
	}
	if prod.Stock <= 0 {
		return c.removeCartItem(ctx, prod.ID), service.ErrInsufficientStock
	}
	maxAllowed := prod.Stock
	if maxAllowed > service.MaxOrderItemQuantity {
		maxAllowed = service.MaxOrderItemQuantity
	}
	if qty > maxAllowed {
		qty = maxAllowed
	}

	found := false
	for i := range entries {
		if entries[i].ProductID == prod.ID || entries[i].ProductID == prod.Slug || entries[i].ProductID == productKey {
			entries[i].ProductID = prod.ID
			entries[i].Quantity = qty
			found = true
			break
		}
	}
	if !found {
		entries = append(entries, cartSessionEntry{ProductID: prod.ID, Quantity: qty})
	}
	c.saveCartEntries(entries)
	return c.loadCart(ctx), nil
}

func (c *BaseController) removeCartItem(ctx context.Context, productKey string) models.Cart {
	entries := c.readCartEntries()
	next := make([]cartSessionEntry, 0, len(entries))
	for _, entry := range entries {
		if entry.ProductID == productKey {
			continue
		}
		next = append(next, entry)
	}
	c.saveCartEntries(next)
	return c.loadCart(ctx)
}

func (c *BaseController) clearCart() {
	c.saveCartEntries(nil)
}

func (c *BaseController) setFlashNotice(msg string) {
	flash := web.NewFlash()
	flash.Notice("%s", msg)
	flash.Store(&c.Controller)
}

func (c *BaseController) setFlashError(msg string) {
	flash := web.NewFlash()
	flash.Error("%s", msg)
	flash.Store(&c.Controller)
}

func (c *BaseController) wantsJSON() bool {
	accept := c.Ctx.Input.Header("Accept")
	xrw := c.Ctx.Input.Header("X-Requested-With")
	return strings.Contains(accept, "application/json") || strings.EqualFold(xrw, "XMLHttpRequest")
}

func (c *BaseController) renderError(status int, title, message string) {
	c.Ctx.Output.SetStatus(status)
	c.Data["PageTitle"] = title
	c.Data["ErrorCode"] = status
	c.Data["ErrorTitle"] = title
	c.Data["ErrorMessage"] = message
	c.TplName = "error.tpl"
}

func publicErrorMessage(err error) string {
	status := httpStatusForError(err)
	if status >= 500 {
		log.Printf("[beego-shop] internal/upstream error: %v", err)
		return "服务暂时繁忙，请稍后重试"
	}
	return err.Error()
}

func httpStatusForError(err error) int {
	switch {
	case errors.Is(err, service.ErrNotFound):
		return http.StatusNotFound
	case errors.Is(err, service.ErrConflict), errors.Is(err, service.ErrCategoryInUse):
		return http.StatusConflict
	case errors.Is(err, service.ErrInsufficientStock), errors.Is(err, service.ErrInvalidOrder), errors.Is(err, service.ErrInvalidInput):
		return http.StatusBadRequest
	default:
		return http.StatusBadGateway
	}
}
