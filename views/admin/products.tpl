<section class="panel">
  <div class="toolbar">
    <form action="/admin/products" method="get" class="filter-form">
      <input type="search" name="q" value="{{.FilterSearch}}" placeholder="搜索名称 / SKU / 材质 / 产地...">

      <select name="category" aria-label="按分类筛选">
        <option value="">全部分类</option>
        {{range .Categories}}
        <option value="{{.Slug}}" {{if eq $.FilterCategory .Slug}}selected{{end}}>{{.Name}}</option>
        {{end}}
      </select>

      <select name="status" aria-label="按状态筛选">
        <option value="">全部状态</option>
        <option value="published" {{if eq .FilterStatus "published"}}selected{{end}}>在售</option>
        <option value="draft" {{if eq .FilterStatus "draft"}}selected{{end}}>已下架</option>
        <option value="archived" {{if eq .FilterStatus "archived"}}selected{{end}}>已归档</option>
      </select>

      <select name="stock" aria-label="按库存筛选">
        <option value="">全部库存</option>
        <option value="low" {{if eq .FilterStock "low"}}selected{{end}}>低库存预警 (≤ {{.LowStockThreshold}})</option>
      </select>

      <select name="sort" aria-label="排序方式">
        <option value="" {{if eq .FilterSort ""}}selected{{end}}>默认排序</option>
        <option value="newest" {{if eq .FilterSort "newest"}}selected{{end}}>最新创建</option>
        <option value="stock_asc" {{if eq .FilterSort "stock_asc"}}selected{{end}}>库存从低到高</option>
        <option value="price_asc" {{if eq .FilterSort "price_asc"}}selected{{end}}>价格从低到高</option>
        <option value="price_desc" {{if eq .FilterSort "price_desc"}}selected{{end}}>价格从高到低</option>
      </select>

      <button type="submit" class="btn btn-primary btn-sm">筛选</button>
      {{if or .FilterSearch .FilterCategory .FilterStatus .FilterStock .FilterSort}}
      <a href="/admin/products" class="btn btn-ghost btn-sm">重置</a>
      {{end}}
    </form>

    <div class="muted" style="font-size: 0.85rem;">共 <strong>{{.Result.Total}}</strong> 件商品</div>
  </div>

  {{if .Result.Items}}
  <div class="table-wrap">
    <table class="admin-table">
      <thead>
        <tr>
          <th>商品</th>
          <th>分类</th>
          <th>售价</th>
          <th>库存调整</th>
          <th>状态</th>
          <th>精选</th>
          <th>管理操作</th>
        </tr>
      </thead>
      <tbody>
        {{range .Result.Items}}
        <tr>
          <td>
            <div class="prod-cell">
              <div class="prod-thumb">
                {{if .ImageURL}}
                <img src="{{.ImageURL}}" alt="{{.Name}}">
                {{else}}
                {{productArtwork .Name .AccentTone}}
                {{end}}
              </div>
              <div>
                <a href="/admin/products/{{.ID}}/edit" class="prod-name">{{.Name}}</a>
                <div class="prod-sub mono">{{.SKU}} · /{{.Slug}}</div>
              </div>
            </div>
          </td>
          <td>{{if .CategoryName}}{{.CategoryName}}{{else}}<span class="muted">未分类</span>{{end}}</td>
          <td class="price-cell">
            {{formatPrice .Price}}
            {{if .HasDiscount}}
            <span class="compare-price">{{formatPrice .ComparePrice}}</span>
            {{end}}
          </td>
          <td>
            <form action="/admin/products/{{.ID}}/stock" method="post" class="inline-form">
              <input type="hidden" name="_csrf" value="{{$.CSRFToken}}">
              <input type="hidden" name="return_to" value="{{$.CurrentURI}}">
              <input type="number" name="stock" value="{{.Stock}}" min="0" class="inline-num-input" aria-label="调整库存">
              <button type="submit" class="btn btn-ghost btn-xs">保存</button>
            </form>
            {{if eq .Stock 0}}
            <div class="prod-sub"><span class="badge badge-danger">售罄</span></div>
            {{else if le .Stock $.LowStockThreshold}}
            <div class="prod-sub"><span class="badge badge-warn">低库存</span></div>
            {{end}}
          </td>
          <td>
            <span class="badge {{statusBadgeClass .Status}}">{{productStatusLabel .Status}}</span>
          </td>
          <td>
            <form action="/admin/products/{{.ID}}/featured" method="post" class="inline-form">
              <input type="hidden" name="_csrf" value="{{$.CSRFToken}}">
              <input type="hidden" name="return_to" value="{{$.CurrentURI}}">
              <input type="hidden" name="featured" value="{{if .Featured}}false{{else}}true{{end}}">
              <button type="submit" class="btn {{if .Featured}}btn-accent{{else}}btn-ghost{{end}} btn-xs">
                {{if .Featured}}★ 已精选{{else}}☆ 设精选{{end}}
              </button>
            </form>
          </td>
          <td>
            <div class="action-group">
              <form action="/admin/products/{{.ID}}/status" method="post" class="inline-form">
                <input type="hidden" name="_csrf" value="{{$.CSRFToken}}">
                <input type="hidden" name="return_to" value="{{$.CurrentURI}}">
                {{if eq .Status "published"}}
                <input type="hidden" name="status" value="draft">
                <button type="submit" class="btn btn-ghost btn-xs">下架</button>
                {{else}}
                <input type="hidden" name="status" value="published">
                <button type="submit" class="btn btn-primary btn-xs">上架</button>
                {{end}}
              </form>
              <a href="/admin/products/{{.ID}}/edit" class="btn btn-ghost btn-xs">编辑</a>
              <form action="/admin/products/{{.ID}}/delete" method="post" class="inline-form" onsubmit="return confirm('确认删除商品「{{.Name}}」？此操作不可撤销。');">
                <input type="hidden" name="_csrf" value="{{$.CSRFToken}}">
                <input type="hidden" name="return_to" value="{{$.CurrentURI}}">
                <button type="submit" class="btn btn-danger-outline btn-xs">删除</button>
              </form>
            </div>
          </td>
        </tr>
        {{end}}
      </tbody>
    </table>
  </div>

  {{if gt .Result.TotalPages 1}}
  <div class="pagination">
    {{range seq .Result.TotalPages}}
    <a href="/admin/products?q={{$.FilterSearch}}&category={{$.FilterCategory}}&status={{$.FilterStatus}}&stock={{$.FilterStock}}&sort={{$.FilterSort}}&page={{.}}" class="page-btn {{if eq . $.Result.Page}}is-active{{end}}">{{.}}</a>
    {{end}}
  </div>
  {{end}}
  {{else}}
  <div class="empty-box">
    <p>没有符合筛选条件的商品。</p>
    <a href="/admin/products/new" class="btn btn-primary btn-sm">+ 新增商品</a>
  </div>
  {{end}}
</section>
