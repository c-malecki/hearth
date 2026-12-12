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

test('in Arrange mode, one selected thing resizes by its handles', async ({ page }) => {
  await signIn(page)
  await page.getByRole('button', { name: 'Arrange' }).click()
  const hutch = onMap(page, 'Hutch')
  const body = hutch.locator('.body')
  await hutch.click()
  const h0 = Number(await body.getAttribute('height'))
  const handle = page.locator('.stage svg.plan .selection .handle[data-handle="s"]')
  const b = (await handle.boundingBox())!
  await page.mouse.move(b.x + b.width / 2, b.y + b.height / 2)
  await page.mouse.down()
  const to = await screen(page, 9, 96 + h0 + 12)
  await page.mouse.move(b.x + b.width / 2, to.y, { steps: 6 })
  await page.mouse.up()
  // The bottom edge snaps to the 6-inch grid.
  const h1 = Math.round((96 + h0 + 12) / 6) * 6 - 96
  await expect(body).toHaveAttribute('height', String(h1))
  await page.reload()
  await expect(onMap(page, 'Hutch').locator('.body')).toHaveAttribute('height', String(h1))
})

test('a box dragged out on the floor selects several, and they move together', async ({ page }) => {
  await signIn(page)
  await page.getByRole('button', { name: 'Arrange' }).click()
  // Box the hutch and the coffee cabinet along the kitchen's west wall.
  const hutch = onMap(page, 'Hutch')
  const coffee = onMap(page, 'Coffee cabinet')
  const h = (await hutch.boundingBox())!
  const c = (await coffee.boundingBox())!
  const left = Math.min(h.x, c.x) - 4
  const top = Math.min(h.y, c.y) - 4
  const right = Math.max(h.x + h.width, c.x + c.width) + 4
  const bottom = Math.max(h.y + h.height, c.y + c.height) + 4
  await page.mouse.move(right + 30, bottom + 30)
  await page.mouse.down()
  await page.mouse.move((left + right) / 2, (top + bottom) / 2, { steps: 4 })
  await page.mouse.move(left, top, { steps: 4 })
  await expect(page.locator('.stage svg.plan .marquee')).toBeVisible()
  await page.mouse.up()
  const marked = page.locator('.stage svg.plan [data-testid="marked"] .outline')
  await expect(marked).toHaveCount(2)
  await expect(page.locator('.stage .bar')).toContainText('2 selected')

  // Drag one; both go into the living room (the coffee cabinet keeps its place, 66" above the hutch).
  await page.mouse.move(h.x + h.width / 2, h.y + h.height / 2)
  await page.mouse.down()
  const to = await screen(page, 300, 160)
  await page.mouse.move(to.x, to.y, { steps: 8 })
  await page.mouse.up()
  await expect(page.getByText(/Moved .*Hutch → Living room/)).toBeVisible()
  await expect(page.getByText(/Coffee cabinet → Living room/)).toBeVisible()

  // One undo puts both back.
  await page.keyboard.press('Control+z')
  await expect(page.getByText(/Hutch → Kitchen/)).toBeVisible()
  await expect(page.getByText(/Coffee cabinet → Kitchen/)).toBeVisible()
})
