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
