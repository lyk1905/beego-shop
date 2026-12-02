<section class="panel">
  <div class="panel-head">
    <div>
      <h2>{{if .IsEdit}}编辑商品信息{{else}}创建新商品{{end}}</h2>
      <p class="panel-sub">维护商品定价、库存、上下架状态与详情描述，实时同步至前台商城</p>
    </div>
    <a href="/admin/products" class="btn btn-ghost btn-sm">← 返回商品列表</a>
  </div>

  {{if .FormError}}
  <div class="alert alert-error" role="alert">{{.FormError}}</div>
  {{end}}

  <form action="{{if .IsEdit}}/admin/products/{{.ProductID}}{{else}}/admin/products{{end}}" method="post" class="admin-form">
    <input type="hidden" name="_csrf" value="{{.CSRFToken}}">
    <div class="form-grid-2">
      <div class="form-field">
        <label for="name">商品名称 *</label>
        <input id="name" name="name" type="text" value="{{.Form.Name}}" placeholder="例如：青瓷盖碗" required>
      </div>

      <div class="form-field">
        <label for="category_id">所属分类</label>
        <select id="category_id" name="category_id">
          <option value="">未分类</option>
          {{range .Categories}}
          <option value="{{.ID}}" {{if eq $.Form.CategoryID .ID}}selected{{end}}>{{.Name}}</option>
          {{end}}
        </select>
      </div>
    </div>

    <div class="form-grid-2">
      <div class="form-field">
        <label for="slug">商品 Slug（URL 标识）</label>
        <input id="slug" name="slug" type="text" value="{{.Form.Slug}}" placeholder="留空将自动生成，例如 celadon-gaiwan">
        <span class="form-hint">仅保留英文、数字与连字符，用于 /products/:slug 路径。</span>
      </div>

      <div class="form-field">
        <label for="sku">商品 SKU 编码</label>
        <input id="sku" name="sku" type="text" value="{{.Form.SKU}}" placeholder="留空将自动生成，例如 NX-TW-008">
      </div>
    </div>

    <div class="form-grid-3">
      <div class="form-field">
        <label for="price">售价（元）*</label>
        <input id="price" name="price" type="number" step="0.01" min="0.01" value="{{if gt .Form.Price 0.0}}{{.Form.Price}}{{end}}" placeholder="198.00" required>
      </div>

      <div class="form-field">
        <label for="compare_price">划线原价（可选）</label>
        <input id="compare_price" name="compare_price" type="number" step="0.01" min="0" value="{{if gt .Form.ComparePrice 0.0}}{{.Form.ComparePrice}}{{end}}" placeholder="留空则不显示折扣">
      </div>

      <div class="form-field">
        <label for="stock">库存数量 *</label>
        <input id="stock" name="stock" type="number" min="0" value="{{.Form.Stock}}" required>
      </div>
    </div>

    <div class="form-grid-3">
      <div class="form-field">
        <label for="status">上架状态</label>
        <select id="status" name="status">
          {{range .ProductStatuses}}
          <option value="{{.}}" {{if eq $.Form.Status .}}selected{{end}}>{{productStatusLabel .}}</option>
          {{end}}
        </select>
      </div>

      <div class="form-field">
        <label for="accent_tone">默认图卡色调</label>
        <select id="accent_tone" name="accent_tone">
          {{range .AccentTones}}
          <option value="{{.}}" {{if eq $.Form.AccentTone .}}selected{{end}}>{{accentToneLabel .}}</option>
          {{end}}
        </select>
      </div>

      <div class="form-field">
        <label for="image_url">主图链接（可选）</label>
        <input id="image_url" name="image_url" type="url" value="{{.Form.ImageURL}}" placeholder="https://...">
      </div>
    </div>

    <label class="checkbox-row">
      <input type="checkbox" name="featured" value="true" {{if .Form.Featured}}checked{{end}}>
      <span>设为首页「精选器物」推荐商品</span>
    </label>

    <div class="form-grid-2">
      <div class="form-field">
        <label for="material">材质</label>
        <input id="material" name="material" type="text" value="{{.Form.Material}}" placeholder="例如：龙泉青瓷">
      </div>

      <div class="form-field">
        <label for="origin">产地</label>
        <input id="origin" name="origin" type="text" value="{{.Form.Origin}}" placeholder="例如：浙江龙泉">
      </div>
    </div>

    <div class="form-field">
      <label for="summary">一句话简介</label>
      <input id="summary" name="summary" type="text" value="{{.Form.Summary}}" placeholder="显示在商品卡片与详情页副标题">
    </div>

    <div class="form-field">
      <label for="description">详细描述</label>
      <textarea id="description" name="description" rows="4" placeholder="工艺特点、尺寸规格、使用建议等">{{.Form.Description}}</textarea>
    </div>

    <div class="form-actions">
      <button type="submit" class="btn btn-primary">{{if .IsEdit}}保存修改{{else}}创建商品{{end}}</button>
      <a href="/admin/products" class="btn btn-ghost">取消</a>
    </div>
  </form>
</section>
