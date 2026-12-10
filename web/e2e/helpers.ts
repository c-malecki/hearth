// Shared steps for the end-to-end tests.
import { expect, type Page } from '@playwright/test'

/** Open a page as one of the demo people (Sam, Robin, Kid A, Kid B): pick them in the picker. */
export async function openAs(page: Page, path: string, who = 'Sam') {
  await page.goto(path)
  const picker = page.getByRole('dialog').filter({ hasText: "Who's using this?" })
  await expect(picker).toBeVisible()
  await picker.getByRole('button', { name: new RegExp(`^${who}`) }).click()
  await expect(picker).toBeHidden()
}
