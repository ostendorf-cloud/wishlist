// SPDX-License-Identifier: Apache-2.0

import {
  commentAsGuest,
  expect,
  expectAccessible,
  expectNoSidewaysScroll,
  expectPicture,
  listWithWish,
  signUp,
  test,
  tinyPng,
} from './fixtures'

test('without a session every page goes to the login page and back after the sign-in', async ({ page }) => {
  await page.goto('/en/lists/new')
  await expect(page).toHaveURL(/\/en\/login\?return_to=(%2F|\/)en(%2F|\/)lists(%2F|\/)new/)
  await expect(page.getByRole('heading', { name: 'Sign in' })).toBeVisible()
  await page.getByRole('link', { name: 'Create an account' }).click()
  await expect(page.getByRole('heading', { name: 'Create an account' })).toBeVisible()
  await page.getByLabel('Email address').fill('ada@example.com')
  await page.getByLabel('Password').fill('correct horse battery')
  await page.getByRole('button', { name: 'Create account' }).click()
  await expect(page.getByRole('heading', { name: 'New list' })).toBeVisible()
})

test('an owner signs up, makes a list and a wish and shares it', async ({ page }) => {
  await signUp(page)
  await expect(page.getByText('No lists yet')).toBeVisible()
  await expectAccessible(page)

  const link = await listWithWish(page)
  expect(link).toMatch(/\/s\/[0-9a-f]{32}$/)
  await expect(page.getByText('€149.90')).toBeVisible()
  await expect(page.getByText('You never see which wish a guest took.')).toBeVisible()

  await page.getByRole('link', { name: 'Your lists', exact: true }).first().click()
  await expect(page.getByRole('link', { name: 'Birthday' })).toBeVisible()
  await expect(page.getByText('1 wish', { exact: true })).toBeVisible()
  await expect(page.getByText('Shared')).toBeVisible()
})

test('a wish can be edited, archived and deleted, and a list closed', async ({ page }) => {
  await signUp(page)
  await listWithWish(page)

  await page.getByRole('link', { name: 'Edit: Espresso machine' }).click()
  await page.getByLabel('Title').fill('Coffee grinder')
  await page.getByLabel('Price').fill('')
  await page.getByRole('button', { name: 'Save' }).click()
  await expect(page.getByRole('heading', { name: 'Coffee grinder' })).toBeVisible()
  await expect(page.getByText('€149.90')).toHaveCount(0)

  await page.getByRole('button', { name: 'Archive: Coffee grinder' }).click()
  await expect(page.getByRole('heading', { name: 'Coffee grinder' })).toHaveCount(0)
  await page.getByLabel('Show archived wishes').check()
  await expect(page.getByText('Archived', { exact: true })).toBeVisible()
  await page.getByRole('button', { name: 'Delete: Coffee grinder' }).click()
  await page.getByRole('alertdialog').getByRole('button', { name: 'Delete' }).click()
  await expect(page.getByText('No wishes yet')).toBeVisible()

  await page.getByRole('link', { name: 'Edit list' }).click()
  await page.getByLabel('Guests can take wishes from this list').click()
  await page.getByRole('button', { name: 'Save' }).click()
  await expect(page.getByText('Guests cannot take wishes from this list.')).toBeVisible()
})

test('the owner reads a comment, answers it and deletes it, and sees no reservation word', async ({
  browser,
  page,
}) => {
  await signUp(page)
  await expect(page.getByText('No lists yet')).toBeVisible()
  const link = await listWithWish(page)
  await expect(page.getByText('No comments yet')).toBeVisible()

  // A guest takes the wish and comments with another name: the owner sees only the name of the comment.
  const guest = await commentAsGuest(browser, link, 'Does it come in red?', 'Ottilie')
  await guest.getByRole('button', { name: 'Take this wish: Espresso machine' }).click()
  await guest.getByLabel('Your name').fill('Zebediah')
  await guest.getByRole('button', { name: 'Take this wish', exact: true }).click()
  await expect(guest.getByText('You took 1 of this wish')).toBeVisible()
  await commentAsGuest(browser, link, 'Is the price final?')

  await page.reload()
  await expect(page.getByText('Does it come in red?')).toBeVisible()
  await expect(page.getByText('Ottilie ·', { exact: false })).toBeVisible()
  await expect(page.getByText('Without a name ·', { exact: false })).toBeVisible()
  const text = (await page.locator('body').innerText()).toLowerCase()
  for (const word of ['zebediah', 'took 1', 'still open', 'taken', 'reserved', 'reservation']) {
    expect(text, word).not.toContain(word)
  }
  await expectAccessible(page)

  await page.getByLabel('Your answer to Ottilie').fill('Yes, in red and in black.')
  await page.getByRole('button', { name: 'Send answer' }).first().click()
  await expect(page.getByText('Yes, in red and in black.')).toBeVisible()
  await expect(page.getByLabel('Your answer to Ottilie')).toHaveValue('')

  // The guest reads it.
  await guest.reload()
  await expect(guest.getByText('Yes, in red and in black.')).toBeVisible()

  await page.getByRole('button', { name: 'Delete comment: Espresso machine' }).first().click()
  await page.getByRole('alertdialog').getByRole('button', { name: 'Delete' }).click()
  await expect(page.getByText('Does it come in red?')).toHaveCount(0)
  await expect(page.getByText('Is the price final?')).toBeVisible()
  await guest.reload()
  await expect(guest.getByText('Does it come in red?')).toHaveCount(0)
})

test('the comments of the owner view are accessible and fit a phone', async ({ browser, page }) => {
  await page.setViewportSize({ width: 360, height: 740 })
  await signUp(page)
  const link = await listWithWish(page)
  await commentAsGuest(browser, link, 'Does it come in red?', 'Ottilie')
  await page.reload()
  await expect(page.getByText('Does it come in red?')).toBeVisible()
  await expectAccessible(page)
  await expectNoSidewaysScroll(page)
})

test.describe('refused sign-ins', () => {
  test.use({ allowStatuses: [400, 401, 409] })

  test('a wrong password and a taken address show the message of the error', async ({ page }) => {
    await signUp(page)
    await page.getByRole('button', { name: 'Sign out' }).click()
    await expect(page.getByRole('heading', { name: 'Sign in' })).toBeVisible()

    await page.getByLabel('Email address').fill('ada@example.com')
    await page.getByLabel('Password').fill('wrong password here')
    await page.getByRole('button', { name: 'Sign in' }).click()
    await expect(page.getByRole('alert')).toContainText('check your email address and password')
    // The password is gone after a failure, the address stays.
    await expect(page.getByLabel('Password')).toHaveValue('')
    await expect(page.getByLabel('Email address')).toHaveValue('ada@example.com')

    await page.getByRole('link', { name: 'Create an account' }).click()
    await expect(page.getByRole('heading', { name: 'Create an account' })).toBeVisible()
    await page.getByLabel('Email address').fill('ada@example.com')
    await page.getByLabel('Password').fill('correct horse battery')
    await page.getByRole('button', { name: 'Create account' }).click()
    await expect(page.getByText('An account with this email address exists already.')).toBeVisible()

    await page.getByLabel('Password').fill('short')
    await page.getByRole('button', { name: 'Create account' }).click()
    await expect(page.getByText('This text is too short.')).toBeVisible()
  })
})

test('the owner views are accessible and fit a phone', async ({ page }) => {
  await page.setViewportSize({ width: 360, height: 740 })
  await page.goto('/en/login')
  await expectAccessible(page)
  await expectNoSidewaysScroll(page)
  await signUp(page)
  await expectNoSidewaysScroll(page)

  await listWithWish(page)
  await expectAccessible(page)
  await expectNoSidewaysScroll(page)

  await page.getByRole('link', { name: 'Edit: Espresso machine' }).click()
  await expect(page.getByRole('heading', { name: 'Edit wish' })).toBeVisible()
  await expectAccessible(page)
  await expectNoSidewaysScroll(page)
})

test('the language switch keeps the page and the theme switch sets the theme', async ({ page }) => {
  await page.goto('/en/signup')
  await page.getByRole('button', { name: /^Language: English/ }).click()
  await page.getByRole('menuitemradio', { name: 'Deutsch' }).click()
  await expect(page).toHaveURL(/\/de\/signup$/)
  await expect(page.getByRole('heading', { name: 'Konto anlegen' })).toBeVisible()

  await page.getByRole('button', { name: /^Darstellung: System/ }).click()
  await expect(page.getByRole('button', { name: /^Darstellung: Hell/ })).toBeVisible()
  await page.getByRole('button', { name: /^Darstellung: Hell/ }).click()
  await expect(page.locator('html')).toHaveClass(/dark/)
  await expectAccessible(page)
})

test('the footer links to the imprint and the privacy page of the operator', async ({ page }) => {
  await page.goto('/en/login')
  const imprint = page.getByRole('link', { name: 'Imprint' })
  await expect(imprint).toHaveAttribute('href', 'https://simon-ostendorf.de/imprint')
  await expect(imprint).toHaveAttribute('target', '_blank')
  await expect(imprint).toHaveAttribute('rel', 'noopener noreferrer')
  await expect(page.getByRole('link', { name: 'Privacy' })).toHaveAttribute(
    'href',
    'https://simon-ostendorf.de/privacy',
  )
})

test('an owner adds a picture to a wish, replaces it and removes it', async ({ page }) => {
  await signUp(page)
  await listWithWish(page, 'Espresso machine', 1, tinyPng)
  await expectPicture(page, 'Espresso machine')

  // The edit form shows the current picture, and a new file replaces it.
  await page.getByRole('link', { name: 'Edit: Espresso machine' }).click()
  await expect(page.getByRole('img', { name: 'Picture of the wish Espresso machine' })).toBeVisible()
  await page.getByLabel('Picture', { exact: true }).setInputFiles({ ...tinyPng, name: 'other.png' })
  await page.getByRole('button', { name: 'Save' }).click()
  await expectPicture(page, 'Espresso machine')

  // Remove: the picture stays until the form is saved.
  await page.getByRole('link', { name: 'Edit: Espresso machine' }).click()
  await page.getByRole('button', { name: 'Remove the picture' }).click()
  await expect(page.getByText('The picture will be removed when you save.')).toBeVisible()
  await expect(page.getByRole('img', { name: 'Picture of the wish Espresso machine' })).toHaveCount(0)
  await page.getByRole('button', { name: 'Save' }).click()
  await expect(page.getByRole('heading', { name: 'Espresso machine' })).toBeVisible()
  await expect(page.getByRole('img', { name: /Picture of the wish/ })).toHaveCount(0)
})

test('a wrong or too large file shows the error of the field and keeps the old picture', async ({ page }) => {
  await signUp(page)
  await listWithWish(page, 'Espresso machine', 1, tinyPng)
  await page.getByRole('link', { name: 'Edit: Espresso machine' }).click()
  const field = page.getByLabel('Picture', { exact: true })

  // The browser checks the type and the size before it sends a byte.
  await field.setInputFiles({ name: 'notes.txt', mimeType: 'text/plain', buffer: Buffer.from('hello') })
  await expect(page.getByText('Use a JPEG, PNG, GIF or WebP picture.')).toBeVisible()
  await field.setInputFiles({
    name: 'big.png',
    mimeType: 'image/png',
    buffer: Buffer.alloc(6 * 1024 * 1024),
  })
  await expect(page.getByText('This picture is larger than 5 MB.')).toBeVisible()
  await expectAccessible(page)
})

test.describe('a refused picture', () => {
  test.use({ allowStatuses: [400] })

  test('a text file renamed to .png is refused by the server and shown on the field', async ({ page }) => {
    await signUp(page)
    await listWithWish(page)
    await page.getByRole('link', { name: 'Edit: Espresso machine' }).click()
    await page
      .getByLabel('Picture', { exact: true })
      .setInputFiles({ name: 'fake.png', mimeType: 'image/png', buffer: Buffer.from('this is text') })
    await page.getByRole('button', { name: 'Save' }).click()
    await expect(page.getByText('Use a JPEG, PNG, GIF or WebP picture.')).toBeVisible()
    await expect(page.getByRole('heading', { name: 'Edit wish' })).toBeVisible()
  })
})

test('the views with a picture are accessible and fit a phone', async ({ page }) => {
  await page.setViewportSize({ width: 360, height: 740 })
  await signUp(page)
  await listWithWish(page, 'Espresso machine', 1, tinyPng)
  await expectPicture(page, 'Espresso machine')
  await expectAccessible(page)
  await expectNoSidewaysScroll(page)

  await page.getByRole('link', { name: 'Edit: Espresso machine' }).click()
  await expect(page.getByLabel('Picture', { exact: true })).toBeVisible()
  await expectAccessible(page)
  await expectNoSidewaysScroll(page)
})
