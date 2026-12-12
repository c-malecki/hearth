// The floor plan editor, in the dashboard at desktop size, against the demo house.
import { expect, test, type Page } from '@playwright/test'
import { find, signIn, window } from './helpers'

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

test('drawing a room and putting a container in it', async ({ page }) => {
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

  // A cube shelf, clicked into the playroom.
  await page.getByRole('button', { name: 'Container…' }).click()
  await page.getByRole('radio', { name: /Cube shelf/ }).click()
  await expect(page.locator('.gallery-pop')).toBeHidden()
  const at = await screen(page, 96, 230)
  await page.mouse.click(at.x, at.y)
  await expect(page.locator('.inspector')).toContainText('Will be in Playroom')
  await page.locator('.inspector input').first().fill('Toy cubbies')

  await page.getByRole('button', { name: 'Save' }).click()
  await expect(page.getByRole('tab', { name: 'Upstairs', selected: true })).toBeVisible()
  await page.locator('.stage svg.plan .item[data-name="Playroom"]').click({ position: { x: 20, y: 20 } })
  await expect(window(page, 'Playroom').locator('[data-slot="Toy cubbies"]')).toBeVisible()
  await expect(page.locator('.stage svg.plan')).toContainText('Playroom')
})

test('dragging the hutch into the living room moves it there', async ({ page }) => {
  await signIn(page)
  await openPlanOf(page, 'Main floor')
  const hutch = page.locator('.canvas svg .item[data-name="Hutch"]')
  const box = (await hutch.boundingBox())!
  await page.mouse.move(box.x + box.width / 2, box.y + box.height / 2)
  await page.mouse.down()
  const to = await screen(page, 300, 60)
  await page.mouse.move(to.x, to.y, { steps: 8 })
  // The room it would land in is marked while dragging.
  await expect(page.locator('.canvas svg .item.drop[data-name="Living room"]')).toBeVisible()
  await page.mouse.up()
  await expect(page.locator('.inspector')).toContainText('Will be in Living room')
  // Turn it to face the room.
  await page.keyboard.press('r')

  await page.getByRole('button', { name: 'Save' }).click()
  await expect(page.getByText('Moved Hutch → Living room')).toBeVisible()
  await find(page, 'Hutch')
  await expect(page.getByRole('navigation', { name: 'You are here' })).toContainText('Living room')
  await expect(page.locator('.stage svg.plan .item.glow[data-name="Hutch"]')).toBeVisible()
})

test('leaving the editor with changes asks first', async ({ page }) => {
  await signIn(page)
  await openPlanOf(page, 'Basement')
  await page.getByRole('button', { name: 'Shape', exact: true }).click()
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
  await page.getByRole('button', { name: 'Shape', exact: true }).click()
  const at = await screen(page, 400, 250)
  await page.mouse.click(at.x, at.y)
  await page.getByPlaceholder('e.g. Stairs').fill('Workbench')
  await page.locator('.inspector').getByRole('button', { name: 'Solid' }).click()
  await expect(page.locator('.canvas svg .item.solid[data-name="Workbench"]')).toBeVisible()
  await page.getByRole('button', { name: 'Save' }).click()
  await expect(page.getByRole('tab', { name: 'Basement', selected: true })).toBeVisible()
  await expect(page.locator('.stage svg.plan .item.solid[data-name="Workbench"]')).toBeVisible()
})
