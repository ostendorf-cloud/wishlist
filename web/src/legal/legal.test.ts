// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

import { screen, within } from '@testing-library/vue'
import { beforeEach, describe, expect, it } from 'vitest'

import { routes } from '../router'
import { fakeApi, installOperator, operatorFixture, renderApp } from '../testing'
import { legalRouteRecords, pages } from './site'

const paths = ['/de/imprint', '/en/imprint', '/de/privacy', '/en/privacy']

describe('legal pages', () => {
  beforeEach(() => {
    installOperator()
  })

  it('has the four canonical routes and no terms route', () => {
    expect(legalRouteRecords.map((r) => r.path).sort()).toEqual([...paths].sort())
    expect(pages).not.toHaveProperty('terms')
    expect(routes.some((r) => r.path.includes('terms') || r.path.includes('agb'))).toBe(false)
  })

  it.each([
    ['/de/imprint', 'Impressum'],
    ['/en/imprint', 'Imprint'],
    ['/de/privacy', 'Datenschutzerklärung'],
    ['/en/privacy', 'Privacy policy'],
  ])('renders %s with the heading %s and one main landmark', async (path, heading) => {
    await renderApp(fakeApi(), path)

    expect(await screen.findByRole('heading', { name: heading, level: 1 })).toBeVisible()
    expect(screen.getAllByRole('main')).toHaveLength(1)
  })

  it.each([
    ['/de/imprint', 'Kontakt', 'Umsatzsteuer-ID'],
    ['/en/imprint', 'Contact', 'VAT ID'],
  ])('states the operator on %s', async (path, contact, vat) => {
    await renderApp(fakeApi(), path)
    const main = within(await screen.findByRole('main'))

    // The address stands twice: under the imprint heading and under the MStV heading.
    expect(main.getAllByText(/Erika Mustermann/)).toHaveLength(2)
    expect(main.getAllByText(/Musterstr\. 12/)).toHaveLength(2)
    expect(main.getAllByText(/12345 Musterstadt/)).toHaveLength(2)
    expect(main.getByRole('heading', { name: contact })).toBeVisible()
    expect(main.getByRole('heading', { name: vat })).toBeVisible()
    expect(main.getByRole('link', { name: operatorFixture.phone })).toHaveAttribute(
      'href',
      'tel:+49301234567',
    )
    expect(main.getByRole('link', { name: operatorFixture.email })).toHaveAttribute(
      'href',
      `mailto:${operatorFixture.email}`,
    )
    expect(main.getByText(/DE123456789/)).toBeVisible()
  })

  it.each(paths)('has no dispute resolution section on %s', async (path) => {
    await renderApp(fakeApi(), path)
    const main = await screen.findByRole('main')

    expect(main.textContent).not.toMatch(
      /Streitbeilegung|Verbraucherschlichtung|dispute resolution/i,
    )
  })

  it.each(['/de/privacy', '/en/privacy'])('states only what exists today on %s', async (path) => {
    await renderApp(fakeApi(), path)
    const text = (await screen.findByRole('main')).textContent ?? ''

    // Guests exist since the share link: the page names their cookie.
    expect(text).toMatch(/__Host-guest/)
    expect(text).toContain(operatorFixture.email)
    expect(text).toMatch(/IP/)
  })

  it.each([
    ['/de/privacy', /Art\. 6 Abs\. 1 lit\. f DSGVO/, /ein Schlüssel für alle geteilten Listen/],
    ['/en/privacy', /Art\. 6\(1\)\(f\) GDPR/, /one key applies to all shared lists/],
  ])(
    'names the basis and the one key of all lists for the guest cookie on %s',
    async (path, basis, allLists) => {
      await renderApp(fakeApi(), path)
      const text = (await screen.findByRole('main')).textContent ?? ''

      expect(text).toMatch(basis)
      expect(text).toMatch(allLists)
    },
  )

  it.each(['/de/privacy', '/en/privacy'])(
    'names the session cookie and the 24 hours of unconfirmed accounts on %s',
    async (path) => {
      await renderApp(fakeApi(), path)
      const text = (await screen.findByRole('main')).textContent ?? ''

      expect(text).toContain('__Host-session')
      expect(text).toMatch(/\b24\b/)
      expect(text).toMatch(/TOTP/)
      expect(text).toMatch(/Argon2id/)
      expect(text).toMatch(/CSRF/)
      expect(text).not.toMatch(/Anmeldung ist derzeit nicht möglich|sets no cookies/)
      expect(text).not.toMatch(/Signing in is not possible/)
    },
  )

  it.each(['/de/privacy', '/en/privacy'])(
    'names the sign in cookie and the identity data of the provider on %s',
    async (path) => {
      await renderApp(fakeApi(), path)
      const text = (await screen.findByRole('main')).textContent ?? ''

      expect(text).toContain('__Host-login')
      expect(text).toContain('__Host-session')
      expect(text).toMatch(/Issuer/i)
      expect(text).toMatch(/Subject/i)
      expect(text).toMatch(/openid, profile/)
      expect(text).toMatch(/owner_identities|owner-/)
      // The first sentence of the storage section must no longer promise one cookie.
      expect(text).not.toMatch(/ein einziges Cookie|a single cookie/)
    },
  )

  it.each([
    ['/de/privacy', /nur dann ein Konto für sie an, wenn die Registrierung geöffnet ist/],
    ['/en/privacy', /creates an account for it only if\s+registration is open/],
  ])('states the registration rule for an unknown identity on %s', async (path, rule) => {
    await renderApp(fakeApi(), path)
    const text = (await screen.findByRole('main')).textContent ?? ''

    expect(text).toMatch(rule)
  })

  it.each([
    ['/de/privacy', /Cookie govue-language enthält nur den Code der gewählten Sprache/],
    ['/en/privacy', /cookie govue-language contains only the code of the chosen language/],
  ])('names the language cookie and what it holds on %s', async (path, sentence) => {
    await renderApp(fakeApi(), path)
    const text = (await screen.findByRole('main')).textContent ?? ''

    expect(text).toMatch(sentence)
    expect(text).not.toMatch(/does not set that cookie itself|setzt dieses Cookie\s+nicht selbst/)
    expect(text).not.toMatch(/single cookie|einziges Cookie/)
  })

  it.each([
    ['/de/privacy', /höchstens vier\s+Cookies/],
    ['/en/privacy', /at most four cookies/],
  ])('counts all four cookies in the storage section on %s', async (path, count) => {
    await renderApp(fakeApi(), path)
    const text = (await screen.findByRole('main')).textContent ?? ''

    expect(text).toMatch(count)
    for (const name of ['govue-language', '__Host-session', '__Host-login', '__Host-guest']) {
      expect(text).toContain(name)
    }
    expect(text).not.toMatch(/höchstens drei|at most three/)
  })

  it.each([
    [
      '/de/privacy',
      /spätestens bei einer der nächsten Anfragen entfernt/,
      /mindestens einmal pro Minute/,
    ],
    [
      '/en/privacy',
      /removed at the latest at one of the next requests/,
      /at least once per minute/,
    ],
  ])('says the limiter tidies up on a request only, on %s', async (path, yes, no) => {
    await renderApp(fakeApi(), path)
    const text = (await screen.findByRole('main')).textContent ?? ''

    expect(text).toMatch(yes)
    expect(text).not.toMatch(no)
  })

  it.each([
    ['/de/privacy', ['Inhalte Ihres Kontos', 'Anlass']],
    ['/en/privacy', ['Content of your account', 'occasion']],
  ])('lists what an account stores on %s', async (path, [heading, occasion]) => {
    await renderApp(fakeApi(), path)
    const main = within(await screen.findByRole('main'))
    const text = main.getByRole('heading', { name: heading }).parentElement?.textContent ?? ''

    expect(text).toMatch(new RegExp(occasion))
    // The owner marks no wish as a group gift any more: any wish takes a pledge.
    expect(text).not.toMatch(/group gift|gemeinsames Geschenk|Gruppengeschenk/i)
    expect(text).toMatch(/owner-/)
    for (const word of [
      'Priorität|priority',
      'Preis|price',
      'Geschäft|shop',
      'Internetadresse|web address',
    ]) {
      expect(text).toMatch(new RegExp(word))
    }
  })

  it.each([
    ['/de/privacy', 'Besucherstatistik mit Umami', /Routenmuster/, /Do Not Track/, /\/24/, /\/48/],
    [
      '/en/privacy',
      'Visitor statistics with Umami',
      /route pattern/,
      /Do Not Track/,
      /\/24/,
      /\/48/,
    ],
  ])('states what the page view counting reports on %s', async (path, heading, ...fragments) => {
    await renderApp(fakeApi(), path)
    const element = await screen.findByRole('main')

    expect(within(element).getByRole('heading', { name: heading })).toBeVisible()
    const text = element.textContent ?? ''
    for (const fragment of fragments) {
      expect(text).toMatch(fragment)
    }
    expect(text).toMatch(/Global Privacy Control/)
  })

  it.each([
    [
      '/de/privacy',
      [
        /eigener Hardware in Deutschland/,
        /nach 30 Tagen automatisch gelöscht/,
        /nach 14 Monaten/,
        /Art\. 6 Abs\. 1 lit\. f DSGVO/,
        /Art\. 6 Abs\. 1 lit\. b DSGVO/,
        /Protokoll, Domain und gegebenenfalls Port/,
        /die Adresse, die dieser als Ihre meldet/,
      ],
      [/Wenn die Besucherstatistik eingeschaltet ist/, /Hetzner/, /Protokoll und Domain/],
    ],
    [
      '/en/privacy',
      [
        /own hardware in Germany/,
        /deleted after 30 days/,
        /after 14 months/,
        /Art\. 6\(1\)\(f\) GDPR/,
        /Art\. 6\(1\)\(b\) GDPR/,
        /protocol, domain and, where applicable, port/,
        /the address the ingress reports as yours/,
      ],
      [/When visitor statistics are switched on/, /Hetzner/, /protocol and domain/],
    ],
  ] as const)('states the operator facts and drops the hedging on %s', async (path, yes, no) => {
    await renderApp(fakeApi(), path)
    const text = ((await screen.findByRole('main')).textContent ?? '').replace(/\s+/g, ' ')

    for (const fragment of yes) {
      expect(text).toMatch(fragment)
    }
    for (const fragment of no) {
      expect(text).not.toMatch(fragment)
    }
  })

  it.each(paths)('has a back link to the start page that exists, on %s', async (path) => {
    await renderApp(fakeApi(), path)
    const main = within(await screen.findByRole('main'))
    const back = main.getAllByRole('link')[0]

    expect(back).toHaveAttribute('href', '/')
  })

  it('notes in English that the German text is binding, and not in German', async () => {
    await renderApp(fakeApi(), '/en/privacy')
    expect(await screen.findByText(/German version is the legally binding one/)).toBeVisible()
    expect(screen.getByRole('link', { name: 'View the German version' })).toHaveAttribute(
      'href',
      '/de/privacy',
    )
  })

  it.each([
    ['/de/imprint', 'de'],
    ['/en/privacy', 'en'],
    ['/', 'en'],
    ['/lists/new', 'en'],
  ])('links the legal pages of its own language in the footer on %s', async (path, code) => {
    await renderApp(fakeApi(), path)
    const nav = within(screen.getByRole('contentinfo'))

    const links = nav.getAllByRole('link').map((a) => a.getAttribute('href'))
    expect(links).toEqual([`/${code}/imprint`, `/${code}/privacy`])
  })
})
