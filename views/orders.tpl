<section class="section">
  <div class="container">
    <div class="section-head">
      <div>
        <h1>订单中心</h1>
        <p class="section-sub">输入订单号查询详情，或浏览最近提交的订单记录</p>
      </div>
      <form action="/orders" method="get" class="order-search-form">
        <input type="text" name="order_no" placeholder="输入订单号，例如 NX-20261201-..." required>
        <button type="submit" class="btn btn-primary btn-sm">查询订单</button>
      </form>
    </div>

    {{if .Orders}}
    <div class="order-list">
      {{range .Orders}}
      <article class="order-card">
        <div class="order-card-head">
          <div>
            <span class="mono order-no">{{.OrderNo}}</span>
            <span class="status-tag">{{orderStatusLabel .Status}}</span>
          </div>
          <span class="muted">{{formatTime .CreatedAt}}</span>
        </div>
        <div class="order-card-body">
          <div>
            <p><strong>收货人：</strong>{{.CustomerName}}（{{.CustomerPhone}}）</p>
            <p class="muted">{{.ShippingAddress}}</p>
          </div>
          <div class="order-card-right">
            <span class="price">{{formatPrice .TotalAmount}}</span>
            <a href="/orders/{{.OrderNo}}" class="btn btn-ghost btn-sm">查看详情</a>
          </div>
        </div>
      </article>
      {{end}}
    </div>
    {{else}}
    <div class="empty-state">
      <h3>暂无订单记录</h3>
      <p>完成一次结账后，订单会写入 Directus `orders` / `order_items` 集合并显示在这里。</p>
      <a href="/products" class="btn btn-primary">去选购商品</a>
    </div>
    {{end}}
  </div>
</section>
