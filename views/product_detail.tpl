<section class="section">
  <div class="container">
    <div class="breadcrumb">
      <a href="/">首页</a>
      <span>/</span>
      <a href="/products">全部商品</a>
      {{if .Product.CategorySlug}}
      <span>/</span>
      <a href="/categories/{{.Product.CategorySlug}}">{{.Product.CategoryName}}</a>
      {{end}}
      <span>/</span>
      <span>{{.Product.Name}}</span>
    </div>

    <div class="detail-grid">
      <div class="detail-media">
        {{if .Product.ImageURL}}
        <img src="{{.Product.ImageURL}}" alt="{{.Product.Name}}">
        {{else}}
        {{productArtwork .Product.Name .Product.AccentTone}}
        {{end}}
      </div>

      <div class="detail-info">
        <div class="detail-badges">
          {{if .Product.CategoryName}}<span class="tag">{{.Product.CategoryName}}</span>{{end}}
          {{if .Product.SKU}}<span class="tag tag-muted">SKU {{.Product.SKU}}</span>{{end}}
        </div>

        <h1>{{.Product.Name}}</h1>
        <p class="detail-summary">{{.Product.Summary}}</p>

        <div class="detail-price-row">
          <span class="price-lg">{{formatPrice .Product.Price}}</span>
          {{if .Product.HasDiscount}}
          <span class="compare-price">{{formatPrice .Product.ComparePrice}}</span>
          {{end}}
          <span class="stock-pill {{if .Product.InStock}}in-stock{{else}}out-stock{{end}}">
            {{if .Product.InStock}}现货充足（剩余 {{.Product.Stock}} 件）{{else}}暂时缺货{{end}}
          </span>
        </div>

        <div class="detail-description">
          <h3>器物介绍</h3>
          <p>{{.Product.Description}}</p>
        </div>

        <dl class="spec-list">
          {{if .Product.Material}}
          <div>
            <dt>材质工艺</dt>
            <dd>{{.Product.Material}}</dd>
          </div>
          {{end}}
          {{if .Product.Origin}}
          <div>
            <dt>产地</dt>
            <dd>{{.Product.Origin}}</dd>
          </div>
          {{end}}
          <div>
            <dt>配送说明</dt>
            <dd>满 {{formatPrice .FreeShippingThreshold}} 包邮，48 小时内发出</dd>
          </div>
        </dl>

        {{if .Product.InStock}}
        <form action="/cart/add" method="post" class="detail-add-form">
          <input type="hidden" name="_csrf" value="{{.CSRFToken}}">
          <input type="hidden" name="product_id" value="{{.Product.ID}}">
          <input type="hidden" name="return_to" value="/cart">
          <div class="qty-stepper">
            <button type="button" class="qty-btn" data-step="-1" aria-label="减少数量">−</button>
            <input type="number" name="quantity" value="1" min="1" max="{{.Product.Stock}}" aria-label="购买数量">
            <button type="button" class="qty-btn" data-step="1" aria-label="增加数量">+</button>
          </div>
          <button type="submit" class="btn btn-primary btn-lg">加入购物袋</button>
        </form>
        {{else}}
        <div class="detail-out-box">
          <button type="button" class="btn btn-disabled btn-lg" disabled>当前缺货</button>
          <a href="/products" class="btn btn-ghost">挑选其他商品</a>
        </div>
        {{end}}
      </div>
    </div>

    {{if .RelatedProducts}}
    <div class="related-block">
      <div class="section-head">
        <h2>同分类推荐</h2>
        <a href="/categories/{{.Product.CategorySlug}}" class="text-link">查看更多 →</a>
      </div>
      <div class="product-grid">
        {{range .RelatedProducts}}
        <article class="product-card">
          <a href="/products/{{.Slug}}" class="product-media">
            {{if .ImageURL}}
            <img src="{{.ImageURL}}" alt="{{.Name}}" loading="lazy">
            {{else}}
            {{productArtwork .Name .AccentTone}}
            {{end}}
          </a>
          <div class="product-body">
            <h3 class="product-title"><a href="/products/{{.Slug}}">{{.Name}}</a></h3>
            <p class="product-summary">{{.Summary}}</p>
            <div class="product-foot">
              <span class="price">{{formatPrice .Price}}</span>
              <a href="/products/{{.Slug}}" class="text-link">查看详情</a>
            </div>
          </div>
        </article>
        {{end}}
      </div>
    </div>
    {{end}}
  </div>
</section>
