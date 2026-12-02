<section class="panel">
  <div class="status-tabs" aria-label="按订单状态筛选">
    <a href="/admin/orders{{if .FilterSearch}}?q={{.FilterSearch}}{{end}}" class="status-tab {{if eq .FilterStatus ""}}is-active{{end}}">全部订单</a>
    {{range .OrderStatuses}}
    <a href="/admin/orders?status={{.}}{{if $.FilterSearch}}&q={{$.FilterSearch}}{{end}}" class="status-tab {{if eq $.FilterStatus .}}is-active{{end}}">{{orderStatusLabel .}}</a>
    {{end}}
  </div>

  <div class="toolbar">
    <form action="/admin/orders" method="get" class="filter-form">
      {{if .FilterStatus}}<input type="hidden" name="status" value="{{.FilterStatus}}">{{end}}
      <input type="search" name="q" value="{{.FilterSearch}}" placeholder="搜索订单号 / 收货人 / 手机号...">
      <button type="submit" class="btn btn-primary btn-sm">搜索</button>
      {{if or .FilterSearch .FilterStatus}}
      <a href="/admin/orders" class="btn btn-ghost btn-sm">清除筛选</a>
      {{end}}
    </form>

    <div class="muted" style="font-size: 0.85rem;">共 <strong>{{len .Orders}}</strong> 笔订单</div>
  </div>

  {{if .Orders}}
  <div class="table-wrap">
    <table class="admin-table">
      <thead>
        <tr>
          <th>订单号</th>
          <th>客户信息</th>
          <th>商品件数</th>
          <th>实付总额</th>
          <th>支付方式</th>
          <th>当前状态</th>
          <th>下单时间</th>
          <th>快捷流转 / 详情</th>
        </tr>
      </thead>
      <tbody>
        {{range .Orders}}
        <tr>
          <td>
            <a href="/admin/orders/{{.OrderNo}}" class="mono" style="font-weight: 700; color: var(--brand);">{{.OrderNo}}</a>
          </td>
          <td>
            <div class="prod-name">{{.CustomerName}}</div>
            <div class="prod-sub">{{.CustomerPhone}}</div>
          </td>
          <td>{{len .Items}} 项</td>
          <td class="price-cell">{{formatPrice .TotalAmount}}</td>
          <td>{{paymentLabel .PaymentMethod}}</td>
          <td><span class="badge {{statusBadgeClass .Status}}">{{orderStatusLabel .Status}}</span></td>
          <td class="muted">{{formatTime .CreatedAt}}</td>
          <td>
            <div class="action-group">
              <form action="/admin/orders/{{.OrderNo}}/status" method="post" class="inline-form">
                <input type="hidden" name="_csrf" value="{{$.CSRFToken}}">
                <input type="hidden" name="return_to" value="{{$.CurrentURI}}">
                <select name="status" class="inline-select" aria-label="更改订单状态">
                  {{$cur := .Status}}
                  {{range $.OrderStatuses}}
                  <option value="{{.}}" {{if eq $cur .}}selected{{end}}>{{orderStatusLabel .}}</option>
                  {{end}}
                </select>
                <button type="submit" class="btn btn-primary btn-xs">更新</button>
              </form>
              <a href="/admin/orders/{{.OrderNo}}" class="btn btn-ghost btn-xs">明细</a>
            </div>
          </td>
        </tr>
        {{end}}
      </tbody>
    </table>
  </div>
  {{else}}
  <div class="empty-box">
    <p>当前筛选条件下暂无订单记录。</p>
  </div>
  {{end}}
</section>
