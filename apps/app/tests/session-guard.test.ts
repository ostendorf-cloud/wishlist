// SPDX-License-Identifier: Apache-2.0

import { describe, expect, it } from 'vitest'
import {
  guardSession,
  legacyLocalePath,
  pathBelowLocale,
  pickLocale,
  safeReturnPath,
  type GuardDeps,
  type Owner,
} from '../app/utils/session-guard'

const locales = ['en-US', 'de-DE']
const ada: Owner = { id: '1', email: 'ada@example.com', totp_enabled: false }

function deps(owner: Owner | null | Error): GuardDeps & { calls: number } {
  const state = { calls: 0 }
  return {
    locale: 'en-US',
    locales,
    loadSession: async () => {
      state.calls += 1
      if (owner instanceof Error) throw owner
      return owner
    },
    get calls() {
      return state.calls
    },
  }
}

describe('pathBelowLocale', () => {
  it.each([
    ['/en-US', '/'],
    ['/en-US/', '/'],
    ['/de-DE/login', '/login'],
    ['/en-US/lists/1/edit', '/lists/1/edit'],
    ['/english', null],
    ['/s/abc', null],
    ['/', null],
  ])('%s gives %s', (path, want) => {
    expect(pathBelowLocale(path, locales)).toBe(want)
  })
})

describe('guardSession', () => {
  const cases: {
    name: string
    to: string
    returnTo?: string | null
    owner: Owner | null | Error
    want: unknown
    asks: boolean
  }[] = [
    { name: 'a guest page needs no session', to: '/en-US/s/abc', owner: null, want: null, asks: false },
    {
      name: 'a page of the owner goes to the login page and keeps the way back',
      to: '/en-US/lists/new',
      owner: null,
      want: { redirect: '/en-US/login?return_to=%2Fen-US%2Flists%2Fnew' },
      asks: true,
    },
    {
      name: 'the dashboard goes to the login page without a way back to the login page itself',
      to: '/de-DE',
      owner: null,
      want: { redirect: '/en-US/login?return_to=%2Fde-DE' },
      asks: true,
    },
    {
      name: 'the login page is open without a session',
      to: '/en-US/login',
      owner: null,
      want: null,
      asks: true,
    },
    {
      name: 'the signup page is open without a session',
      to: '/de-DE/signup',
      owner: null,
      want: null,
      asks: true,
    },
    {
      name: 'a page of the owner opens with a session',
      to: '/en-US/lists/1',
      owner: ada,
      want: null,
      asks: true,
    },
    {
      name: 'the login page of a signed-in owner goes to the lists',
      to: '/en-US/login',
      owner: ada,
      want: { redirect: '/en-US' },
      asks: true,
    },
    {
      name: 'the login page of a signed-in owner goes back to the wanted page',
      to: '/en-US/login',
      returnTo: '/en-US/lists/1',
      owner: ada,
      want: { redirect: '/en-US/lists/1' },
      asks: true,
    },
    {
      name: 'a way back to another site is ignored',
      to: '/en-US/login',
      returnTo: '//evil.example/en-US/lists',
      owner: ada,
      want: { redirect: '/en-US' },
      asks: true,
    },
    {
      name: 'an API that cannot be reached is not a missing session',
      to: '/en-US/lists/1',
      owner: new Error('down'),
      want: { unavailable: true },
      asks: true,
    },
    { name: 'a path outside the locales passes', to: '/s/abc', owner: null, want: null, asks: false },
  ]
  it.each(cases)('$name', async ({ to, returnTo, owner, want, asks }) => {
    const d = deps(owner)
    expect(await guardSession({ path: to, fullPath: to }, returnTo ?? null, d)).toEqual(want)
    expect(d.calls).toBe(asks ? 1 : 0)
  })
})

describe('safeReturnPath', () => {
  it.each([
    ['/en-US', '/en-US'],
    ['/en-US/lists/1?x=1', '/en-US/lists/1?x=1'],
    ['//evil.example', null],
    ['/\\evil.example', null],
    ['https://evil.example', null],
    ['/en-US/login', null],
    ['/en-US/s/abc', null],
    ['/other', null],
    ['/en/lists/1', null],
    ['/en-US/a\nb', null],
    [42, null],
    [`/en-US/${'a'.repeat(600)}`, null],
  ])('%s gives %s', (value, want) => {
    expect(safeReturnPath(value, locales)).toBe(want)
  })
})

describe('legacyLocalePath', () => {
  it.each([
    ['/de', '/de-DE'],
    ['/en/', '/en-US/'],
    ['/en/lists/1?x=1#w', '/en-US/lists/1?x=1#w'],
    ['/de/login?return_to=%2Fde%2Flists', '/de-DE/login?return_to=%2Fde%2Flists'],
    ['/login', '/de-DE/login'],
    ['/settings?x=1', '/de-DE/settings?x=1'],
    ['/lists/1#top', '/de-DE/lists/1#top'],
    ['/s/abc', '/de-DE/s/abc'],
    ['/english', '/de-DE/english'],
    ['/en-US/login', null],
    ['/de-DE', null],
    ['/', null],
    ['/?x=1', null],
  ])('%s gives %s', (path, want) => {
    expect(legacyLocalePath(path, locales, 'de-DE')).toBe(want)
  })
})

describe('pickLocale', () => {
  it.each([
    ['a stored new code', 'de-DE', ['en-US'], 'de-DE'],
    ['a stored old code', 'de', ['en-US'], 'de-DE'],
    ['a stored value that is none', 'fr', ['de-AT'], 'de-DE'],
    ['the full browser tag', undefined, ['EN-us'], 'en-US'],
    ['the language of the browser tag', undefined, ['de-AT'], 'de-DE'],
    ['the language of a British browser', undefined, ['en-GB'], 'en-US'],
    ['the first browser language that fits', undefined, ['fr', 'de'], 'de-DE'],
    ['the fallback', undefined, ['fr'], 'en-US'],
    ['the fallback without a language', null, [], 'en-US'],
  ])('%s', (_name, stored, languages, want) => {
    expect(pickLocale(stored, languages, locales, 'en-US')).toBe(want)
  })
})
