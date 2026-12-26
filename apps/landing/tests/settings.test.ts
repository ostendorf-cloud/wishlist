// SPDX-License-Identifier: Apache-2.0

import { describe, expect, it } from 'vitest'
import { normalizeUrl, pageUrl, readSettings, variables } from '../shared/settings'

describe('readSettings', () => {
  it('has the public addresses as defaults', () => {
    expect(readSettings({})).toEqual({
      siteUrl: 'https://my-wishes.de',
      appUrl: 'https://app.my-wishes.de',
      repositoryUrl: 'https://github.com/ostendorf-cloud/wishlist',
      imprintUrl: '',
      privacyUrl: '',
      basePath: '',
    })
  })

  it('takes every address from its variable and drops a trailing slash', () => {
    const settings = readSettings({
      [variables.siteUrl]: 'https://example.com/',
      [variables.appUrl]: 'https://app.example.com',
      [variables.repositoryUrl]: 'https://git.example.com/org/wishlist///',
      [variables.imprintUrl]: 'https://example.com/imprint',
      [variables.privacyUrl]: 'https://example.com/privacy',
      [variables.basePath]: '/site',
    })
    expect(settings).toEqual({
      siteUrl: 'https://example.com',
      appUrl: 'https://app.example.com',
      repositoryUrl: 'https://git.example.com/org/wishlist',
      imprintUrl: 'https://example.com/imprint',
      privacyUrl: 'https://example.com/privacy',
      basePath: '/site',
    })
  })

  it('reads the variables the build and the image document', () => {
    expect(variables).toEqual({
      siteUrl: 'WISHLIST_LANDING_URL',
      appUrl: 'WISHLIST_APP_URL',
      repositoryUrl: 'WISHLIST_REPOSITORY_URL',
      imprintUrl: 'WISHLIST_IMPRINT_URL',
      privacyUrl: 'WISHLIST_PRIVACY_URL',
      basePath: 'WISHLIST_LANDING_BASE',
    })
  })

  it('treats an empty variable as unset', () => {
    expect(readSettings({ [variables.appUrl]: '  ' }).appUrl).toBe('https://app.my-wishes.de')
  })

  it('has no legal page for a variable that is empty or not set', () => {
    for (const value of [undefined, '', ' ']) {
      const settings = readSettings({ [variables.imprintUrl]: value, [variables.privacyUrl]: value })
      expect(settings.imprintUrl).toBe('')
      expect(settings.privacyUrl).toBe('')
    }
  })

  it('refuses a value that is no http address and names the variable', () => {
    expect(() => readSettings({ [variables.appUrl]: 'app.example.com' })).toThrow(/WISHLIST_APP_URL/)
    expect(() => readSettings({ [variables.repositoryUrl]: 'ftp://example.com' })).toThrow(/http/)
  })
})

describe('normalizeUrl', () => {
  it('refuses a query and a fragment', () => {
    expect(() => normalizeUrl('X', 'https://example.com/?a=1')).toThrow(/query/)
    expect(() => normalizeUrl('X', 'https://example.com/#a')).toThrow(/fragment/)
  })
})

describe('pageUrl', () => {
  it('puts the locale into the address of the page', () => {
    expect(pageUrl(readSettings({}), 'de-DE')).toBe('https://my-wishes.de/de-DE/')
    expect(pageUrl(readSettings({}), 'de-DE', '/imprint')).toBe('https://my-wishes.de/de-DE/imprint/')
  })
})
