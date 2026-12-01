package controllers

import (
	"net/http"

	"beego-shop/internal/models"
)

// HomeController renders the storefront landing page.
type HomeController struct {
	BaseController
}

func (c *HomeController) Get() {
	ctx, cancel := c.reqContext()
	defer cancel()

	store := GetStore()
	categories, err := store.ListCategories(ctx)
	if err != nil {
		c.renderError(http.StatusBadGateway, "无法加载分类", err.Error())
		return
	}

	featured, err := store.ListProducts(ctx, models.ProductFilter{
		FeaturedOnly: true,
		Page:         1,
		Limit:        6,
	})
	if err != nil {
		c.renderError(http.StatusBadGateway, "无法加载精选商品", err.Error())
		return
	}

	latest, err := store.ListProducts(ctx, models.ProductFilter{
		Sort:  "newest",
		Page:  1,
		Limit: 8,
	})
	if err != nil {
		c.renderError(http.StatusBadGateway, "无法加载最新商品", err.Error())
		return
	}

	c.Data["PageTitle"] = "南巷市集 · 日常器物与生活好物"
	c.Data["Categories"] = categories
	c.Data["FeaturedProducts"] = featured.Items
	c.Data["LatestProducts"] = latest.Items
	c.Data["Health"] = store.Health(ctx)
	c.TplName = "home.tpl"
}
