// Phone-sized checks (390px wide). The dashboard is for PCs and laptops, but stays usable in a
// narrow window; the real phone checks come with the client apps (cut 2).
import { expect, test } from '@playwright/test'
import { find, signIn, window } from './helpers'

const fits = async (page: import('@playwright/test').Page) =>
  expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(390)

test('the landing and sign-in pages fit a phone', async ({ page }) => {
  await page.goto('/')
  await expect(page.getByRole('heading', { name: 'Hearth', level: 1 })).toBeVisible()
  await fits(page)
  await page.goto('/admin')
  await expect(page.getByRole('heading', { name: 'Sign in' })).toBeVisible()
  await fits(page)
})

test('the house in a narrow window: the map, then the newest window under it', async ({ page }) => {
  await signIn(page, '/admin/house')
  await expect(page.locator('.stage svg.plan')).toBeVisible()
  await find(page, 'Hutch')
  await window(page, 'Hutch').getByRole('button', { name: 'Left door' }).click()
  await expect(window(page, 'Left door')).toBeVisible()
  // Earlier windows squeeze into tabs.
  await expect(page.locator('.dock .squeezed[data-place="Hutch"]')).toBeVisible()
  await expect(page.locator('.stage svg.plan')).toBeVisible()
  await fits(page)
})
