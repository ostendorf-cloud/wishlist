// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

import { describe, expect, it } from 'vitest'

import { checkPicture, guestPictureUrl, maxPictureBytes, ownerPictureUrl } from './pictures'

describe('picture addresses', () => {
  it('names the owner route of a wish', () => {
    expect(ownerPictureUrl(7)).toBe('/api/v1/owner/wishes/7/picture')
  })

  it('names the guest route under the share token and escapes the token', () => {
    expect(guestPictureUrl('a'.repeat(32), 7)).toBe(
      `/api/v1/guest/lists/${'a'.repeat(32)}/wishes/7/picture`,
    )
    expect(guestPictureUrl('a/b?c', 7)).toBe('/api/v1/guest/lists/a%2Fb%3Fc/wishes/7/picture')
  })
})

describe('checkPicture', () => {
  it.each(['image/png', 'image/jpeg', 'image/gif', 'image/webp'])('accepts %s', (type) => {
    expect(checkPicture({ type, size: 1000 })).toBe('ok')
  })

  it.each(['image/svg+xml', 'text/html', 'application/pdf', ''])(
    'refuses the type "%s"',
    (type) => {
      expect(checkPicture({ type, size: 1000 })).toBe('invalid')
    },
  )

  it('accepts the limit and refuses one byte more', () => {
    expect(checkPicture({ type: 'image/png', size: maxPictureBytes })).toBe('ok')
    expect(checkPicture({ type: 'image/png', size: maxPictureBytes + 1 })).toBe('too_long')
  })

  it('refuses an empty file', () => {
    expect(checkPicture({ type: 'image/png', size: 0 })).toBe('required')
  })
})
