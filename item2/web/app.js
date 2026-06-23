(function () {
  var state = {
    apiBase: localStorage.getItem("coupon_api_base") || "http://localhost:8080",
    latestCampaign: "",
    latestOrder: ""
  };

  var els = {
    apiForm: document.getElementById("api-form"),
    apiBase: document.getElementById("api-base"),
    apiDisplay: document.getElementById("api-display"),
    latestCampaign: document.getElementById("latest-campaign"),
    latestOrder: document.getElementById("latest-order"),
    notice: document.getElementById("notice"),
    output: document.getElementById("response-output"),
    campaignForm: document.getElementById("campaign-form"),
    preheatForm: document.getElementById("preheat-form"),
    seckillForm: document.getElementById("seckill-form"),
    ordersForm: document.getElementById("orders-form"),
    ordersList: document.getElementById("orders-list"),
    ordersCount: document.getElementById("orders-count"),
    healthButton: document.getElementById("health-button")
  };

  function apiPath(path) {
    return state.apiBase.replace(/\/+$/, "") + path;
  }

  function setBusy(form, busy) {
    var button = form.querySelector("button");
    if (button) {
      button.disabled = busy;
    }
  }

  function showNotice(message, type) {
    els.notice.textContent = message;
    els.notice.className = "notice " + (type || "neutral");
  }

  function showJSON(data) {
    els.output.textContent = JSON.stringify(data, null, 2);
  }

  function syncHeader() {
    els.apiBase.value = state.apiBase;
    els.apiDisplay.textContent = state.apiBase;
    els.latestCampaign.textContent = state.latestCampaign || "未创建";
    els.latestOrder.textContent = state.latestOrder || "暂无";
  }

  function payload(form) {
    var data = new FormData(form);
    var result = {};
    data.forEach(function (value, key) {
      if (key.toLowerCase().includes("id") || key === "stock") {
        result[key] = Number(value);
      } else {
        result[key] = value;
      }
    });
    return result;
  }

  function request(path, options) {
    return fetch(apiPath(path), options).then(function (res) {
      return res.text().then(function (text) {
        var body = text ? JSON.parse(text) : {};
        if (!res.ok) {
          var error = new Error(body.message || "request failed");
          error.status = res.status;
          error.body = body;
          throw error;
        }
        return body;
      });
    });
  }

  function post(path, body) {
    return request(path, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(body || {})
    });
  }

  function friendlyError(err) {
    var code = err.body && err.body.code;
    if (code === "duplicate_order") {
      return "该用户已经抢过这个活动，后端唯一索引和 Redis 用户标记都在保护一人一单。";
    }
    if (code === "out_of_stock") {
      return "库存不足，Lua 脚本拒绝了本次抢券。";
    }
    if (code === "stock_not_preheated") {
      return "活动库存还没有预热到 Redis，请先执行预热。";
    }
    return err.message || "请求失败，请确认后端服务已启动。";
  }

  function renderOrders(orders) {
    els.ordersCount.textContent = orders.length + " 条";
    if (!orders.length) {
      els.ordersList.innerHTML = '<div class="empty">暂无订单</div>';
      return;
    }
    els.ordersList.innerHTML = orders.map(function (order) {
      return [
        '<article class="order-row">',
        '<div><strong>', escapeHTML(order.order_no || "ORD"), '</strong><span>用户 ',
        escapeHTML(order.user_id), ' / 活动 ', escapeHTML(order.campaign_id), '</span></div>',
        '<span>', escapeHTML(order.status || "created"), '</span>',
        '</article>'
      ].join("");
    }).join("");
  }

  function escapeHTML(value) {
    return String(value == null ? "" : value)
      .replace(/&/g, "&amp;")
      .replace(/</g, "&lt;")
      .replace(/>/g, "&gt;")
      .replace(/"/g, "&quot;");
  }

  els.apiForm.addEventListener("submit", function (event) {
    event.preventDefault();
    state.apiBase = els.apiBase.value.trim();
    localStorage.setItem("coupon_api_base", state.apiBase);
    syncHeader();
    showNotice("后端地址已保存。", "success");
  });

  els.healthButton.addEventListener("click", function () {
    setBusy(els.healthButton.parentElement, true);
    request("/health")
      .then(function (data) {
        showJSON(data);
        showNotice("后端健康检查通过。", "success");
      })
      .catch(function (err) {
        showJSON(err.body || { message: err.message });
        showNotice(friendlyError(err), "error");
      })
      .finally(function () {
        els.healthButton.disabled = false;
      });
  });

  els.campaignForm.addEventListener("submit", function (event) {
    event.preventDefault();
    setBusy(els.campaignForm, true);
    var body = payload(els.campaignForm);
    post("/api/campaigns", { name: body.name, stock: body.stock })
      .then(function (data) {
        state.latestCampaign = "#" + data.id + " / 库存 " + data.stock;
        els.preheatForm.elements.campaignId.value = data.id;
        els.seckillForm.elements.campaignId.value = data.id;
        syncHeader();
        showJSON(data);
        showNotice("活动创建成功，可以预热库存。", "success");
      })
      .catch(function (err) {
        showJSON(err.body || { message: err.message });
        showNotice(friendlyError(err), "error");
      })
      .finally(function () {
        setBusy(els.campaignForm, false);
      });
  });

  els.preheatForm.addEventListener("submit", function (event) {
    event.preventDefault();
    setBusy(els.preheatForm, true);
    var body = payload(els.preheatForm);
    post("/api/campaigns/" + body.campaignId + "/preheat")
      .then(function (data) {
        showJSON(data);
        showNotice("库存已预热到 Redis，抢券请求会先走 Lua 原子脚本。", "success");
      })
      .catch(function (err) {
        showJSON(err.body || { message: err.message });
        showNotice(friendlyError(err), "error");
      })
      .finally(function () {
        setBusy(els.preheatForm, false);
      });
  });

  els.seckillForm.addEventListener("submit", function (event) {
    event.preventDefault();
    setBusy(els.seckillForm, true);
    var body = payload(els.seckillForm);
    post("/api/campaigns/" + body.campaignId + "/seckill", { user_id: body.userId })
      .then(function (data) {
        state.latestOrder = data.order_no || "处理中";
        syncHeader();
        showJSON(data);
        showNotice("抢券成功，订单已进入 Redis Stream，后台 worker 会异步落库。", "success");
      })
      .catch(function (err) {
        showJSON(err.body || { message: err.message });
        showNotice(friendlyError(err), err.status === 409 ? "warning" : "error");
      })
      .finally(function () {
        setBusy(els.seckillForm, false);
      });
  });

  els.ordersForm.addEventListener("submit", function (event) {
    event.preventDefault();
    setBusy(els.ordersForm, true);
    var body = payload(els.ordersForm);
    request("/api/users/" + body.userId + "/orders")
      .then(function (data) {
        var orders = data.orders || [];
        renderOrders(orders);
        showJSON(data);
        showNotice("订单查询完成。", orders.length ? "success" : "neutral");
      })
      .catch(function (err) {
        showJSON(err.body || { message: err.message });
        showNotice(friendlyError(err), "error");
      })
      .finally(function () {
        setBusy(els.ordersForm, false);
      });
  });

  syncHeader();
})();
