# ShowKhun Mobile

Cross-platform mobile client for the ShowKhun IoT platform, built with
[Lynx.js](https://lynxjs.org) (ReactLynx + Rspeedy).

## Requirements

- Node.js `^20.19.0 || >=22.12.0`
- The ShowKhun backend running and reachable (REST + WebSocket on the same host)

## Configuration

The backend base URL is read at build time from the environment and injected by
`lynx.config.ts`. Copy `.env.example` and adjust:

```bash
cp .env.example .env
# SHOWKHUN_API_BASE_URL=http://localhost:3000
```

No host, token, or secret is hard-coded in source; the REST and WebSocket URLs
are both derived from `SHOWKHUN_API_BASE_URL`.

## Scripts

```bash
npm install        # install dependencies
npm run typecheck  # tsc project build (no emit)
npm run lint       # eslint
npm run build      # rspeedy production bundle (emits dist/)
npm run dev        # rspeedy dev server (scan the QR code with LynxExplorer)
npm run preview    # preview a built bundle
```

## Running on a device

Lynx renders through the native LynxExplorer app (iOS/Android). Run `npm run dev`
and scan the printed QR code with LynxExplorer to load the bundle on a device or
simulator. The web/CI gates used here are `typecheck`, `lint`, and `build`.

## Screenshots

The admin console is screenshotted end-to-end with Playwright (see `../e2e`).
The mobile app **cannot** currently be captured that way — see below — so
screenshots are taken manually from LynxExplorer.

### Why there are no automated (headless web) mobile screenshots

Lynx does ship an official "Lynx for Web" runtime (`@lynx-js/web-core` +
`@lynx-js/web-elements`, both already present transitively), and a web build is
possible by adding a `web` environment to rspeedy; it emits a `main.web.bundle`
that `<lynx-view url="...">` runs in a browser. That path was attempted: the web
bundle builds and the web runtime loads and executes it.

It does **not** render this app headlessly, however. The first tab
(`DashboardScreen`) opens a realtime connection through `@lynx-js/websocket` on
mount, which resolves `NativeModules.LynxWebSocketModule`. The Lynx web runtime
does not provide that native module, so the worker throws
`WebSocket is not found …` during the initial render and the screen stays blank.
Making it render on the web would require authoring a custom
`LynxWebSocketModule` web shim (wired via `<lynx-view>`'s `nativeModulesMap`)
that bridges to the browser's `WebSocket`, and likely guarding other
native-only APIs — i.e. real code changes, not a config tweak. That is out of
scope for the screenshot task, so **no mobile screenshots are fabricated**.

### Manual capture procedure (LynxExplorer)

1. Start the backend (`make run` from the repo root) and the infra stack
   (`make up`) so the app has live data.
2. From `frontend-mobile/`, run `npm run dev`. Rspeedy prints a dev-server URL
   and a QR code.
3. Open **LynxExplorer**:
   - iOS Simulator: install LynxExplorer, then open the printed
     `lynx://…?fullscreen=true` URL (or paste the dev-server URL in the
     Explorer's URL bar).
   - Android emulator / physical device: scan the QR code with LynxExplorer.
4. Navigate the bottom tabs (Dashboard → Devices → Charts/Detail → Alerts →
   Settings) and capture each screen:
   - iOS Simulator: `⌘S` (or `xcrun simctl io booted screenshot dash.png`).
   - Android: `adb exec-out screencap -p > dash.png`.
5. Drop the PNGs into `../e2e/screenshots/mobile/` using the
   `mobile-NN-<screen>.png` naming convention, and (optionally) embed them in
   the dev-10..14 blog posts.

## Features

- Dashboard: live sensor overview over the WebSocket hub (`/api/v1/ws`), with
  auto-reconnect and pull-to-refresh.
- Devices: searchable, status-filtered list; detail with command sending
  (`POST /api/v1/devices/:id/commands`) behind confirmation dialogs.
- Readings: per-device line charts from `GET /api/v1/devices/:id/readings`
  with time-range and downsample-window selection.
- Alerts: alert rules from `GET /api/v1/alert-rules` with severity badges,
  client-side read/unread, and in-app notification preferences.

## Backend contract notes

- The alerts surface reads alert *rules*; the backend has no triggered-alert
  history endpoint and does not broadcast alerts over WebSocket (alert delivery
  is an operator-configured webhook). Read/unread and notification preferences
  are therefore in-app affordances.

## Structure

```
src/
  api/         typed REST client, realtime WebSocket client, config, domain types
  navigation/  bottom tab bar
  screens/     dashboard, devices, charts, alerts, settings + hooks
  theme/       light/dark theme provider + tokens
  ui/          shared primitives (Card, Button, Badge, Dialog, Toggle, ...)
```
