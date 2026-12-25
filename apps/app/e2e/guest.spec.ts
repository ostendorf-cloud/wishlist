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
  await expect(guest).toHaveURL(/\/en-US\/s\/[0-9a-f]{32}$/)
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
  // The form closes after sending and opens empty the next time.
  const write = guest.getByRole('button', { name: 'Write a comment: Espresso machine' })
  await expect(guest.getByLabel('Comment', { exact: true })).toHaveCount(0)
  await expect(write).toBeFocused()
  await write.click()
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

test('a guest at the comment cap is told that no more comments are possible', async ({ browser, page }) => {
  await signUp(page)
  const link = await listWithWish(page)
  const guest = await (await browser.newContext()).newPage()
  await guest.goto(link)
  const field = guest.getByLabel('Comment', { exact: true })
  const send = guest.getByRole('button', { name: 'Send comment' })
  const write = guest.getByRole('button', { name: 'Write a comment: Espresso machine' })
  for (let i = 1; i <= 50; i++) {
    await write.click()
    await field.fill(`Comment ${i}`)
    await send.click()
    await expect(field).toHaveCount(0)
  }
  await write.click()
  await field.fill('One too many')
  await send.click()
  await expect(guest.getByText('You cannot write more comments on this wish.')).toBeVisible()
  // A refused comment keeps the form open with its text.
  await expect(field).toHaveValue('One too many')
  await expect(guest.getByText('Reload the page')).toHaveCount(0)
})

test('the comment form opens from its button and closes with Cancel', async ({ browser, page }) => {
  await signUp(page)
  const link = await listWithWish(page)
  const guest = await (await browser.newContext()).newPage()
  await guest.goto(link)
  const write = guest.getByRole('button', { name: 'Write a comment: Espresso machine' })
  const field = guest.getByLabel('Comment', { exact: true })
  await expect(write).toBeVisible()
  await expect(field).toHaveCount(0)
  await expect(guest.getByRole('heading', { name: 'Your comments' })).toHaveCount(0)

  await write.click()
  await expect(field).toBeFocused()
  await field.fill('Never sent')
  await expectAccessible(guest)
  await guest.getByRole('button', { name: 'Cancel' }).click()
  await expect(field).toHaveCount(0)
  await expect(write).toBeFocused()
})

test('a guest cannot cancel a comment that is being sent', async ({ browser, page }) => {
  await signUp(page)
  const link = await listWithWish(page)
  const guest = await (await browser.newContext()).newPage()
  await guest.goto(link)
  // The answer waits until the test has looked at the form.
  let release = () => {}
  const released = new Promise<void>((resolve) => (release = resolve))
  await guest.route('**/comments', async (route) => {
    await released
    await route.continue()
  })
  const field = guest.getByLabel('Comment', { exact: true })
  const cancel = guest.getByRole('button', { name: 'Cancel' })
  await guest.getByRole('button', { name: 'Write a comment: Espresso machine' }).click()
  await field.fill('Does it come in red?')
  await guest.getByRole('button', { name: 'Send comment' }).click()
  await expect(cancel).toBeDisabled()
  release()
  await expect(field).toHaveCount(0)
  await expect(guest.getByText('Does it come in red?')).toBeVisible()
})

test('a guest cannot send an empty comment', async ({ browser, page }) => {
  await signUp(page)
  const link = await listWithWish(page)
  const guest = await (await browser.newContext()).newPage()
  await guest.goto(link)
  await guest.getByRole('button', { name: 'Write a comment: Espresso machine' }).click()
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

test('guests pool money for a wish, and the owner sees nothing of it', async ({ browser, page }) => {
  await signUp(page)
  const link = await listWithWish(page, 'Espresso machine', 1)

  const first = await (await browser.newContext()).newPage()
  await first.goto(link)
  await expect(first.getByRole('button', { name: 'Chip in: Espresso machine' })).toBeVisible()
  await first.getByRole('button', { name: 'Chip in: Espresso machine' }).click()
  await first.getByLabel('Your amount').fill('100,00')
  await first.getByLabel('Your name').fill('Anna')
  await first.getByRole('button', { name: 'Save pledge' }).click()
  await expect(first.getByText('Pledge saved')).toBeVisible()
  await expect(first.getByText('Your pledge')).toBeVisible()
  await expect(first.getByRole('button', { name: 'Take this wish' })).toHaveCount(0)

  // A second guest sees the name and the amount, and chips in the rest.
  const secondContext = await browser.newContext({ viewport: { width: 360, height: 740 } })
  const second = await secondContext.newPage()
  await second.goto(link)
  await expect(second.getByText('Anna')).toBeVisible()
  await expect(second.getByText('€100.00', { exact: true })).toBeVisible()
  await expect(second.getByText('€100.00 of €149.90 pledged')).toBeVisible()
  await expect(second.getByRole('button', { name: 'Take this wish' })).toHaveCount(0)
  await expectAccessible(second)
  await expectNoSidewaysScroll(second)

  await second.getByRole('button', { name: 'Chip in: Espresso machine' }).click()
  await second.getByLabel('Your amount').fill('50')
  await second.getByRole('button', { name: 'Save pledge' }).click()
  await expect(second.getByLabel('Your amount')).toBeVisible()
  await expect(second.getByText('This number is out of range.')).toBeVisible()
  await second.getByLabel('Your amount').fill('49,90')
  await second.getByRole('button', { name: 'Save pledge' }).click()
  await expect(second.getByText('Funded', { exact: true })).toBeVisible()
  await expect(second.getByRole('button', { name: 'Chip in: Espresso machine' })).toHaveCount(0)
  await expect(second.getByRole('button', { name: 'Change pledge: Espresso machine' })).toBeVisible()
  await expectAccessible(second)
  await expectNoSidewaysScroll(second)

  // The owner page shows no pledge, no name and no sum.
  const answers: string[] = []
  page.on('response', async (response) => {
    if (response.url().startsWith(apiOrigin) && response.request().method() === 'GET') {
      answers.push(await response.text())
    }
  })
  await page.reload()
  await expect(page.getByRole('heading', { name: 'Espresso machine' })).toBeVisible()
  const text = (await page.locator('body').innerText()).toLowerCase()
  for (const word of ['anna', 'pledge', 'funded', '100,00', '49,90']) {
    expect(text, word).not.toContain(word)
  }
  expect(answers.length).toBeGreaterThan(0)
  for (const answer of answers) {
    expect(answer.toLowerCase()).not.toMatch(/anna|pledge|funded/)
  }

  // A withdrawal frees the rest again.
  await second.getByRole('button', { name: 'Withdraw pledge: Espresso machine' }).click()
  await expect(second.getByText('Funded', { exact: true })).toHaveCount(0)
  await expect(second.getByRole('button', { name: 'Chip in: Espresso machine' })).toBeVisible()
})

test('a closed list takes no pledge but lets a guest withdraw theirs', async ({ browser, page }) => {
  await signUp(page)
  const link = await listWithWish(page)

  const guest = await (await browser.newContext()).newPage()
  await guest.goto(link)
  await guest.getByRole('button', { name: 'Chip in: Espresso machine' }).click()
  await guest.getByLabel('Your amount').fill('20')
  await guest.getByRole('button', { name: 'Save pledge' }).click()
  await expect(guest.getByText('Your pledge')).toBeVisible()

  await page.getByRole('link', { name: 'Edit list' }).click()
  await page.getByLabel('Guests can take wishes from this list').click()
  await page.getByRole('button', { name: 'Save' }).click()
  await expect(page.getByText('Guests cannot take wishes from this list.')).toBeVisible()

  await guest.reload()
  await expect(guest.getByRole('button', { name: /Change pledge/ })).toHaveCount(0)
  await guest.getByRole('button', { name: 'Withdraw pledge: Espresso machine' }).click()
  await expect(guest.getByText('Your pledge')).toHaveCount(0)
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
    await page.goto('/en-US/s/0000000000000000')
    await expect(page.getByRole('heading', { name: 'This list is not available' })).toBeVisible()
    await expectAccessible(page)

    await page.goto('/s/0000000000000000')
    await expect(page).toHaveURL(/\/en-US\/s\/0000000000000000$/)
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
  await expect(guest).toHaveURL(/\/de-DE\/s\//)
  await expect(guest.getByText('Noch 1 offen')).toBeVisible()
  await expect(guest.getByText('149,90')).toBeVisible()
  await expectAccessible(guest)
  await expectNoSidewaysScroll(guest)

  // The comment form and a comment with an answer are accessible and fit a phone too.
  await guest.getByRole('button', { name: 'Kommentar schreiben: Espresso machine' }).click()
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

test('a guest sees the picture of a wish, and it does not change when the wish is taken', async ({
  browser,
  page,
}) => {
  await signUp(page)
  const link = await listWithWish(page, 'Espresso machine', 1, tinyPng)
  await expectPicture(page, 'Espresso machine')

  const context = await browser.newContext({ viewport: { width: 360, height: 740 } })
  const guest = await context.newPage()
  const pictures: string[] = []
  guest.on('response', (response) => {
    if (response.url().endsWith('/picture')) pictures.push(`${response.status()} ${response.url()}`)
  })
  await guest.goto(link)
  await expectPicture(guest, 'Espresso machine')
  await expectAccessible(guest)
  await expectNoSidewaysScroll(guest)
  // The guest asks the API for it, below the share link, and the request carries no wish of the owner.
  expect(
    pictures.some((entry) => /^200 .*\/api\/shared\/[0-9a-f]{32}\/wishes\/[^/]+\/picture$/.test(entry)),
  ).toBe(true)

  await guest.getByRole('button', { name: 'Take this wish: Espresso machine' }).click()
  await guest.getByRole('button', { name: 'Take this wish', exact: true }).click()
  await expect(guest.getByText('All taken')).toBeVisible()
  await expectPicture(guest, 'Espresso machine')
  await context.close()
})
