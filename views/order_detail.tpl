<section class="section">
  <div class="container">
    <div class="breadcrumb">
      <a href="/">首页</a>
      <span>/</span>
      <a href="/orders">订单中心</a>
      <span>/</span>
      <span>{{.Order.OrderNo}}</span>
    </div>

    <div class="order-confirm-card card">
      <div class="order-confirm-head">
        <div>
          <p class="eyebrow">ORDER CONFIRMATION</p>
          <h1>订单 {{.Order.OrderNo}}</h1>
          <p class="muted">下单时间：{{formatTime .Order.CreatedAt}}</p>
        </div>
        <span class="status-tag status-tag-lg">{{orderStatusLabel .Order.Status}}</span>
      </div>

      <div class="order-info-grid">
        <div>
          <h3>收货信息</h3>
          <p><strong>{{.Order.CustomerName}}</strong> · {{.Order.CustomerPhone}}</p>
          {{if .Order.CustomerEmail}}<p class="muted">{{.Order.CustomerEmail}}</p>{{end}}
          <p>{{.Order.ShippingAddress}}</p>
        </div>
        <div>
          <h3>支付与备注</h3>
          <p>支付方式：<strong>{{paymentLabel .Order.PaymentMethod}}</strong></p>
          <p>订单备注：{{if .Order.Note}}{{.Order.Note}}{{else}}<span class="muted">无</span>{{end}}</p>
        </div>
      </div>

      <div class="order-items-table-wrap">
        <table class="order-table">
          <thead>
            <tr>
              <th>商品</th>
              <th>单价</th>
              <th>数量</th>
              <th>小计</th>
            </tr>
          </thead>
          <tbody>
            {{range .Order.Items}}
            <tr>
              <td>
                {{if .ProductSlug}}
                <a href="/products/{{.ProductSlug}}">{{.ProductName}}</a>
                {{else}}
                {{.ProductName}}
                {{end}}
              </td>
              <td>{{formatPrice .UnitPrice}}</td>
              <td>{{.Quantity}}</td>
              <td><strong>{{formatPrice .Subtotal}}</strong></td>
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
          <span>实付总额</span>
          <span>{{formatPrice .Order.TotalAmount}}</span>
        </div>
      </div>

      <div class="order-confirm-actions">
        <a href="/products" class="btn btn-primary">继续购物</a>
        <a href="/orders" class="btn btn-ghost">返回订单中心</a>
      </div>
    </div>
  </div>
</section>
