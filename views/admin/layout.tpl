<!DOCTYPE html>
<html lang="zh-CN">
<head>
  <meta charset="UTF-8">
  <meta name="viewport" content="width=device-width, initial-scale=1.0">
  <title>{{.PageTitle}}</title>
  <link rel="stylesheet" href="/static/css/admin.css">
</head>
<body class="admin-body">
  <div class="admin-shell">
    <aside class="admin-sidebar" aria-label="后台导航">
      <div class="sidebar-brand">
        <a href="/admin" class="sidebar-brand-title">{{.AppName}}</a>
        <span class="sidebar-brand-sub">电商运营管理后台</span>
      </div>

      <nav class="sidebar-nav">
        <a href="/admin" class="sidebar-link {{if eq .CurrentPath "/admin"}}is-active{{end}}">
          <span class="sidebar-icon">◈</span>
          <span>运营仪表盘</span>
        </a>
        <a href="/admin/products" class="sidebar-link {{if hasPrefix .CurrentPath "/admin/products"}}is-active{{end}}">
          <span class="sidebar-icon">▣</span>
          <span>商品管理</span>
        </a>
        <a href="/admin/categories" class="sidebar-link {{if hasPrefix .CurrentPath "/admin/categories"}}is-active{{end}}">
          <span class="sidebar-icon">▤</span>
          <span>分类管理</span>
        </a>
        <a href="/admin/orders" class="sidebar-link {{if hasPrefix .CurrentPath "/admin/orders"}}is-active{{end}}">
          <span class="sidebar-icon">☷</span>
          <span>订单管理</span>
        </a>

        <div class="sidebar-divider"></div>

        <a href="/" class="sidebar-link" target="_blank" rel="noopener">
          <span class="sidebar-icon">↗</span>
          <span>访问前台商城</span>
        </a>
      </nav>

      <div class="sidebar-footer">
        <div class="sidebar-user">
          <span>管理员</span>
          <strong class="mono">{{.AdminUser}}</strong>
        </div>
        <form action="/admin/logout" method="post">
          <button type="submit" class="sidebar-logout-btn">退出登录</button>
        </form>
      </div>
    </aside>

    <div class="admin-workspace">
      <header class="admin-topbar">
        <div class="topbar-title-group">
          <h1>{{.SectionTitle}}</h1>
          <span class="source-pill source-{{.DataSource}}">
            {{if eq .DataSource "directus"}}Directus 已接入{{else}}演示数据模式{{end}}
          </span>
        </div>
        <div class="topbar-actions">
          <a href="/admin/products/new" class="btn btn-primary btn-sm">+ 新增商品</a>
          <a href="/admin/categories/new" class="btn btn-ghost btn-sm">+ 新增分类</a>
        </div>
      </header>

      <main class="admin-content">
        {{if .FlashNotice}}
        <div class="alert alert-notice" role="status">{{.FlashNotice}}</div>
        {{end}}
        {{if .FlashError}}
        <div class="alert alert-error" role="alert">{{.FlashError}}</div>
        {{end}}

        {{.LayoutContent}}
      </main>
    </div>
  </div>
</body>
</html>
