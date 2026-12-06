// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

import { render } from '@testing-library/vue'
import { describe, expect, it } from 'vitest'
import { createSSRApp, h } from 'vue'
import { renderToString } from 'vue/server-renderer'

import { files } from '../prerender'
import { installOperator, operatorFixture } from '../testing'
import ImprintTextDe from './ImprintTextDe.vue'
import ImprintTextEn from './ImprintTextEn.vue'
import {
  fieldToken,
  lineTokens,
  OPERATOR_TOKENS,
  tokenOperator,
  type Operator,
  type OptionalKey,
} from './operator'
import PrivacyTextDe from './PrivacyTextDe.vue'
import PrivacyTextEn from './PrivacyTextEn.vue'

const OPTIONAL_FIELDS: OptionalKey[] = [
  'country',
  'phone',
  'representative',
  'register',
  'vatId',
  'contentResponsible',
  'dataProtection',
]

/** What govue's operator.Fill does to a page: lines of empty fields go, tokens become values. */
function fillTokens(page: string, operator: Operator): string {
  let out = page
  for (const field of OPTIONAL_FIELDS) {
    const { begin, end } = lineTokens(field)
    const line = new RegExp(`${begin}([\\s\\S]*?)${end}`, 'g')
    out = out.replace(line, operator[field] ? '$1' : '')
  }
  for (const field of Object.keys(tokenOperator()) as (keyof Operator)[]) {
    out = out.split(fieldToken(field)).join(operator[field] ?? '')
  }
  return out
}

function squash(text: string | null): string {
  return (text ?? '').replace(/\s+/g, ' ').trim()
}

const template = `<!doctype html>
<html lang="en" data-theme="wishlist">
  <head><meta charset="UTF-8" /><title>wishlist</title><meta name="wishlist-operator" content="__WISHLIST_OPERATOR__" /><!--app-head--></head>
  <body><div id="app"><!--app-html--></div></body>
</html>`

describe('prerender of the legal pages', () => {
  it('writes the four pages and the sitemap, and nothing for terms', async () => {
    const out = await files(template)

    expect(out.map((f) => f.path).sort()).toEqual([
      'de/imprint/index.html',
      'de/privacy/index.html',
      'en/imprint/index.html',
      'en/privacy/index.html',
      'sitemap.xml',
    ])
  })

  it('gives every page its language and the exact footer links of that language', async () => {
    const out = await files(template)

    for (const file of out.filter((f) => f.path.endsWith('.html'))) {
      const code = file.path.slice(0, 2)
      expect(file.content).toContain(`<html lang="${code}"`)
      expect(file.content).toContain(`href="/${code}/imprint"`)
      expect(file.content).toContain(`href="/${code}/privacy"`)
      expect(file.content).toContain(
        `rel="canonical" href="https://my-wishes.de/${file.path.replace('/index.html', '')}"`,
      )
      expect(file.content).not.toContain('/terms')
      expect(file.content).not.toContain('/agb')
    }
  })

  it('gives every page its own title', async () => {
    const out = await files(template)
    const titles = out
      .filter((f) => f.path.endsWith('.html'))
      .map((f) => /<title>([^<]*)<\/title>/.exec(f.content)?.[1])

    expect(titles.sort()).toEqual([
      'Datenschutzerklärung | Wishlist',
      'Impressum | Wishlist',
      'Imprint | Wishlist',
      'Privacy policy | Wishlist',
    ])
  })

  it('keeps the operator placeholder for the server and writes no operator fact', async () => {
    const out = (await files(template)).filter((f) => f.path.endsWith('.html'))

    for (const file of out) {
      // The server swaps the placeholder at start. The page carries no name before that.
      expect(file.content).toContain('content="__WISHLIST_OPERATOR__"')
      expect(file.content).not.toMatch(/mailto:|tel:/)
      expect(file.content).not.toContain(operatorFixture.name)
      expect(file.content).not.toContain(operatorFixture.email)
    }
  })

  it('writes the tokens of operator.Fill into the text of every page', async () => {
    const out = (await files(template)).filter((f) => f.path.endsWith('.html'))

    for (const file of out) {
      for (const field of ['name', 'street', 'postalCode', 'city', 'email'] as const) {
        expect(file.content).toContain(fieldToken(field))
      }
      // No page shows the fallback: the tokens are the operator until the server fills them.
      expect(file.content).not.toMatch(/JavaScript/)
      // A token sits in text. It is never in an attribute.
      const page = new DOMParser().parseFromString(file.content, 'text/html')
      expect(page.body.textContent).toContain(fieldToken('name'))
      for (const element of page.querySelectorAll('*')) {
        for (const attribute of element.attributes) {
          expect(attribute.value).not.toContain('__GOVUE_OPERATOR_')
        }
      }
    }
  })

  it('puts each optional line between its tokens, touching the markup', async () => {
    const out = await files(template)
    const imprint = out.find((f) => f.path === 'de/imprint/index.html')?.content ?? ''
    const privacy = out.find((f) => f.path === 'en/privacy/index.html')?.content ?? ''

    for (const field of ['representative', 'register', 'vatId', 'contentResponsible'] as const) {
      const { begin, end } = lineTokens(field)
      expect(imprint).toMatch(
        new RegExp(`${begin}<(p|section)[ >][\\s\\S]*?</(p|section)>${end}`),
      )
    }
    expect(imprint).toContain(`${lineTokens('representative').begin}<p>Vertreten durch: `)
    expect(imprint).toContain(`${lineTokens('country').begin}<br>`)
    expect(imprint).toContain(`${lineTokens('phone').begin}Telefon:`)
    expect(imprint).toContain(`<br>${lineTokens('phone').end}`)
    expect(privacy).toContain(`${lineTokens('dataProtection').begin}<p>Data protection: `)
    expect(privacy).toContain(`</p>${lineTokens('dataProtection').end}`)
    expect(imprint).not.toMatch(/__GOVUE_OPERATOR_(BEGIN|END)_[A-Z_]+__\s/)
  })

  // The chain with cmd/wishlist TestTheServedLegalPagesNameTheOperatorWithoutAScript: the
  // prerender writes tokens, the Go server fills them, and the browser renders the same text
  // from the meta tag. This fills in JavaScript the way govue's operator.Fill does and compares.
  it.each([
    ['ImprintTextDe', ImprintTextDe],
    ['ImprintTextEn', ImprintTextEn],
    ['PrivacyTextDe', PrivacyTextDe],
    ['PrivacyTextEn', PrivacyTextEn],
  ] as const)(
    'reads the same after the server fills the tokens as the browser renders %s',
    async (_name, component) => {
      const app = createSSRApp({ render: () => h(component) })
      app.provide(OPERATOR_TOKENS, true)
      const prerendered = await renderToString(app)

      const filled = fillTokens(prerendered, operatorFixture)
      expect(filled).not.toContain('__GOVUE_OPERATOR_')
      const served = squash(new DOMParser().parseFromString(filled, 'text/html').body.textContent)

      installOperator(operatorFixture)
      const { container } = render(component)

      expect(served).toBe(squash(container.textContent))
      expect(served).toContain(operatorFixture.name)
      expect(served).toContain(operatorFixture.street)
    },
  )

  it('lists the four pages in the sitemap on one origin', async () => {
    const sitemap = (await files(template)).find((f) => f.path === 'sitemap.xml')?.content ?? ''
    const locs = [...sitemap.matchAll(/<loc>([^<]+)<\/loc>/g)].map((m) => m[1])

    expect(locs.sort()).toEqual(
      ['de', 'en']
        .flatMap((c) => ['imprint', 'privacy'].map((p) => `https://my-wishes.de/${c}/${p}`))
        .sort(),
    )
  })
})
