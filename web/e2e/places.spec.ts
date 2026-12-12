// The House view (map + inventory windows) and the container editor, at desktop size, against the
// demo house.
import { expect, test } from '@playwright/test'
import { find, signIn, window } from './helpers'

test('drilling from the floor into a shelf without losing the map', async ({ page }) => {
  await signIn(page)
  await expect(page.getByRole('tab', { name: 'Main floor', selected: true })).toBeVisible()
  const map = page.locator('.stage svg.plan')

  // A room on the map: the camera moves to it, the map stays, its card opens.
  await map.locator('.item[data-name="Kitchen"]').click({ position: { x: 60, y: 80 } })
  await expect(window(page, 'Kitchen')).toBeVisible()
  await expect(map.locator('.item[data-name="Living room"]')).toHaveClass(/\bdim\b/)
  await expect(map.locator('.item[data-name="Kitchen"]')).not.toHaveClass(/\bdim\b/)

  // A container: its window opens beside the room, and it glows on the map.
  await map.locator('.item[data-name="Hutch"]').click()
  const hutch = window(page, 'Hutch')
  await expect(hutch).toContainText('also “pet pantry”')
  await expect(map.locator('.item.glow[data-name="Hutch"]')).toBeVisible()
  for (const name of ['Left drawer', 'Right drawer', 'Left door', 'Right door']) {
    await expect(hutch.getByRole('button', { name })).toBeVisible()
  }

  // A compartment: a second window, lit in the first one.
  await hutch.getByRole('button', { name: 'Left door' }).click()
  await expect(window(page, 'Left door').getByRole('button', { name: 'Top shelf' })).toBeVisible()
  await expect(hutch.locator('.cell.glow')).toHaveCount(1)
  await expect(page.getByRole('navigation', { name: 'You are here' })).toContainText('Kitchen')
  await expect(map).toBeVisible()

  // Esc closes the newest window; Back goes back a step.
  await page.keyboard.press('Escape')
  await expect(window(page, 'Left door')).toHaveCount(0)
  await expect(hutch).toBeVisible()
  await page.goBack()
  await expect(window(page, 'Hutch')).toHaveCount(0)
  await expect(window(page, 'Kitchen')).toBeVisible()
})

test('quick search and the places drawer', async ({ page }) => {
  await signIn(page)
  await find(page, 'pet pantry', 'Hutch')
  await expect(page.locator('.stage svg.plan .item.glow[data-name="Hutch"]')).toBeVisible()

  await page.keyboard.press('t')
  const drawer = page.locator('.n-drawer')
  await expect(drawer.getByText('All places')).toBeVisible()
  await drawer.locator('.tree a[data-kind="room"]', { hasText: 'Shed' }).click()
  await expect(drawer).toBeHidden()
  await expect(page.getByRole('tab', { name: 'Yard', selected: true })).toBeVisible()
  await expect(window(page, 'Shed')).toBeVisible()
})

test('a kitchen cabinet preset is one container, wall cabinet to base', async ({ page }) => {
  await signIn(page)
  await find(page, 'Kitchen')
  await window(page, 'Kitchen').getByRole('button', { name: 'Container' }).click()
  await page.getByRole('radio', { name: /Kitchen cabinet$/ }).click()
  await page.getByPlaceholder('e.g. Hutch').fill('Spice cabinet')
  await page.getByRole('button', { name: 'Add', exact: true }).click()
  const cab = window(page, 'Spice cabinet')
  for (const name of ['Upper cabinet', 'Drawer', 'Left door', 'Right door'])
    await expect(cab.getByRole('button', { name, exact: true })).toBeVisible()
})

test('building a container and splitting a shelf into bins', async ({ page }) => {
  await signIn(page)
  await find(page, 'Kitchen')
  await window(page, 'Kitchen').getByRole('button', { name: 'Container' }).click()
  await page.getByRole('radio', { name: /Shelves/ }).click()
  await page.getByPlaceholder('e.g. Hutch').fill('Spice rack')
  await page.getByRole('button', { name: 'Add', exact: true }).click()
  const rack = window(page, 'Spice rack')
  await expect(rack).toContainText('5 compartments')

  await rack.getByRole('button', { name: 'Spice rack: more' }).click()
  await page.getByText('Edit layout').click()
  const editor = page.locator('.n-card.editor')
  await editor.locator('.cell').first().click()
  await editor.getByRole('button', { name: '3', exact: true }).last().click() // columns: 3
  await expect(editor.getByText('7 compartments')).toBeVisible()
  await editor.locator('.cell').first().click()
  await editor.getByRole('button', { name: 'Bin', exact: true }).click()
  await editor.getByRole('button', { name: 'Undo' }).click()
  await expect(editor.locator('.cell').first()).toHaveClass(/t-shelf/)
  await editor.getByRole('button', { name: 'Redo' }).click()
  await expect(editor.locator('.cell').first()).toHaveClass(/t-bin/)
  await editor.getByRole('button', { name: 'Save' }).click()
  await expect(editor).toBeHidden()

  await expect(rack).toContainText('7 compartments')
  await expect(rack.getByRole('button', { name: 'Bottom shelf' })).toBeVisible()
})

test('renaming a compartment, then back to its automatic name', async ({ page }) => {
  await signIn(page)
  await find(page, 'Hutch')
  await window(page, 'Hutch').getByRole('button', { name: 'Right drawer' }).click()
  const drawer = window(page, 'Right drawer')
  await drawer.getByRole('button', { name: 'Right drawer: more' }).click()
  await page.getByText('Edit details').click()
  const dialog = page.getByRole('dialog').filter({ hasText: 'Other names' })
  await dialog.getByPlaceholder('Leave empty for the automatic name').fill('Treats drawer')
  await dialog.getByRole('button', { name: 'Save' }).click()
  await expect(window(page, 'Treats drawer')).toBeVisible()
  await expect(window(page, 'Hutch').getByRole('button', { name: 'Treats drawer' })).toBeVisible()

  await window(page, 'Treats drawer').getByRole('button', { name: 'Treats drawer: more' }).click()
  await page.getByText('Edit details').click()
  await dialog.getByPlaceholder('Leave empty for the automatic name').fill('')
  await dialog.getByRole('button', { name: 'Save' }).click()
  await expect(window(page, 'Right drawer')).toBeVisible()
})

test('removing a room asks before removing what is in it', async ({ page }) => {
  await signIn(page)
  await find(page, 'Shed')
  await window(page, 'Shed').getByRole('button', { name: 'Shed: more' }).click()
  await page.getByText('Remove', { exact: true }).click()
  await page.getByRole('button', { name: 'Remove', exact: true }).last().click()
  await expect(page.getByText(/Shed has \d+ places? inside it/)).toBeVisible()
  await page.getByRole('button', { name: 'Remove everything' }).click()
  await expect(window(page, 'Yard')).toBeVisible()
  await expect(window(page, 'Yard')).not.toContainText('Shed')
})
