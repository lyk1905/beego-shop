<section class="panel">
  <div class="panel-head">
    <div>
      <h2>商品分类列表</h2>
      <p class="panel-sub">调整排序值（数字越小越靠前）可控制前台导航栏与分类入口展示顺序</p>
    </div>
    <a href="/admin/categories/new" class="btn btn-primary btn-sm">+ 新增分类</a>
  </div>

  {{if .Categories}}
  <div class="table-wrap">
    <table class="admin-table">
      <thead>
        <tr>
          <th>排序</th>
          <th>分类名称</th>
          <th>Slug</th>
          <th>描述</th>
          <th>关联商品</th>
          <th>状态</th>
          <th>操作</th>
        </tr>
      </thead>
      <tbody>
        {{range .Categories}}
        <tr>
          <td>
            <form action="/admin/categories/{{.ID}}/sort" method="post" class="inline-form">
              <input type="hidden" name="_csrf" value="{{$.CSRFToken}}">
              <input type="number" name="sort" value="{{.Sort}}" class="inline-num-input" aria-label="排序值">
              <button type="submit" class="btn btn-ghost btn-xs">更新</button>
            </form>
          </td>
          <td><a href="/admin/categories/{{.ID}}/edit" class="prod-name">{{.Name}}</a></td>
          <td class="mono muted">{{.Slug}}</td>
          <td class="muted">{{if .Description}}{{.Description}}{{else}}-{{end}}</td>
          <td>
            <a href="/admin/products?category={{.Slug}}" class="badge badge-info">{{.ProductCount}} 件</a>
          </td>
          <td>
            <span class="badge {{statusBadgeClass .Status}}">{{categoryStatusLabel .Status}}</span>
          </td>
          <td>
            <div class="action-group">
              <a href="/admin/categories/{{.ID}}/edit" class="btn btn-ghost btn-xs">编辑</a>
              <form action="/admin/categories/{{.ID}}/delete" method="post" class="inline-form" onsubmit="return confirm('确认删除分类「{{.Name}}」？');">
                <input type="hidden" name="_csrf" value="{{$.CSRFToken}}">
                <button type="submit" class="btn btn-danger-outline btn-xs">删除</button>
              </form>
            </div>
          </td>
        </tr>
        {{end}}
      </tbody>
    </table>
  </div>
  {{else}}
  <div class="empty-box">
    <p>暂无商品分类。</p>
    <a href="/admin/categories/new" class="btn btn-primary btn-sm">+ 新增分类</a>
  </div>
  {{end}}
</section>
