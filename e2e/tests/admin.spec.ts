import { test, expect, type Page } from '@playwright/test'
import { fileURLToPath } from 'node:url'
import { dirname, join } from 'node:path'

// End-to-end walkthrough of the ShowKhun admin console.
//
// The single test signs in once and then navigates the whole app via the
// sidebar (the refresh token is in-memory only, so a full page reload would drop
// the session — we must move between screens with SPA navigation, never goto).
// Along the way it asserts a key element on each screen and captures a full-page
// PNG for the workshop blog.

const __dirname = dirname(fileURLToPath(import.meta.url))
const SHOT_DIR = join(__dirname, '..', 'screenshots', 'admin')

const ADMIN_EMAIL = process.env.ADMIN_EMAIL ?? 'admin@showkhun.dev'
const ADMIN_PASSWORD = process.env.ADMIN_PASSWORD ?? 'ShowKhunAdmin123!'

// NOTE on theming: the admin console ships a single dark palette. Its design
// tokens (src/index.css @theme) are fixed dark values and `dark:` utilities sit
// on top of an already-dark base, so toggling the `.dark` class produces no
// visible change. We therefore capture the screens in the app's real theme
// rather than fabricating a "light" variant that would be byte-identical.

async function shot(page: Page, name: string) {
  // Let fonts settle and any chart animation finish before capturing.
  await page.waitForTimeout(600)
  await page.screenshot({ path: join(SHOT_DIR, `${name}.png`), fullPage: true })
}

test('admin console: walk every screen and capture screenshots', async ({
  page,
}) => {
  // --- Login screen ---------------------------------------------------------
  await page.goto('/login')
  await expect(
    page.getByRole('heading', { name: 'ShowKhun Admin' }),
  ).toBeVisible()
  await expect(page.getByLabel('Email')).toBeVisible()
  await shot(page, 'admin-01-login')

  // --- Sign in --------------------------------------------------------------
  await page.getByLabel('Email').fill(ADMIN_EMAIL)
  await page.getByLabel('Password').fill(ADMIN_PASSWORD)
  await page.getByRole('button', { name: 'Sign in' }).click()

  // The sidebar navigation. Scope nav clicks here so they never collide with
  // the stat cards on the Overview page, which are also links (e.g. "Total
  // devices" -> /devices).
  const sidebar = page.getByRole('navigation')

  // Landed on the Overview page (sidebar visible).
  await expect(
    sidebar.getByRole('link', { name: 'Overview' }),
  ).toBeVisible({ timeout: 20_000 })

  // --- Overview -------------------------------------------------------------
  await expect(
    page.getByRole('heading', { name: 'Overview', level: 1 }),
  ).toBeVisible()
  // Stat cards have loaded their numbers from the API.
  await expect(page.getByText('Devices', { exact: false }).first()).toBeVisible()
  await page.waitForTimeout(800)
  await shot(page, 'admin-02-overview')

  // --- Devices list ---------------------------------------------------------
  await sidebar.getByRole('link', { name: 'Devices' }).click()
  await expect(
    page.getByRole('heading', { name: 'Devices', level: 1 }),
  ).toBeVisible()
  // Seeded devices render in the table.
  await expect(page.getByText('th-lobby-01')).toBeVisible()
  await expect(page.getByText('Lobby Temp/Humidity')).toBeVisible()
  await shot(page, 'admin-03-devices-list')

  // --- Device create form (modal) ------------------------------------------
  await page.getByRole('button', { name: 'New device' }).click()
  // Scope to the dialog so form labels never collide with the page behind it
  // (e.g. the "Search name or device ID" box also matches "Device ID").
  let dialog = page.getByRole('dialog')
  await expect(
    dialog.getByRole('heading', { name: 'New device' }),
  ).toBeVisible()
  // Fill in a representative device so the form looks real in the shot.
  await dialog.getByLabel('Device ID').fill('th-meeting-room-1')
  await dialog.getByLabel('Name').fill('Meeting Room Temp/Humidity')
  await dialog
    .getByLabel('Description')
    .fill('DHT22 sensor monitoring the 4th-floor meeting room')
  await dialog.getByLabel('Tags').fill('building-a, floor-4, meeting-room')
  await shot(page, 'admin-04-device-create-form')
  // Close without saving (Cancel).
  await dialog.getByRole('button', { name: 'Cancel' }).click()
  await expect(dialog).toBeHidden()

  // --- Device edit form (modal) --------------------------------------------
  // The edit button is the pencil action on the lobby device's row.
  await page
    .getByRole('row', { name: /th-lobby-01/ })
    .getByRole('button', { name: 'Edit' })
    .click()
  dialog = page.getByRole('dialog')
  await expect(
    dialog.getByRole('heading', { name: 'Edit device' }),
  ).toBeVisible()
  await expect(dialog.getByLabel('Name')).toHaveValue('Lobby Temp/Humidity')
  await shot(page, 'admin-05-device-edit-form')
  await dialog.getByRole('button', { name: 'Cancel' }).click()
  await expect(dialog).toBeHidden()

  // --- Alert rules list -----------------------------------------------------
  await sidebar.getByRole('link', { name: 'Alert Rules' }).click()
  await expect(
    page.getByRole('heading', { name: 'Alert Rules', level: 1 }),
  ).toBeVisible()
  await expect(
    page.getByText('High Temperature — Server Room'),
  ).toBeVisible()
  await shot(page, 'admin-06-alert-rules-list')

  // --- Alert rule create form (modal) --------------------------------------
  await page.getByRole('button', { name: 'New rule' }).click()
  dialog = page.getByRole('dialog')
  await expect(
    dialog.getByRole('heading', { name: 'New alert rule' }),
  ).toBeVisible()
  await dialog.getByLabel('Name').fill('High CO₂ — Meeting Room')
  await dialog
    .getByLabel('Description')
    .fill('Warn when meeting-room CO₂ exceeds a healthy ceiling')
  await shot(page, 'admin-07-alert-rule-form')
  await dialog.getByRole('button', { name: 'Cancel' }).click()
  await expect(dialog).toBeHidden()

  // --- Monitoring -----------------------------------------------------------
  await sidebar.getByRole('link', { name: 'Monitoring' }).click()
  await expect(
    page.getByRole('heading', { name: 'Monitoring', level: 1 }),
  ).toBeVisible()
  await expect(
    page.getByRole('heading', { name: 'Device status' }),
  ).toBeVisible()
  // Select a temperature/humidity device that has seeded readings so the chart
  // renders real time-series (the default first device is a motion sensor with
  // no telemetry). The card is a button labelled by the device name + id.
  await page
    .getByRole('button', { name: /Lobby Temp\/Humidity/ })
    .click()
  // The readings panel switches to the picked device.
  await expect(
    page.getByRole('heading', { name: /Readings — Lobby Temp\/Humidity/ }),
  ).toBeVisible()
  // Switch to the 1h range: it queries the raw bucket directly (the wider
  // presets read a downsampled bucket that a scheduled aggregation job fills),
  // so the seeded raw readings render as a real line chart.
  await page.getByRole('button', { name: '1h', exact: true }).click()
  // Give the readings chart time to fetch from InfluxDB and render.
  await page.waitForTimeout(3000)
  await shot(page, 'admin-08-monitoring')
})
