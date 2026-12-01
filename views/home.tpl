<section class="hero">
  <div class="container hero-grid">
    <div class="hero-copy">
      <p class="eyebrow">BEEGO V2 × DIRECTUS HEADLESS COMMERCE</p>
      <h1>日常里的好器物，<br>经得起长久使用。</h1>
      <p class="hero-desc">
        由 Go 语言 Beego 框架驱动服务端渲染与购物车/订单流程，深度集成 Directus REST API 管理商品、分类、库存与订单。
      </p>
      <div class="hero-cta">
        <a href="/products" class="btn btn-primary">浏览全部商品</a>
        <a href="/orders" class="btn btn-ghost">查看订单记录</a>
      </div>
    </div>
    <div class="hero-panel">
      <div class="status-card">
        <div class="status-row">
          <span class="status-label">数据源模式</span>
          <span class="status-val">{{if eq .Health.DataSource "directus"}}Directus REST API{{else}}内置演示目录{{end}}</span>
        </div>
        <div class="status-row">
          <span class="status-label">服务状态</span>
          <span class="status-val status-ok">{{.Health.Status}}</span>
        </div>
        {{if .Health.DirectusURL}}
        <div class="status-row">
          <span class="status-label">Directus 地址</span>
          <span class="status-val mono">{{.Health.DirectusURL}}</span>
        </div>
        {{end}}
        <p class="status-msg">{{.Health.Message}}</p>
      </div>
    </div>
  </div>
</section>

<section class="section">
  <div class="container">
    <div class="section-head">
      <div>
        <h2>按分类探索</h2>
        <p class="section-sub">四种日常主题，来自 Directus `categories` 集合</p>
      </div>
      <a href="/products" class="text-link">查看全部 →</a>
    </div>
    <div class="category-grid">
      {{range .Categories}}
      <a href="/categories/{{.Slug}}" class="category-card">
        <span class="category-slug">{{.Slug}}</span>
        <h3>{{.Name}}</h3>
        <p>{{.Description}}</p>
        <span class="card-arrow">进入分类 →</span>
      </a>
      {{end}}
    </div>
  </div>
</section>

<section class="section section-tinted">
  <div class="container">
    <div class="section-head">
      <div>
        <h2>精选器物</h2>
        <p class="section-sub">当下推荐的常备单品，点击即可加入购物袋</p>
      </div>
      <a href="/products" class="text-link">浏览更多 →</a>
    </div>
    <div class="product-grid">
      {{range .FeaturedProducts}}
      <article class="product-card">
        <a href="/products/{{.Slug}}" class="product-media">
          {{if .ImageURL}}
          <img src="{{.ImageURL}}" alt="{{.Name}}" loading="lazy">
          {{else}}
          {{productArtwork .Name .AccentTone}}
          {{end}}
          {{if not .InStock}}<span class="badge-soldout">暂时缺货</span>{{end}}
          {{if .HasDiscount}}<span class="badge-sale">特惠</span>{{end}}
        </a>
        <div class="product-body">
          <div class="product-meta">
            <span>{{.CategoryName}}</span>
            {{if .Origin}}<span>{{.Origin}}</span>{{end}}
          </div>
          <h3 class="product-title"><a href="/products/{{.Slug}}">{{.Name}}</a></h3>
          <p class="product-summary">{{.Summary}}</p>
          <div class="product-foot">
            <div class="price-box">
              <span class="price">{{formatPrice .Price}}</span>
              {{if .HasDiscount}}<span class="compare-price">{{formatPrice .ComparePrice}}</span>{{end}}
            </div>
            {{if .InStock}}
            <form action="/cart/add" method="post" class="js-cart-add">
              <input type="hidden" name="product_id" value="{{.ID}}">
              <input type="hidden" name="quantity" value="1">
              <input type="hidden" name="return_to" value="/">
              <button type="submit" class="btn btn-sm btn-primary">加入购物袋</button>
            </form>
            {{else}}
            <span class="stock-muted">已售罄</span>
            {{end}}
          </div>
        </div>
      </article>
      {{end}}
    </div>
  </div>
</section>

<section class="section">
  <div class="container">
    <div class="section-head">
      <div>
        <h2>最新上架</h2>
        <p class="section-sub">实时同步目录与库存</p>
      </div>
      <a href="/products?sort=newest" class="text-link">按最新浏览 →</a>
    </div>
    <div class="product-grid product-grid-4">
      {{range .LatestProducts}}
      <article class="product-card product-card-compact">
        <a href="/products/{{.Slug}}" class="product-media">
          {{if .ImageURL}}
          <img src="{{.ImageURL}}" alt="{{.Name}}" loading="lazy">
          {{else}}
          {{productArtwork .Name .AccentTone}}
          {{end}}
          {{if not .InStock}}<span class="badge-soldout">缺货</span>{{end}}
        </a>
        <div class="product-body">
          <div class="product-meta">
            <span>{{.CategoryName}}</span>
            <span>库存 {{.Stock}}</span>
          </div>
          <h3 class="product-title"><a href="/products/{{.Slug}}">{{.Name}}</a></h3>
          <div class="product-foot">
            <span class="price">{{formatPrice .Price}}</span>
            <a href="/products/{{.Slug}}" class="text-link">查看详情</a>
          </div>
        </div>
      </article>
      {{end}}
    </div>
  </div>
</section>
