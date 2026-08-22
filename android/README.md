# EnaLisis QuickFire — Android

One screen, one job: type the entry price, tap BUY or SELL, and a bracket
market order (TP + SL) goes straight to Delta Exchange via your own
QuickFire backend.

## What's on the screen

1. **Settings** (tap "Edit" to unlock) — Lot, Leverage, TP Distance, SL
   Buffer, Support, Resistance. Tap **Save Settings** once.
2. **Quick Fire** — type the **Entry Price**, see the live TP/SL preview
   for both directions, then tap **BUY** (SL at Support) or **SELL**
   (SL at Resistance).
3. **Activity** — a live log of every settings save and every fire
   (including latency in ms), pulled from the backend.

Tap the gear icon in the top bar to point the app at your backend's
address (e.g. `http://192.168.1.42:8080` — your PC's LAN IP). The
emulator default `http://10.0.2.2:8080` is pre-filled.

## Build

Open the `android/` folder in Android Studio (Koala or newer) and hit
Run — no other setup needed. Or from the command line, from inside
`android/`:

```bash
./gradlew assembleDebug
```

The APK will be at `app/build/outputs/apk/debug/app-debug.apk`.

## App icon

The launcher icon is generated from your EnaLisis logo — black
background, logo centered as the adaptive-icon foreground layer
(`res/mipmap-xxxhdpi/ic_launcher_foreground.png` +
`res/drawable/ic_launcher_background.xml`). Since `minSdk = 26`, only the
adaptive icon is needed (no legacy per-density PNGs).

## Project layout

```
app/src/main/java/com/enalisis/quickfire/
  MainActivity.kt              hosts the single screen
  ui/QuickFireScreen.kt         the entire UI — settings, fire panel, activity log
  ui/QuickFireViewModel.kt      state + calls into the backend
  ui/theme/Theme.kt             black/blue brand theme
  network/ApiService.kt         Retrofit interface
  network/BackendRepository.kt  REST calls + error unwrapping
  network/Models.kt             JSON models matching the Go backend
  network/Settings.kt           persists the backend URL
```
