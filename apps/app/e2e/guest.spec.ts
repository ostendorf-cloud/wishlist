// SPDX-License-Identifier: Apache-2.0

import {
  apiOrigin,
  commentAsGuest,
  expect,
  expectAccessible,
  expectNoSidewaysScroll,
  listWithWish,
  signUp,
  test,
} from './fixtures'

test('a guest takes a wish and gives it back, and the owner sees nothing of it', async ({
  browser,
  page,
}) => {
  await signUp(page)
  const link = await listWithWish(page, 'Espresso machine', 2)

  // A second browser context is a private window: no cookie of the owner.
  const guestContext = await browser.newContext()
  const guest = await guestContext.newPage()
  const problems: string[] = []
  guest.on('console', (message) => message.type() === 'error' && problems.push(message.text()))

  // The bare link goes to the page in the language of the visitor.
  await guest.goto(link)
  await expect(guest).toHaveURL(/\/en\/s\/[0-9a-f]{32}$/)
  await expect(guest.getByRole('heading', { name: 'Birthday', level: 1 })).toBeVisible()
  await expect(guest.getByText('2 still open')).toBeVisible()
  await expect(guest.getByRole('button', { name: 'Sign out' })).toHaveCount(0)
  await expectAccessible(guest)

  await guest.getByRole('button', { name: 'Take this wish: Espresso machine' }).click()
  await guest.getByLabel('How many do you take?').fill('1')
  await guest.getByLabel('Your name').fill('Grandma')
  await guest.getByRole('button', { name: 'Take this wish' }).click()
  await expect(guest.getByText('You took 1 of this wish')).toBeVisible()
  await expect(guest.getByText('1 still open')).toBeVisible()

  // The same guest after a reload still knows what they took: the browser carries the guest cookie.
  await guest.reload()
  await expect(guest.getByText('You took 1 of this wish')).toBeVisible()

  // The owner reloads: nothing shows a reservation, in the page or in the answers of the API.
  const answers: string[] = []
  page.on('response', async (response) => {
    if (response.url().startsWith(apiOrigin) && response.request().method() === 'GET') {
      answers.push(await response.text())
    }
  })
  await page.reload()
  await expect(page.getByRole('heading', { name: 'Espresso machine' })).toBeVisible()
  const text = (await page.locator('body').innerText()).toLowerCase()
  for (const word of ['grandma', 'took 1', 'still open', 'taken', 'reserved']) {
    expect(text, word).not.toContain(word)
  }
  expect(answers.length).toBeGreaterThan(0)
  for (const answer of answers) {
    expect(answer.toLowerCase()).not.toMatch(/grandma|reservation|available|"mine"|taken|bought/)
  }

  await guest.getByRole('button', { name: 'Give it back: Espresso machine' }).click()
  await expect(guest.getByText('2 still open')).toBeVisible()
  await expect(guest.getByText('You took')).toHaveCount(0)
  expect(problems).toEqual([])
  await guestContext.close()
})

test('a guest writes a comment, reads the answer of the owner and deletes the comment, and no other guest sees it', async ({
  browser,
  page,
  request,
}) => {
  await signUp(page)
  const link = await listWithWish(page)

  const guest = await commentAsGuest(browser, link, 'Does it come in red?', 'Ottilie')
  await expect(guest.getByText('Ottilie ·', { exact: false })).toBeVisible()
  // The form is empty again after sending.
  await expect(guest.getByLabel('Comment', { exact: true })).toHaveValue('')

  // The owner answers. The guest sees the answer after a reload.
  await request.post(`${apiOrigin}/__mock/answer`, { data: { body: 'Yes, in red and in black.' } })
  await guest.reload()
  await expect(guest.getByText('Does it come in red?')).toBeVisible()
  await expect(guest.getByText('Yes, in red and in black.')).toBeVisible()

  // A second private window is another guest: no comment, no answer.
  const other = await (await browser.newContext()).newPage()
  await other.goto(link)
  await expect(other.getByRole('heading', { name: 'Birthday', level: 1 })).toBeVisible()
  await expect(other.getByText('Does it come in red?')).toHaveCount(0)
  await expect(other.getByText('Yes, in red and in black.')).toHaveCount(0)

  await guest.getByRole('button', { name: 'Delete comment: Espresso machine' }).click()
  await guest.getByRole('alertdialog').getByRole('button', { name: 'Delete' }).click()
  await expect(guest.getByText('Does it come in red?')).toHaveCount(0)
  await guest.reload()
  await expect(guest.getByRole('heading', { name: 'Birthday', level: 1 })).toBeVisible()
  await expect(guest.getByText('Does it come in red?')).toHaveCount(0)
})

test('a guest cannot send an empty comment', async ({ browser, page }) => {
  await signUp(page)
  const link = await listWithWish(page)
  const guest = await (await browser.newContext()).newPage()
  await guest.goto(link)
  await guest.getByRole('button', { name: 'Send comment' }).click()
  await expect(guest.getByText('This field is required.')).toBeVisible()
})

test('a second guest sees what the first guest took as taken, not who took it', async ({ browser, page }) => {
  await signUp(page)
  const link = await listWithWish(page)

  const first = await (await browser.newContext()).newPage()
  await first.goto(link)
  await first.getByRole('button', { name: 'Take this wish: Espresso machine' }).click()
  await first.getByRole('button', { name: 'Take this wish', exact: true }).click()
  await expect(first.getByText('You took 1 of this wish')).toBeVisible()

  const second = await (await browser.newContext()).newPage()
  await second.goto(link)
  await expect(second.getByText('All taken')).toBeVisible()
  await expect(second.getByRole('button', { name: /Take this wish/ })).toHaveCount(0)
  await expect(second.getByText('You took')).toHaveCount(0)
})

test('a closed list shows the notice and no button to take, but a guest can still give back', async ({
  browser,
  page,
}) => {
  await signUp(page)
  const link = await listWithWish(page)

  const guest = await (await browser.newContext()).newPage()
  await guest.goto(link)
  await guest.getByRole('button', { name: 'Take this wish: Espresso machine' }).click()
  await guest.getByRole('button', { name: 'Take this wish', exact: true }).click()
  await expect(guest.getByText('You took 1 of this wish')).toBeVisible()

  await page.getByRole('link', { name: 'Edit list' }).click()
  await page.getByLabel('Guests can take wishes from this list').click()
  await page.getByRole('button', { name: 'Save' }).click()
  await expect(page.getByText('Guests cannot take wishes from this list.')).toBeVisible()

  await guest.reload()
  await expect(guest.getByText('This list is closed')).toBeVisible()
  await expect(guest.getByRole('button', { name: /Change how many/ })).toHaveCount(0)
  await guest.getByRole('button', { name: 'Give it back: Espresso machine' }).click()
  await expect(guest.getByText('All taken')).toHaveCount(0)
})

test.describe('an unknown link', () => {
  test.use({ allowStatuses: [404] })

  test('shows that the list is not available', async ({ page }) => {
    await page.goto('/en/s/0000000000000000')
    await expect(page.getByRole('heading', { name: 'This list is not available' })).toBeVisible()
    await expectAccessible(page)

    await page.goto('/s/0000000000000000')
    await expect(page).toHaveURL(/\/en\/s\/0000000000000000$/)
  })
})

test('the guest page is German in a browser that asks for German, accessible, and fits a phone', async ({
  browser,
  page,
}) => {
  await signUp(page)
  const link = await listWithWish(page)

  const context = await browser.newContext({ locale: 'de-DE', viewport: { width: 360, height: 740 } })
  const guest = await context.newPage()
  await guest.goto(link)
  await expect(guest).toHaveURL(/\/de\/s\//)
  await expect(guest.getByText('Noch 1 offen')).toBeVisible()
  await expect(guest.getByText('149,90')).toBeVisible()
  await expectAccessible(guest)
  await expectNoSidewaysScroll(guest)

  // The comment form and a comment with an answer are accessible and fit a phone too.
  await guest.getByLabel('Kommentar', { exact: true }).fill('Gibt es ihn auch in Rot?')
  await guest.getByLabel('Name für diesen Kommentar').fill('Ottilie')
  await guest.getByRole('button', { name: 'Kommentar senden' }).click()
  await expect(guest.getByText('Gibt es ihn auch in Rot?')).toBeVisible()
  await expectAccessible(guest)
  await expectNoSidewaysScroll(guest)

  await guest.getByRole('button', { name: /Darstellung: System/ }).click()
  await guest.getByRole('button', { name: /Darstellung: Hell/ }).click()
  await expectAccessible(guest)
  await context.close()
})
