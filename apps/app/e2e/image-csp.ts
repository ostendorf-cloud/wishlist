// SPDX-License-Identifier: Apache-2.0

// Loads the login page from a running app image in Chromium and fails on a Content-Security-Policy
// violation or a console error. The call to the API may fail, because the check runs against whatever
// the server answers.
//
// Then it loads a signed-in page. The API is answered by the browser itself (the origin of the API is
// routed, so the check needs no server of its own), because the policy of the image is what is tested.
// The page opens a menu and a dialog and shows a toast, and it shows a wish with a picture from the API.
// Each of these fails on a violation, and the picture must load.
//
// Usage: node e2e/image-csp.ts <app url>
import { chromium, type Page } from '@playwright/test'

const appUrl = process.argv[2]
if (!appUrl) {
  console.error('usage: node e2e/image-csp.ts <app url>')
  process.exit(2)
}

const problems: string[] = []

// The app may live below a path. The paths below are paths of the app.
const base = new URL(appUrl).pathname.replace(/\/+$/, '')
const at = (path: string) => new URL(base + path, appUrl).href

const id = (n: number) => `0192f0a0-0000-7000-8000-${String(n).padStart(12, '0')}`
const json = (body: unknown, status = 200) => ({
  status,
  contentType: status >= 400 ? 'application/problem+json' : 'application/json',
  body: JSON.stringify(body),
})

// A 1x1 PNG, the picture of the wish.
const picture = Buffer.from(
  'iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mP8z8BQDwAEhQGAhKmMIQAAAABJRU5ErkJggg==',
  'base64',
)
const wish = {
  id: id(20),
  list_id: id(10),
  title: 'Espresso machine',
  description: '',
  url: '',
  shop: '',
  price_cents: null,
  currency: 'EUR',
  priority: 1,
  quantity: 1,
  position: 1,
  archived: false,
  image_id: id(30),
  has_picture: false,
  created_at: '2026-12-17T08:00:00Z',
  updated_at: '2026-12-17T08:00:00Z',
}

const list = {
  id: id(10),
  title: 'Birthday',
  occasion: '',
  event_date: null,
  greeting: '',
  share_token: null,
  reserve_open: true,
  archived: false,
  wish_count: 2,
  created_at: '2026-12-17T08:00:00Z',
  updated_at: '2026-12-17T08:00:00Z',
}

// A wish with a picture: the app shows it with an <img> from the origin of the API, which the policy
// of the image must allow (img-src).
const uploaded = {
  id: id(21),
  list_id: list.id,
  title: 'Headphones',
  description: '',
  url: '',
  shop: '',
  price_cents: null,
  currency: 'EUR',
  priority: 1,
  quantity: 1,
  position: 2,
  archived: false,
  image_id: null,
  has_picture: true,
  created_at: '2026-12-17T08:00:00Z',
  updated_at: '2026-12-17T08:00:00Z',
}

async function signedIn(page: Page, apiOrigin: string) {
  const origin = new URL(appUrl!).origin
  await page.route(`${apiOrigin}/api/**`, async (route) => {
    const request = route.request()
    const path = new URL(request.url()).pathname
    const headers = {
      'access-control-allow-origin': origin,
      'access-control-allow-credentials': 'true',
    }
    if (request.method() === 'OPTIONS') {
      await route.fulfill({
        status: 204,
        headers: {
          ...headers,
          'access-control-allow-methods': 'GET, POST, PUT, PATCH, DELETE',
          'access-control-allow-headers': 'content-type, x-csrf-token',
        },
      })
      return
    }
    const answer = (body: unknown, status = 200) => route.fulfill({ ...json(body, status), headers })
    if (path === '/api/me') return answer({ id: id(1), email: 'ada@example.com' })
    if (path === '/api/lists') return answer({ items: [list] })
    if (path === `/api/images/${wish.image_id}`) {
      return route.fulfill({ status: 200, contentType: 'image/png', body: picture, headers })
    }
    if (path === `/api/wishes/${uploaded.id}/picture`) {
      return route.fulfill({
        status: 200,
        contentType: 'image/png',
        body: picture,
        headers: { ...headers, 'cache-control': 'private, no-cache' },
      })
    }
    if (path === `/api/lists/${list.id}` && request.method() === 'GET') {
      return answer({ list, wishes: [wish, uploaded] })
    }
    if (path === `/api/lists/${list.id}` && request.method() === 'DELETE') {
      return route.fulfill({ status: 204, headers })
    }
    return answer({ type: 'about:blank', title: 'not_found', status: 404, code: 'not_found' }, 404)
  })

  await page.goto(at('/en-US'), { waitUntil: 'networkidle' })
  const check = async (label: string, probe: () => Promise<unknown>) => {
    try {
      await probe()
    } catch (error) {
      problems.push(`${label}: ${(error as Error).message.split('\n').slice(0, 12).join(' | ')}`)
      problems.push(
        `  page text: ${(await page.locator('body').innerText()).replace(/\s+/g, ' ').slice(0, 300)}`,
      )
    }
  }
  await check('the page with a person signed in', () =>
    page.getByRole('link', { name: 'Birthday' }).waitFor({ timeout: 10_000 }),
  )
  // A menu.
  await check('the language menu', async () => {
    await page.getByRole('button', { name: /^Language:/ }).click()
    await page.getByRole('menuitemradio', { name: 'Deutsch' }).waitFor({ timeout: 5000 })
    await page.keyboard.press('Escape')
    await page.getByRole('menuitemradio', { name: 'Deutsch' }).waitFor({ state: 'hidden', timeout: 5000 })
  })
  await check('the theme menu', async () => {
    await page.getByRole('button', { name: 'Theme' }).click()
    await page.getByRole('menuitemradio', { name: 'Dark' }).waitFor({ timeout: 5000 })
    await page.keyboard.press('Escape')
    await page.getByRole('menuitemradio', { name: 'Dark' }).waitFor({ state: 'hidden', timeout: 5000 })
  })
  // The pictures of the API: one that a preview stored, and one that the owner uploaded. The policy
  // of the image decides whether the browser loads them, and a violation is reported by the listener.
  await check('the pictures of a wish', async () => {
    await page.getByRole('link', { name: 'Birthday' }).click()
    const sources = [`/api/images/${wish.image_id}`, `/api/wishes/${uploaded.id}/picture`]
    for (const src of sources) await page.locator(`img[src*="${src}"]`).waitFor({ timeout: 5000 })
    await page.waitForFunction(
      (list) =>
        list.every((src) => {
          const img = document.querySelector<HTMLImageElement>(`img[src*="${src}"]`)
          return !!img && img.complete && img.naturalWidth > 0
        }),
      sources,
      { timeout: 5000 },
    )
  })
  // A dialog, and a toast from the answer of the API.
  await check('the dialog and the toast', async () => {
    await page.getByRole('button', { name: 'Delete list' }).click()
    const dialog = page.getByRole('alertdialog')
    await dialog.waitFor({ timeout: 5000 })
    await dialog.getByRole('button', { name: 'Delete' }).click()
    await page.locator('[data-sonner-toast]').first().waitFor({ timeout: 5000 })
  })
}

const browser = await chromium.launch()
try {
  const page = await browser.newPage()
  const config = await (await page.request.get(at('/config.json'))).json()
  const apiOrigin = new URL(config.api_url || appUrl).origin

  await page.addInitScript(() => {
    document.addEventListener('securitypolicyviolation', (event) => {
      console.error(`CSP violation: ${event.violatedDirective} ${event.blockedURI}`)
    })
  })
  page.on('console', (message) => {
    if (message.type() !== 'error') return
    const text = message.text()
    // The failed calls to the API (the person is not signed in) and the error the app shows for them.
    if (message.location().url.startsWith(`${apiOrigin}/api`) || /status of (401|404)/.test(text)) return
    problems.push(`console error: ${text}`)
  })
  page.on('pageerror', (error) => problems.push(`page error: ${error.message}`))

  const response = await page.goto(at('/en-US/login'), { waitUntil: 'networkidle' })
  if (response?.status() !== 200) problems.push(`/en-US/login answered ${response?.status()}`)
  // No search engine may index the app: a header and a meta tag say noindex. robots.txt lets crawlers
  // in, because a crawler that obeys Disallow never reads noindex.
  if (response?.headers()['x-robots-tag'] !== 'noindex, nofollow')
    problems.push('X-Robots-Tag is not noindex')
  const robotsMeta = await page.locator('meta[name="robots"]').getAttribute('content')
  if (!robotsMeta?.includes('noindex')) problems.push('the page has no robots meta tag with noindex')
  const robots = await page.request.get(at('/robots.txt'))
  if ((await robots.text()).includes('Disallow: /'))
    problems.push('robots.txt disallows the app, which hides noindex')
  // The favicon link carries the base path and the file is served as SVG.
  const iconHref = await page.locator('link[rel="icon"]').first().getAttribute('href')
  if (!iconHref) {
    problems.push('the page has no icon link')
  } else {
    const icon = await page.request.get(new URL(iconHref, page.url()).href)
    if (icon.status() !== 200 || !(icon.headers()['content-type'] ?? '').includes('image/svg+xml')) {
      problems.push(
        `the icon answered ${icon.status()} ${icon.headers()['content-type']}, not 200 image/svg+xml`,
      )
    }
  }
  const header = response?.headers()['content-security-policy'] ?? ''
  if (!header.includes("script-src 'self' 'sha256-")) problems.push('the policy has no script hashes')
  // A guest link carries a secret. The server sends no referrer to another site, and the page says so too.
  if (!['same-origin', 'no-referrer'].includes(response?.headers()['referrer-policy'] ?? '')) {
    problems.push('the answer has no Referrer-Policy that keeps the guest link from other sites')
  }
  if ((await page.locator('meta[name="referrer"]').getAttribute('content')) !== 'no-referrer') {
    problems.push('the page has no referrer meta tag with no-referrer')
  }

  // The links to the imprint and the privacy policy come from config.json of the running image.
  for (const href of [process.env.IMPRINT_URL, process.env.PRIVACY_URL]) {
    if (!href) continue
    await page
      .locator(`a[href="${href}"][rel="noopener noreferrer"][target="_blank"]`)
      .first()
      .waitFor({ timeout: 10_000 })
      .catch(() => problems.push(`the login page has no link to ${href}`))
  }

  // A bare guest link goes to the page with a language in front of it, from the image.
  await page.goto(at('/s/not-a-token'), { waitUntil: 'networkidle' })
  if (!new URL(page.url()).pathname.endsWith('/s/not-a-token') || !/\/(en-US|de-DE)\/s\//.test(page.url())) {
    problems.push(`the bare guest link went to ${page.url()}`)
  }

  await signedIn(page, apiOrigin)
} finally {
  await browser.close()
}

if (problems.length > 0) {
  for (const problem of problems) console.error(`image-csp: ${problem}`)
  process.exit(1)
}
console.log('image-csp: no policy violation and no console error')
