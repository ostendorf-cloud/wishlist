// SPDX-License-Identifier: Apache-2.0

/** The picture types the server accepts. The server decides again from the bytes. */
export const pictureTypes = ['image/jpeg', 'image/png', 'image/gif', 'image/webp'] as const

/** The largest picture the server accepts, in bytes. */
export const maxPictureBytes = 5 * 1024 * 1024

/** The value of the `accept` attribute of the file field. */
export const pictureAccept = pictureTypes.join(',')

/**
 * The message key of the reason a file cannot be a picture, or null when it can. This is a courtesy
 * before the upload: the server checks the bytes, the size and the pixels itself.
 */
export function pictureProblem(file: { type: string; size: number }): string | null {
  if (!(pictureTypes as readonly string[]).includes(file.type)) return 'wishForm.pictureWrongType'
  if (file.size > maxPictureBytes) return 'wishForm.pictureTooBig'
  return null
}

/** The address of the picture of a wish for its owner. `version` makes a replaced picture load again. */
export function ownerPictureUrl(apiUrl: string, wishId: string, version: string): string {
  return `${apiBase(apiUrl)}/wishes/${wishId}/picture?v=${encodeURIComponent(version)}`
}

/** The address of the picture of a wish for a guest of a share link. */
export function sharedPictureUrl(apiUrl: string, token: string, wishId: string): string {
  return `${apiBase(apiUrl)}/shared/${encodeURIComponent(token)}/wishes/${wishId}/picture`
}

/** `/api` below the origin of the API, or below the host of the page when the setting is empty. */
function apiBase(apiUrl: string): string {
  return `${apiUrl}/api`
}

/** What the owner did with the picture in the form of a wish. Nothing is `{ file: null, remove: false }`. */
export interface PictureChange {
  /** A new picture to upload. */
  file: File | null
  /** Take the current picture off the wish. Ignored when `file` is set, which replaces it. */
  remove: boolean
}
