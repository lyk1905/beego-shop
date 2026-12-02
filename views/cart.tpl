<section class="section">
  <div class="container">
    <div class="section-head">
      <div>
        <h1>购物袋</h1>
        <p class="section-sub">共 {{.Cart.TotalQuantity}} 件商品</p>
      </div>
      {{if .Cart.Items}}
      <form action="/cart/clear" method="post">
        <input type="hidden" name="_csrf" value="{{.CSRFToken}}">
        <button type="submit" class="btn btn-ghost btn-sm">清空购物袋</button>
      </form>
      {{end}}
    </div>

    {{if .Cart.Items}}
    <div class="cart-layout">
      <div class="cart-list">
        {{range .Cart.Items}}
        <article class="cart-item">
          <a href="/products/{{.ProductSlug}}" class="cart-thumb">
            {{if .ImageURL}}
            <img src="{{.ImageURL}}" alt="{{.ProductName}}">
            {{else}}
            {{productArtwork .ProductName .AccentTone}}
            {{end}}
          </a>
          <div class="cart-item-info">
            <h3><a href="/products/{{.ProductSlug}}">{{.ProductName}}</a></h3>
            <p class="cart-unit">单价 {{formatPrice .UnitPrice}} · 库存 {{.Stock}} 件</p>
          </div>
          <form action="/cart/update" method="post" class="cart-qty-form">
            <input type="hidden" name="_csrf" value="{{$.CSRFToken}}">
            <input type="hidden" name="product_id" value="{{.ProductID}}">
            <div class="qty-stepper qty-stepper-sm">
              <button type="button" class="qty-btn" data-step="-1" aria-label="减少">−</button>
              <input type="number" name="quantity" value="{{.Quantity}}" min="1" max="{{.Stock}}" aria-label="数量">
              <button type="button" class="qty-btn" data-step="1" aria-label="增加">+</button>
            </div>
            <button type="submit" class="btn btn-ghost btn-sm">更新</button>
          </form>
          <div class="cart-line-total">{{formatPrice .Subtotal}}</div>
          <form action="/cart/remove" method="post">
            <input type="hidden" name="_csrf" value="{{$.CSRFToken}}">
            <input type="hidden" name="product_id" value="{{.ProductID}}">
            <button type="submit" class="btn-link-danger" aria-label="删除">移除</button>
          </form>
        </article>
        {{end}}
      </div>

      <aside class="summary-card">
        <h2>费用汇总</h2>
        <div class="summary-row">
          <span>商品小计</span>
          <span>{{formatPrice .Cart.Subtotal}}</span>
        </div>
        <div class="summary-row">
          <span>运费</span>
          <span>{{if eq .Cart.ShippingFee 0.0}}免运费{{else}}{{formatPrice .Cart.ShippingFee}}{{end}}</span>
        </div>
        <p class="summary-hint">订单满 {{formatPrice .Cart.FreeShippingThreshold}} 享免运费配送</p>
        <div class="summary-row summary-total">
          <span>应付总额</span>
          <span>{{formatPrice .Cart.TotalAmount}}</span>
        </div>
        <a href="/checkout" class="btn btn-primary btn-block btn-lg">去结账</a>
        <a href="/products" class="btn btn-ghost btn-block">继续逛逛</a>
      </aside>
    </div>
    {{else}}
    <div class="empty-state">
      <h3>购物袋还是空的</h3>
      <p>挑选心仪的茶器、织物、香氛或文具，加入购物袋即可在线下单。</p>
      <a href="/products" class="btn btn-primary">去逛逛商品</a>
    </div>
    {{end}}
  </div>
</section>
