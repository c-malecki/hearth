// The main paths through the app at desktop size, against the demo household.
import { expect, test } from '@playwright/test'
import { openAs } from './helpers'

test('picking who is using the app, and switching', async ({ page }) => {
  await openAs(page, '/', 'Robin')
  await expect(page.getByRole('heading', { name: 'Hi, Robin' })).toBeVisible()
  await page.getByRole('button', { name: 'Robin: menu' }).click()
  await page.getByText('Switch person').click()
  await page
    .getByRole('dialog')
    .filter({ hasText: "Who's using this?" })
    .getByRole('button', { name: /^Kid A/ })
    .click()
  await expect(page.getByRole('heading', { name: 'Hi, Kid A' })).toBeVisible()
})

test('a change shows up live in the console', async ({ page, context }) => {
  await openAs(page, '/console')
  await expect(page.getByText('Live', { exact: true })).toBeVisible()

  // Another tab adds someone; the console's event stream shows it without reloading.
  const other = await context.newPage()
  await other.goto('/people')
  await other.getByRole('button', { name: 'Add someone' }).click()
  await other.getByPlaceholder('e.g. Sam').fill('Grandma')
  await other.getByRole('button', { name: 'Add', exact: true }).click()
  await expect(other.getByText('Grandma')).toBeVisible()

  await expect(page.locator('li[data-type="person.saved"]').first()).toContainText('Added Grandma')
})

test('the virtual house is a device screen: no picker', async ({ page }) => {
  await page.goto('/virtual')
  await expect(page.getByRole('heading', { name: 'Virtual house' })).toBeVisible()
  await expect(page.getByRole('dialog').filter({ hasText: "Who's using this?" })).toHaveCount(0)
})
