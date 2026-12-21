// SPDX-License-Identifier: Apache-2.0

import { describe, expect, it } from 'vitest'
import { siteLinks } from '../shared/links'
import { readSettings, variables } from '../shared/settings'

describe('siteLinks', () => {
  it('links the app, the repository, the imprint and the privacy policy by default', () => {
    expect(siteLinks(readSettings({}))).toEqual({
      app: 'https://app.my-wishes.de',
      repository: 'https://github.com/ostendorf-cloud/wishlist',
      imprint: 'https://simon-ostendorf.de/imprint',
      privacy: 'https://simon-ostendorf.de/privacy',
    })
  })

  it('has no link for a legal page that is set and empty', () => {
    const links = siteLinks(readSettings({ [variables.imprintUrl]: '' }))
    expect(links.imprint).toBeNull()
    expect(links.privacy).toBe('https://simon-ostendorf.de/privacy')
  })

  it('has no link for an empty address', () => {
    expect(siteLinks({ ...readSettings({}), repositoryUrl: '' }).repository).toBeNull()
  })
})
