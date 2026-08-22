# EnaLisis QuickFire

A clean, minimal implementation of exactly one requirement: save your
lot/leverage/TP-distance/support/resistance once, then type an entry
price and tap BUY or SELL to fire a bracket market order (TP + SL) on
Delta Exchange as fast as the network allows.

- **BUY**  → SL at Support (− buffer), TP = entry + TP distance
- **SELL** → SL at Resistance (+ buffer), TP = entry − TP distance

No auto-strategy, no ATR/volume signals, no background jobs — just the
manual scalping panel, in Go (backend) and Kotlin/Compose (Android),
both branded with your EnaLisis logo.

## Contents

```
backend/    Go service + built-in web panel (see backend/README.md)
android/    Android app, package com.enalisis.quickfire (see android/README.md)
```

## Quick start

```bash
cd backend
cp .env.example .env      # add your Delta Exchange API key/secret
go run ./cmd/server
```

Open `http://localhost:8080` in a browser for the web panel, or open
`android/` in Android Studio and run the app (point it at your PC's LAN
IP in the app's Settings icon).

**Ships with `DRY_RUN=true`** — nothing is sent to Delta Exchange until
you set `DRY_RUN=false` in `backend/.env`.
