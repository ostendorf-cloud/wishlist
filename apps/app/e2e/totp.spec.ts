// SPDX-License-Identifier: Apache-2.0

import { expect, expectAccessible, expectNoSidewaysScroll, signUp, test } from './fixtures'

// The mock API accepts the code 123456 once, and hands out the recovery codes mockc-00000 to mockc-00009.

async function turnOn(page: import('@playwright/test').Page) {
  await page.getByRole('link', { name: 'Settings' }).click()
  await expect(page.getByRole('heading', { name: 'Settings' })).toBeVisible()
  await page.getByRole('button', { name: 'Turn on' }).click()
  await expect(page.getByRole('img', { name: 'QR code for your authenticator app' })).toBeVisible()
  await expect(page.getByText('JBSW Y3DP EHPK 3PXP')).toBeVisible()
}

test.describe('second factor', () => {
  test.use({ allowStatuses: [401] })

  test('turn on, sign in with a code and with a recovery code, turn off', async ({ page }) => {
    await signUp(page)
    await turnOn(page)
    await expectAccessible(page)
    await expectNoSidewaysScroll(page)

    await page.getByLabel('Code from the app').fill('123 456')
    await page.getByRole('button', { name: 'Confirm and turn on' }).click()
    await expect(page.getByRole('heading', { name: 'Your recovery codes' })).toBeVisible()
    await expect(page.getByTestId('recovery-codes').getByRole('listitem')).toHaveCount(10)
    await expectAccessible(page)
    await expectNoSidewaysScroll(page)
    await page.getByRole('button', { name: 'I saved the codes' }).click()
    await expect(page.getByText('The second factor is on.')).toBeVisible()

    // Sign in again: the password first, then the code.
    await page.getByRole('button', { name: 'Sign out' }).click()
    await page.getByLabel('Email address').fill('ada@example.com')
    await page.getByLabel('Password').fill('correct horse battery')
    await page.getByRole('button', { name: 'Sign in' }).click()
    await expect(page.getByLabel('Code', { exact: true })).toBeVisible()
    await expectAccessible(page)
    await expectNoSidewaysScroll(page)

    // A wrong code shows the error and empties the field.
    await page.getByLabel('Code', { exact: true }).fill('000000')
    await page.getByRole('button', { name: 'Sign in' }).click()
    await expect(page.getByRole('alert')).toContainText('wrong or was used already')
    await expect(page.getByLabel('Code', { exact: true })).toHaveValue('')
    await page.getByLabel('Code', { exact: true }).fill('123456')
    await page.getByRole('button', { name: 'Sign in' }).click()
    await expect(page.getByRole('heading', { name: 'Your lists' })).toBeVisible()

    // The same code is refused a second time, and a recovery code works.
    await page.getByRole('button', { name: 'Sign out' }).click()
    await page.getByLabel('Email address').fill('ada@example.com')
    await page.getByLabel('Password').fill('correct horse battery')
    await page.getByRole('button', { name: 'Sign in' }).click()
    await page.getByLabel('Code', { exact: true }).fill('123456')
    await page.getByRole('button', { name: 'Sign in' }).click()
    await expect(page.getByRole('alert')).toContainText('wrong or was used already')
    await page.getByRole('button', { name: 'Use a recovery code' }).click()
    await page.getByLabel('Recovery code').fill('mockc-00003')
    await page.getByRole('button', { name: 'Sign in' }).click()
    await expect(page.getByRole('heading', { name: 'Your lists' })).toBeVisible()

    // Turn it off with the password and another recovery code.
    await page.getByRole('link', { name: 'Settings' }).click()
    await page.getByRole('button', { name: 'Turn off', exact: true }).click()
    await expect(page.getByLabel('Password')).toBeVisible()
    await expectAccessible(page)
    await page.getByLabel('Password').fill('wrong password here')
    await page.getByRole('button', { name: 'Use a recovery code' }).click()
    await page.getByLabel('Recovery code').fill('mockc-00004')
    await page.getByRole('button', { name: 'Turn off second factor' }).click()
    // A wrong password does not sign the person out.
    await expect(page.getByRole('alert')).toBeVisible()
    await page.getByLabel('Password').fill('correct horse battery')
    await page.getByLabel('Recovery code').fill('mockc-00004')
    await page.getByRole('button', { name: 'Turn off second factor' }).click()
    await expect(page.getByRole('button', { name: 'Turn on' })).toBeVisible()
  })

  test('back returns to the first step', async ({ page }) => {
    await signUp(page)
    await turnOn(page)
    await page.getByLabel('Code from the app').fill('123456')
    await page.getByRole('button', { name: 'Confirm and turn on' }).click()
    await page.getByRole('button', { name: 'I saved the codes' }).click()
    await page.getByRole('button', { name: 'Sign out' }).click()
    await page.getByLabel('Email address').fill('ada@example.com')
    await page.getByLabel('Password').fill('correct horse battery')
    await page.getByRole('button', { name: 'Sign in' }).click()
    await page.getByRole('button', { name: 'Back' }).click()
    await expect(page.getByLabel('Password')).toHaveValue('')
    await expect(page.getByLabel('Email address')).toHaveValue('ada@example.com')
  })
})
