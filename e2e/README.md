# E2E screenshots (Playwright)

End-to-end tests that drive the **real** ShowKhun admin console against the
**real** Go backend and capture a full-page screenshot of every screen. The
screenshots are reused as illustrations in the workshop blog.

## What it covers

`tests/admin.spec.ts` signs in once and walks the whole admin app via the
sidebar (the refresh token is in-memory only, so a full reload would drop the
session — navigation is SPA-only, never `goto` after login). On each screen it
asserts a key element and writes a PNG to `screenshots/admin/`:

| File | Screen |
| --- | --- |
| `admin-01-login.png` | Login |
| `admin-02-overview.png` | Overview / fleet stats |
| `admin-03-devices-list.png` | Devices table |
| `admin-04-device-create-form.png` | New-device modal (filled) |
| `admin-05-device-edit-form.png` | Edit-device modal |
| `admin-06-alert-rules-list.png` | Alert-rules table |
| `admin-07-alert-rule-form.png` | New-rule modal (filled) |
| `admin-08-monitoring.png` | Monitoring + live readings chart |

Viewport is a fixed **1440x900** at `deviceScaleFactor: 2` for crisp captures.

> **Theme note:** the admin console ships a single dark palette (its design
> tokens in `frontend-admin/src/index.css` are fixed dark values), so there is
> no separate light theme to capture.

## Prerequisites

The tests need a populated environment so tables and charts are not empty:

1. **Infra** — `docker compose -f ../infra/docker-compose.yml up -d`
   (MongoDB + InfluxDB + Mosquitto + Telegraf).
2. **Backend** — run the API on `:3000` with auth enabled and an admin user
   seeded. Provide the auth + seed config as environment variables (a `.env`
   file is *not* reliably read for the `APP_AUTH_*` keys), e.g.:

   ```bash
   cd ../backend
   APP_AUTH_JWT_SECRET="$(openssl rand -base64 48)" \
   APP_AUTH_SEED_ADMIN_EMAIL=admin@showkhun.dev \
   APP_AUTH_SEED_ADMIN_PASSWORD='ShowKhunAdmin123!' \
   go run ./cmd/server
   ```

3. **Sample data** — register a handful of devices + alert rules and ingest a
   few sensor readings (so the monitoring chart has a line). Any method works
   (the admin UI, `curl`, or a small script); the suite expects at least the
   device `th-lobby-01` ("Lobby Temp/Humidity") and the alert rule
   "High Temperature — Server Room" to exist, and raw readings within the last
   hour for `th-lobby-01`.

4. **Admin deps** — `npm --prefix ../frontend-admin install` (already vendored
   in the workshop).

## Run

```bash
npm install                 # installs @playwright/test
npx playwright install chromium
npm test                    # or: npx playwright test --project=chromium
```

Playwright starts the admin Vite dev server (port 5174, which proxies `/api` to
the backend on `:3000`) automatically and reuses one if already running.

Override credentials / base URL via env: `ADMIN_EMAIL`, `ADMIN_PASSWORD`,
`ADMIN_BASE_URL`.

The HTML report is written to `playwright-report/` (`npm run report` to open).
