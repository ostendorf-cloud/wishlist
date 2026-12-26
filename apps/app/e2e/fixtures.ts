// SPDX-License-Identifier: Apache-2.0

import AxeBuilder from '@axe-core/playwright'
import { expect, test as base, type Browser, type Page } from '@playwright/test'

export const apiOrigin = `http://127.0.0.1:${process.env.E2E_API_PORT ?? 8787}`

// Every test starts from empty data, and fails on a console error or an error of the page.
export const test = base.extend<{ allowStatuses: number[]; allowErrors: string[] }>({
  allowStatuses: [[], { option: true }],
  allowErrors: [[], { option: true }],
  page: async ({ page, request, allowStatuses, allowErrors }, use) => {
    await request.post(`${apiOrigin}/__mock/reset`)
    const problems: string[] = []
    page.on('console', (message) => {
      if (message.type() !== 'error') return
      // The app asks who is signed in. A visitor without a session gets a 401, which the browser logs.
      if (message.text().includes('status of 401')) return
      // A status that a test provokes on purpose.
      if (allowStatuses.some((status) => message.text().includes(`status of ${status}`))) return
      if (allowErrors.some((text) => message.text().includes(text))) return
      problems.push(message.text())
    })
    page.on('pageerror', (error) => problems.push(error.message))
    await use(page)
    expect(problems).toEqual([])
  },
})

export { expect }

/** Fails when axe finds a violation of WCAG 2.2 AA on the page as it is now. */
export async function expectAccessible(page: Page) {
  // The app sets the title after it renders. A page without one fails, a page that has not set it yet does not.
  await expect(page).toHaveTitle(/.+/)
  // A color that is still changing has the contrast of a color in between. An animation that is
  // canceled on the way rejects, and another one may have taken its place, so look again.
  await page.evaluate(async () => {
    for (;;) {
      const ends = await Promise.allSettled(document.getAnimations().map((animation) => animation.finished))
      if (ends.every((end) => end.status === 'fulfilled')) return
    }
  })
  const result = await new AxeBuilder({ page })
    .withTags(['wcag2a', 'wcag2aa', 'wcag21a', 'wcag21aa', 'wcag22aa'])
    .analyze()
  expect(
    result.violations.map(
      (v) => `${v.id}: ${v.nodes.map((n) => `${n.target.join(' ')} ${n.failureSummary ?? ''}`).join(', ')}`,
    ),
  ).toEqual([])
}

/** Fails when the page scrolls sideways. */
export async function expectNoSidewaysScroll(page: Page) {
  const overflow = await page.evaluate(
    () => document.documentElement.scrollWidth - document.documentElement.clientWidth,
  )
  expect(overflow).toBeLessThanOrEqual(0)
}

/** Signs a new owner up and returns the page on their lists. */
export async function signUp(page: Page, email = 'ada@example.com', password = 'correct horse battery') {
  await page.goto('/en-US/signup')
  await page.getByLabel('Email address').fill(email)
  await page.getByLabel('Password').fill(password)
  await page.getByRole('button', { name: 'Create account' }).click()
  await expect(page.getByRole('heading', { name: 'Your lists' })).toBeVisible()
}

/** A real PNG of one pixel. */
export const tinyPng = {
  name: 'wish.png',
  mimeType: 'image/png',
  buffer: Buffer.from(
    'iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mNkYPhfDwAChwGA60e6kgAAAABJRU5ErkJggg==',
    'base64',
  ),
}

/** Waits until the picture of a wish is on the page and the browser could decode it. */
export async function expectPicture(page: Page, wish: string) {
  const picture = page.getByRole('img', { name: `Picture of the wish ${wish}` })
  await expect(picture).toBeVisible()
  await expect
    .poll(() => picture.evaluate((img: HTMLImageElement) => img.complete && img.naturalWidth))
    .toBeGreaterThan(0)
}

/** Creates a list with one wish and a guest link. Returns the bare link. */
export async function listWithWish(
  page: Page,
  wish = 'Espresso machine',
  quantity = 1,
  picture: typeof tinyPng | null = null,
): Promise<string> {
  await page.getByRole('link', { name: 'New list' }).click()
  await page.getByLabel('Title').fill('Birthday')
  await page.getByRole('button', { name: 'Save' }).click()
  await expect(page.getByRole('heading', { name: 'Birthday' })).toBeVisible()
  await page.getByRole('link', { name: 'Add wish' }).click()
  await page.getByLabel('Title').fill(wish)
  await page.getByLabel('Price').fill('149,90')
  await page.getByLabel('How many').fill(String(quantity))
  if (picture) await page.getByLabel('Picture', { exact: true }).setInputFiles(picture)
  await page.getByRole('button', { name: 'Save' }).click()
  await expect(page.getByRole('heading', { name: wish })).toBeVisible()
  await page.getByRole('button', { name: 'Create guest link' }).click()
  const link = page.getByLabel('Guest link', { exact: true })
  await expect(link).toBeVisible()
  return link.inputValue()
}

/** Opens the link in a private window and writes a comment there. Returns the page of the guest. */
export async function commentAsGuest(browser: Browser, link: string, body: string, name = ''): Promise<Page> {
  const guest = await (await browser.newContext()).newPage()
  await guest.goto(link)
  await guest.getByRole('button', { name: /^Write a comment: / }).click()
  await guest.getByLabel('Comment', { exact: true }).fill(body)
  if (name) await guest.getByLabel('Name for this comment').fill(name)
  await guest.getByRole('button', { name: 'Send comment' }).click()
  await expect(guest.getByText(body)).toBeVisible()
  return guest
}
