// Putting furniture on the map: placing right after adding, the "Not on the map" badge, dragging a
// tile onto the map, Arrange mode, and the floor plan editor's tiles. Desktop, demo house.
import { expect, test, type Page } from '@playwright/test'
import { find, signIn, window } from './helpers'

/** Where a point of a plan (inches) is on the screen, in the House view's map or the editor. */
async function screen(page: Page, x: number, y: number, sel = '.stage svg.plan') {
  return page.evaluate(
    ([x, y, sel]) => {
      const svg = document.querySelector(sel as string) as SVGSVGElement
      const p = new DOMPoint(x as number, y as number).matrixTransform(svg.getScreenCTM()!)
      return { x: p.x, y: p.y }
    },
    [x, y, sel] as const,
  )
}
/** Adds a container from the open room card, starting from a preset. */
async function addContainer(page: Page, room: string, preset: RegExp, name: string) {
  await window(page, room).getByRole('button', { name: 'Container' }).click()
  await page.getByRole('radio', { name: preset }).click()
  await page.getByPlaceholder('e.g. Hutch').fill(name)
  await page.getByRole('button', { name: 'Add', exact: true }).click()
  await expect(window(page, name)).toBeVisible()
}
const onMap = (page: Page, name: string) => page.locator(`.stage svg.plan .item[data-key^="p"][data-name="${name}"]`)

test('a new container is put down on the map right after adding it', async ({ page }) => {
  await signIn(page)
  await find(page, 'Kitchen')
  await addContainer(page, 'Kitchen', /Base cabinet/, 'Sink base')
  const bar = page.locator('.stage .bar')
  await expect(bar).toContainText('Sink base')

  const at = await screen(page, 150, 140)
  await page.mouse.move(at.x, at.y)
  await expect(page.locator('.stage svg.plan .item[data-key="__ghost"]')).toBeVisible()
  await page.keyboard.press('r') // turned a quarter
  await page.mouse.click(at.x, at.y)
  await expect(bar).toBeHidden()
  await expect(onMap(page, 'Sink base')).toBeVisible()
  await expect(window(page, 'Sink base')).toBeVisible() // its window stayed open

  await page.reload()
  await expect(onMap(page, 'Sink base')).toBeVisible()
})

test('Esc leaves it for later; the tile badge puts it down, and so does dragging the tile', async ({ page }) => {
  await signIn(page)
  await find(page, 'Kitchen')
  await addContainer(page, 'Kitchen', /Shelves/, 'Shoe rack')
  await page.keyboard.press('Escape') // later
  await expect(page.locator('.stage .bar')).toBeHidden()
  await expect(window(page, 'Shoe rack')).toBeVisible()
  await page.keyboard.press('Escape') // close its window
  const card = window(page, 'Kitchen')
  await expect(card).toContainText('1 not on the map')
  await expect(card.locator('[data-slot="Shoe rack"]')).toHaveClass(/unplaced/)

  // The badge starts placing.
  await card.getByRole('button', { name: 'Put Shoe rack on the map' }).click()
  await expect(page.locator('.stage .bar')).toContainText('Shoe rack')
  const at = await screen(page, 120, 60)
  await page.mouse.move(at.x, at.y)
  await page.mouse.click(at.x, at.y)
  await expect(onMap(page, 'Shoe rack')).toBeVisible()
  await expect(card.locator('[data-slot="Shoe rack"]')).not.toHaveClass(/unplaced/)

  // Another, dragged from its tile onto the map.
  await addContainer(page, 'Kitchen', /Drawer stack/, 'Junk drawers')
  await page.keyboard.press('Escape')
  await page.keyboard.press('Escape')
  const svg = page.locator('.stage svg.plan')
  const box = (await svg.boundingBox())!
  const to = await screen(page, 170, 120)
  await card.locator('[data-slot="Junk drawers"]').dragTo(svg, { targetPosition: { x: to.x - box.x, y: to.y - box.y } })
  await expect(onMap(page, 'Junk drawers')).toBeVisible()
  await expect(card).not.toContainText('not on the map')
})

test('Arrange mode moves furniture between rooms, and undo moves it back', async ({ page }) => {
  await signIn(page)
  await page.getByRole('button', { name: 'Arrange' }).click()
  await expect(page.locator('.stage.arranging')).toBeVisible()
  const hutch = onMap(page, 'Hutch')
  const b = (await hutch.boundingBox())!
  await page.mouse.move(b.x + b.width / 2, b.y + b.height / 2)
  await page.mouse.down()
  const to = await screen(page, 300, 60)
  await page.mouse.move(to.x, to.y, { steps: 8 })
  await expect(page.locator('.stage svg.plan .item.drop[data-name="Living room"]')).toBeVisible()
  await page.mouse.up()
  await expect(page.getByText('Moved Hutch → Living room')).toBeVisible()

  await page.keyboard.press('Control+z')
  await expect(page.getByText('Moved Hutch → Kitchen')).toBeVisible()
  // Clicking in Arrange mode selects; it doesn't open.
  await hutch.click()
  await expect(window(page, 'Hutch')).toHaveCount(0)
  await page.getByRole('button', { name: 'Done arranging' }).click()
  await hutch.click()
  await expect(window(page, 'Hutch')).toBeVisible()
})

test("the floor plan editor's tiles: drag what isn't placed, click a preset", async ({ page }) => {
  await signIn(page)
  await page.getByRole('tab', { name: 'Upstairs' }).click()
  await page.locator('.stage svg.plan .item[data-name="Kid A\'s room"]').click({ position: { x: 30, y: 60 } })
  await addContainer(page, "Kid A's room", /Nightstand/, 'Nightstand')
  await page.keyboard.press('Escape') // not now
  await page.getByRole('button', { name: 'Edit floor plan' }).click()
  await expect(page.getByRole('heading', { name: /Floor plan/ })).toBeVisible()

  const palette = page.locator('.palette')
  await expect(palette).toContainText('To place')
  const canvas = page.locator('.canvas svg')
  const box = (await canvas.boundingBox())!
  const a = await screen(page, 40, 60, '.canvas svg')
  await palette
    .locator('[data-slot="Nightstand"]')
    .dragTo(canvas, { targetPosition: { x: a.x - box.x, y: a.y - box.y } })
  await expect(page.locator('.canvas svg .item[data-name="Nightstand"]')).toBeVisible()
  await expect(palette).not.toContainText('To place')

  await page.getByRole('button', { name: 'Container…' }).click()
  await page.getByRole('radio', { name: /Toy bin organizer/ }).click()
  const c = await screen(page, 120, 120, '.canvas svg')
  await expect(page.locator('.gallery-pop')).toBeHidden()
  await page.mouse.move(c.x - 10, c.y - 10)
  await page.mouse.move(c.x, c.y)
  await expect(page.locator('.canvas svg .item[data-key="__ghost"]')).toBeVisible()
  await page.mouse.click(c.x, c.y)
  await expect(page.locator('.inspector')).toContainText("Will be in Kid A's room")

  await page.getByRole('button', { name: 'Save' }).click()
  await expect(page.getByRole('tab', { name: 'Upstairs', selected: true })).toBeVisible()
  await expect(onMap(page, 'Nightstand')).toBeVisible()
  await expect(onMap(page, 'Toy bin organizer')).toBeVisible()
})
