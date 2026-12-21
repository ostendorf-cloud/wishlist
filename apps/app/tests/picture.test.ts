// SPDX-License-Identifier: Apache-2.0

import { describe, expect, it } from 'vitest'
import {
  maxPictureBytes,
  ownerPictureUrl,
  pictureAccept,
  pictureProblem,
  sharedPictureUrl,
} from '../app/utils/picture'

describe('pictureProblem', () => {
  it.each(['image/jpeg', 'image/png', 'image/gif', 'image/webp'])('accepts %s', (type) => {
    expect(pictureProblem({ type, size: 1000 })).toBeNull()
  })
  it('accepts a file of exactly the size limit', () => {
    expect(pictureProblem({ type: 'image/png', size: maxPictureBytes })).toBeNull()
  })
  it('refuses a file one byte over the limit', () => {
    expect(pictureProblem({ type: 'image/png', size: maxPictureBytes + 1 })).toBe('wishForm.pictureTooBig')
  })
  it.each(['text/plain', 'image/svg+xml', 'image/bmp', 'application/pdf', ''])(
    'refuses the type "%s"',
    (type) => {
      expect(pictureProblem({ type, size: 10 })).toBe('wishForm.pictureWrongType')
    },
  )
  it('names the type before the size', () => {
    expect(pictureProblem({ type: 'text/plain', size: maxPictureBytes + 1 })).toBe(
      'wishForm.pictureWrongType',
    )
  })
  it('puts every accepted type into the accept attribute', () => {
    expect(pictureAccept.split(',')).toEqual(['image/jpeg', 'image/png', 'image/gif', 'image/webp'])
  })
})

describe('picture addresses', () => {
  const id = '0192f0a0-0000-7000-8000-000000000001'
  it('builds the owner address below the API origin, with the version', () => {
    expect(ownerPictureUrl('http://localhost:8080', id, '2026-12-17T08:00:00Z')).toBe(
      `http://localhost:8080/api/wishes/${id}/picture?v=2026-12-17T08%3A00%3A00Z`,
    )
  })
  it('builds a relative address when the API lives on the host of the app', () => {
    expect(ownerPictureUrl('', id, 'v1')).toBe(`/api/wishes/${id}/picture?v=v1`)
  })
  it('builds the guest address from the share token, without a version', () => {
    expect(sharedPictureUrl('http://localhost:8080', 'abc123', id)).toBe(
      `http://localhost:8080/api/shared/abc123/wishes/${id}/picture`,
    )
  })
})
