const API = ""; // same origin

const el = (id) => document.getElementById(id);

const fields = {
  lots: el("lots"),
  leverage: el("leverage"),
  tpPoints: el("tpPoints"),
  srBuffer: el("srBuffer"),
  support: el("support"),
  resistance: el("resistance"),
};

let settings = null;

function setSettingsDisabled(disabled) {
  Object.values(fields).forEach((f) => (f.disabled = disabled));
}

async function loadHealth() {
  try {
    const res = await fetch(`${API}/api/health`);
    const data = await res.json();
    el("symbolBadge").textContent = data.symbol || "—";
    const dry = el("dryRunBadge");
    if (data.dry_run) {
      dry.textContent = "DRY RUN";
      dry.className = "badge badge-dryrun dry";
    } else {
      dry.textContent = "LIVE";
      dry.className = "badge badge-dryrun live";
    }
  } catch (e) {
    el("symbolBadge").textContent = "offline";
  }
}

async function loadSettings() {
  const res = await fetch(`${API}/api/quick/settings`);
  settings = await res.json();
  fields.lots.value = settings.lots ?? "";
  fields.leverage.value = settings.leverage ?? "";
  fields.tpPoints.value = settings.tp_points ?? "";
  fields.srBuffer.value = settings.sr_buffer ?? "";
  fields.support.value = settings.support ?? "";
  fields.resistance.value = settings.resistance ?? "";
  setSettingsDisabled(true);
  updatePreview();
}

el("toggleSettings").addEventListener("click", () => {
  const nowDisabled = fields.lots.disabled;
  setSettingsDisabled(!nowDisabled);
  el("toggleSettings").textContent = nowDisabled ? "Lock" : "Edit";
  if (!nowDisabled) fields.lots.focus();
});

el("saveSettings").addEventListener("click", async () => {
  const body = {
    lots: Number(fields.lots.value),
    leverage: Number(fields.leverage.value),
    tp_points: Number(fields.tpPoints.value),
    sr_buffer: Number(fields.srBuffer.value),
    support: Number(fields.support.value),
    resistance: Number(fields.resistance.value),
  };
  const msg = el("settingsMsg");
  try {
    const res = await fetch(`${API}/api/quick/settings`, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(body),
    });
    const data = await res.json();
    if (!res.ok) throw new Error(data.error || "save failed");
    settings = data;
    msg.textContent = "Saved";
    msg.className = "msg ok";
    setSettingsDisabled(true);
    el("toggleSettings").textContent = "Edit";
    updatePreview();
  } catch (e) {
    msg.textContent = e.message;
    msg.className = "msg err";
  }
  setTimeout(() => (msg.textContent = ""), 3000);
});

function updatePreview() {
  const entry = Number(el("entryPrice").value);
  const p = el("preview");
  if (!settings || !entry) {
    p.innerHTML = "";
    return;
  }
  const tpBuy = entry + (settings.tp_points || 0);
  const slBuy = (settings.support || 0) - (settings.sr_buffer || 0);
  const tpSell = entry - (settings.tp_points || 0);
  const slSell = (settings.resistance || 0) + (settings.sr_buffer || 0);
  p.innerHTML =
    `BUY &nbsp;→ TP <b>${tpBuy.toFixed(2)}</b> · SL <b>${slBuy.toFixed(2)}</b><br>` +
    `SELL → TP <b>${tpSell.toFixed(2)}</b> · SL <b>${slSell.toFixed(2)}</b>`;
}

el("entryPrice").addEventListener("input", updatePreview);

async function fire(side) {
  const entry = Number(el("entryPrice").value);
  const result = el("fireResult");
  if (!entry) {
    result.textContent = "Enter an entry price first";
    result.className = "fire-result err";
    return;
  }
  el("buyBtn").disabled = true;
  el("sellBtn").disabled = true;
  try {
    const res = await fetch(`${API}/api/quick/fire`, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ side, entry_price: entry }),
    });
    const data = await res.json();
    if (!res.ok) throw new Error(data.error || "fire failed");
    result.textContent =
      `${data.side.toUpperCase()} ${data.dry_run ? "(dry run) " : ""}` +
      `entry ${data.entry} · TP ${data.tp.toFixed(2)} · SL ${data.sl.toFixed(2)} · ` +
      `size ${data.size} · ${data.latency_ms.toFixed(1)}ms`;
    result.className = "fire-result ok";
    loadActivity();
  } catch (e) {
    result.textContent = e.message;
    result.className = "fire-result err";
  }
  el("buyBtn").disabled = false;
  el("sellBtn").disabled = false;
}

el("buyBtn").addEventListener("click", () => fire("buy"));
el("sellBtn").addEventListener("click", () => fire("sell"));

async function loadActivity() {
  try {
    const res = await fetch(`${API}/api/activity`);
    const items = await res.json();
    const list = el("activityList");
    list.innerHTML = "";
    items.slice(0, 40).forEach((a) => {
      const li = document.createElement("li");
      li.className = a.level;
      const ts = new Date(a.time);
      const tsStr = ts.toLocaleTimeString();
      li.innerHTML = `<span class="ts">${tsStr}</span>${a.message}`;
      list.appendChild(li);
    });
  } catch (e) {
    // backend offline — leave existing list as-is
  }
}

loadHealth();
loadSettings();
loadActivity();
setInterval(loadHealth, 15000);
setInterval(loadActivity, 5000);
