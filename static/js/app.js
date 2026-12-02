(function () {
  function showToast(message) {
    var root = document.getElementById("toast-root");
    if (!root) return;
    var el = document.createElement("div");
    el.className = "toast";
    el.textContent = message;
    root.appendChild(el);
    window.setTimeout(function () {
      el.remove();
    }, 2600);
  }

  // Quantity stepper buttons
  document.addEventListener("click", function (e) {
    var btn = e.target.closest(".qty-btn");
    if (!btn) return;
    var wrap = btn.closest(".qty-stepper");
    if (!wrap) return;
    var input = wrap.querySelector("input[type='number']");
    if (!input) return;
    var step = parseInt(btn.getAttribute("data-step") || "0", 10);
    var min = parseInt(input.getAttribute("min") || "1", 10);
    var max = parseInt(input.getAttribute("max") || "999", 10);
    var next = (parseInt(input.value || "1", 10) || 1) + step;
    if (next < min) next = min;
    if (next > max) next = max;
    input.value = String(next);
  });

  // Progressive-enhancement AJAX add-to-cart for catalog cards
  var csrfMeta = document.querySelector("meta[name='csrf-token']");
  document.querySelectorAll("form.js-cart-add").forEach(function (form) {
    form.addEventListener("submit", function (e) {
      e.preventDefault();
      var body = new URLSearchParams(new FormData(form));
      var headers = {
        "Accept": "application/json",
        "X-Requested-With": "XMLHttpRequest",
        "Content-Type": "application/x-www-form-urlencoded"
      };
      if (csrfMeta && csrfMeta.content) {
        headers["X-CSRF-Token"] = csrfMeta.content;
      }
      fetch(form.action, {
        method: "POST",
        headers: headers,
        body: body.toString()
      })
        .then(function (res) {
          return res.json();
        })
        .then(function (data) {
          if (!data || !data.ok) {
            showToast((data && data.error) || "加入购物袋失败");
            return;
          }
          var badge = document.getElementById("header-cart-count");
          if (badge && data.cart) {
            badge.textContent = String(data.cart.total_quantity || 0);
          }
          showToast(data.message || "已加入购物袋");
        })
        .catch(function () {
          form.submit();
        });
    });
  });
})();
