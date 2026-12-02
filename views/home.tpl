<section class="hero">
  <div class="container hero-grid">
    <div class="hero-copy">
      <p class="eyebrow">NANXIANG MARKET · 东方日常器物</p>
      <h1>日常里的好器物，<br>经得起长久使用。</h1>
      <p class="hero-desc">
        甄选龙泉青瓷、景德镇白瓷、天然草木织物与手作香氛，每一件皆为经久耐用的日常器物，让居家与茶席都更显从容温润。
      </p>
      <div class="hero-cta">
        <a href="/products" class="btn btn-primary">浏览全部商品</a>
        <a href="/orders" class="btn btn-ghost">查询我的订单</a>
      </div>
    </div>
    <div class="hero-panel">
      <div class="status-card">
        <div class="status-row">
          <span class="status-label">满额包邮</span>
          <span class="status-val">满 {{formatPrice .FreeShippingThreshold}} 免运费</span>
        </div>
        <div class="status-row">
          <span class="status-label">发货时效</span>
          <span class="status-val">下单 48 小时内发出</span>
        </div>
        <div class="status-row">
          <span class="status-label">器物严选</span>
          <span class="status-val">产地直供 · 手工品控</span>
        </div>
        <div class="status-row">
          <span class="status-label">售后保障</span>
          <span class="status-val">破损包赔 · 7 天无忧退换</span>
        </div>
        <p class="status-msg">每件器物均配防震礼盒妥善包装，送礼自用皆宜。</p>
      </div>
    </div>
  </div>
</section>

<section class="section">
  <div class="container">
    <div class="section-head">
      <div>
        <h2>按分类探索</h2>
        <p class="section-sub">精选茶器、织物、香氛与案头文具，为生活增添温润质感</p>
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
              <input type="hidden" name="_csrf" value="{{$.CSRFToken}}">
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
        <p class="section-sub">新近到店的手作器物与当季好物</p>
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
