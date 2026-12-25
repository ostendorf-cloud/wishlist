// SPDX-License-Identifier: Apache-2.0

import type { Page } from '@playwright/test'
import { apiOrigin, expect, expectAccessible, expectNoSidewaysScroll, signUp, test } from './fixtures'

// The mock API accepts the code 123456 once, and hands out the recovery codes mockc-00000 to mockc-00009.

const oldPassword = 'correct horse battery'
const newPassword = 'staple battery horse'

async function openSettings(page: Page) {
  await page.getByRole('link', { name: 'Settings' }).click()
  await expect(page.getByRole('heading', { name: 'Settings' })).toBeVisible()
}

/** The button of the card that opens the form. */
const openButton = (page: Page) => page.getByRole('button', { name: 'Change password', exact: true })
const submit = (page: Page) => page.getByRole('button', { name: 'Save new password', exact: true })
const current = (page: Page) => page.getByLabel('Current password', { exact: true })
const next = (page: Page) => page.getByLabel('New password', { exact: true })
const repeated = (page: Page) => page.getByLabel('Repeat new password', { exact: true })

async function fill(page: Page, was: string, will: string, again = will) {
  await current(page).fill(was)
  await next(page).fill(will)
  await repeated(page).fill(again)
}

async function signIn(page: Page, password: string) {
  await page.getByLabel('Email address').fill('ada@example.com')
  await page.getByLabel('Password').fill(password)
  await page.getByRole('button', { name: 'Sign in', exact: true }).click()
}

test.describe('change password', () => {
  // A wrong password answers 401, a new one that is too short 400.
  test.use({ allowStatuses: [400, 401] })

  test('shows what is wrong with the input', async ({ page }) => {
    let sent = 0
    page.on('request', (request) => {
      if (request.method() === 'POST' && request.url().endsWith('/me/password')) sent++
    })
    await signUp(page)
    await openSettings(page)
    await openButton(page).click()

    await submit(page).click()
    await expect(page.getByText('This field is required.')).toHaveCount(3)
    await fill(page, oldPassword, newPassword, 'something else entirely')
    await submit(page).click()
    await expect(page.getByText('The two new passwords are not the same.')).toBeVisible()
    expect(sent).toBe(0)

    await fill(page, oldPassword, 'too short')
    await submit(page).click()
    await expect(next(page)).toHaveAttribute('aria-invalid', 'true')
    await expect(page.getByText('This text is too short.')).toBeVisible()

    await page.getByRole('button', { name: 'Cancel', exact: true }).click()
    await openButton(page).click()
    await expect(current(page)).toHaveValue('')
    await expect(next(page)).toHaveValue('')
  })

  test('with a wrong and then the right current password', async ({ page }) => {
    await signUp(page)
    await openSettings(page)
    await openButton(page).click()

    await fill(page, 'wrong password here', newPassword)
    await submit(page).click()
    // A wrong password does not sign the person out.
    await expect(page.getByRole('alert')).toContainText('The current password is wrong')
    await expect(page.getByRole('heading', { name: 'Settings' })).toBeVisible()
    await expect(current(page)).toHaveValue('')
    await expect(next(page)).toHaveValue(newPassword)

    await current(page).fill(oldPassword)
    await submit(page).click()
    await expect(page.getByText('Password changed. Your other sessions are signed out.')).toBeVisible()
    await expect(current(page)).toBeHidden()

    await page.getByRole('button', { name: 'Sign out' }).click()
    await signIn(page, oldPassword)
    await expect(page.getByRole('alert')).toBeVisible()
    await signIn(page, newPassword)
    await expect(page.getByRole('heading', { name: 'Your lists' })).toBeVisible()
  })

  test('ends the other sessions', async ({ page, browser }) => {
    await signUp(page)
    const other = await (await browser.newContext()).newPage()
    await other.goto('/en-US/login')
    await signIn(other, oldPassword)
    await expect(other.getByRole('heading', { name: 'Your lists' })).toBeVisible()

    await openSettings(page)
    await openButton(page).click()
    await fill(page, oldPassword, newPassword)
    await submit(page).click()
    await expect(page.getByText('Password changed.')).toBeVisible()

    await other.getByRole('link', { name: 'Settings' }).click()
    await other.getByRole('link', { name: 'API tokens' }).click()
    await expect(other.getByRole('heading', { name: 'Sign in' })).toBeVisible()
    await other.context().close()
  })

  test('with the second factor and a recovery code', async ({ page }) => {
    await signUp(page)
    await openSettings(page)
    await page.getByRole('button', { name: 'Turn on' }).click()
    await page.getByLabel('Code from the app').fill('123456')
    await page.getByRole('button', { name: 'Confirm and turn on' }).click()
    await page.getByRole('button', { name: 'I saved the codes' }).click()

    await openButton(page).click()
    await fill(page, oldPassword, newPassword)
    await page.getByRole('button', { name: 'Use a recovery code' }).click()
    await page.getByLabel('Recovery code').fill('mockc-00002')
    await submit(page).click()
    await expect(page.getByText('Password changed.')).toBeVisible()
  })

  test('is not offered through the provider', async ({ page, request }) => {
    await request.post(`${apiOrigin}/__mock/oidc`)
    await page.goto('/en-US/login')
    await page.getByRole('link', { name: 'Sign in with Example ID' }).click()
    await openSettings(page)
    await expect(page.getByRole('button', { name: 'Delete account', exact: true })).toBeVisible()
    await expect(page.getByText('Change password')).toHaveCount(0)
  })

  test('says that API tokens stay valid and links to them', async ({ page }) => {
    await signUp(page)
    await openSettings(page)
    await openButton(page).click()
    await expect(page.getByText('Your API tokens stay valid.')).toBeVisible()
    await page.getByRole('link', { name: 'Go to API tokens' }).click()
    await expect(page).toHaveURL(/\/en-US\/tokens$/)
    await expect(page.getByRole('heading', { name: 'API tokens', level: 1 })).toBeVisible()
  })

  for (const { locale, settings, open, save } of [
    { locale: 'en-US', settings: 'Settings', open: 'Change password', save: 'Save new password' },
    { locale: 'de-DE', settings: 'Einstellungen', open: 'Passwort ändern', save: 'Neues Passwort speichern' },
  ]) {
    test(`is accessible in ${locale}`, async ({ page }) => {
      await signUp(page)
      await page.goto(`/${locale}/settings`)
      await expect(page.getByRole('heading', { name: settings })).toBeVisible()
      await page.getByRole('button', { name: open, exact: true }).click()
      await expect(page.getByRole('button', { name: save, exact: true })).toBeVisible()
      await expectAccessible(page)
      await expectNoSidewaysScroll(page)
      // With the errors at the fields. Sent with the keyboard: the errors move the button away from under
      // a pointer, which cancels its transition while the check waits for it.
      await page.locator('input[type="password"]').first().press('Enter')
      await expect(page.locator('[aria-invalid="true"]')).toHaveCount(3)
      await expectAccessible(page)
      await expectNoSidewaysScroll(page)
    })
  }
})
