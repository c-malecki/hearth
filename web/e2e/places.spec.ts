// Places and the container editor (M2), at desktop size, against the demo house.
import { expect, test, type Page } from '@playwright/test'
import { openAs } from './helpers'

/** Open a place by clicking its name in the tree (the first match). */
async function openInTree(page: Page, name: string) {
  await page
    .locator('aside .tree a', { hasText: new RegExp(`^\\S*\\s*${name}$`) })
    .first()
    .click()
  await expect(page.getByRole('heading', { level: 1, name })).toBeVisible()
}

test('browsing the demo house down to a shelf inside a door', async ({ page }) => {
  await openAs(page, '/places')
  await openInTree(page, 'Hutch')
  await expect(page.getByText('also “pet pantry”')).toBeVisible()
  const front = page.locator('.frame').first()
  for (const name of ['Left drawer', 'Right drawer', 'Left door', 'Right door']) {
    await expect(front.getByRole('button', { name })).toBeVisible()
  }
  await front.getByRole('button', { name: 'Left door' }).click()
  await expect(page.getByRole('heading', { level: 1, name: 'Left door' })).toBeVisible()
  // Shown glowing in its hutch, and its own shelves inside.
  await expect(page.locator('.cell.glow')).toHaveCount(1)
  await expect(page.getByRole('button', { name: 'Top shelf' })).toBeVisible()
  await expect(page.getByRole('button', { name: 'Bottom shelf' })).toBeVisible()
})

test('building a container and splitting a shelf into bins', async ({ page }) => {
  await openAs(page, '/places')
  await openInTree(page, 'Kitchen')
  await page.getByRole('button', { name: 'Container' }).click()
  await page.getByRole('radio', { name: /Shelves/ }).click()
  await page.getByPlaceholder('e.g. Hutch').fill('Spice rack')
  await page.getByRole('button', { name: 'Add', exact: true }).click()
  await expect(page.getByRole('heading', { level: 1, name: 'Spice rack' })).toBeVisible()
  await expect(page.locator('.head').getByText('5 compartments')).toBeVisible()

  await page.getByRole('button', { name: 'Edit layout' }).click()
  const editor = page.locator('.n-card.editor')
  await editor.locator('.cell').first().click()
  await editor.getByRole('button', { name: '3', exact: true }).last().click() // columns: 3
  await expect(editor.getByText('7 compartments')).toBeVisible()
  await editor.locator('.cell').first().click()
  await editor.getByRole('button', { name: 'Bin', exact: true }).click()
  // Undo and redo the type change.
  await editor.getByRole('button', { name: 'Undo' }).click()
  await expect(editor.locator('.cell').first()).toHaveClass(/t-shelf/)
  await editor.getByRole('button', { name: 'Redo' }).click()
  await expect(editor.locator('.cell').first()).toHaveClass(/t-bin/)
  await editor.getByRole('button', { name: 'Save' }).click()
  await expect(editor).toBeHidden()

  await expect(page.locator('.head').getByText('7 compartments')).toBeVisible()
  await expect(page.locator('.comp-list')).toContainText('Bin')
  await expect(page.locator('.comp-list')).toContainText('Bottom shelf')
})

test('renaming a compartment, then back to its automatic name', async ({ page }) => {
  await openAs(page, '/places')
  await openInTree(page, 'Hutch')
  await page.locator('.frame').first().getByRole('button', { name: 'Right drawer' }).click()
  await page.getByRole('button', { name: 'Edit details' }).click()
  const dialog = page.getByRole('dialog').filter({ hasText: 'Other names' })
  await dialog.getByPlaceholder('Leave empty for the automatic name').fill('Treats drawer')
  await dialog.getByRole('button', { name: 'Save' }).click()
  await expect(page.getByRole('heading', { level: 1, name: 'Treats drawer' })).toBeVisible()
  // The other drawer is now the only one without a name of its own.
  await expect(page.locator('aside .tree.top')).toContainText('Treats drawer')

  await page.getByRole('button', { name: 'Edit details' }).click()
  await dialog.getByPlaceholder('Leave empty for the automatic name').fill('')
  await dialog.getByRole('button', { name: 'Save' }).click()
  await expect(page.getByRole('heading', { level: 1, name: 'Right drawer' })).toBeVisible()
})

test('lining a photo up with a container', async ({ page }) => {
  await openAs(page, '/places')
  await openInTree(page, 'Pantry')
  // A photo made in the browser: a brown cabinet with a lighter front.
  const png = await page.evaluate(() => {
    const c = document.createElement('canvas')
    c.width = 400
    c.height = 600
    const g = c.getContext('2d')!
    g.fillStyle = '#5b4636'
    g.fillRect(0, 0, 400, 600)
    g.fillStyle = '#c8a27a'
    g.fillRect(60, 50, 280, 500)
    return c.toDataURL('image/png').split(',')[1]!
  })
  await page.getByRole('button', { name: 'Edit layout' }).click()
  const editor = page.locator('.n-card.editor')
  await editor.locator('.n-tabs-tab', { hasText: 'Photo' }).click()
  await editor
    .locator('input[type=file]')
    .setInputFiles({ name: 'pantry.png', mimeType: 'image/png', buffer: Buffer.from(png, 'base64') })
  await expect(editor.locator('.align img')).toBeVisible()
  await expect(editor.locator('.fit .grip')).toHaveCount(4)
  await editor.getByRole('button', { name: 'Save' }).click()
  await expect(editor).toBeHidden()
  await expect(page.locator('.frame img.bg').first()).toBeVisible()
})

test('removing a room asks before removing what is in it', async ({ page }) => {
  await openAs(page, '/places')
  await openInTree(page, 'Shed')
  await page.getByRole('button', { name: 'Remove' }).click()
  await page.getByRole('button', { name: 'Remove', exact: true }).last().click()
  await expect(page.getByText(/Shed has \d+ places? inside it/)).toBeVisible()
  await page.getByRole('button', { name: 'Remove everything' }).click()
  await expect(page.locator('aside .tree.top')).not.toContainText('Shed')
})
