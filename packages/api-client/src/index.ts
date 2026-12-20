// SPDX-License-Identifier: Apache-2.0

import createClient, { type Middleware } from 'openapi-fetch'
import { errorCodes } from './enums.ts'
import type { components, paths } from './schema'

export * from './enums.ts'
export type { components, paths }
export type Schemas = components['schemas']
export type ErrorCode = Schemas['ErrorCode']
export type Problem = Schemas['Problem']

/** Error thrown for every answer that is a `Problem`. Carries the stable `code`. */
export class ApiError extends Error {
  readonly code: ErrorCode | 'unknown'
  readonly status: number
  readonly problem: Problem | null

  constructor(code: ErrorCode | 'unknown', status: number, message: string, problem: Problem | null) {
    super(message)
    this.name = 'ApiError'
    this.code = code
    this.status = status
    this.problem = problem
  }
}

const knownCodes: readonly string[] = errorCodes

function isProblem(value: unknown): value is Problem {
  if (typeof value !== 'object' || value === null) return false
  const v = value as Record<string, unknown>
  return typeof v.code === 'string' && typeof v.status === 'number' && typeof v.title === 'string'
}

/** Maps a failed response body to a typed error. An unknown code stays readable as `unknown`. */
export function toApiError(status: number, body: unknown): ApiError {
  if (isProblem(body)) {
    const code = knownCodes.includes(body.code) ? body.code : 'unknown'
    return new ApiError(code, status, body.title, body)
  }
  return new ApiError(
    status >= 500 ? 'internal' : 'unknown',
    status,
    `Request failed with status ${status}`,
    null,
  )
}

function trimSlashes(value: string): string {
  let end = value.length
  while (end > 0 && value[end - 1] === '/') end -= 1
  return value.slice(0, end)
}

/** The names of the cookie that carries the CSRF token: with the `__Host-` prefix, and without it on localhost. */
const csrfCookies = ['__Host-wishlist_csrf', 'wishlist_csrf']

/** Reads the CSRF token from a cookie string, or an empty string. */
export function readCsrfToken(cookies: string): string {
  for (const part of cookies.split(';')) {
    const [name, ...value] = part.trim().split('=')
    if (name !== undefined && csrfCookies.includes(name)) return decodeURIComponent(value.join('='))
  }
  return ''
}

const changing = new Set(['POST', 'PUT', 'PATCH', 'DELETE'])

export interface ClientOptions {
  /** Replaces the global `fetch`, for tests. */
  fetch?: typeof fetch
  /** Where the cookies come from. The default is `document.cookie`. */
  cookies?: () => string
  /** Called with the URL of the request when the API answers `unauthenticated`. */
  onUnauthenticated?: (url: string) => void
}

/**
 * Builds the API client. `apiUrl` is the origin of the API from the runtime settings, empty when the
 * API lives on the same host. The client sends the cookies, adds the CSRF header to every change and
 * throws an `ApiError` for every answer that is not successful.
 */
export function createApiClient(apiUrl: string, options: ClientOptions = {}) {
  // An empty address is the host of the page. A request needs an absolute address, so it is spelled out.
  const origin = trimSlashes(apiUrl) || (typeof location === 'undefined' ? '' : location.origin)
  const client = createClient<paths>({
    baseUrl: `${origin}/api`,
    credentials: 'include',
    ...(options.fetch ? { fetch: options.fetch } : {}),
  })
  const cookies = options.cookies ?? (() => (typeof document === 'undefined' ? '' : document.cookie))
  const csrf: Middleware = {
    onRequest({ request }) {
      if (changing.has(request.method)) {
        const token = readCsrfToken(cookies())
        if (token !== '') request.headers.set('X-CSRF-Token', token)
      }
      return request
    },
  }
  const throwOnProblem: Middleware = {
    async onResponse({ response }) {
      if (response.ok) return undefined
      let body: unknown = null
      try {
        body = await response.clone().json()
      } catch {
        body = null
      }
      const error = toApiError(response.status, body)
      if (error.code === 'unauthenticated') options.onUnauthenticated?.(response.url)
      throw error
    },
  }
  client.use(csrf, throwOnProblem)
  return client
}

export type ApiClient = ReturnType<typeof createApiClient>
