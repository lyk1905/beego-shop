<section class="page-head">
  <div class="container">
    <div class="breadcrumb">
      <a href="/">首页</a>
      <span>/</span>
      {{if .ActiveCategory}}
      <a href="/products">全部商品</a>
      <span>/</span>
      <span>{{.ActiveCategory.Name}}</span>
      {{else}}
      <span>全部商品</span>
      {{end}}
    </div>
    <div class="page-head-row">
      <div>
        <h1>{{if .ActiveCategory}}{{.ActiveCategory.Name}}{{else}}全部商品{{end}}</h1>
        <p class="section-sub">
          {{if .ActiveCategory}}{{.ActiveCategory.Description}}{{else}}共找到 {{.Result.Total}} 件商品{{end}}
        </p>
      </div>
      <form action="{{if .ActiveCategory}}/categories/{{.ActiveCategory.Slug}}{{else}}/products{{end}}" method="get" class="filter-bar">
        {{if and (not .ActiveCategory) .ActiveCategorySlug}}
        <input type="hidden" name="category" value="{{.ActiveCategorySlug}}">
        {{end}}
        <input type="search" name="q" value="{{.SearchQuery}}" placeholder="关键词过滤..." aria-label="关键词过滤">
        <select name="sort" aria-label="排序方式" onchange="this.form.submit()">
          <option value="" {{if eq .SortBy ""}}selected{{end}}>推荐排序</option>
          <option value="newest" {{if eq .SortBy "newest"}}selected{{end}}>最新上架</option>
          <option value="price_asc" {{if eq .SortBy "price_asc"}}selected{{end}}>价格由低到高</option>
          <option value="price_desc" {{if eq .SortBy "price_desc"}}selected{{end}}>价格由高到低</option>
        </select>
        <button type="submit" class="btn btn-sm btn-ghost">筛选</button>
      </form>
    </div>

    <div class="category-pills">
      <a href="/products{{if .SearchQuery}}?q={{.SearchQuery}}{{end}}" class="pill {{if eq .ActiveCategorySlug ""}}is-active{{end}}">全部</a>
      {{range .NavCategories}}
      <a href="/categories/{{.Slug}}{{if $.SearchQuery}}?q={{$.SearchQuery}}{{end}}" class="pill {{if eq $.ActiveCategorySlug .Slug}}is-active{{end}}">{{.Name}}</a>
      {{end}}
    </div>
  </div>
</section>

<section class="section">
  <div class="container">
    {{if .Result.Items}}
    <div class="product-grid">
      {{range .Result.Items}}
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
            <span>{{if .InStock}}库存 {{.Stock}}{{else}}缺货{{end}}</span>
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
              <input type="hidden" name="return_to" value="{{$.CurrentPath}}">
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

    {{if gt .Result.TotalPages 1}}
    <nav class="pagination" aria-label="分页导航">
      {{if gt .Result.Page 1}}
      <a class="page-btn" href="?page={{sub .Result.Page 1}}{{if .SearchQuery}}&q={{.SearchQuery}}{{end}}{{if .SortBy}}&sort={{.SortBy}}{{end}}">上一页</a>
      {{end}}
      {{range seq .Result.TotalPages}}
      <a class="page-btn {{if eq . $.Result.Page}}is-active{{end}}" href="?page={{.}}{{if $.SearchQuery}}&q={{$.SearchQuery}}{{end}}{{if $.SortBy}}&sort={{$.SortBy}}{{end}}">{{.}}</a>
      {{end}}
      {{if lt .Result.Page .Result.TotalPages}}
      <a class="page-btn" href="?page={{add .Result.Page 1}}{{if .SearchQuery}}&q={{.SearchQuery}}{{end}}{{if .SortBy}}&sort={{.SortBy}}{{end}}">下一页</a>
      {{end}}
    </nav>
    {{end}}

    {{else}}
    <div class="empty-state">
      <h3>没有找到符合条件的商品</h3>
      <p>试试清空搜索词或切换其他商品分类。</p>
      <a href="/products" class="btn btn-primary">查看全部商品</a>
    </div>
    {{end}}
  </div>
</section>
