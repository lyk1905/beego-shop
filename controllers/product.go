package controllers

import (
	"errors"
	"net/http"
	"strings"

	"beego-shop/internal/models"
	"beego-shop/internal/service"
)

// ProductController renders product listing, category pages, and product detail pages.
type ProductController struct {
	BaseController
}

func (c *ProductController) List() {
	ctx, cancel := c.reqContext()
	defer cancel()

	store := GetStore()
	categorySlug := strings.TrimSpace(c.Ctx.Input.Param(":slug"))
	if categorySlug == "" {
		categorySlug = strings.TrimSpace(c.GetString("category"))
	}
	search := strings.TrimSpace(c.GetString("q"))
	sortBy := strings.TrimSpace(c.GetString("sort"))
	page, err := c.GetInt("page", 1)
	if err != nil || page < 1 {
		page = 1
	}

	var activeCategory *models.Category
	if categorySlug != "" {
		cat, err := store.GetCategoryBySlug(ctx, categorySlug)
		if err != nil {
			if errors.Is(err, service.ErrNotFound) {
				c.renderError(http.StatusNotFound, "分类不存在", "未找到对应的商品分类，请返回商品列表浏览其他好物。")
				return
			}
			c.renderError(http.StatusBadGateway, "加载分类失败", publicErrorMessage(err))
			return
		}
		activeCategory = cat
	}

	result, err := store.ListProducts(ctx, models.ProductFilter{
		CategorySlug: categorySlug,
		Search:       search,
		Sort:         sortBy,
		Page:         page,
		Limit:        9,
	})
	if err != nil {
		c.renderError(http.StatusBadGateway, "加载商品列表失败", publicErrorMessage(err))
		return
	}

	pageTitle := "全部商品 · 南巷市集"
	if activeCategory != nil {
		pageTitle = activeCategory.Name + " · 南巷市集"
	} else if search != "" {
		pageTitle = "搜索：" + search + " · 南巷市集"
	}

	c.Data["PageTitle"] = pageTitle
	c.Data["ActiveCategory"] = activeCategory
	c.Data["ActiveCategorySlug"] = categorySlug
	c.Data["SearchQuery"] = search
	c.Data["SortBy"] = sortBy
	c.Data["Result"] = result
	c.TplName = "products.tpl"
}

func (c *ProductController) Detail() {
	ctx, cancel := c.reqContext()
	defer cancel()

	store := GetStore()
	slugOrID := strings.TrimSpace(c.Ctx.Input.Param(":slug"))
	product, err := store.GetProduct(ctx, slugOrID)
	if err != nil {
		if errors.Is(err, service.ErrNotFound) {
			c.renderError(http.StatusNotFound, "商品不存在", "该商品可能已下架或链接有误。")
			return
		}
		c.renderError(http.StatusBadGateway, "加载商品详情失败", publicErrorMessage(err))
		return
	}

	related := make([]models.Product, 0, 3)
	if product.CategorySlug != "" {
		res, err := store.ListProducts(ctx, models.ProductFilter{
			CategorySlug: product.CategorySlug,
			Page:         1,
			Limit:        4,
		})
		if err == nil {
			for _, candidate := range res.Items {
				if candidate.ID != product.ID && len(related) < 3 {
					related = append(related, candidate)
				}
			}
		}
	}

	c.Data["PageTitle"] = product.Name + " · 南巷市集"
	c.Data["Product"] = product
	c.Data["RelatedProducts"] = related
	c.TplName = "product_detail.tpl"
}
