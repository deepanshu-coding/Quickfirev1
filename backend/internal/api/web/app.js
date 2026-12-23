
const API = ""; // same origin
const el = (id) => document.getElementById(id);

const fields = {
  lots: el("lots"),
  leverage: el("leverage"),
  tp_points: el("tpPoints"),
  sr_buffer: el("srBuffer"),
  support: el("support"),
  resistance: el("resistance"),
};

let settings = null;
let livePriceFresh = false;
let orderInProgress = false;

function toast(type, title, text) {
  const t = document.createElement("div");
  t.className = `toast ${type}`;
  t.setAttribute("role", type === "error" ? "alert" : "status");

  const body = document.createElement("div");
  const head = document.createElement("strong");
  head.textContent = title;
  body.append(head, text);

  const close = document.createElement("button");
  close.textContent = "×";
  close.setAttribute("aria-label", "Close notification");
  close.onclick = () => t.remove();

  t.append(body, close);

  const container = el("toasts");
  container.prepend(t);

  // Keep the notification stack compact during rapid BUY/SELL clicks.
  while (container.children.length > 3) {
    container.lastElementChild.remove();
  }
  if (type !== "error") {
    setTimeout(() => t.remove(), 5000);
  }
}

async function request(path, body) {
  const res = await fetch(API + path, body && {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(body),
  });

  const data = await res.json();

  if (!res.ok) {
    throw new Error(data.error || `Request failed (${res.status})`);
  }

  return data;
}

function updateOrderButtons() {
  const disabled = !livePriceFresh || orderInProgress;
  el("buyBtn").disabled = disabled;
  el("sellBtn").disabled = disabled;
}

function setPriceStatus(status) {
  let badge = el("priceStatus");

  if (!badge) {
    badge = document.createElement("span");
    badge.id = "priceStatus";
    badge.className = "tag";
    el("entryPrice").insertAdjacentElement("afterend", badge);
  }

  badge.textContent = status;
  badge.className = `tag ${livePriceFresh ? "live" : "dry"}`;
}

function setEditing(on) {
  Object.values(fields).forEach((f) => {
    f.disabled = !on;
  });

  el("saveSettings").disabled = !on;
  el("toggleSettings").textContent = on ? "Lock" : "Edit";
}

function fillSettings() {
  for (const [key, input] of Object.entries(fields)) {
    input.value = settings[key] ?? "";
  }

  updatePreview();
}

async function loadHealth() {
  const dry = el("dryRunBadge");

  try {
    const data = await request("/api/health");

    el("symbolBadge").textContent = data.symbol || "—";
    dry.textContent = data.dry_run ? "Dry run" : "Live";
    dry.className = `tag ${data.dry_run ? "dry" : "live"}`;
  } catch {
    el("symbolBadge").textContent = "Offline";
    dry.textContent = "Unknown";
    dry.className = "tag";
  }
}

async function loadSettings() {
  try {
    settings = await request("/api/quick/settings");
    fillSettings();
  } catch (e) {
    toast("error", "Settings not loaded", e.message);
  }
}

el("toggleSettings").addEventListener("click", () => {
  const editing = fields.lots.disabled;

  setEditing(editing);

  if (editing) {
    fields.lots.focus();
  } else if (settings) {
    fillSettings();
  }
});

el("saveSettings").addEventListener("click", async () => {
  const body = Object.fromEntries(
    Object.entries(fields).map(([key, input]) => [
      key,
      Number(input.value),
    ])
  );

  try {
    settings = await request("/api/quick/settings", body);

    setEditing(false);
    fillSettings();

    toast(
      "success",
      "Settings saved",
      "New values apply to the next order."
    );
  } catch (e) {
    toast("error", "Settings not saved", e.message);
  }
});

function updatePreview() {
  const entry = Number(el("entryPrice").value);
  const s = settings;

  const values = s && entry ? {
    tpBuy: entry + (s.tp_points || 0),
    slBuy: (s.support || 0) - (s.sr_buffer || 0),
    tpSell: entry - (s.tp_points || 0),
    slSell: (s.resistance || 0) + (s.sr_buffer || 0),
  } : {};

  ["tpBuy", "slBuy", "tpSell", "slSell"].forEach((id) => {
    el(id).textContent = values[id]?.toFixed(2) ?? "—";
  });
}

el("entryPrice").addEventListener("input", updatePreview);

// Connect to the backend's persistent Delta WebSocket feed via SSE.
function connectPriceStream() {
  if (!("EventSource" in window)) {
    livePriceFresh = false;
    setPriceStatus("Live feed unsupported");
    updateOrderButtons();
    return;
  }

  const stream = new EventSource("/api/price/stream");

  stream.addEventListener("price", (event) => {
    try {
      const snapshot = JSON.parse(event.data);
      const price = Number(snapshot.price);

      if (!Number.isFinite(price) || price <= 0) {
        throw new Error("Invalid market price");
      }

      livePriceFresh = true;

      // Keep entry price synchronized with the latest BTCUSD trade.
      el("entryPrice").value = price.toFixed(2);

      // Recalculate TP and SL immediately.
      updatePreview();

      setPriceStatus("Live price");
      updateOrderButtons();
    } catch (error) {
      console.error("Market price update error:", error);
    }
  });

  stream.addEventListener("stale", () => {
    livePriceFresh = false;
    setPriceStatus("Price unavailable");
    updateOrderButtons();
  });

  stream.onerror = () => {
    livePriceFresh = false;
    setPriceStatus("Reconnecting");
    updateOrderButtons();
  };
}

async function fire(side) {
  if (!livePriceFresh) {
    toast(
      "warning",
      "Live price unavailable",
      "Wait for a fresh BTCUSD price before placing an order."
    );
    return;
  }

  if (orderInProgress) return;

  const entry = Number(el("entryPrice").value);

  if (!entry || entry <= 0) {
    toast(
      "warning",
      "Entry price missing",
      "Waiting for a valid live price."
    );
    return;
  }

  orderInProgress = true;
  updateOrderButtons();

  try {
    // Backend independently validates and uses its latest fresh price.
    const d = await request("/api/quick/fire", {
      side,
      entry_price: entry,
    });

    const title =
      `${d.side.toUpperCase()} order sent${d.dry_run ? " (dry run)" : ""}`;

    const text =
      `Entry ${d.entry}, TP ${d.tp.toFixed(2)}, SL ${d.sl.toFixed(2)}, size ${d.size}, ${d.latency_ms.toFixed(1)} ms`;

    el("fireResult").textContent = `${title}. ${text}`;

    toast("success", title, text);
    loadActivity();
  } catch (e) {
    el("fireResult").textContent = e.message;

    toast(
      "error",
      "Order failed",
      `${e.message}. Check the exchange before retrying.`
    );
  } finally {
    orderInProgress = false;
    updateOrderButtons();
  }
}

el("buyBtn").addEventListener("click", () => fire("buy"));
el("sellBtn").addEventListener("click", () => fire("sell"));

async function loadActivity() {
  try {
    const items = await request("/api/activity");

    const rows = (items || []).slice(0, 40).map((a) => {
      const li = document.createElement("li");
      li.className = a.level;

      const ts = document.createElement("span");
      ts.className = "ts";
      ts.textContent = new Date(a.time).toLocaleTimeString();

      li.append(ts, a.message);
      return li;
    });

    if (!rows.length) {
      const li = document.createElement("li");
      li.className = "empty";
      li.textContent =
        "No activity yet. Orders you fire will show here.";
      rows.push(li);
    }

    el("activityList").replaceChildren(...rows);
  } catch {
    // Keep existing activity if backend is unavailable.
  }
}

// Initial state: orders remain disabled until a fresh price arrives.
livePriceFresh = false;
updateOrderButtons();
setPriceStatus("Connecting");

connectPriceStream();

loadHealth();
loadSettings();
loadActivity();

setInterval(loadHealth, 15000);
setInterval(loadActivity, 5000);
