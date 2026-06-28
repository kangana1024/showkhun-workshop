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

## Structure

```
src/
  api/         typed REST client, config, domain types (mirror the Go contract)
  navigation/  bottom tab bar
  screens/     dashboard, devices, alerts, settings
  theme/       light/dark theme provider + tokens
  ui/          shared primitives (Card, Button, Badge, ScreenHeader)
```
