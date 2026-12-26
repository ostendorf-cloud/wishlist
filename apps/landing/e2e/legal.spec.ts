// SPDX-License-Identifier: Apache-2.0

import AxeBuilder from '@axe-core/playwright'
import { expect, test, type Page } from '@playwright/test'
import { browserStorage, privacySections } from '../app/legal/text'

// The server of this suite has an invented operator and the settings for a rented server,
// Cloudflare and an own mail server.
const locales = ['en-US', 'de-DE'] as const
const titles = {
  'en-US': { imprint: 'Imprint', privacy: 'Privacy policy' },
  'de-DE': { imprint: 'Impressum', privacy: 'Datenschutzerklärung' },
}
const blocks = {
  'en-US': ['Hosting on a rented server', 'Delivery through Cloudflare', 'Server log files'],
  'de-DE': ['Hosting auf einem gemieteten Server', 'Auslieferung über Cloudflare', 'Server-Log-Dateien'],
}
const mail = { 'en-US': 'mail server that we operate', 'de-DE': 'Mailserver verarbeitet' }
/** The address of a page. The server adds a slash to the address of a folder. */
const address = (locale: string, path: string) => new RegExp(`/${locale}${path}/?$`)

/** Collects everything that must not happen while a page is used. */
async function watch(page: Page): Promise<string[]> {
  const problems: string[] = []
  page.on('console', (message) => {
    if (message.type() === 'error' || message.type() === 'warning') problems.push(message.text())
  })
  page.on('pageerror', (error) => problems.push(error.message))
  await page.addInitScript(() => {
    document.addEventListener('securitypolicyviolation', (event) => {
      console.error(`CSP violation: ${event.violatedDirective} ${event.blockedURI}`)
    })
  })
  return problems
}

/** The page has hydrated: the menu of the language opens only then. */
async function hydrated(page: Page) {
  await expect(async () => {
    await page
      .getByRole('banner')
      .getByRole('button', { name: /^(Language|Sprache)/ })
      .click()
    await expect(page.getByRole('menuitemradio').first()).toBeVisible({ timeout: 1000 })
  }).toPass({ timeout: 15_000 })
  await page.keyboard.press('Escape')
  await expect(page.getByRole('menuitemradio')).toHaveCount(0)
}

for (const locale of locales) {
  for (const name of ['imprint', 'privacy'] as const) {
    test(`the ${name} page names the operator in ${locale}`, async ({ page }) => {
      await page.goto(`/${locale}/${name}`)
      await hydrated(page)
      const main = page.getByRole('main')
      await expect(page.getByRole('heading', { level: 1 })).toHaveText(titles[locale][name])
      await expect(main.getByText('Example Operator').first()).toBeVisible()
      await expect(main.getByRole('link', { name: 'legal@example.com' }).first()).toBeVisible()
      expect(await page.content()).not.toContain('__ss_')
      // Each theme loads the page anew: a switch on a loaded page is measured in the middle of the
      // transition of its colors.
      for (const scheme of ['light', 'dark'] as const) {
        await page.emulateMedia({ colorScheme: scheme, reducedMotion: 'reduce' })
        await page.reload()
        await hydrated(page)
        const result = await new AxeBuilder({ page }).analyze()
        expect(result.violations.map((v) => `${scheme} ${v.id}: ${v.help}`)).toEqual([])
      }
    })
  }

  test(`the privacy page has every own section and the shared blocks in ${locale}`, async ({ page }) => {
    await page.goto(`/${locale}/privacy`)
    await hydrated(page)
    for (const heading of blocks[locale]) {
      await expect(page.getByRole('heading', { name: heading })).toBeVisible()
    }
    await expect(page.getByText(mail[locale])).toBeVisible()
    for (const section of privacySections[locale]) {
      const element = page.locator(`section#${section.id}`)
      await expect(element.getByRole('heading', { level: 2 })).toHaveText(section.title)
      await expect(element.locator('p')).toHaveText([...section.paragraphs])
    }
    for (const paragraph of browserStorage[locale]) {
      await expect(page.locator('section#local-storage')).toContainText(paragraph)
    }
  })
}

for (const locale of locales) {
  for (const colorScheme of ['light', 'dark'] as const) {
    for (const width of [360, 820, 1440]) {
      test(`every page loads cleanly in ${locale}, ${colorScheme}, at ${width} pixels`, async ({ page }) => {
        const problems = await watch(page)
        await page.emulateMedia({ colorScheme })
        await page.setViewportSize({ width, height: 900 })
        for (const path of ['', '/imprint', '/privacy']) {
          await page.goto(`/${locale}${path}`)
          await hydrated(page)
          const sideways = await page.evaluate(() => document.documentElement.scrollWidth - window.innerWidth)
          expect(sideways, `${path} scrolls sideways`).toBeLessThanOrEqual(0)
        }
        expect(problems).toEqual([])
      })
    }
  }
}

test('a visit stores no language, and a choice is kept without a cookie', async ({ page, context }) => {
  await page.goto('/en-US/privacy/')
  await hydrated(page)
  expect(await context.cookies()).toEqual([])
  expect(await page.evaluate(() => localStorage.getItem('ui-locale'))).toBeNull()

  await page.getByRole('button', { name: 'Language: English' }).click()
  await page.getByRole('menuitemradio', { name: 'Deutsch' }).click()
  await page.waitForURL(address('de-DE', '/privacy'))
  expect(await page.evaluate(() => localStorage.getItem('ui-locale'))).toBe('de-DE')
  expect(await context.cookies()).toEqual([])

  for (const path of ['/', '/imprint/', '/privacy/']) {
    await page.goto(path)
    await page.waitForURL(address('de-DE', path.replace(/\/$/, '')))
  }
})

for (const [language, target] of [
  ['de-DE', 'de-DE'],
  ['fr-FR', 'en-US'],
] as const) {
  test.describe(`a browser in ${language}`, () => {
    test.use({ locale: language })

    test(`gets ${target} without a choice`, async ({ page }) => {
      for (const path of ['/imprint/', '/privacy/']) {
        await page.goto(path)
        await page.waitForURL(address(target, path.replace(/\/$/, '')))
      }
    })
  })
}
