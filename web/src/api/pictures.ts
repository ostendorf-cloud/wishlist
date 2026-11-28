// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

/**
 * The addresses of a wish's picture. Both answer the bytes with
 * `Cache-Control: private, no-cache`, so the browser revalidates every time and
 * a replaced picture needs no cache buster in the address.
 */

/** The picture for the owner, who is signed in. */
export function ownerPictureUrl(wishId: number): string {
  return `/api/v1/owner/wishes/${wishId}/picture`
}

/** The picture for a guest: the share token of the list is the only way in. */
export function guestPictureUrl(token: string, wishId: number): string {
  return `/api/v1/guest/lists/${encodeURIComponent(token)}/wishes/${wishId}/picture`
}

/** The most a picture may weigh, the same limit the server enforces. */
export const maxPictureBytes = 5 * 1024 * 1024

/** The types the server accepts, found from the bytes there. This list only spares a round trip. */
export const pictureTypes = ['image/png', 'image/jpeg', 'image/gif', 'image/webp'] as const

/** The codes are the server's field codes, so one function words both. */
export type PictureCheck = 'ok' | 'required' | 'invalid' | 'too_long'

/** A quick check before the upload. The server checks the bytes again and decides. */
export function checkPicture(file: { type: string; size: number }): PictureCheck {
  if (file.size === 0) {
    return 'required'
  }
  if (!(pictureTypes as readonly string[]).includes(file.type)) {
    return 'invalid'
  }
  return file.size > maxPictureBytes ? 'too_long' : 'ok'
}
