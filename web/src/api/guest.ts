// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

import { createClient, type ApiClient } from '@ostendorf-cloud/govue'
import { inject, type InjectionKey } from 'vue'

import type { GuestCommentRequest, GuestList } from './types'

/**
 * The guest API. The share token in the path is the only way in: this client
 * holds no CSRF token and reacts to no sign out, because a guest has no session.
 * The server refuses the owner of a list on its own link with the answer of an
 * unknown token, so the view shows the same "not found" page.
 *
 * A write names the wish or the comment and never a guest: the cookie the
 * browser sends says whose it is, and the page cannot see that cookie.
 */
export interface GuestApi {
  list(token: string): Promise<GuestList>
  /** Takes a wish, or changes how many of it this guest took. One is the default. */
  reserve(token: string, wishId: number, quantity?: number): Promise<void>
  /** Gives back what this guest took of a wish. */
  release(token: string, wishId: number): Promise<void>
  addComment(token: string, wishId: number, comment: GuestCommentRequest): Promise<void>
  /** Deletes a comment of this guest. */
  deleteComment(token: string, commentId: number): Promise<void>
}

export const guestApiKey: InjectionKey<GuestApi> = Symbol('guest-api')

export function createGuestApi(client: ApiClient): GuestApi {
  const list = (token: string): string => `/guest/lists/${encodeURIComponent(token)}`
  return {
    list: (token) => client.get(list(token)),
    reserve: (token, wishId, quantity) =>
      client.put(
        `${list(token)}/wishes/${wishId}/reservation`,
        quantity === undefined ? {} : { quantity },
      ),
    release: (token, wishId) => client.del(`${list(token)}/wishes/${wishId}/reservation`),
    addComment: (token, wishId, comment) =>
      client.post(`${list(token)}/wishes/${wishId}/comments`, comment),
    deleteComment: (token, commentId) => client.del(`${list(token)}/comments/${commentId}`),
  }
}

export function createDefaultGuestApi(): GuestApi {
  return createGuestApi(createClient({ baseUrl: '/api/v1' }))
}

let shared: GuestApi | undefined

/** The API a view uses: the one a parent provided, a fake in a test, else the real one. */
export function useGuestApi(): GuestApi {
  return inject(guestApiKey, () => (shared ??= createDefaultGuestApi()), true)
}
