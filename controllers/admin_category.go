package controllers

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"beego-shop/internal/models"
	"beego-shop/internal/service"
)

// AdminCategoryController manages product categories under /admin/categories.
type AdminCategoryController struct {
	AdminBaseController
}

func (c *AdminCategoryController) List() {
	ctx, cancel := c.reqContext()
	defer cancel()

	categories, err := GetStore().ListAllCategories(ctx)
	if err != nil {
		c.renderAdminError(http.StatusBadGateway, "加载分类列表失败", err.Error())
		return
	}

	c.Data["PageTitle"] = "分类管理 · 管理后台"
	c.Data["SectionTitle"] = "分类管理"
	c.Data["Categories"] = categories
	c.TplName = "admin/categories.tpl"
}

func (c *AdminCategoryController) NewForm() {
	ctx, cancel := c.reqContext()
	defer cancel()

	categories, _ := GetStore().ListAllCategories(ctx)
	nextSort := len(categories) + 1

	c.Data["PageTitle"] = "新增分类 · 管理后台"
	c.Data["SectionTitle"] = "新增分类"
	c.Data["IsEdit"] = false
	c.Data["Form"] = models.CategoryInput{
		Sort:   nextSort,
		Status: "published",
	}
	c.TplName = "admin/category_form.tpl"
}

func (c *AdminCategoryController) Create() {
	ctx, cancel := c.reqContext()
	defer cancel()

	input, parseErr := c.parseCategoryForm()
	if parseErr != nil {
		c.renderCategoryFormError(false, "", input, parseErr.Error(), http.StatusBadRequest)
		return
	}

	cat, err := GetStore().CreateCategory(ctx, input)
	if err != nil {
		c.renderCategoryFormError(false, "", input, err.Error(), httpStatusForError(err))
		return
	}

	c.setFlashNotice("已新增分类「" + cat.Name + "」")
	c.Redirect("/admin/categories", http.StatusSeeOther)
}

func (c *AdminCategoryController) EditForm() {
	ctx, cancel := c.reqContext()
	defer cancel()

	id := strings.TrimSpace(c.Ctx.Input.Param(":id"))
	cat, err := GetStore().GetCategoryByID(ctx, id)
	if err != nil {
		if errors.Is(err, service.ErrNotFound) {
			c.renderAdminError(http.StatusNotFound, "分类不存在", "未找到编号为「"+id+"」的分类。")
			return
		}
		c.renderAdminError(http.StatusBadGateway, "加载分类失败", err.Error())
		return
	}

	c.Data["PageTitle"] = "编辑分类 · " + cat.Name
	c.Data["SectionTitle"] = "编辑分类"
	c.Data["IsEdit"] = true
	c.Data["CategoryID"] = cat.ID
	c.Data["Form"] = models.CategoryInput{
		Name:        cat.Name,
		Slug:        cat.Slug,
		Description: cat.Description,
		Sort:        cat.Sort,
		Status:      cat.Status,
	}
	c.TplName = "admin/category_form.tpl"
}

func (c *AdminCategoryController) Update() {
	ctx, cancel := c.reqContext()
	defer cancel()

	id := strings.TrimSpace(c.Ctx.Input.Param(":id"))
	input, parseErr := c.parseCategoryForm()
	if parseErr != nil {
		c.renderCategoryFormError(true, id, input, parseErr.Error(), http.StatusBadRequest)
		return
	}

	cat, err := GetStore().UpdateCategory(ctx, id, input)
	if err != nil {
		c.renderCategoryFormError(true, id, input, err.Error(), httpStatusForError(err))
		return
	}

	c.setFlashNotice("已保存分类「" + cat.Name + "」的修改")
	c.Redirect("/admin/categories", http.StatusSeeOther)
}

func (c *AdminCategoryController) UpdateSort() {
	ctx, cancel := c.reqContext()
	defer cancel()

	id := strings.TrimSpace(c.Ctx.Input.Param(":id"))
	rawSort := strings.TrimSpace(c.GetString("sort"))
	sortVal, err := strconv.Atoi(rawSort)
	if err != nil {
		c.setFlashError("排序值必须是整数")
		c.Redirect("/admin/categories", http.StatusSeeOther)
		return
	}

	if err := GetStore().UpdateCategorySort(ctx, id, sortVal); err != nil {
		c.setFlashError("更新排序失败：" + err.Error())
	} else {
		c.setFlashNotice("分类排序已更新")
	}
	c.Redirect("/admin/categories", http.StatusSeeOther)
}

func (c *AdminCategoryController) Delete() {
	ctx, cancel := c.reqContext()
	defer cancel()

	id := strings.TrimSpace(c.Ctx.Input.Param(":id"))
	if err := GetStore().DeleteCategory(ctx, id); err != nil {
		c.setFlashError("删除分类失败：" + err.Error())
	} else {
		c.setFlashNotice("分类已删除")
	}
	c.Redirect("/admin/categories", http.StatusSeeOther)
}

func (c *AdminCategoryController) parseCategoryForm() (models.CategoryInput, error) {
	input := models.CategoryInput{
		Name:        strings.TrimSpace(c.GetString("name")),
		Slug:        strings.TrimSpace(c.GetString("slug")),
		Description: strings.TrimSpace(c.GetString("description")),
		Status:      strings.TrimSpace(c.GetString("status")),
	}
	rawSort := strings.TrimSpace(c.GetString("sort"))
	if rawSort != "" {
		sortVal, err := strconv.Atoi(rawSort)
		if err != nil {
			return input, errors.New("排序值必须是整数")
		}
		input.Sort = sortVal
	}
	return input, nil
}

func (c *AdminCategoryController) renderCategoryFormError(isEdit bool, id string, input models.CategoryInput, errMsg string, status int) {
	c.Ctx.Output.SetStatus(status)
	if isEdit {
		c.Data["PageTitle"] = "编辑分类 · 管理后台"
		c.Data["SectionTitle"] = "编辑分类"
		c.Data["CategoryID"] = id
	} else {
		c.Data["PageTitle"] = "新增分类 · 管理后台"
		c.Data["SectionTitle"] = "新增分类"
	}
	c.Data["IsEdit"] = isEdit
	c.Data["Form"] = input
	c.Data["FormError"] = errMsg
	c.TplName = "admin/category_form.tpl"
}
