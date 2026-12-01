<div class="kpi-grid">
  <div class="kpi-card">
    <div class="kpi-label">有效总销售额 (GMV)</div>
    <div class="kpi-value kpi-value-brand">{{formatPrice .Stats.TotalRevenue}}</div>
    <div class="kpi-meta">
      <span>有效订单 {{.Stats.ValidOrders}} 笔</span>
      <span>已取消 {{.Stats.CancelledOrders}} 笔</span>
    </div>
  </div>

  <div class="kpi-card">
    <div class="kpi-label">订单总数</div>
    <div class="kpi-value">{{.Stats.TotalOrders}}</div>
    <div class="kpi-meta">
      <span>待处理 {{.Stats.PendingOrders}}</span>
      <span>已支付 {{.Stats.PaidOrders}}</span>
      <span>已发货 {{.Stats.ShippedOrders}}</span>
      <span>已完成 {{.Stats.CompletedOrders}}</span>
    </div>
  </div>

  <div class="kpi-card">
    <div class="kpi-label">商品总数</div>
    <div class="kpi-value">{{.Stats.TotalProducts}}</div>
    <div class="kpi-meta">
      <span>在售 {{.Stats.PublishedProducts}}</span>
      <span>下架/归档 {{.Stats.DraftProducts}}</span>
      <span>分类 {{.Stats.TotalCategories}} 个</span>
    </div>
  </div>

  <div class="kpi-card {{if gt .Stats.LowStockCount 0}}kpi-card-warn{{end}}">
    <div class="kpi-label">低库存预警（≤ {{.Stats.LowStockThreshold}} 件）</div>
    <div class="kpi-value {{if gt .Stats.LowStockCount 0}}kpi-value-warn{{end}}">{{.Stats.LowStockCount}}</div>
    <div class="kpi-meta">
      <span>已售罄 {{.Stats.OutOfStockCount}} 件</span>
      <a href="/admin/products?stock=low" style="color: var(--brand); font-weight: 600;">查看全部 →</a>
    </div>
  </div>
</div>

<div class="dashboard-grid">
  <section class="panel">
    <div class="panel-head">
      <div>
        <h2>最近订单</h2>
        <p class="panel-sub">最新提交的客户订单，点击订单号可查看明细并流转状态</p>
      </div>
      <a href="/admin/orders" class="btn btn-ghost btn-sm">全部订单</a>
    </div>

    {{if .Stats.RecentOrders}}
    <div class="table-wrap">
      <table class="admin-table">
        <thead>
          <tr>
            <th>订单号</th>
            <th>客户</th>
            <th>金额</th>
            <th>状态</th>
            <th>下单时间</th>
            <th>操作</th>
          </tr>
        </thead>
        <tbody>
          {{range .Stats.RecentOrders}}
          <tr>
            <td><a href="/admin/orders/{{.OrderNo}}" class="mono" style="font-weight: 600; color: var(--brand);">{{.OrderNo}}</a></td>
            <td>
              <div>{{.CustomerName}}</div>
              <div class="prod-sub">{{.CustomerPhone}}</div>
            </td>
            <td class="price-cell">{{formatPrice .TotalAmount}}</td>
            <td><span class="badge {{statusBadgeClass .Status}}">{{orderStatusLabel .Status}}</span></td>
            <td class="muted">{{formatTime .CreatedAt}}</td>
            <td><a href="/admin/orders/{{.OrderNo}}" class="btn btn-ghost btn-xs">处理</a></td>
          </tr>
          {{end}}
        </tbody>
      </table>
    </div>
    {{else}}
    <div class="empty-box">
      <p>暂无订单记录，前台下单后将自动出现在这里。</p>
    </div>
    {{end}}
  </section>

  <div>
    <section class="panel">
      <div class="panel-head">
        <div>
          <h2>低库存预警商品</h2>
          <p class="panel-sub">库存 ≤ {{.Stats.LowStockThreshold}} 件，可直接快捷补货</p>
        </div>
        <a href="/admin/products?stock=low" class="btn btn-ghost btn-xs">筛选列表</a>
      </div>

      {{if .Stats.LowStockProducts}}
      <div class="low-stock-list">
        {{range .Stats.LowStockProducts}}
        <div class="low-stock-item">
          <div>
            <a href="/admin/products/{{.ID}}/edit" class="prod-name">{{.Name}}</a>
            <div class="prod-sub">
              <span class="mono">{{.SKU}}</span> ·
              {{if eq .Stock 0}}
              <span class="badge badge-danger">已售罄</span>
              {{else}}
              <span class="badge badge-warn">仅剩 {{.Stock}} 件</span>
              {{end}}
            </div>
          </div>
          <form action="/admin/products/{{.ID}}/stock" method="post" class="inline-form">
            <input type="hidden" name="return_to" value="/admin">
            <input type="number" name="stock" value="{{add .Stock 10}}" min="0" class="inline-num-input" aria-label="补货库存">
            <button type="submit" class="btn btn-primary btn-xs">更新库存</button>
          </form>
        </div>
        {{end}}
      </div>
      {{else}}
      <div class="empty-box">
        <p>所有商品库存充足。</p>
      </div>
      {{end}}
    </section>

    <section class="panel">
      <div class="panel-head">
        <div>
          <h2>订单状态分布</h2>
        </div>
      </div>
      <div class="status-chip-grid">
        <a href="/admin/orders?status=pending" class="status-chip">
          <span>待处理 / 已确认</span>
          <strong>{{.Stats.PendingOrders}}</strong>
        </a>
        <a href="/admin/orders?status=paid" class="status-chip">
          <span>已支付</span>
          <strong>{{.Stats.PaidOrders}}</strong>
        </a>
        <a href="/admin/orders?status=shipped" class="status-chip">
          <span>已发货</span>
          <strong>{{.Stats.ShippedOrders}}</strong>
        </a>
        <a href="/admin/orders?status=completed" class="status-chip">
          <span>已完成</span>
          <strong>{{.Stats.CompletedOrders}}</strong>
        </a>
      </div>
      <p class="panel-sub" style="margin-top: 14px;">{{.Health.Message}}</p>
    </section>
  </div>
</div>
