// SPDX-License-Identifier: Apache-2.0

import type { Page } from '@playwright/test'
import {
  apiOrigin,
  expect,
  expectAccessible,
  expectNoSidewaysScroll,
  listWithWish,
  signUp,
  test,
} from './fixtures'

// The mock API accepts the code 123456 once, and hands out the recovery codes mockc-00000 to mockc-00009.

const password = 'correct horse battery'

async function openSettings(page: Page) {
  await page.getByRole('link', { name: 'Settings' }).click()
  await expect(page.getByRole('heading', { name: 'Settings' })).toBeVisible()
}

/** The button of the card that opens the form, and then the button that submits it. */
const deleteButton = (page: Page) => page.getByRole('button', { name: 'Delete account', exact: true })

const dialog = (page: Page) => page.getByRole('alertdialog')

/** Counts the requests that would delete the account. */
function countDeletions(page: Page): () => number {
  let sent = 0
  page.on('request', (request) => {
    if (request.method() === 'POST' && request.url().endsWith('/me/delete')) sent++
  })
  return () => sent
}

test.describe('delete account', () => {
  // A wrong password answers 401, a wrong email address 400.
  test.use({ allowStatuses: [400, 401] })

  test('with a password', async ({ page }) => {
    const sent = countDeletions(page)
    await signUp(page)
    await openSettings(page)

    // What is lost is on the page before the first click.
    await expect(page.getByText('Deletes your account ada@example.com at once and for good.')).toBeVisible()
    await expect(page.getByText('Your guest links stop working.')).toBeVisible()

    await deleteButton(page).click()
    await deleteButton(page).click()
    await expect(page.getByText('This field is required.')).toBeVisible()
    await expect(dialog(page)).toBeHidden()

    await page.getByLabel('Password').fill('wrong password here')
    await deleteButton(page).click()
    await dialog(page).getByRole('button', { name: 'Cancel' }).click()
    await expect(dialog(page)).toBeHidden()
    expect(sent()).toBe(0)

    await deleteButton(page).click()
    await dialog(page).getByRole('button', { name: 'Delete for good' }).click()
    // A wrong password does not sign the person out.
    await expect(page.getByRole('alert')).toBeVisible()
    await expect(page.getByRole('heading', { name: 'Settings' })).toBeVisible()
    await expect(page.getByLabel('Password')).toHaveValue('')

    await page.getByLabel('Password').fill(password)
    await deleteButton(page).click()
    await dialog(page).getByRole('button', { name: 'Delete for good' }).click()
    await expect(page.getByRole('heading', { name: 'Sign in' })).toBeVisible()
    await expect(page.getByText('Your account is deleted')).toBeVisible()

    await page.getByLabel('Email address').fill('ada@example.com')
    await page.getByLabel('Password').fill(password)
    await page.getByRole('button', { name: 'Sign in', exact: true }).click()
    await expect(page.getByRole('alert')).toBeVisible()
  })

  test('with the second factor and a recovery code', async ({ page }) => {
    await signUp(page)
    await openSettings(page)
    await page.getByRole('button', { name: 'Turn on' }).click()
    await page.getByLabel('Code from the app').fill('123456')
    await page.getByRole('button', { name: 'Confirm and turn on' }).click()
    await page.getByRole('button', { name: 'I saved the codes' }).click()

    await deleteButton(page).click()
    await page.getByLabel('Password').fill(password)
    await page.getByRole('button', { name: 'Use a recovery code' }).click()
    await page.getByLabel('Recovery code').fill('mockc-00002')
    await deleteButton(page).click()
    await dialog(page).getByRole('button', { name: 'Delete for good' }).click()
    await expect(page.getByRole('heading', { name: 'Sign in' })).toBeVisible()
  })

  test('through the provider', async ({ page, request }) => {
    await request.post(`${apiOrigin}/__mock/oidc`)
    await page.goto('/en-US/login')
    await page.getByRole('link', { name: 'Sign in with Example ID' }).click()
    await page.getByRole('link', { name: 'New list' }).click()
    await page.getByLabel('Title').fill('Birthday')
    await page.getByRole('button', { name: 'Save' }).click()
    await expect(page.getByRole('heading', { name: 'Birthday' })).toBeVisible()
    await openSettings(page)
    await expect(page.getByText('you get a new, empty account')).toBeVisible()

    await deleteButton(page).click()
    await page.getByLabel('Email address').fill('bob@example.com')
    await deleteButton(page).click()
    await dialog(page).getByRole('button', { name: 'Delete for good' }).click()
    await expect(page.getByText('This is not the email address of your account.')).toBeVisible()

    await page.getByLabel('Email address').fill('oidc@example.com')
    await deleteButton(page).click()
    await dialog(page).getByRole('button', { name: 'Delete for good' }).click()
    await expect(page.getByText('Your account is deleted')).toBeVisible()

    await page.getByRole('link', { name: 'Sign in with Example ID' }).click()
    await expect(page.getByText('No lists yet')).toBeVisible()
  })

  test('says that sign-up is closed only while it is', async ({ page, request }) => {
    const closed = page.getByText('Sign-up is closed on this server')
    await signUp(page)
    await openSettings(page)
    await expect(deleteButton(page)).toBeVisible()
    await expect(closed).toBeHidden()

    await request.post(`${apiOrigin}/__mock/signup?mode=off`)
    await page.reload()
    await expect(closed).toBeVisible()
  })

  test('shows the same texts after a guest took a wish', async ({ page, browser }) => {
    await signUp(page)
    const link = await listWithWish(page)
    const card = page.getByTestId('delete-account')
    await openSettings(page)
    await expect(card).toContainText('Your guest links stop working.')
    const before = await card.innerText()

    const guest = await (await browser.newContext()).newPage()
    await guest.goto(link)
    await guest.getByRole('button', { name: /^Take this wish/ }).click()
    await guest
      .getByRole('button', { name: /^Take this wish/ })
      .last()
      .click()
    await expect(guest.getByText('You took 1 of this wish')).toBeVisible()
    await guest.context().close()

    await page.reload()
    await expect(card).toContainText('Your guest links stop working.')
    expect(await card.innerText()).toBe(before)
  })

  for (const { locale, settings, open, confirm } of [
    { locale: 'en-US', settings: 'Settings', open: 'Delete account', confirm: 'Delete your account?' },
    { locale: 'de-DE', settings: 'Einstellungen', open: 'Konto löschen', confirm: 'Dein Konto löschen?' },
  ]) {
    test(`is accessible in ${locale}`, async ({ page }) => {
      await signUp(page)
      await page.goto(`/${locale}/settings`)
      await expect(page.getByRole('heading', { name: settings })).toBeVisible()
      const button = page.getByRole('button', { name: open, exact: true })
      await button.click()
      await expect(page.locator('input[type="password"]')).toBeVisible()
      await expectAccessible(page)
      await expectNoSidewaysScroll(page)

      await page.locator('input[type="password"]').fill(password)
      await button.click()
      await expect(dialog(page)).toContainText(confirm)
      await expectAccessible(page)
      await expectNoSidewaysScroll(page)
    })
  }
})
