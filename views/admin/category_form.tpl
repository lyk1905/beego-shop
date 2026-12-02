<section class="panel">
  <div class="panel-head">
    <div>
      <h2>{{if .IsEdit}}编辑分类{{else}}创建新分类{{end}}</h2>
      <p class="panel-sub">分类将出现在前台顶部导航栏与商品筛选器中</p>
    </div>
    <a href="/admin/categories" class="btn btn-ghost btn-sm">← 返回分类列表</a>
  </div>

  {{if .FormError}}
  <div class="alert alert-error" role="alert">{{.FormError}}</div>
  {{end}}

  <form action="{{if .IsEdit}}/admin/categories/{{.CategoryID}}{{else}}/admin/categories{{end}}" method="post" class="admin-form">
    <input type="hidden" name="_csrf" value="{{.CSRFToken}}">
    <div class="form-grid-2">
      <div class="form-field">
        <label for="name">分类名称 *</label>
        <input id="name" name="name" type="text" value="{{.Form.Name}}" placeholder="例如：茶器" required>
      </div>

      <div class="form-field">
        <label for="slug">分类 Slug（URL 标识）</label>
        <input id="slug" name="slug" type="text" value="{{.Form.Slug}}" placeholder="留空将自动生成，例如 tea-ware">
      </div>
    </div>

    <div class="form-grid-2">
      <div class="form-field">
        <label for="sort">排序权重</label>
        <input id="sort" name="sort" type="number" value="{{.Form.Sort}}">
        <span class="form-hint">数值越小排在越前面。</span>
      </div>

      <div class="form-field">
        <label for="status">显示状态</label>
        <select id="status" name="status">
          {{range .CategoryStatuses}}
          <option value="{{.}}" {{if eq $.Form.Status .}}selected{{end}}>{{categoryStatusLabel .}}</option>
          {{end}}
        </select>
      </div>
    </div>

    <div class="form-field">
      <label for="description">分类描述</label>
      <textarea id="description" name="description" rows="3" placeholder="简要介绍该分类下的商品风格与材质">{{.Form.Description}}</textarea>
    </div>

    <div class="form-actions">
      <button type="submit" class="btn btn-primary">{{if .IsEdit}}保存修改{{else}}创建分类{{end}}</button>
      <a href="/admin/categories" class="btn btn-ghost">取消</a>
    </div>
  </form>
</section>
