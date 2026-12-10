// Phone-sized checks (390px wide).
import { expect, test } from '@playwright/test'
import { openAs } from './helpers'

test('the app fits a phone screen', async ({ page }) => {
  await openAs(page, '/', 'Kid B')
  await expect(page.getByRole('heading', { name: 'Hi, Kid B' })).toBeVisible()
  const width = await page.evaluate(() => document.documentElement.scrollWidth)
  expect(width).toBeLessThanOrEqual(390)
})

test('places on a phone: the tree, then a place, then back', async ({ page }) => {
  await openAs(page, '/places', 'Robin')
  await page.locator('.tree a', { hasText: 'Hutch' }).first().click()
  await expect(page.getByRole('heading', { level: 1, name: 'Hutch' })).toBeVisible()
  await expect(page.locator('aside')).toBeHidden()
  const width = await page.evaluate(() => document.documentElement.scrollWidth)
  expect(width).toBeLessThanOrEqual(390)
  await page.getByRole('link', { name: 'All places' }).click()
  await expect(page.locator('.tree.top')).toBeVisible()
})
