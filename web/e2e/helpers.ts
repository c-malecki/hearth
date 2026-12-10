// Shared steps for the end-to-end tests.
import { expect, type Page } from '@playwright/test'

/** The demo household's admin passphrase (Sam's; see internal/app/demo.go). */
export const demoPassphrase = 'hearth-demo'

/** Open a dashboard page, signing in as Sam (the demo's only admin) on the way. The House view
 * opens on a floor, so /admin/house ends at /admin/house/<id>. */
export async function signIn(page: Page, path = '/admin/house') {
  await page.goto(path)
  await expect(page.getByRole('heading', { name: 'Sign in' })).toBeVisible()
  await page.getByLabel('Passphrase').fill(demoPassphrase)
  await page.getByRole('button', { name: 'Sign in' }).click()
  await expect(page.getByRole('navigation', { name: 'Dashboard' })).toBeVisible()
  const escaped = path.replace(/[/?]/g, '\\$&')
  await expect(page).toHaveURL(new RegExp(escaped + (path === '/admin/house' ? '(/\\d+)?$' : '$')))
}

/** Jump to a place with quick search (Ctrl+K) and wait for its window or card. */
export async function find(page: Page, query: string, name = query) {
  await page.keyboard.press('Control+k')
  await page.getByLabel('Find a place').fill(query)
  await page.getByRole('option').first().click()
  await expect(window(page, name)).toBeVisible()
}

/** The open window (or card) of a place in the dock. */
export const window = (page: Page, name: string) => page.locator(`.dock section.window[data-place="${name}"]`)
