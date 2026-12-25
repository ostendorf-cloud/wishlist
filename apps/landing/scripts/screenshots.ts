// SPDX-License-Identifier: Apache-2.0

// `task landing:screenshots`: takes the pictures of the hero from the real web app.
//
// It starts the mock API of the browser tests of the app and the static build of the app, opens
// the board in Chromium in both languages and both themes, and writes optimized WebP files into
// public/screenshots. The files are committed. Run it again when the web app changes its look.
//
// The static build of the app must exist: the task builds it first.
import { type ChildProcess, spawn } from 'node:child_process'
import { mkdir, readdir, rm, writeFile } from 'node:fs/promises'
import { join } from 'node:path'
import { fileURLToPath } from 'node:url'
import { chromium } from '@playwright/test'
import sharp from 'sharp'
import { locales } from '../shared/settings.ts'
import { shotHeight, shotName, shotScales, shotWidth, themes } from '../shared/shots.ts'

const appDir = fileURLToPath(new URL('../../app', import.meta.url))
const outDir = fileURLToPath(new URL('../public/screenshots', import.meta.url))
// The mock API allows the origin of the static build on port 4173 only, so the ports are the ones
// of the browser tests of the app. Stop `task check:web-e2e` before this task.
const zoomOut = 1.25
const apiPort = 8787
const appPort = 4173
const apiOrigin = `http://127.0.0.1:${apiPort}`
const appOrigin = `http://127.0.0.1:${appPort}`

// What the picture shows: the page a guest opens from the link of a list. Two other guests took and
// pledged before, so the page shows a wish that is taken, one that is partly taken, one with a
// pledge and one that is open. The texts are in the language of the picture.
interface Shown {
  appLocale: string
  list: { title: string; occasion: string; greeting: string }
  wishes: {
    title: string
    description: string
    shop: string
    price: number
    priority: number
    quantity: number
  }[]
  names: [string, string, string]
}
const shown: Record<string, Shown> = {
  'en-US': {
    appLocale: 'en-US',
    list: {
      title: 'Ada turns 40',
      occasion: 'Birthday',
      greeting: 'Thank you for helping me celebrate. Take what you like, I will not know who took what.',
    },
    wishes: [
      {
        title: 'Espresso machine',
        description: 'A small one for the kitchen, with a steam wand.',
        shop: 'Kaffeeland',
        price: 14990,
        priority: 2,
        quantity: 1,
      },
      {
        title: 'Hiking boots',
        description: 'Size 40, waterproof.',
        shop: 'Trailhouse',
        price: 12900,
        priority: 1,
        quantity: 1,
      },
      {
        title: 'Seasonal baking book',
        description: 'Cakes and bread for every month.',
        shop: 'Bookshop Nord',
        price: 2800,
        priority: 1,
        quantity: 2,
      },
      {
        title: 'Picnic blanket',
        description: 'Large and waterproof on one side.',
        shop: 'Outdoor Corner',
        price: 3900,
        priority: 0,
        quantity: 1,
      },
    ],
    names: ['Grandma', 'Uncle Tom', 'Mia'],
  },
  'de-DE': {
    appLocale: 'de-DE',
    list: {
      title: 'Ada wird 40',
      occasion: 'Geburtstag',
      greeting:
        'Schön, dass ihr mit mir feiert. Sucht euch aus, was ihr schenken möchtet. Ich erfahre nicht, wer was übernimmt.',
    },
    wishes: [
      {
        title: 'Espressomaschine',
        description: 'Eine kleine für die Küche, mit Dampfdüse.',
        shop: 'Kaffeeland',
        price: 14990,
        priority: 2,
        quantity: 1,
      },
      {
        title: 'Wanderschuhe',
        description: 'Größe 40, wasserdicht.',
        shop: 'Trailhaus',
        price: 12900,
        priority: 1,
        quantity: 1,
      },
      {
        title: 'Backbuch für jede Jahreszeit',
        description: 'Kuchen und Brot für jeden Monat.',
        shop: 'Buchhandlung Nord',
        price: 2800,
        priority: 1,
        quantity: 2,
      },
      {
        title: 'Picknickdecke',
        description: 'Groß und mit wasserdichter Unterseite.',
        shop: 'Outdoor-Ecke',
        price: 3900,
        priority: 0,
        quantity: 1,
      },
    ],
    names: ['Oma', 'Onkel Tom', 'Mia'],
  },
}

// A client of the mock API with its own cookies: the owner who makes the list, and the guests who
// took and pledged before the picture. The mock API accepts a change from the origin of the app only.
class Client {
  private jar = new Map<string, string>()

  async call(method: string, path: string, body?: unknown): Promise<unknown> {
    const headers: Record<string, string> = {
      Origin: appOrigin,
      Cookie: [...this.jar].map(([name, value]) => `${name}=${value}`).join('; '),
    }
    const csrf = this.jar.get('wishlist_csrf')
    if (csrf) headers['X-CSRF-Token'] = csrf
    if (body !== undefined) headers['Content-Type'] = 'application/json'
    const response = await fetch(`${apiOrigin}${path}`, {
      method,
      headers,
      body: body === undefined ? undefined : JSON.stringify(body),
    })
    for (const line of response.headers.getSetCookie()) {
      const [pair = ''] = line.split(';')
      const [name = '', ...value] = pair.split('=')
      this.jar.set(name, value.join('='))
    }
    if (!response.ok)
      throw new Error(`${method} ${path} answered ${response.status} ${await response.text()}`)
    return response.status === 204 ? null : response.json()
  }
}

/** Makes the list of the picture and returns the token of its guest link. */
async function seed(locale: string): Promise<string> {
  const data = shown[locale]!
  // Every picture starts from empty data, so the accounts and the guests do not pile up.
  await fetch(`${apiOrigin}/__mock/reset`, { method: 'POST' })
  const owner = new Client()
  await owner.call('POST', '/api/auth/signup', {
    email: `ada-${locale}@example.com`,
    password: 'a long password',
  })
  const list = (await owner.call('POST', '/api/lists', data.list)) as { id: string }
  const wishes: { id: string }[] = []
  for (const wish of data.wishes) {
    wishes.push(
      (await owner.call('POST', `/api/lists/${list.id}/wishes`, {
        title: wish.title,
        description: wish.description,
        shop: wish.shop,
        price_cents: wish.price,
        currency: 'EUR',
        priority: wish.priority,
        quantity: wish.quantity,
      })) as { id: string },
    )
  }
  const shared = (await owner.call('POST', `/api/lists/${list.id}/share`)) as { share_token: string }
  const token = shared.share_token
  const [first, second, third] = data.names
  const guestA = new Client()
  const guestB = new Client()
  const guestC = new Client()
  const wish = (index: number) => `/api/shared/${token}/wishes/${wishes[index]!.id}`
  // Two guests chip in for the espresso machine, one takes the boots and one takes one book.
  await guestA.call('PUT', `${wish(0)}/pledge`, { amount_cents: 6000, name: first })
  await guestB.call('PUT', `${wish(0)}/pledge`, { amount_cents: 4000, name: second })
  await guestC.call('PUT', `${wish(1)}/reservation`, { quantity: 1, name: third })
  await guestA.call('PUT', `${wish(2)}/reservation`, { quantity: 1, name: first })
  return token
}

const children: ChildProcess[] = []

function start(script: string, env: Record<string, string>) {
  const child = spawn('node', [script], { cwd: appDir, env: { ...process.env, ...env }, stdio: 'ignore' })
  children.push(child)
}

async function waitFor(url: string) {
  for (let attempt = 0; attempt < 100; attempt++) {
    try {
      if ((await fetch(url)).ok) return
    } catch {
      // Not up yet.
    }
    await new Promise((resolve) => setTimeout(resolve, 200))
  }
  throw new Error(`${url} did not answer`)
}

try {
  start('e2e/mock-api.ts', { E2E_API_PORT: String(apiPort) })
  start('e2e/static-server.ts', {
    E2E_APP_PORT: String(appPort),
    E2E_API_URL: apiOrigin,
  })
  await waitFor(`${apiOrigin}/health`)
  await waitFor(`${appOrigin}/config.json`)

  await mkdir(outDir, { recursive: true })
  // A name that no longer belongs to the set goes away.
  const wanted = new Set(
    locales.flatMap((locale) =>
      themes.flatMap((theme) => shotScales.map((scale) => shotName(locale, theme, scale))),
    ),
  )
  for (const name of await readdir(outDir)) {
    if (!wanted.has(name)) await rm(join(outDir, name))
  }

  const browser = await chromium.launch()
  try {
    for (const locale of locales) {
      for (const theme of themes) {
        const context = await browser.newContext({
          // The page of a guest is a narrow column that is tall. The browser is larger than the
          // picture and the picture is scaled down, so more of the page fits in.
          viewport: { width: shotWidth * zoomOut, height: shotHeight * zoomOut },
          deviceScaleFactor: Math.max(...shotScales) / zoomOut,
          colorScheme: theme,
          locale,
          reducedMotion: 'reduce',
        })
        const token = await seed(locale)
        const page = await context.newPage()
        await page.goto(`${appOrigin}/${shown[locale]!.appLocale}/s/${token}`, { waitUntil: 'networkidle' })
        // The page shows the title of the list and the wishes. Wait for the last wish, then the fonts.
        await page.getByRole('heading', { name: shown[locale]!.wishes.at(-1)!.title }).waitFor()
        await page.evaluate(() => document.fonts.ready)
        const picture = await page.screenshot({ type: 'png' })
        await context.close()

        for (const scale of shotScales) {
          const width = shotWidth * scale
          const webp = await sharp(picture)
            .resize({ width })
            .webp({ quality: 82, effort: 6, smartSubsample: true })
            .toBuffer()
          const name = shotName(locale, theme, scale)
          await writeFile(join(outDir, name), webp)
          console.log(`${name}: ${(webp.length / 1024).toFixed(0)} KiB`)
        }
      }
    }
  } finally {
    await browser.close()
  }
} finally {
  for (const child of children) child.kill()
}
