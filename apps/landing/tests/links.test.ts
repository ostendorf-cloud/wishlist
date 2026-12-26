// SPDX-License-Identifier: Apache-2.0

import { describe, expect, it } from 'vitest'
import { siteLinks } from '../shared/links'
import { readSettings, variables } from '../shared/settings'

describe('siteLinks', () => {
  it('links the app and the repository, and no legal page, by default', () => {
    expect(siteLinks(readSettings({}))).toEqual({
      app: 'https://app.my-wishes.de',
      repository: 'https://github.com/ostendorf-cloud/wishlist',
      imprint: null,
      privacy: null,
    })
  })

  it('has no link for a legal page that is set and empty, and one for a page with an address', () => {
    const links = siteLinks(
      readSettings({
        [variables.imprintUrl]: '',
        [variables.privacyUrl]: 'https://example.com/privacy',
      }),
    )
    expect(links.imprint).toBeNull()
    expect(links.privacy).toBe('https://example.com/privacy')
  })

  it('has no link for an empty address', () => {
    expect(siteLinks({ ...readSettings({}), repositoryUrl: '' }).repository).toBeNull()
  })
})
