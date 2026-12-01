package controllers

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"beego-shop/internal/models"
	"beego-shop/internal/service"
)

// AdminProductController manages product CRUD and quick operational actions under /admin/products.
type AdminProductController struct {
	AdminBaseController
}

func (c *AdminProductController) List() {
	ctx, cancel := c.reqContext()
	defer cancel()

	store := GetStore()
	categories, err := store.ListAllCategories(ctx)
	if err != nil {
		c.renderAdminError(http.StatusBadGateway, "加载分类列表失败", err.Error())
		return
	}

	search := strings.TrimSpace(c.GetString("q"))
	categorySlug := strings.TrimSpace(c.GetString("category"))
	status := strings.TrimSpace(c.GetString("status"))
	stockFilter := strings.TrimSpace(c.GetString("stock"))
	sortBy := strings.TrimSpace(c.GetString("sort"))
	page, err := c.GetInt("page", 1)
	if err != nil || page < 1 {
		page = 1
	}

	result, err := store.ListProducts(ctx, models.ProductFilter{
		CategorySlug:       categorySlug,
		Search:             search,
		Sort:               sortBy,
		IncludeAllStatuses: true,
		Status:             status,
		LowStockOnly:       stockFilter == "low",
		LowStockThreshold:  service.LowStockThreshold,
		Page:               page,
		Limit:              12,
	})
	if err != nil {
		c.renderAdminError(http.StatusBadGateway, "加载商品列表失败", err.Error())
		return
	}

	c.Data["PageTitle"] = "商品管理 · 管理后台"
	c.Data["SectionTitle"] = "商品管理"
	c.Data["Categories"] = categories
	c.Data["Result"] = result
	c.Data["FilterSearch"] = search
	c.Data["FilterCategory"] = categorySlug
	c.Data["FilterStatus"] = status
	c.Data["FilterStock"] = stockFilter
	c.Data["FilterSort"] = sortBy
	c.TplName = "admin/products.tpl"
}

func (c *AdminProductController) NewForm() {
	ctx, cancel := c.reqContext()
	defer cancel()

	categories, err := GetStore().ListAllCategories(ctx)
	if err != nil {
		c.renderAdminError(http.StatusBadGateway, "加载分类列表失败", err.Error())
		return
	}

	defaultCatID := ""
	if len(categories) > 0 {
		defaultCatID = categories[0].ID
	}

	c.Data["PageTitle"] = "新增商品 · 管理后台"
	c.Data["SectionTitle"] = "新增商品"
	c.Data["IsEdit"] = false
	c.Data["Categories"] = categories
	c.Data["Form"] = models.ProductInput{
		CategoryID: defaultCatID,
		Stock:      10,
		Status:     "published",
		AccentTone: "celadon",
	}
	c.TplName = "admin/product_form.tpl"
}

func (c *AdminProductController) Create() {
	ctx, cancel := c.reqContext()
	defer cancel()

	input, parseErr := c.parseProductForm()
	if parseErr != nil {
		c.renderProductFormError(ctx, false, "", input, parseErr.Error(), http.StatusBadRequest)
		return
	}

	prod, err := GetStore().CreateProduct(ctx, input)
	if err != nil {
		c.renderProductFormError(ctx, false, "", input, err.Error(), httpStatusForError(err))
		return
	}

	c.setFlashNotice("已新增商品「" + prod.Name + "」")
	c.Redirect("/admin/products", http.StatusSeeOther)
}

func (c *AdminProductController) EditForm() {
	ctx, cancel := c.reqContext()
	defer cancel()

	id := strings.TrimSpace(c.Ctx.Input.Param(":id"))
	store := GetStore()
	prod, err := store.GetProductByID(ctx, id)
	if err != nil {
		if errors.Is(err, service.ErrNotFound) {
			c.renderAdminError(http.StatusNotFound, "商品不存在", "未找到编号为「"+id+"」的商品。")
			return
		}
		c.renderAdminError(http.StatusBadGateway, "加载商品失败", err.Error())
		return
	}

	categories, err := store.ListAllCategories(ctx)
	if err != nil {
		c.renderAdminError(http.StatusBadGateway, "加载分类列表失败", err.Error())
		return
	}

	c.Data["PageTitle"] = "编辑商品 · " + prod.Name
	c.Data["SectionTitle"] = "编辑商品"
	c.Data["IsEdit"] = true
	c.Data["ProductID"] = prod.ID
	c.Data["Categories"] = categories
	c.Data["Form"] = models.ProductInput{
		Name:         prod.Name,
		Slug:         prod.Slug,
		SKU:          prod.SKU,
		CategoryID:   prod.CategoryID,
		Price:        prod.Price,
		ComparePrice: prod.ComparePrice,
		Stock:        prod.Stock,
		Summary:      prod.Summary,
		Description:  prod.Description,
		Material:     prod.Material,
		Origin:       prod.Origin,
		ImageURL:     prod.ImageURL,
		Featured:     prod.Featured,
		Status:       prod.Status,
		AccentTone:   prod.AccentTone,
	}
	c.TplName = "admin/product_form.tpl"
}

func (c *AdminProductController) Update() {
	ctx, cancel := c.reqContext()
	defer cancel()

	id := strings.TrimSpace(c.Ctx.Input.Param(":id"))
	input, parseErr := c.parseProductForm()
	if parseErr != nil {
		c.renderProductFormError(ctx, true, id, input, parseErr.Error(), http.StatusBadRequest)
		return
	}

	prod, err := GetStore().UpdateProduct(ctx, id, input)
	if err != nil {
		c.renderProductFormError(ctx, true, id, input, err.Error(), httpStatusForError(err))
		return
	}

	c.setFlashNotice("已保存商品「" + prod.Name + "」的修改")
	c.Redirect("/admin/products", http.StatusSeeOther)
}

func (c *AdminProductController) UpdateStatus() {
	ctx, cancel := c.reqContext()
	defer cancel()

	id := strings.TrimSpace(c.Ctx.Input.Param(":id"))
	targetStatus := strings.TrimSpace(c.GetString("status"))
	store := GetStore()

	if targetStatus == "" {
		prod, err := store.GetProductByID(ctx, id)
		if err != nil {
			c.setFlashError("更新状态失败：" + err.Error())
			c.Redirect(c.safeReturnTo("/admin/products"), http.StatusSeeOther)
			return
		}
		if prod.Status == "published" {
			targetStatus = "draft"
		} else {
			targetStatus = "published"
		}
	}

	if err := store.UpdateProductStatus(ctx, id, targetStatus); err != nil {
		c.setFlashError("更新状态失败：" + err.Error())
	} else if targetStatus == "published" {
		c.setFlashNotice("商品已上架销售")
	} else if targetStatus == "archived" {
		c.setFlashNotice("商品已归档")
	} else {
		c.setFlashNotice("商品已下架")
	}
	c.Redirect(c.safeReturnTo("/admin/products"), http.StatusSeeOther)
}

func (c *AdminProductController) UpdateStock() {
	ctx, cancel := c.reqContext()
	defer cancel()

	id := strings.TrimSpace(c.Ctx.Input.Param(":id"))
	rawStock := strings.TrimSpace(c.GetString("stock"))
	stock, err := strconv.Atoi(rawStock)
	if err != nil || stock < 0 {
		c.setFlashError("库存必须是大于等于 0 的整数")
		c.Redirect(c.safeReturnTo("/admin/products"), http.StatusSeeOther)
		return
	}

	if err := GetStore().UpdateProductStock(ctx, id, stock); err != nil {
		c.setFlashError("更新库存失败：" + err.Error())
	} else {
		c.setFlashNotice("商品库存已更新为 " + strconv.Itoa(stock))
	}
	c.Redirect(c.safeReturnTo("/admin/products"), http.StatusSeeOther)
}

func (c *AdminProductController) ToggleFeatured() {
	ctx, cancel := c.reqContext()
	defer cancel()

	id := strings.TrimSpace(c.Ctx.Input.Param(":id"))
	store := GetStore()
	raw := strings.TrimSpace(c.GetString("featured"))

	var next bool
	if raw == "" {
		prod, err := store.GetProductByID(ctx, id)
		if err != nil {
			c.setFlashError("切换精选状态失败：" + err.Error())
			c.Redirect(c.safeReturnTo("/admin/products"), http.StatusSeeOther)
			return
		}
		next = !prod.Featured
	} else {
		next = raw == "1" || strings.EqualFold(raw, "true") || strings.EqualFold(raw, "on")
	}

	if err := store.SetProductFeatured(ctx, id, next); err != nil {
		c.setFlashError("切换精选状态失败：" + err.Error())
	} else if next {
		c.setFlashNotice("已设为首页精选推荐")
	} else {
		c.setFlashNotice("已取消首页精选推荐")
	}
	c.Redirect(c.safeReturnTo("/admin/products"), http.StatusSeeOther)
}

func (c *AdminProductController) Delete() {
	ctx, cancel := c.reqContext()
	defer cancel()

	id := strings.TrimSpace(c.Ctx.Input.Param(":id"))
	if err := GetStore().DeleteProduct(ctx, id); err != nil {
		c.setFlashError("删除商品失败：" + err.Error())
	} else {
		c.setFlashNotice("商品已删除")
	}
	c.Redirect(c.safeReturnTo("/admin/products"), http.StatusSeeOther)
}

func (c *AdminProductController) parseProductForm() (models.ProductInput, error) {
	input := models.ProductInput{
		Name:        strings.TrimSpace(c.GetString("name")),
		Slug:        strings.TrimSpace(c.GetString("slug")),
		SKU:         strings.TrimSpace(c.GetString("sku")),
		CategoryID:  strings.TrimSpace(c.GetString("category_id")),
		Summary:     strings.TrimSpace(c.GetString("summary")),
		Description: strings.TrimSpace(c.GetString("description")),
		Material:    strings.TrimSpace(c.GetString("material")),
		Origin:      strings.TrimSpace(c.GetString("origin")),
		ImageURL:    strings.TrimSpace(c.GetString("image_url")),
		Status:      strings.TrimSpace(c.GetString("status")),
		AccentTone:  strings.TrimSpace(c.GetString("accent_tone")),
	}

	rawFeatured := strings.TrimSpace(c.GetString("featured"))
	input.Featured = rawFeatured == "1" || strings.EqualFold(rawFeatured, "true") || strings.EqualFold(rawFeatured, "on")

	rawPrice := strings.TrimSpace(c.GetString("price"))
	price, err := strconv.ParseFloat(rawPrice, 64)
	if err != nil {
		return input, errors.New("请填写有效的商品售价")
	}
	input.Price = price

	if rawCompare := strings.TrimSpace(c.GetString("compare_price")); rawCompare != "" {
		cp, cpErr := strconv.ParseFloat(rawCompare, 64)
		if cpErr != nil {
			return input, errors.New("划线原价格式不正确")
		}
		input.ComparePrice = cp
	}

	rawStock := strings.TrimSpace(c.GetString("stock"))
	if rawStock == "" {
		input.Stock = 0
	} else {
		stock, sErr := strconv.Atoi(rawStock)
		if sErr != nil {
			return input, errors.New("库存必须是整数")
		}
		input.Stock = stock
	}

	return input, nil
}

func (c *AdminProductController) renderProductFormError(ctx context.Context, isEdit bool, id string, input models.ProductInput, errMsg string, status int) {
	categories, _ := GetStore().ListAllCategories(ctx)

	c.Ctx.Output.SetStatus(status)
	if isEdit {
		c.Data["PageTitle"] = "编辑商品 · 管理后台"
		c.Data["SectionTitle"] = "编辑商品"
		c.Data["ProductID"] = id
	} else {
		c.Data["PageTitle"] = "新增商品 · 管理后台"
		c.Data["SectionTitle"] = "新增商品"
	}
	c.Data["IsEdit"] = isEdit
	c.Data["Categories"] = categories
	c.Data["Form"] = input
	c.Data["FormError"] = errMsg
	c.TplName = "admin/product_form.tpl"
}
