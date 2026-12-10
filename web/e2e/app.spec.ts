// The dashboard's frame, signing in and out, and who may change what, at desktop size, against the
// demo household (Sam is the admin, Robin an adult, Kid A and Kid B kids).
import { expect, test } from '@playwright/test'
import { demoPassphrase, signIn } from './helpers'

test('signing in to the dashboard, and out', async ({ page }) => {
  await page.goto('/admin/people')
  await expect(page.getByRole('heading', { name: 'Sign in' })).toBeVisible()
  // Sam is the only admin, so is already chosen.
  await expect(page.getByText('Sam', { exact: true })).toBeVisible()
  await page.getByLabel('Passphrase').fill('not the passphrase')
  await page.getByRole('button', { name: 'Sign in' }).click()
  await expect(page.getByRole('alert')).toContainText("that passphrase isn't right")

  await page.getByLabel('Passphrase').fill(demoPassphrase)
  await page.getByRole('button', { name: 'Sign in' }).click()
  // Back where we were going.
  await expect(page).toHaveURL(/\/admin\/people$/)
  await expect(page.locator('li[data-person="Sam"]')).toContainText('Admin')

  await page.getByRole('button', { name: 'Sam: menu' }).click()
  await page.getByText('Sign out').click()
  await expect(page.getByRole('heading', { name: 'Sign in' })).toBeVisible()
  await page.goto('/admin/house')
  await expect(page.getByRole('heading', { name: 'Sign in' })).toBeVisible()
})

test('old addresses lead into the dashboard', async ({ page }) => {
  await page.goto('/places')
  await expect(page.getByRole('heading', { name: 'Sign in' })).toBeVisible()
  await page.getByLabel('Passphrase').fill(demoPassphrase)
  await page.getByRole('button', { name: 'Sign in' }).click()
  await expect(page).toHaveURL(/\/admin\/house\/\d+$/)
})

test('a change shows up live on the activity page', async ({ page, context }) => {
  await signIn(page, '/admin/activity')
  await expect(page.getByText('Live', { exact: true })).toBeVisible()

  // Another tab adds someone; the event stream shows it without reloading.
  const other = await context.newPage()
  await other.goto('/admin/people')
  await other.getByRole('button', { name: 'Add someone' }).click()
  await other.getByPlaceholder('e.g. Sam').fill('Grandma')
  await other.getByRole('button', { name: 'Add', exact: true }).click()
  await expect(other.locator('li[data-person="Grandma"]')).toBeVisible()

  await expect(page.locator('li[data-type="person.saved"]').first()).toContainText('Added Grandma')
})

test('only a signed-in admin may change the house', async ({ request }) => {
  const people: { id: number; name: string }[] = await (await request.get('/api/v1/people')).json()
  const id = (name: string) => String(people.find((p) => p.name === name)!.id)
  const level = { kind: 'level', name: 'Attic' }
  const asRobin = await request.post('/api/v1/places', {
    data: level,
    headers: { 'X-Hearth-Client': 'e2e', 'X-Hearth-Person': id('Robin') },
  })
  expect(asRobin.status()).toBe(403)
  expect((await asRobin.json()).error.code).toBe('not_admin')
  const nobody = await request.post('/api/v1/places', { data: level, headers: { 'X-Hearth-Client': 'e2e' } })
  expect(nobody.status()).toBe(401)
  expect((await nobody.json()).error.code).toBe('signin')
})

test('the virtual house is a device screen: no sign-in, no picker', async ({ page }) => {
  await page.goto('/virtual')
  await expect(page.getByRole('heading', { name: 'Virtual house' })).toBeVisible()
  await expect(page.getByRole('dialog')).toHaveCount(0)
})
