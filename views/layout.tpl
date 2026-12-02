<!DOCTYPE html>
<html lang="zh-CN">
<head>
  <meta charset="UTF-8">
  <meta name="viewport" content="width=device-width, initial-scale=1.0">
  <title>{{.PageTitle}}</title>
  <link rel="stylesheet" href="/static/css/style.css">
</head>
<body>
  <header class="site-header">
    <div class="container header-inner">
      <div class="brand-group">
        <a href="/" class="brand-logo">{{.AppName}}</a>
        <span class="source-pill source-{{.DataSource}}">
          {{if eq .DataSource "directus"}}Directus 已接入{{else}}演示数据模式{{end}}
        </span>
      </div>

      <nav class="main-nav" aria-label="主导航">
        <a href="/" class="nav-link {{if eq .CurrentPath "/"}}is-active{{end}}">首页</a>
        <a href="/products" class="nav-link {{if eq .CurrentPath "/products"}}is-active{{end}}">全部商品</a>
        {{range .NavCategories}}
        <a href="/categories/{{.Slug}}" class="nav-link">{{.Name}}</a>
        {{end}}
        <a href="/orders" class="nav-link {{if eq .CurrentPath "/orders"}}is-active{{end}}">订单查询</a>
        <a href="/admin" class="nav-link">管理后台</a>
      </nav>

      <div class="header-actions">
        <form action="/products" method="get" class="header-search" role="search">
          <input type="search" name="q" value="{{.SearchQuery}}" placeholder="搜索器物、材质、产地..." aria-label="搜索商品">
          <button type="submit">搜索</button>
        </form>
        <a href="/cart" class="cart-link" aria-label="购物车">
          <span>购物袋</span>
          <span class="cart-badge" id="header-cart-count">{{.CartCount}}</span>
        </a>
      </div>
    </div>
  </header>

  <main class="site-main">
    {{if .FlashNotice}}
    <div class="container">
      <div class="alert alert-notice" role="status">{{.FlashNotice}}</div>
    </div>
    {{end}}
    {{if .FlashError}}
    <div class="container">
      <div class="alert alert-error" role="alert">{{.FlashError}}</div>
    </div>
    {{end}}

    {{.LayoutContent}}
  </main>

  <footer class="site-footer">
    <div class="container footer-inner">
      <div>
        <p class="footer-brand">{{.AppName}} · Go Beego + Directus</p>
        <p class="footer-note">满 {{formatPrice .FreeShippingThreshold}} 包邮 · 支持 Directus Headless CMS 实时商品与订单管理</p>
      </div>
      <div class="footer-links">
        <a href="/products">商品目录</a>
        <a href="/cart">购物车</a>
        <a href="/orders">订单查询</a>
        <a href="/admin">管理后台</a>
        <a href="/api/v1/health" target="_blank" rel="noopener">API 健康检查</a>
      </div>
    </div>
  </footer>

  <div id="toast-root" class="toast-root" aria-live="polite"></div>
  <script src="/static/js/app.js"></script>
</body>
</html>
