// SPDX-License-Identifier: Apache-2.0

import { describe, expect, it } from 'vitest'
import {
  bareSharePath,
  guardSession,
  pathBelowLocale,
  safeReturnPath,
  type GuardDeps,
  type Owner,
} from '../app/utils/session-guard'

const locales = ['en', 'de']
const ada: Owner = { id: '1', email: 'ada@example.com', totp_enabled: false }

function deps(owner: Owner | null | Error): GuardDeps & { calls: number } {
  const state = { calls: 0 }
  return {
    locale: 'en',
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
    ['/en', '/'],
    ['/en/', '/'],
    ['/de/login', '/login'],
    ['/en/lists/1/edit', '/lists/1/edit'],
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
    { name: 'a guest page needs no session', to: '/en/s/abc', owner: null, want: null, asks: false },
    {
      name: 'a page of the owner goes to the login page and keeps the way back',
      to: '/en/lists/new',
      owner: null,
      want: { redirect: '/en/login?return_to=%2Fen%2Flists%2Fnew' },
      asks: true,
    },
    {
      name: 'the dashboard goes to the login page without a way back to the login page itself',
      to: '/de',
      owner: null,
      want: { redirect: '/en/login?return_to=%2Fde' },
      asks: true,
    },
    {
      name: 'the login page is open without a session',
      to: '/en/login',
      owner: null,
      want: null,
      asks: true,
    },
    {
      name: 'the signup page is open without a session',
      to: '/de/signup',
      owner: null,
      want: null,
      asks: true,
    },
    {
      name: 'a page of the owner opens with a session',
      to: '/en/lists/1',
      owner: ada,
      want: null,
      asks: true,
    },
    {
      name: 'the login page of a signed-in owner goes to the lists',
      to: '/en/login',
      owner: ada,
      want: { redirect: '/en' },
      asks: true,
    },
    {
      name: 'the login page of a signed-in owner goes back to the wanted page',
      to: '/en/login',
      returnTo: '/en/lists/1',
      owner: ada,
      want: { redirect: '/en/lists/1' },
      asks: true,
    },
    {
      name: 'a way back to another site is ignored',
      to: '/en/login',
      returnTo: '//evil.example/en/lists',
      owner: ada,
      want: { redirect: '/en' },
      asks: true,
    },
    {
      name: 'an API that cannot be reached is not a missing session',
      to: '/en/lists/1',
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
    ['/en', '/en'],
    ['/en/lists/1?x=1', '/en/lists/1?x=1'],
    ['//evil.example', null],
    ['/\\evil.example', null],
    ['https://evil.example', null],
    ['/en/login', null],
    ['/en/s/abc', null],
    ['/other', null],
    ['/en/a\nb', null],
    [42, null],
    [`/en/${'a'.repeat(600)}`, null],
  ])('%s gives %s', (value, want) => {
    expect(safeReturnPath(value, locales)).toBe(want)
  })
})

describe('bareSharePath', () => {
  it.each([
    ['/s/abc123', 'abc123'],
    ['/s/abc123/', 'abc123'],
    ['/en/s/abc123', null],
    ['/s/a/b', null],
    ['/lists', null],
  ])('%s gives %s', (path, want) => {
    expect(bareSharePath(path, locales)).toBe(want)
  })
})
