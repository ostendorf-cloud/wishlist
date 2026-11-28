// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

import { createClient, type ApiClient } from '@ostendorf-cloud/govue'
import { inject, reactive, type InjectionKey } from 'vue'

/** The answer of GET /account/session. */
interface SessionInfo {
  signed_in: boolean
  login?: string
  csrf_token?: string
  registration_open: boolean
  /** A provider is configured: the sign in page offers the second way in. */
  oidc_enabled?: boolean
  /** The session came from the provider, so its sign out goes through the provider too. */
  via_oidc?: boolean
}

/** The answer of POST /account/oidc/logout. */
interface OidcLogout {
  redirect: string
}

/** Where the browser starts a sign in at the identity provider. A page navigation, not a fetch. */
export const oidcLoginPath = '/api/v1/account/oidc/login'

export interface AuthState {
  /** False until the first answer of the server. */
  loaded: boolean
  signedIn: boolean
  login: string
  registrationOpen: boolean
  oidcEnabled: boolean
  /** The session came from the identity provider. */
  viaOidc: boolean
}

/**
 * Who is signed in. The session is the server's cookie, which the page cannot
 * read. The page holds only what the server tells it: the login and the CSRF
 * token of that session, in memory and never in storage.
 */
export interface Auth {
  readonly state: AuthState
  /** The client of the sign in forms and of every owner request. */
  readonly client: ApiClient
  /** Asks the server who is signed in. A failure counts as signed out. */
  refresh(): Promise<void>
  /**
   * Ends the session on the server, then forgets it here. The answer is the
   * address of the provider's end session page, which the browser has to visit
   * to end the provider's own session, or '' when there is nothing more to do.
   */
  signOut(): Promise<string>
  /**
   * PUTs a file as the raw body of the request, which the JSON client cannot
   * do. The session cookie, the CSRF token and the error mapping are the
   * client's: a refusal is thrown as the same ApiError.
   */
  upload: <T>(path: string, file: Blob) => Promise<T>
}

/** An upload may carry 5 MiB over a slow line, so it gets more time than a JSON call. */
const uploadTimeoutMs = 60_000

/**
 * A client for raw bodies. govue's client always JSON encodes a body, so the
 * file travels as a claim ticket: the client is handed a random string, and
 * this fetch swaps the string for the file just before the request leaves.
 */
function createUploader(
  base: { csrfToken: () => string | undefined; onUnauthenticated: () => void },
  doFetch: typeof globalThis.fetch,
): <T>(path: string, file: Blob) => Promise<T> {
  const waiting = new Map<string, Blob>()
  const client = createClient({
    baseUrl: '/api/v1',
    timeoutMs: uploadTimeoutMs,
    ...base,
    fetch: (input, init) => {
      const ticket = typeof init?.body === 'string' ? (JSON.parse(init.body) as unknown) : null
      const file = typeof ticket === 'string' ? waiting.get(ticket) : undefined
      if (!file) {
        return Promise.reject(new TypeError('an upload has no file'))
      }
      waiting.delete(ticket as string)
      const headers = { ...(init?.headers as Record<string, string>) }
      headers['Content-Type'] = file.type || 'application/octet-stream'
      return doFetch(input, { ...init, headers, body: file })
    },
  })
  return async <T>(path: string, file: Blob): Promise<T> => {
    const ticket = crypto.randomUUID()
    waiting.set(ticket, file)
    try {
      return await client.put<T>(path, ticket)
    } finally {
      waiting.delete(ticket)
    }
  }
}

export const authKey: InjectionKey<Auth> = Symbol('auth')

export function createAuth(options: { fetch?: typeof globalThis.fetch } = {}): Auth {
  const state = reactive<AuthState>({
    loaded: false,
    signedIn: false,
    login: '',
    registrationOpen: false,
    oidcEnabled: false,
    viaOidc: false,
  })
  let token: string | undefined

  function forget(): void {
    token = undefined
    state.signedIn = false
    state.login = ''
    state.viaOidc = false
  }

  const client = createClient({
    baseUrl: '/api/v1',
    csrfToken: () => token,
    // The server says the session is gone: the router sends the page to /login.
    onUnauthenticated: forget,
    ...(options.fetch ? { fetch: options.fetch } : {}),
  })

  const upload = createUploader(
    { csrfToken: () => token, onUnauthenticated: forget },
    options.fetch ?? globalThis.fetch.bind(globalThis),
  )

  return {
    state,
    client,
    upload,
    async refresh() {
      try {
        const info = await client.get<SessionInfo>('/account/session')
        token = info.signed_in ? info.csrf_token || undefined : undefined
        state.signedIn = info.signed_in && token !== undefined
        state.login = state.signedIn ? (info.login ?? '') : ''
        state.registrationOpen = info.registration_open
        state.oidcEnabled = info.oidc_enabled === true
        state.viaOidc = state.signedIn && info.via_oidc === true
      } catch {
        // Fail closed: nothing proves a session, so nobody is signed in.
        forget()
      } finally {
        state.loaded = true
      }
    },
    async signOut() {
      // A session from the provider ends through the provider's route, which
      // also answers where the browser goes to end the provider's session.
      if (state.viaOidc) {
        const answer = await client.post<OidcLogout>('/account/oidc/logout')
        forget()
        return answer?.redirect ?? ''
      }
      await client.post('/account/logout')
      forget()
      return ''
    },
  }
}

let shared: Auth | undefined

/** The auth of the running app, created once. */
export function sharedAuth(): Auth {
  return (shared ??= createAuth())
}

/** The auth a view uses: the one a parent provided, a fake in a test, else the real one. */
export function useAuth(): Auth {
  return inject(authKey, () => sharedAuth(), true)
}
