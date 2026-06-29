import { defineConfig, devices } from '@playwright/test'

// Playwright configuration for the ShowKhun admin console E2E + screenshot suite.
//
// The tests drive a REAL admin build talking to the REAL Go backend (which in
// turn talks to MongoDB + InfluxDB from infra/docker-compose). We start the Vite
// dev server here because it already proxies `/api` to the backend on :3000
// (see frontend-admin/vite.config.ts), so the browser hits a same-origin API
// exactly like a developer would locally.
//
// Prereqs (see e2e/README.md):
//   1. docker compose -f infra/docker-compose.yml up -d
//   2. backend running on :3000 with an admin user seeded + sample data
//   3. npm --prefix frontend-admin install (already done in the workshop)

const ADMIN_DIR = '../frontend-admin'
const BASE_URL = process.env.ADMIN_BASE_URL ?? 'http://localhost:5174'

export default defineConfig({
  testDir: './tests',
  // Screenshots are stateful (login -> seeded data), so run serially.
  fullyParallel: false,
  workers: 1,
  forbidOnly: !!process.env.CI,
  retries: 0,
  reporter: [['list'], ['html', { open: 'never' }]],
  timeout: 60_000,
  expect: { timeout: 15_000 },

  use: {
    baseURL: BASE_URL,
    // 1440x900 — a stable "desktop admin" viewport.
    viewport: { width: 1440, height: 900 },
    deviceScaleFactor: 2,
    ignoreHTTPSErrors: true,
    trace: 'retain-on-failure',
  },

  projects: [
    {
      name: 'chromium',
      use: { ...devices['Desktop Chrome'], viewport: { width: 1440, height: 900 } },
    },
  ],

  // Reuse a running dev server if one is already up; otherwise start it.
  webServer: {
    command: `npm --prefix ${ADMIN_DIR} run dev`,
    url: BASE_URL,
    reuseExistingServer: !process.env.CI,
    timeout: 120_000,
    stdout: 'pipe',
    stderr: 'pipe',
  },
})
