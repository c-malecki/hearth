// Items: quick add, edit, move, find, and the depth limit, against the demo house.
import { expect, test } from '@playwright/test'
import { find, signIn, window } from './helpers'

test('adding items to a cubby, then changing and moving one', async ({ page }) => {
  await signIn(page)
  await find(page, 'TV cubbies')
  await window(page, 'TV cubbies').getByRole('button', { name: 'Top-right cubby' }).click()
  const cubby = window(page, 'Top-right cubby')
  await cubby.getByRole('button', { name: 'Add items' }).click()
  await cubby.getByLabel('Items to add').fill('Phone chargers')
  await page.keyboard.press('Shift+Enter')
  await page.keyboard.type('Camera batteries x12')
  await page.keyboard.press('Enter')
  await expect(cubby.locator('[data-item="Phone chargers"]')).toBeVisible()
  await expect(cubby.locator('[data-item="Camera batteries"]')).toContainText('×12')
  // The cubby's count shows on the shelf's front.
  await expect(window(page, 'TV cubbies').locator('.cell[data-place] .count').first()).toBeVisible()

  // Change the count, then move it to the hutch's right drawer.
  await cubby.locator('[data-item="Camera batteries"]').click()
  const dialog = page.getByRole('dialog').filter({ hasText: 'How many' })
  await dialog.getByPlaceholder('Not counted').fill('10')
  await dialog.locator('.n-select').click()
  await page.keyboard.type('hutch')
  await page.locator('.n-base-select-option', { hasText: 'Hutch › Right drawer' }).click()
  await dialog.getByRole('button', { name: 'Save' }).click()
  await expect(dialog).toBeHidden()
  await expect(cubby.locator('[data-item="Camera batteries"]')).toHaveCount(0)

  await find(page, 'Camera batteries', 'Right drawer')
  await expect(window(page, 'Right drawer').locator('[data-item="Camera batteries"]')).toContainText('×10')
  await expect(window(page, 'Right drawer').locator('.item.on')).toHaveCount(1)
})

test('there are no boxes inside furniture: only items', async ({ page }) => {
  await signIn(page)
  await find(page, 'Hutch')
  await window(page, 'Hutch').getByRole('button', { name: 'Left door' }).click()
  await window(page, 'Left door').getByRole('button', { name: 'Top shelf' }).click()
  const shelf = window(page, 'Top shelf')
  await expect(shelf.locator('[data-item="Cat treats"]')).toBeVisible()
  await expect(page.getByText('Bin or box')).toHaveCount(0)
  // A shelf inside a door can't be divided again.
  await expect(shelf.getByRole('button', { name: 'Divide inside' })).toHaveCount(0)
  await shelf.getByRole('button', { name: 'Top shelf: more' }).click()
  await expect(page.getByText('Edit inside')).toHaveCount(0)
  await expect(page.getByText('Divide inside')).toHaveCount(0)
})

test('items kept in a room and at a spot', async ({ page }) => {
  await signIn(page)
  await find(page, 'Hall closet')
  await expect(window(page, 'Hall closet').locator('[data-item="Vacuum"]')).toBeVisible()
  await find(page, 'Cat bowl')
  await expect(window(page, 'Cat bowl').locator('[data-item="Food scoop"]')).toBeVisible()
})
