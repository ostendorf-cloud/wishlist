// SPDX-License-Identifier: Apache-2.0

// Loads the landing page from a running landing image in Chromium and fails on a
// Content-Security-Policy violation, a page error, a console error, a failed request or a request
// to another origin. The page must work with no call outside its own origin.
//
// It opens both languages, switches the language and the theme with the controls of the page, and
// opens the page of an unknown address and the path of an old guest link, which both answer 404.
//
// Usage: node scripts/image-csp.ts <site url>
import { chromium } from '@playwright/test'

const siteUrl = process.argv[2]
if (!siteUrl) {
  console.error('usage: node scripts/image-csp.ts <site url>')
  process.exit(2)
}
const origin = new URL(siteUrl).origin
// The page may live below a path. The paths below are paths of the site.
const base = new URL(siteUrl).pathname.replace(/\/+$/, '')
const at = (path: string) => new URL(base + path, siteUrl).href

const problems: string[] = []
const browser = await chromium.launch()
try {
  const page = await browser.newPage()
  let expectNotFound = false
  await page.addInitScript(() => {
    document.addEventListener('securitypolicyviolation', (event) => {
      console.error(`CSP violation: ${event.violatedDirective} ${event.blockedURI}`)
    })
  })
  page.on('console', (message) => {
    if (message.type() !== 'error') return
    // The page of an unknown address: the browser logs the status, and Nuxt logs the error it shows.
    if (expectNotFound && !message.text().startsWith('CSP violation')) return
    problems.push(`console error: ${message.text()}`)
  })
  page.on('pageerror', (error) => problems.push(`page error: ${error.message}`))
  page.on('requestfailed', (request) => problems.push(`request failed: ${request.url()}`))
  page.on('request', (request) => {
    const url = request.url()
    if (!url.startsWith('data:') && !url.startsWith('blob:') && new URL(url).origin !== origin) {
      problems.push(`request to another origin: ${url}`)
    }
  })

  for (const path of ['/', '/en-US/', '/de-DE/']) {
    const response = await page.goto(at(path), { waitUntil: 'networkidle' })
    if (response?.status() !== 200) problems.push(`${path} answered ${response?.status()}`)
    if (path === '/') continue
    const header = response?.headers()['content-security-policy'] ?? ''
    if (!header.includes("script-src 'self'") || !header.includes("'sha256-"))
      problems.push(`${path}: the policy has no script hashes`)
    // The structured data is a data block. It must be there, parse, hold no placeholder and name
    // addresses of this site, and the policy must not report it.
    const data = await page.locator('script[type="application/ld+json"]').first().textContent()
    try {
      const graph = JSON.parse(data ?? '')['@graph'] as { url: string }[]
      if (!graph.every((item) => item.url === at(path)))
        problems.push(`${path}: the structured data does not name ${at(path)}`)
    } catch {
      problems.push(`${path}: the structured data is missing or no JSON`)
    }
    const canonical = await page.locator('link[rel="canonical"]').getAttribute('href')
    if (canonical !== at(path)) problems.push(`${path}: the canonical link is ${canonical}, want ${at(path)}`)
  }

  // The settings of the running image: the file server wrote the addresses into the page. An
  // address that is set shows its link, an address that is set and empty shows none.
  await page.goto(at('/en-US/'), { waitUntil: 'networkidle' })
  const legal = page.getByRole('navigation', { name: 'Legal' })
  for (const [name, href] of [
    ['Imprint', process.env.IMPRINT_URL],
    ['Privacy', process.env.PRIVACY_URL],
  ] as const) {
    if (href === undefined) continue
    const link = legal.getByRole('link', { name })
    if (href === '') {
      if ((await link.count()) !== 0) problems.push(`the ${name} link is there, but its address is empty`)
      continue
    }
    await link.waitFor({ timeout: 10_000 })
    if ((await link.getAttribute('href')) !== href)
      problems.push(`the ${name} link does not point to ${href}`)
  }
  const repository = process.env.REPOSITORY_URL
  if (repository) {
    const href = await page
      .getByRole('contentinfo')
      .getByRole('link', { name: 'Source code' })
      .getAttribute('href')
    if (href !== repository) problems.push(`the repository link is ${href}, want ${repository}`)
  }
  const app = process.env.APP_URL
  if (app) {
    const buttons = page.getByRole('link', { name: 'Open the app' })
    const hrefs = await buttons.evaluateAll((links) => links.map((link) => link.getAttribute('href')))
    if (hrefs.length === 0 || !hrefs.every((href) => href === app))
      problems.push(`the buttons of the app point to ${hrefs.join(', ')}, want ${app}`)
  }

  // The menus must open without a policy violation: no inline style may be injected.
  await page.getByRole('button', { name: 'Language: English' }).click()
  await page.getByRole('menuitemradio', { name: 'Deutsch' }).click()
  await page.waitForURL(`**${base}/de-DE{,/}`)
  await page.getByRole('heading', { level: 1, name: /Wunschlisten/ }).waitFor({ timeout: 10_000 })
  await page.getByRole('button', { name: /^Darstellung/ }).click()
  await page.getByRole('menuitemradio', { name: 'Dunkel' }).click()
  await page.locator('html.dark').waitFor({ timeout: 5_000 })

  // The picture of the product loads in both themes.
  const loaded = await page.evaluate(() =>
    Promise.all(
      [...document.images].map(async (image) => {
        await image.decode().catch(() => undefined)
        return image.naturalWidth > 0
      }),
    ),
  )
  if (loaded.length === 0 || !loaded.every(Boolean)) problems.push('a picture did not load')

  // The start page, the imprint and the privacy page in both languages, light and dark, at the
  // widths of a phone, a tablet and a desktop: no console message, no policy violation, no cookie
  // and nothing that scrolls sideways.
  for (const colorScheme of ['light', 'dark'] as const) {
    for (const width of [390, 820, 1440]) {
      const context = await browser.newContext({ colorScheme, viewport: { width, height: 900 } })
      const view = await context.newPage()
      let where = ''
      await view.addInitScript(() => {
        document.addEventListener('securitypolicyviolation', (event) => {
          console.error(`CSP violation: ${event.violatedDirective} ${event.blockedURI}`)
        })
      })
      view.on('console', (message) => {
        if (message.type() === 'error' || message.type() === 'warning')
          problems.push(`${where}: console ${message.type()}: ${message.text()}`)
      })
      view.on('pageerror', (error) => problems.push(`${where}: page error: ${error.message}`))
      for (const locale of ['en-US', 'de-DE']) {
        for (const path of ['', 'imprint/', 'privacy/']) {
          where = `/${locale}/${path} ${colorScheme} ${width}`
          const response = await view.goto(at(`/${locale}/${path}`), { waitUntil: 'networkidle' })
          if (response?.status() !== 200) problems.push(`${where} answered ${response?.status()}`)
          const sideways = await view.evaluate(() => document.documentElement.scrollWidth - window.innerWidth)
          if (sideways > 0) problems.push(`${where} scrolls sideways by ${sideways} pixels`)
        }
      }
      if ((await context.cookies()).length > 0) problems.push(`${where}: the site set a cookie`)
      await context.close()
    }
  }

  expectNotFound = true
  // An old guest link of the app is no redirect either: it is an unknown address here.
  for (const path of ['/s/some-token', '/no-such-page']) {
    const missing = await page.goto(at(path), { waitUntil: 'networkidle' })
    if (missing?.status() !== 404) problems.push(`${path} answered ${missing?.status()}, want 404`)
    if (new URL(page.url()).pathname !== base + path) problems.push(`${path} was redirected`)
  }
  await page.getByRole('heading', { level: 1 }).waitFor({ timeout: 10_000 })
  // The menus of the 404 page open without a violation too.
  await page
    .getByRole('banner')
    .getByRole('button', { name: /^(Language|Sprache)/ })
    .click()
  await page.getByRole('menuitemradio').first().waitFor({ timeout: 5_000 })
  await page.keyboard.press('Escape')
  await page
    .getByRole('banner')
    .getByRole('button', { name: /^(Theme|Darstellung)/ })
    .click()
  await page.getByRole('menuitemradio').first().waitFor({ timeout: 5_000 })
} catch (error) {
  problems.push(`the check failed: ${error instanceof Error ? error.message : String(error)}`)
} finally {
  await browser.close()
}

if (problems.length > 0) {
  for (const problem of new Set(problems)) console.error(`image-csp: ${problem}`)
  process.exit(1)
}
console.log('image-csp: no policy violation, no failed request and no request to another origin')
