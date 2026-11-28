// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

import { createClient, type ApiClient } from '@ostendorf-cloud/govue'
import { inject, type InjectionKey } from 'vue'

import type { GuestList } from './types'

/**
 * The guest API. The share token in the path is the only way in: this client
 * holds no CSRF token and reacts to no sign out, because a guest has no session.
 * The server refuses the owner of a list on its own link with the answer of an
 * unknown token, so the view shows the same "not found" page.
 */
export interface GuestApi {
  list(token: string): Promise<GuestList>
}

export const guestApiKey: InjectionKey<GuestApi> = Symbol('guest-api')

export function createGuestApi(client: ApiClient): GuestApi {
  return {
    list: (token) => client.get(`/guest/lists/${encodeURIComponent(token)}`),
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
