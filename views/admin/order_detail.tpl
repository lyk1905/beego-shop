<section class="panel">
  <div class="panel-head">
    <div>
      <div style="display: flex; align-items: center; gap: 10px; flex-wrap: wrap;">
        <h2 class="mono" style="font-size: 1.2rem;">{{.Order.OrderNo}}</h2>
        <span class="badge {{statusBadgeClass .Order.Status}}">{{orderStatusLabel .Order.Status}}</span>
      </div>
      <p class="panel-sub">下单时间：{{formatTime .Order.CreatedAt}} · 支付方式：{{paymentLabel .Order.PaymentMethod}}</p>
    </div>

    <div class="action-group">
      <form action="/admin/orders/{{.Order.OrderNo}}/status" method="post" class="inline-form">
        <input type="hidden" name="_csrf" value="{{.CSRFToken}}">
        <input type="hidden" name="return_to" value="/admin/orders/{{.Order.OrderNo}}">
        <select name="status" class="inline-select" aria-label="更新订单状态">
          {{$cur := .Order.Status}}
          {{range .OrderStatuses}}
          <option value="{{.}}" {{if eq $cur .}}selected{{end}}>{{orderStatusLabel .}}</option>
          {{end}}
        </select>
        <button type="submit" class="btn btn-primary btn-sm">更新状态</button>
      </form>
      <a href="/admin/orders" class="btn btn-ghost btn-sm">← 返回订单列表</a>
    </div>
  </div>

  <div class="order-meta-grid">
    <div>
      <h3>收货人信息</h3>
      <p><strong>{{.Order.CustomerName}}</strong> · {{.Order.CustomerPhone}}</p>
      {{if .Order.CustomerEmail}}<p class="muted">{{.Order.CustomerEmail}}</p>{{end}}
      <p>{{.Order.ShippingAddress}}</p>
    </div>
    <div>
      <h3>支付与订单备注</h3>
      <p>支付方式：<strong>{{paymentLabel .Order.PaymentMethod}}</strong></p>
      <p>当前状态：<strong>{{orderStatusLabel .Order.Status}}</strong>（<span class="mono">{{.Order.Status}}</span>）</p>
      <p>买家备注：{{if .Order.Note}}{{.Order.Note}}{{else}}<span class="muted">无</span>{{end}}</p>
    </div>
  </div>

  <div class="table-wrap">
    <table class="admin-table">
      <thead>
        <tr>
          <th>商品名称</th>
          <th>商品 ID</th>
          <th>单价</th>
          <th>数量</th>
          <th>小计</th>
        </tr>
      </thead>
      <tbody>
        {{range .Order.Items}}
        <tr>
          <td>
            {{if .ProductID}}
            <a href="/admin/products/{{.ProductID}}/edit" class="prod-name">{{.ProductName}}</a>
            {{else}}
            <span class="prod-name">{{.ProductName}}</span>
            {{end}}
          </td>
          <td class="mono muted">{{if .ProductID}}{{.ProductID}}{{else}}-{{end}}</td>
          <td>{{formatPrice .UnitPrice}}</td>
          <td>× {{.Quantity}}</td>
          <td class="price-cell">{{formatPrice .Subtotal}}</td>
        </tr>
        {{end}}
      </tbody>
    </table>
  </div>

  <div class="order-totals">
    <div class="summary-row">
      <span>商品小计</span>
      <span>{{formatPrice .Order.Subtotal}}</span>
    </div>
    <div class="summary-row">
      <span>运费</span>
      <span>{{if eq .Order.ShippingFee 0.0}}免运费{{else}}{{formatPrice .Order.ShippingFee}}{{end}}</span>
    </div>
    <div class="summary-row summary-total">
      <span>订单实付总额</span>
      <span>{{formatPrice .Order.TotalAmount}}</span>
    </div>
  </div>
</section>
