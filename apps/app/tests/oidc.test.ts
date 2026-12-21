// SPDX-License-Identifier: Apache-2.0

import { describe, expect, it } from 'vitest'
import { hasOidcError, oidcLoginHref, withoutOidcError } from '../app/utils/oidc'

describe('oidcLoginHref', () => {
  it('stays on the host of the page when the API has no address of its own', () => {
    expect(oidcLoginHref('', 'en-US')).toBe('/api/auth/oidc/login?locale=en-US')
  })

  it('leads to the API when it lives elsewhere', () => {
    expect(oidcLoginHref('http://localhost:8080/', 'de-DE')).toBe(
      'http://localhost:8080/api/auth/oidc/login?locale=de-DE',
    )
  })

  it('takes the language of the page and falls back to English', () => {
    expect(oidcLoginHref('', 'de-DE')).toContain('locale=de-DE')
    expect(oidcLoginHref('', 'fr')).toContain('locale=en-US')
  })
})

describe('hasOidcError', () => {
  it.each([
    [{ error: 'oidc' }, true],
    [{ error: ['oidc'] }, true],
    [{ error: 'other' }, false],
    [{ return_to: '/en/' }, false],
    [{}, false],
  ])('%j gives %s', (query, want) => {
    expect(hasOidcError(query)).toBe(want)
  })
})

describe('withoutOidcError', () => {
  it('drops the error and keeps the rest', () => {
    expect(withoutOidcError({ error: 'oidc', return_to: '/en/lists' })).toEqual({ return_to: '/en/lists' })
  })
})
