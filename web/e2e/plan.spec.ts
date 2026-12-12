// The floor plan editor, in the dashboard at desktop size, against the demo house.
import { expect, test, type Page } from '@playwright/test'
import { signIn } from './helpers'

/** Where a point of the plan (inches) is on the screen. */
async function screen(page: Page, x: number, y: number) {
  return page.evaluate(
    ([x, y]) => {
      const svg = document.querySelector('.canvas svg') as SVGSVGElement
      const p = new DOMPoint(x, y).matrixTransform(svg.getScreenCTM()!)
      return { x: p.x, y: p.y }
    },
    [x, y],
  )
}
async function drag(page: Page, from: [number, number], to: [number, number]) {
  const a = await screen(page, ...from)
  const b = await screen(page, ...to)
  await page.mouse.move(a.x, a.y)
  await page.mouse.down()
  await page.mouse.move((a.x + b.x) / 2, (a.y + b.y) / 2, { steps: 4 })
  await page.mouse.move(b.x, b.y, { steps: 4 })
  await page.mouse.up()
}
async function openPlanOf(page: Page, level: string) {
  await page.getByRole('tab', { name: level }).click()
  await expect(page.getByRole('tab', { name: level, selected: true })).toBeVisible()
  await expect(page.locator('.stage svg.plan')).toBeVisible()
  await page.getByRole('button', { name: 'Edit floor plan' }).click()
  await expect(page.getByRole('heading', { name: /Floor plan/ })).toBeVisible()
  await expect(page.locator('.canvas svg .item').first()).toBeVisible()
}

test('drawing a room with a doorway and a window', async ({ page }) => {
  await signIn(page)
  await openPlanOf(page, 'Upstairs')
  const items = page.locator('.canvas svg .item')
  const before = await items.count()

  // A room, dragged out below the bedrooms.
  await page.getByRole('button', { name: 'Room', exact: true }).click()
  await drag(page, [12, 186], [180, 258])
  await expect(items).toHaveCount(before + 1)
  await page.getByPlaceholder('e.g. Kitchen').fill('Playroom')
  // Undo and redo the drawing.
  await page.locator('.canvas').click({ position: { x: 5, y: 5 } }) // leave the name field
  await page.keyboard.press('Control+z')
  await page.keyboard.press('Control+z')
  await expect(items).toHaveCount(before)
  await page.keyboard.press('Control+Shift+z')
  await page.keyboard.press('Control+Shift+z')
  await expect(page.locator('.canvas svg .room-names')).toContainText('Playroom')

  // A doorway clicked near its top wall lands on the wall; a window goes in its left wall.
  await page.getByRole('toolbar', { name: 'Tools' }).getByRole('button', { name: 'Doorway' }).click()
  const d = await screen(page, 96, 190)
  await page.mouse.click(d.x, d.y)
  const door = page.locator('.canvas svg .item.o-door')
  await expect(door).toHaveCount(1)
  await expect(door.locator('.hit')).toHaveAttribute('y', '183')
  await expect(page.locator('.inspector h3')).toHaveText('Doorway')
  await page.getByRole('toolbar', { name: 'Tools' }).getByRole('button', { name: 'Window' }).click()
  const w = await screen(page, 15, 222)
  await page.mouse.click(w.x, w.y)
  await expect(page.locator('.canvas svg .item.o-window .hit')).toHaveAttribute('x', '9')
  await page.keyboard.press('Escape')

  await page.getByRole('button', { name: 'Save' }).click()
  await expect(page.getByRole('tab', { name: 'Upstairs', selected: true })).toBeVisible()
  await expect(page.locator('.stage svg.plan')).toContainText('Playroom')
  await expect(page.locator('.stage svg.plan .item.o-door')).toHaveCount(1)
  await expect(page.locator('.stage svg.plan .item.o-window')).toHaveCount(1)
})

test('moving a room brings its furniture and doorway along', async ({ page }) => {
  await signIn(page)
  await openPlanOf(page, 'Main floor')
  const closet = page.locator('.canvas svg .item[data-name="Closet"] .body')
  await expect(closet).toHaveAttribute('y', '0')
  // Grab the hall closet (the Closet in it lets the press through to the room) and drag it down 8 feet.
  await drag(page, [540, 45], [540, 141])
  await expect(page.locator('.inspector h3')).toHaveText('Room')
  await expect(closet).toHaveAttribute('y', '96')
  await expect(page.locator('.canvas svg .item.o-door .hit[y="153"]')).toHaveCount(1)

  await page.getByRole('button', { name: 'Save' }).click()
  await expect(page.getByRole('tab', { name: 'Main floor', selected: true })).toBeVisible()
  await expect(page.locator('.stage svg.plan .item[data-name="Closet"] .body')).toHaveAttribute('y', '96')
})

test('a box selects several rooms, and they move together', async ({ page }) => {
  await signIn(page)
  await openPlanOf(page, 'Main floor')
  // From the bare floor beside the stairs to past the plan's top-left corner: the kitchen and the
  // living room lie wholly inside, with their doorways, windows and objects.
  await drag(page, [484, 260], [-8, -8])
  await expect(page.locator('.inspector h3')).toHaveText(/^\d+ selected$/)
  const living = page.locator('.canvas svg .item[data-name="Living room"] .body')
  const hutch = page.locator('.canvas svg .item[data-name="Hutch"] .body')
  const hutchX = Number(await hutch.getAttribute('x'))
  await expect(living).toHaveAttribute('x', '216')

  await drag(page, [190, 60], [214, 60])
  await expect(living).toHaveAttribute('x', '240')
  await expect(hutch).toHaveAttribute('x', String(hutchX + 24))
  await page.keyboard.press('Control+z')
  await expect(living).toHaveAttribute('x', '216')
  await expect(hutch).toHaveAttribute('x', String(hutchX))
})

test('the floor and a room take colors from the palette', async ({ page }) => {
  await signIn(page)
  await openPlanOf(page, 'Basement')
  await page.getByRole('radio', { name: 'Slate' }).click()
  const at = await screen(page, 150, 100)
  await page.mouse.click(at.x, at.y)
  await expect(page.locator('.inspector h3')).toHaveText('Room')
  await page.getByRole('radio', { name: '#10b981' }).click()
  await page.getByRole('button', { name: 'Save' }).click()
  await expect(page.getByRole('tab', { name: 'Basement', selected: true })).toBeVisible()
  await expect(page.locator('.stage svg.plan')).toHaveAttribute('style', /#475569/)
  await expect(page.locator('.stage svg.plan .item[data-name="Storage"]')).toHaveAttribute('style', /#10b981/)
})

test('leaving the editor with changes asks first', async ({ page }) => {
  await signIn(page)
  await openPlanOf(page, 'Basement')
  await page.getByRole('button', { name: 'Object', exact: true }).click()
  const at = await screen(page, 400, 250)
  await page.mouse.click(at.x, at.y)
  await page.getByRole('button', { name: 'Cancel' }).click()
  await expect(page.getByText('Leave without saving?')).toBeVisible()
  await page.getByRole('button', { name: 'Leave' }).click()
  await expect(page.getByRole('tab', { name: 'Basement', selected: true })).toBeVisible()
})

test('a turned container keeps its name, and a shape can be solid', async ({ page }) => {
  await signIn(page)
  // The demo hutch is turned against the kitchen's west wall: too narrow for its name, which floats.
  await page.getByRole('tab', { name: 'Main floor' }).click()
  await expect(page.locator('.stage svg.plan .float-names')).toContainText('Hutch')

  await openPlanOf(page, 'Basement')
  await page.getByRole('button', { name: 'Object', exact: true }).click()
  const at = await screen(page, 400, 250)
  await page.mouse.click(at.x, at.y)
  await page.getByPlaceholder('e.g. Couch').fill('Workbench')
  await page.locator('.inspector').getByRole('button', { name: 'Solid' }).click()
  await expect(page.locator('.canvas svg .item.solid[data-name="Workbench"]')).toBeVisible()
  await page.getByRole('button', { name: 'Save' }).click()
  await expect(page.getByRole('tab', { name: 'Basement', selected: true })).toBeVisible()
  await expect(page.locator('.stage svg.plan .item.solid[data-name="Workbench"]')).toBeVisible()
})
