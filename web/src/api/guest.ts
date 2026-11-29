// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

import { createClient, type ApiClient } from '@ostendorf-cloud/govue'
import { inject, type InjectionKey } from 'vue'

import type { GuestCommentRequest, GuestList, GuestPledgeRequest } from './types'

/**
 * The guest API. The share token in the path is the only way in. A guest has no
 * session and reacts to no sign out, so a read sends no CSRF token. A write of
 * a signed in owner on somebody else's list carries the token of that session.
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
  /** Pledges an amount to a group gift, or sets this guest's pledge again. */
  pledge(token: string, wishId: number, pledge: GuestPledgeRequest): Promise<void>
  /** Takes this guest's pledge back. */
  withdraw(token: string, wishId: number): Promise<void>
  addComment(token: string, wishId: number, comment: GuestCommentRequest): Promise<void>
  /** Deletes a comment of this guest. */
  deleteComment(token: string, commentId: number): Promise<void>
}

export const guestApiKey: InjectionKey<GuestApi> = Symbol('guest-api')

/**
 * `beforeWrite` runs before every write and never before a read. The default
 * client uses it to learn the CSRF token of a session, see `createDefaultGuestApi`.
 */
export function createGuestApi(
  client: ApiClient,
  beforeWrite: () => Promise<void> = () => Promise.resolve(),
): GuestApi {
  const list = (token: string): string => `/guest/lists/${encodeURIComponent(token)}`
  return {
    list: (token) => client.get(list(token)),
    reserve: async (token, wishId, quantity) => {
      await beforeWrite()
      await client.put(
        `${list(token)}/wishes/${wishId}/reservation`,
        quantity === undefined ? {} : { quantity },
      )
    },
    release: async (token, wishId) => {
      await beforeWrite()
      await client.del(`${list(token)}/wishes/${wishId}/reservation`)
    },
    pledge: async (token, wishId, pledge) => {
      await beforeWrite()
      await client.put(`${list(token)}/wishes/${wishId}/pledge`, pledge)
    },
    withdraw: async (token, wishId) => {
      await beforeWrite()
      await client.del(`${list(token)}/wishes/${wishId}/pledge`)
    },
    addComment: async (token, wishId, comment) => {
      await beforeWrite()
      await client.post(`${list(token)}/wishes/${wishId}/comments`, comment)
    },
    deleteComment: async (token, commentId) => {
      await beforeWrite()
      await client.del(`${list(token)}/comments/${commentId}`)
    },
  }
}

interface SessionInfo {
  signed_in: boolean
  csrf_token?: string
}

/**
 * A guest has no session, but an owner who opens somebody else's list does, and
 * the server then wants the CSRF token of that session on every write. Before
 * each write the client asks `/account/session` and sends the token it gets,
 * or none for an anonymous guest. The token stays in memory and is read again
 * for every write, so a sign in or out in another tab cannot leave a stale one.
 */
export function createDefaultGuestApi(options: { fetch?: typeof globalThis.fetch } = {}): GuestApi {
  let csrf: string | undefined
  const client = createClient({
    baseUrl: '/api/v1',
    csrfToken: () => csrf,
    ...(options.fetch ? { fetch: options.fetch } : {}),
  })
  const learn = async (): Promise<void> => {
    try {
      const info = await client.get<SessionInfo>('/account/session')
      csrf = info.signed_in ? info.csrf_token || undefined : undefined
    } catch {
      // No session answer: the write goes without a token, which is right for a guest.
      csrf = undefined
    }
  }
  return createGuestApi(client, learn)
}

let shared: GuestApi | undefined

/** The API a view uses: the one a parent provided, a fake in a test, else the real one. */
export function useGuestApi(): GuestApi {
  return inject(guestApiKey, () => (shared ??= createDefaultGuestApi()), true)
}
