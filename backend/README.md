# EnaLisis QuickFire — Backend

Ultra-low-latency Go service for the QuickFire scalping panel. No auto
strategy, no polling loop — this is purely the manual "entry price + tap"
bracket-order trigger for Delta Exchange.

## What it does

1. You save **Lot, Leverage, TP Distance, SL Buffer, Support, Resistance**
   once (persisted to `quickfire_settings.json`).
2. You type the current **Entry Price** and tap **BUY** or **SELL**.
3. The backend immediately sends a signed market order to Delta Exchange
   with a bracket TP/SL attached:
   - **BUY** → TP = entry + TP distance, SL = Support − SL buffer
   - **SELL** → TP = entry − TP distance, SL = Resistance + SL buffer

That's it — no indicators, no candles, no background jobs. The hot path
(`Fire`) does nothing but compute two numbers and call
`POST /v2/orders`.

## Run it

```bash
cp .env.example .env   # fill in DELTA_API_KEY / DELTA_API_SECRET
go run ./cmd/server
```

Open `http://localhost:8080` for the built-in web panel, or point the
Android app at `http://<your-pc-lan-ip>:8080`.

**`DRY_RUN=true` by default** — fires are logged but nothing is sent to
Delta Exchange. Set `DRY_RUN=false` in `.env` only when you're ready to
go live.

## API

| Method | Path                  | Purpose                                   |
|--------|-----------------------|--------------------------------------------|
| GET    | `/api/health`         | status, symbol, dry_run flag              |
| GET    | `/api/quick/settings` | current lot/leverage/TP/SR settings       |
| POST   | `/api/quick/settings` | save settings (JSON body, see below)      |
| POST   | `/api/quick/fire`     | fire a bracket order (JSON body, see below)|
| GET    | `/api/activity`       | recent activity log (newest first)        |

**POST `/api/quick/settings`**
```json
{ "lots": 1, "leverage": 10, "tp_points": 50, "sr_buffer": 10, "support": 64800, "resistance": 65200 }
```

**POST `/api/quick/fire`**
```json
{ "side": "buy", "entry_price": 65000 }
```

## Project layout

```
cmd/server/main.go            entrypoint
internal/config                env-based config
internal/deltaclient           signed Delta Exchange v2 REST client
internal/quickfire              settings + fire logic + activity log
internal/api                   HTTP routes + embedded web UI
internal/api/web               index.html / style.css / app.js (built-in panel)
```
