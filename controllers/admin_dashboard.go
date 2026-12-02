package controllers

import "net/http"

// AdminDashboardController renders the admin overview dashboard at /admin.
type AdminDashboardController struct {
	AdminBaseController
}

func (c *AdminDashboardController) Index() {
	ctx, cancel := c.reqContext()
	defer cancel()

	store := GetStore()
	stats, err := store.GetDashboardStats(ctx)
	if err != nil {
		c.renderAdminError(http.StatusBadGateway, "加载仪表盘数据失败", err.Error())
		return
	}

	c.Data["PageTitle"] = "运营仪表盘 · 管理后台"
	c.Data["SectionTitle"] = "运营仪表盘"
	c.Data["Stats"] = stats
	c.Data["Health"] = store.Health(ctx)
	c.TplName = "admin/dashboard.tpl"
}
