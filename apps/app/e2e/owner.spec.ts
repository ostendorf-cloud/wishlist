// SPDX-License-Identifier: Apache-2.0

import {
  apiOrigin,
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
  await page.goto('/en-US/lists/new')
  await expect(page).toHaveURL(/\/en-US\/login\?return_to=(%2F|\/)en-US(%2F|\/)lists(%2F|\/)new/)
  await expect(page.getByRole('heading', { name: 'Sign in' })).toBeVisible()
  await page.getByRole('link', { name: 'Create an account' }).click()
  await expect(page.getByRole('heading', { name: 'Create an account' })).toBeVisible()
  await page.getByLabel('Email address').fill('ada@example.com')
  await page.getByLabel('Password').fill('correct horse battery')
  await page.getByRole('button', { name: 'Create account' }).click()
  await expect(page.getByRole('heading', { name: 'New list' })).toBeVisible()
})

test('the login page offers the provider only when the operator set one up', async ({ page, request }) => {
  await page.goto('/en-US/login')
  await expect(page.getByRole('heading', { name: 'Sign in' })).toBeVisible()
  await expect(page.getByRole('link', { name: /Sign in with/ })).toHaveCount(0)

  await request.post(`${apiOrigin}/__mock/oidc?mode=on`)
  await page.goto('/de-DE/login')
  const link = page.getByRole('link', { name: 'Mit Example ID anmelden' })
  await expect(link).toHaveAttribute('href', `${apiOrigin}/api/auth/oidc/login?locale=de-DE`)
  await expectAccessible(page)
  await expectNoSidewaysScroll(page)
})

test('an owner signs in through the provider and lands on the lists', async ({ page, request }) => {
  await request.post(`${apiOrigin}/__mock/oidc?mode=on`)
  await page.goto('/en-US/login')
  await page.getByRole('link', { name: 'Sign in with Example ID' }).click()
  await expect(page).toHaveURL(/\/en-US\/$/)
  await expect(page.getByRole('heading', { name: 'Your lists' })).toBeVisible()
})

test('an owner who signs in only through the provider gets no second factor to turn on', async ({
  page,
  request,
}) => {
  await request.post(`${apiOrigin}/__mock/oidc?mode=on`)
  await page.goto('/en-US/login')
  await page.getByRole('link', { name: 'Sign in with Example ID' }).click()
  await expect(page.getByRole('heading', { name: 'Your lists' })).toBeVisible()
  await page.goto('/en-US/settings')
  await expect(page.getByText('A second factor here would guard a password login')).toBeVisible()
  await expect(page.getByRole('button', { name: 'Turn on' })).toHaveCount(0)
})

test('a sign-in the provider could not finish shows a notice and clears the query', async ({
  page,
  request,
}) => {
  await request.post(`${apiOrigin}/__mock/oidc?mode=fail`)
  await page.goto('/en-US/login')
  await page.getByRole('link', { name: 'Sign in with Example ID' }).click()
  await expect(page.getByRole('alert')).toContainText('did not work')
  await expect(page).toHaveURL(/\/en-US\/login$/)
  await expectAccessible(page)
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

test.describe('fill from a link', () => {
  test.use({ allowStatuses: [422] })

  test('a wish is filled from a shop link and shows its picture to the owner and a guest', async ({
    page,
    browser,
  }) => {
    await signUp(page)
    await page.getByRole('link', { name: 'New list' }).click()
    await page.getByLabel('Title').fill('Birthday')
    await page.getByRole('button', { name: 'Save' }).click()
    await expect(page.getByRole('heading', { name: 'Birthday' })).toBeVisible()
    await page.getByRole('link', { name: 'Add wish' }).click()

    // A link the server cannot read shows the message and keeps the form.
    await page.getByLabel('Product link').fill('https://127.0.0.1/')
    await page.getByRole('button', { name: 'Fill from link' }).click()
    await expect(page.getByRole('alert')).toContainText('could not be read')
    await expect(page.getByLabel('Title', { exact: true })).toHaveValue('')

    // A readable link fills the fields. What the owner typed is replaced only after a question.
    await page.getByLabel('Title', { exact: true }).fill('My own title')
    await page.getByLabel('Product link').fill('https://shop.example/p/1')
    await page.getByRole('button', { name: 'Fill from link' }).click()
    const dialog = page.getByRole('alertdialog')
    await expect(dialog).toBeVisible()
    // Canceling leaves the fields and the picture as they were.
    await dialog.getByRole('button', { name: 'Cancel' }).click()
    await expect(dialog).toBeHidden()
    await expect(page.getByLabel('Title', { exact: true })).toHaveValue('My own title')
    await expect(page.locator('form img')).toHaveCount(0)
    await page.getByRole('button', { name: 'Fill from link' }).click()
    await expect(dialog).toBeVisible()
    await dialog.getByRole('button', { name: 'Replace' }).click()
    await expect(page.getByLabel('Title', { exact: true })).toHaveValue('Espresso machine')
    await expect(page.getByLabel('Shop')).toHaveValue('Example Shop')
    await expect(page.getByLabel('Price')).toHaveValue('149.90')
    await expect(page.getByLabel('Currency')).toHaveValue('EUR')
    await expect(page.getByLabel('Link', { exact: true })).toHaveValue('https://shop.example/p/1')
    await expect(page.getByText('The fields are filled from the link')).toBeVisible()
    await expectAccessible(page)
    await expect(page.locator('form img')).toHaveCount(1)
    await expect(page.locator('form img')).toHaveJSProperty('complete', true)

    await page.getByRole('button', { name: 'Save' }).click()
    await expect(page.getByRole('heading', { name: 'Espresso machine' })).toBeVisible()
    const picture = page.locator('img[src*="/api/images/"]')
    await expect(picture).toHaveCount(1)
    await expect.poll(() => picture.evaluate((img: HTMLImageElement) => img.naturalWidth)).toBeGreaterThan(0)

    // The picture can be removed on edit.
    await page.getByRole('link', { name: 'Edit: Espresso machine' }).click()
    await page.getByRole('button', { name: 'Remove picture' }).click()
    await page.getByRole('button', { name: 'Save' }).click()
    await expect(page.getByRole('heading', { name: 'Espresso machine' })).toBeVisible()
    await expect(page.locator('img[src*="/api/images/"]')).toHaveCount(0)

    // A guest sees the picture of a wish that has one.
    await page.getByRole('link', { name: 'Edit: Espresso machine' }).click()
    await page.getByLabel('Product link').fill('https://shop.example/p/1')
    await page.getByRole('button', { name: 'Fill from link' }).click()
    await expect(page.locator('form img')).toHaveCount(1)
    await page.getByRole('button', { name: 'Save' }).click()
    await page.getByRole('button', { name: 'Create guest link' }).click()
    const link = await page.getByLabel('Guest link', { exact: true }).inputValue()
    const guestContext = await browser.newContext()
    const guest = await guestContext.newPage()
    await guest.goto(link)
    const shared = guest.locator('img[src*="/images/"]')
    await expect(shared).toHaveCount(1)
    await expect.poll(() => shared.evaluate((img: HTMLImageElement) => img.naturalWidth)).toBeGreaterThan(0)
    await guestContext.close()
  })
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
  await page.goto('/en-US/login')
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

test('an owner creates a token, sees it once and revokes it', async ({ page, context }) => {
  await context.grantPermissions(['clipboard-read', 'clipboard-write'])
  await signUp(page)
  await page.getByRole('link', { name: 'API tokens' }).click()
  await expect(page.getByRole('heading', { name: 'API tokens' })).toBeVisible()
  await expect(page.getByText('No tokens yet')).toBeVisible()
  await expect(page.getByText('No refused calls')).toBeVisible()
  await expectAccessible(page)

  await page.getByLabel('Name').fill('Notes assistant')
  await page.getByLabel('Access').selectOption('write')
  await page.getByRole('button', { name: 'Create token' }).click()

  const panel = page.getByRole('region', { name: 'Your new token' })
  await expect(panel).toBeVisible()
  const secret = await panel.getByLabel('Token', { exact: true }).inputValue()
  expect(secret).toMatch(/^wl_[0-9a-f]{32}$/)
  await expect(panel.getByLabel('Endpoint')).toHaveValue(/\/api\/mcp$/)
  await panel.getByRole('button', { name: 'Copy token' }).click()
  await expect(page.getByText('Token copied')).toBeVisible()
  await expect(page.getByText('Never used')).toBeVisible()
  await expect(page.getByRole('listitem').filter({ hasText: 'Notes assistant' })).toContainText(
    'Read and write',
  )
  await expectAccessible(page)

  // The token is shown once: when the panel is closed or the page is opened again, it is gone.
  await panel.getByRole('button', { name: 'Done' }).click()
  await expect(panel).toHaveCount(0)
  await page.reload()
  await expect(page.getByText('Notes assistant')).toBeVisible()
  await expect(page.locator(`input[value="${secret}"]`)).toHaveCount(0)
  await expect(page.getByText(secret)).toHaveCount(0)

  await page.getByRole('button', { name: 'Revoke: Notes assistant' }).click()
  await page.getByRole('alertdialog').getByRole('button', { name: 'Revoke' }).click()
  await expect(page.getByText('Token revoked')).toBeVisible()
  await expect(page.getByText('No tokens yet')).toBeVisible()
})

test.describe('refused token input', () => {
  test.use({ allowStatuses: [400] })

  test('a token needs a name', async ({ page }) => {
    await signUp(page)
    await page.getByRole('link', { name: 'API tokens' }).click()
    await page.getByRole('button', { name: 'Create token' }).click()
    await expect(page.getByText('This field is required.')).toBeVisible()
  })
})

test('the refused calls of a token are listed', async ({ page, request }) => {
  await page.setViewportSize({ width: 360, height: 740 })
  await signUp(page)
  await page.getByRole('link', { name: 'API tokens' }).click()
  await expect(page.getByText('No refused calls')).toBeVisible()

  await request.post(`${apiOrigin}/__mock/refusals`, {
    data: { token_name: 'Notes assistant', tool: 'create_wish', reason: 'scope' },
  })
  await page.reload()
  await expect(page.getByText('create_wish')).toBeVisible()
  await expect(page.getByText('with Notes assistant')).toBeVisible()
  await expect(page.getByText('The token is read only.')).toBeVisible()
  await expect(page.getByText('No refused calls')).toHaveCount(0)
  await expectAccessible(page)
  await expectNoSidewaysScroll(page)
})

test('the language switch keeps the page and the theme switch sets the theme', async ({ page }) => {
  await page.goto('/en-US/signup')
  await page.getByRole('button', { name: /^Language: English/ }).click()
  await page.getByRole('menuitemradio', { name: 'Deutsch' }).click()
  await expect(page).toHaveURL(/\/de-DE\/signup$/)
  await expect(page.getByRole('heading', { name: 'Konto anlegen' })).toBeVisible()

  await page.getByRole('button', { name: 'Darstellung' }).click()
  await expect(page.getByRole('menuitemradio', { name: 'System' })).toBeChecked()
  await page.getByRole('menuitemradio', { name: 'Dunkel' }).click()
  await expect(page.locator('html')).toHaveClass(/dark/)
  await expectAccessible(page)
})

test.describe('the language without a language in the address', () => {
  // The token of the guest link is made up, so the guest page gets a 404 from the API.
  test.use({ allowStatuses: [404] })

  test('a choice of language is stored without a cookie, and / and a bare guest link follow it', async ({
    page,
    context,
  }) => {
    await page.goto('/en-US/signup')
    await page.getByRole('button', { name: /^Language: English/ }).click()
    await page.getByRole('menuitemradio', { name: 'Deutsch' }).click()
    await expect(page).toHaveURL(/\/de-DE\/signup$/)
    expect(await page.evaluate(() => localStorage.getItem('ui-locale'))).toBe('de-DE')
    expect((await context.cookies()).map((cookie) => cookie.name)).not.toContain('wishlist_locale')

    // The browser of the test is English, so German comes from the stored choice.
    await page.goto('/')
    await expect(page).toHaveURL(/\/de-DE\/login/)
    await page.goto('/s/not-a-token')
    await expect(page).toHaveURL(/\/de-DE\/s\/not-a-token$/)
  })

  for (const [language, target] of [
    ['de-AT', 'de-DE'],
    ['fr-FR', 'en-US'],
  ] as const) {
    test.describe(`a browser in ${language}`, () => {
      test.use({ locale: language })

      test(`gets ${target} for / and for a bare guest link`, async ({ page, context }) => {
        await page.goto('/?from=a#top')
        await expect(page).toHaveURL(new RegExp(`/${target}/login`))
        await page.goto('/s/not-a-token')
        await expect(page).toHaveURL(new RegExp(`/${target}/s/not-a-token$`))
        expect(await page.evaluate(() => localStorage.getItem('ui-locale'))).toBeNull()
        expect((await context.cookies()).map((cookie) => cookie.name)).not.toContain('wishlist_locale')
      })
    })
  }
})

test('the footer links to the imprint and the privacy page of the operator', async ({ page }) => {
  await page.goto('/en-US/login')
  const imprint = page.getByRole('link', { name: 'Imprint' })
  await expect(imprint).toHaveAttribute('href', 'https://example.com/imprint')
  await expect(imprint).toHaveAttribute('target', '_blank')
  await expect(imprint).toHaveAttribute('rel', 'noopener noreferrer')
  await expect(page.getByRole('link', { name: 'Privacy' })).toHaveAttribute(
    'href',
    'https://example.com/privacy',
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

test.describe('with sign-up closed', () => {
  // The page is named so that it is set up first: its set-up resets the mock.
  test.beforeEach(async ({ page, request }) => {
    expect(page.url()).toBe('about:blank')
    await request.post(`${apiOrigin}/__mock/signup?mode=off`)
  })

  test('the login page offers no sign-up and passes axe', async ({ page }) => {
    const asked = page.waitForResponse((response) => response.url().endsWith('/api/auth/signup'))
    await page.goto('/en-US/login')
    await asked
    await expect(page.getByRole('button', { name: 'Sign in' })).toBeVisible()
    await expect(page.getByRole('link', { name: 'Create an account' })).toHaveCount(0)
    await expectAccessible(page)
  })

  test('the address of the sign-up leads to the login page of the same language', async ({ page }) => {
    // Notes a password field for a new account, should one ever reach the page.
    await page.addInitScript(() => {
      new MutationObserver(() => {
        if (document.querySelector('input[autocomplete="new-password"]'))
          sessionStorage.setItem('form', 'shown')
      }).observe(document, { childList: true, subtree: true })
    })
    await page.goto('/de-DE/signup?return_to=/de-DE/settings')
    await expect(page).toHaveURL(/\/de-DE\/login\?return_to=(%2F|\/)de-DE(%2F|\/)settings$/)
    await expect(page.getByRole('heading', { name: 'Anmelden' })).toBeVisible()
    expect(await page.evaluate(() => sessionStorage.getItem('form'))).toBeNull()

    await page.goto('/en-US/signup')
    await expect(page).toHaveURL(/\/en-US\/login$/)
    await expect(page.getByRole('heading', { name: 'Sign in' })).toBeVisible()
  })
})

const headers = [
  { locale: 'en-US', links: ['Your lists', 'Settings', 'API tokens'], signOut: 'Sign out' },
  { locale: 'de-DE', links: ['Deine Listen', 'Einstellungen', 'API-Token'], signOut: 'Abmelden' },
]
for (const { locale, links, signOut } of headers) {
  test(`the header has two rows on a phone in ${locale}`, async ({ page }) => {
    await page.setViewportSize({ width: 360, height: 740 })
    await signUp(page)
    await page.goto(`/${locale}/`)
    const header = page.getByRole('banner')
    const middle = async (name: string, role: 'link' | 'button' = 'link') => {
      const box = await header.getByRole(role, { name, exact: true }).boundingBox()
      expect(box, name).not.toBeNull()
      return Math.round(box!.y + box!.height / 2)
    }
    const second = await Promise.all(links.map((name) => middle(name)))
    expect(new Set(second).size, `links at ${second.join(', ')}`).toBe(1)
    const first = await middle(signOut, 'button')
    const name = await header.getByRole('link').first().boundingBox()
    expect(Math.abs(Math.round(name!.y + name!.height / 2) - first)).toBeLessThanOrEqual(2)
    expect(second[0]).toBeGreaterThan(first)
    await expectNoSidewaysScroll(page)
  })
}

test.describe('an unknown address', () => {
  // Nuxt logs the error of a page that is not found while the app starts.
  test.use({ allowErrors: ['NUXT_E1005'] })

  test('has a title, passes axe and offers no second try', async ({ page }) => {
    // Without a session the address leads to the login page.
    await signUp(page)
    await page.goto('/de-DE/nothing-here')
    await expect(page.getByRole('link', { name: 'Zurück zu deinen Listen' })).toBeVisible()
    await expect(page).toHaveTitle('Seite nicht gefunden - Wunschliste')
    await expect(page.locator('html')).toHaveAttribute('lang', 'de-DE')
    await expectAccessible(page)

    await page.goto('/en-US/nothing-here')
    await expect(page.getByRole('link', { name: 'Back to your lists' })).toBeVisible()
    await expect(page.getByRole('button', { name: 'Try again' })).toHaveCount(0)
    await expectAccessible(page)
  })
})
