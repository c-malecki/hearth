// Show me and the Devices page, against the demo's virtual hutch node (its four jewels are on the
// hutch's drawers and doors) and a virtual node added during the test.
import { expect, test } from '@playwright/test'
import { find, signIn, window } from './helpers'

const sam = '#2563eb'

test("Show me lights a door's jewel in your color, and the map glows", async ({ page }) => {
  await signIn(page)
  await find(page, 'Hutch')
  await window(page, 'Hutch').locator('.cell[aria-label="Left door"]').click()
  await window(page, 'Left door').getByRole('button', { name: 'Show me' }).click()
  // The virtual node reports its jewel lit: the hutch's front shows it on the left door.
  const jewel = window(page, 'Hutch').locator('.cell[aria-label="Left door"] .jewel')
  await expect(jewel).toHaveAttribute('data-lit', sam)
  await expect(window(page, 'Hutch').locator('.cell[aria-label="Right door"] .jewel')).toHaveAttribute('data-lit', '')

  // Closed back to the kitchen, the hutch still glows on the map while it's shown.
  await page.keyboard.press('Escape')
  await page.keyboard.press('Escape')
  await expect(window(page, 'Hutch')).toHaveCount(0)
  await expect(page.locator('.stage svg.plan .item.glow[data-name="Hutch"]')).toBeVisible()

  await find(page, 'Hutch')
  await window(page, 'Hutch').locator('.cell[aria-label="Left door"]').click()
  await window(page, 'Left door').getByRole('button', { name: 'Clear' }).click()
  await expect(jewel).toHaveAttribute('data-lit', '')

  // A container with no jewels says so.
  await find(page, 'Coffee cabinet')
  await window(page, 'Coffee cabinet').getByRole('button', { name: 'Show me' }).click()
  await expect(page.getByText('No jewel on Coffee cabinet yet')).toBeVisible()
})

test('a new node is adopted onto a container and its jewels mapped', async ({ page }) => {
  await signIn(page, '/admin/devices')
  await expect(page.locator('[data-node="Hutch jewels"]')).toContainText('Online')

  // A virtual node says hello and waits.
  await page.getByRole('button', { name: 'Add a virtual node' }).click()
  const waiting = page.locator('.waiting [data-hwid^="virtual-"]')
  await expect(waiting).toBeVisible()
  await waiting.getByRole('button', { name: 'Adopt' }).click()
  const dialog = page.locator('.n-modal')
  await dialog.locator('.n-select').click()
  await page.keyboard.type('Garage rack')
  await page.keyboard.press('Enter')
  await expect(dialog.getByPlaceholder('e.g. Hutch jewels')).toHaveValue('Garage rack jewels')
  await dialog.getByRole('button', { name: 'Adopt' }).click()

  const card = page.locator('[data-node="Garage rack jewels"]')
  await expect(card).toContainText('Online')
  await expect(page.locator('.waiting')).toHaveCount(0)

  // Mapping: jewel 1 lights white on the node; click the shelf it's on.
  await card.getByRole('button', { name: 'Map jewels' }).click()
  const map = page.locator('.map-jewels')
  await expect(map.locator('[data-led="0"]')).toHaveAttribute('data-lit', '#ffffff')
  await map.locator('.cell[aria-label="Top shelf"]').click()
  await expect(map.locator('[data-led="0"]')).toContainText('Top shelf')
  await expect(map.locator('[data-led="1"]')).toHaveAttribute('data-lit', '#ffffff')
  await page.keyboard.press('Escape')
  await expect(card.locator('[data-led="0"]')).toContainText('Top shelf')

  // Show me on that shelf lights its jewel.
  await page.goto('/admin/house')
  await expect(page.locator('.stage svg.plan')).toBeVisible()
  await find(page, 'Garage rack')
  await window(page, 'Garage rack').locator('.cell[aria-label="Top shelf"]').click()
  await window(page, 'Top shelf').getByRole('button', { name: 'Show me' }).click()
  await expect(window(page, 'Garage rack').locator('.cell[aria-label="Top shelf"] .jewel')).toHaveAttribute(
    'data-lit',
    sam,
  )
})
