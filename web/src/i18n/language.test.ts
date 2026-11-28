// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

import { cleanup, screen, within } from '@testing-library/vue'
import userEvent from '@testing-library/user-event'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

import { fakeApi, fakeAuth, renderApp } from '../testing'

const COOKIE = 'govue-language'

function browserLanguages(...languages: string[]): void {
  vi.stubGlobal('navigator', { languages, language: languages[0] })
}

function clearChoice(): void {
  document.cookie = `${COOKIE}=; Path=/; Max-Age=0`
}

function storedChoice(): string | undefined {
  const entry = document.cookie.split('; ').find((part) => part.startsWith(`${COOKIE}=`))
  return entry?.slice(COOKIE.length + 1)
}

const production = { locale: null, storage: { kind: 'cookie' } } as const

beforeEach(() => {
  clearChoice()
  browserLanguages('en-US')
})

afterEach(() => {
  cleanup()
  clearChoice()
  vi.unstubAllGlobals()
})

describe('which language a visitor gets', () => {
  it('follows the browser when nothing was chosen', async () => {
    browserLanguages('en-GB')
    await renderApp(fakeApi(), '/', fakeAuth(), production)

    expect(await screen.findByRole('heading', { name: 'Your lists', level: 1 })).toBeVisible()
    expect(document.documentElement.lang).toBe('en')
  })

  it('takes the first language of the browser that the site has', async () => {
    browserLanguages('fr-FR', 'de-AT', 'en')
    await renderApp(fakeApi(), '/', fakeAuth(), production)

    expect(await screen.findByRole('heading', { name: 'Deine Listen', level: 1 })).toBeVisible()
  })

  it('speaks German when the browser asks for nothing the site has', async () => {
    browserLanguages('fr-FR')
    await renderApp(fakeApi(), '/', fakeAuth(), production)

    expect(await screen.findByRole('heading', { name: 'Deine Listen', level: 1 })).toBeVisible()
    expect(document.documentElement.lang).toBe('de')
  })

  it('prefers the cookie of an earlier choice over the browser', async () => {
    browserLanguages('en-US')
    document.cookie = `${COOKIE}=de; Path=/`
    await renderApp(fakeApi(), '/', fakeAuth(), production)

    expect(await screen.findByRole('heading', { name: 'Deine Listen', level: 1 })).toBeVisible()
  })

  it('ignores a cookie with a language the site does not have', async () => {
    browserLanguages('en-US')
    document.cookie = `${COOKIE}=fr; Path=/`
    await renderApp(fakeApi(), '/', fakeAuth(), production)

    expect(await screen.findByRole('heading', { name: 'Your lists', level: 1 })).toBeVisible()
  })

  it('lets the path decide on a legal page, whatever was chosen', async () => {
    document.cookie = `${COOKIE}=en; Path=/`
    await renderApp(fakeApi(), '/de/imprint', fakeAuth(), production)

    expect(await screen.findByRole('heading', { name: 'Impressum', level: 1 })).toBeVisible()
  })
})

describe('the language switch', () => {
  it('changes every text on the page and stores the choice in the cookie', async () => {
    browserLanguages('en-US')
    await renderApp(fakeApi(), '/', fakeAuth(), production)
    expect(await screen.findByRole('heading', { name: 'Your lists', level: 1 })).toBeVisible()

    await userEvent.selectOptions(
      within(screen.getByRole('banner')).getByRole('combobox', { name: 'Language' }),
      'de',
    )

    expect(await screen.findByRole('heading', { name: 'Deine Listen', level: 1 })).toBeVisible()
    expect(screen.getByRole('link', { name: 'Zum Inhalt springen' })).toBeVisible()
    expect(document.documentElement.lang).toBe('de')
    expect(storedChoice()).toBe('de')
  })

  it('keeps an explicit choice over a reload, against the browser language', async () => {
    browserLanguages('en-US')
    await renderApp(fakeApi(), '/', fakeAuth(), production)
    await userEvent.selectOptions(await screen.findByRole('combobox', { name: 'Language' }), 'de')
    expect(await screen.findByRole('heading', { name: 'Deine Listen', level: 1 })).toBeVisible()

    // A reload: the page is gone, the cookie stays, the browser still says English.
    cleanup()
    await renderApp(fakeApi(), '/', fakeAuth(), production)

    expect(await screen.findByRole('heading', { name: 'Deine Listen', level: 1 })).toBeVisible()
  })

  it('words the dates and amounts of a list in the language of the page', async () => {
    const api = fakeApi()
    browserLanguages('de-DE')
    await renderApp(api, '/', fakeAuth(), production)

    expect(await screen.findByText('Am 1. Mai 2030')).toBeVisible()
  })
})

describe('a visitor without an account', () => {
  it('gets the sign in page in the language of the browser, with the switch', async () => {
    browserLanguages('de-DE')
    await renderApp(fakeApi(), '/login', fakeAuth({ signedIn: false }), production)

    expect(await screen.findByRole('heading', { name: 'Anmelden', level: 1 })).toBeVisible()
    expect(within(screen.getByRole('banner')).getByRole('combobox')).toBeVisible()
  })

  it('can switch the language without signing in', async () => {
    browserLanguages('de-DE')
    await renderApp(fakeApi(), '/login', fakeAuth({ signedIn: false }), production)

    await userEvent.selectOptions(await screen.findByRole('combobox', { name: 'Sprache' }), 'en')

    expect(await screen.findByRole('heading', { name: 'Sign in', level: 1 })).toBeVisible()
    expect(storedChoice()).toBe('en')
  })

  it('keeps the closed registration notice in both languages', async () => {
    const auth = fakeAuth({ signedIn: false, registrationOpen: false })
    browserLanguages('en-US')
    await renderApp(fakeApi(), '/signup', auth, production)
    expect(await screen.findByText('Registration is closed')).toBeVisible()

    cleanup()
    browserLanguages('de-DE')
    await renderApp(fakeApi(), '/signup', auth, { locale: null, storage: { kind: 'none' } })
    expect(await screen.findByText('Die Registrierung ist geschlossen')).toBeVisible()
  })
})

describe('the legal pages', () => {
  it('link to the same page in the other language, as the server redirects by path', async () => {
    await renderApp(fakeApi(), '/en/privacy', fakeAuth({ signedIn: false }), production)

    const group = within(screen.getByRole('banner')).getByRole('group', { name: 'Language' })
    expect(within(group).getByRole('link', { name: 'Deutsch' })).toHaveAttribute(
      'href',
      '/de/privacy',
    )
    expect(within(group).getByRole('link', { name: 'English' })).toHaveAttribute(
      'href',
      '/en/privacy',
    )
  })

  it('switch language through the router without a reload', async () => {
    const { router } = await renderApp(
      fakeApi(),
      '/en/privacy',
      fakeAuth({ signedIn: false }),
      production,
    )

    await userEvent.click(screen.getByRole('link', { name: 'Deutsch' }))

    expect(router.currentRoute.value.fullPath).toBe('/de/privacy')
    expect(
      await screen.findByRole('heading', { name: 'Datenschutzerklärung', level: 1 }),
    ).toBeVisible()
  })
})
