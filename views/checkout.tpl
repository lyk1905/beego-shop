<section class="section">
  <div class="container">
    <div class="breadcrumb">
      <a href="/">首页</a>
      <span>/</span>
      <a href="/cart">购物袋</a>
      <span>/</span>
      <span>确认订单与结账</span>
    </div>
    <h1>确认订单与结账</h1>

    {{if .FormError}}
    <div class="alert alert-error" role="alert">{{.FormError}}</div>
    {{end}}

    <div class="checkout-layout">
      <form action="/checkout" method="post" class="checkout-form card">
        <input type="hidden" name="_csrf" value="{{.CSRFToken}}">
        <h2>收货人信息</h2>

        <div class="form-grid">
          <label class="form-field">
            <span>收货人姓名 *</span>
            <input type="text" name="customer_name" value="{{.Form.CustomerName}}" required placeholder="例如：林清和">
          </label>
          <label class="form-field">
            <span>联系电话 *</span>
            <input type="tel" name="customer_phone" value="{{.Form.CustomerPhone}}" required placeholder="例如：13800138000">
          </label>
        </div>

        <label class="form-field">
          <span>电子邮箱（用于接收订单回执）</span>
          <input type="email" name="customer_email" value="{{.Form.CustomerEmail}}" placeholder="name@example.com">
        </label>

        <label class="form-field">
          <span>详细收货地址 *</span>
          <textarea name="shipping_address" rows="3" required placeholder="省 / 市 / 区、街道门牌号">{{.Form.ShippingAddress}}</textarea>
        </label>

        <fieldset class="payment-fieldset">
          <legend>支付方式</legend>
          <div class="payment-options">
            <label class="radio-card">
              <input type="radio" name="payment_method" value="online" {{if or (eq .Form.PaymentMethod "") (eq .Form.PaymentMethod "online")}}checked{{end}}>
              <span>在线支付</span>
            </label>
            <label class="radio-card">
              <input type="radio" name="payment_method" value="wechat" {{if eq .Form.PaymentMethod "wechat"}}checked{{end}}>
              <span>微信支付</span>
            </label>
            <label class="radio-card">
              <input type="radio" name="payment_method" value="alipay" {{if eq .Form.PaymentMethod "alipay"}}checked{{end}}>
              <span>支付宝</span>
            </label>
            <label class="radio-card">
              <input type="radio" name="payment_method" value="cod" {{if eq .Form.PaymentMethod "cod"}}checked{{end}}>
              <span>货到付款</span>
            </label>
          </div>
        </fieldset>

        <label class="form-field">
          <span>订单备注（选填）</span>
          <input type="text" name="note" value="{{.Form.Note}}" placeholder="如配送时间偏好、礼盒包装等">
        </label>

        <div class="checkout-submit-row">
          <a href="/cart" class="btn btn-ghost">返回修改购物袋</a>
          <button type="submit" class="btn btn-primary btn-lg">提交订单（{{formatPrice .Cart.TotalAmount}}）</button>
        </div>
      </form>

      <aside class="summary-card">
        <h2>订单商品（{{.Cart.TotalQuantity}} 件）</h2>
        <ul class="mini-item-list">
          {{range .Cart.Items}}
          <li>
            <div>
              <strong>{{.ProductName}}</strong>
              <span class="muted">× {{.Quantity}}</span>
            </div>
            <span>{{formatPrice .Subtotal}}</span>
          </li>
          {{end}}
        </ul>
        <div class="summary-row">
          <span>商品小计</span>
          <span>{{formatPrice .Cart.Subtotal}}</span>
        </div>
        <div class="summary-row">
          <span>运费</span>
          <span>{{if eq .Cart.ShippingFee 0.0}}免运费{{else}}{{formatPrice .Cart.ShippingFee}}{{end}}</span>
        </div>
        <div class="summary-row summary-total">
          <span>实付金额</span>
          <span>{{formatPrice .Cart.TotalAmount}}</span>
        </div>
      </aside>
    </div>
  </div>
</section>
