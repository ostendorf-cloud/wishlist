// SPDX-License-Identifier: Apache-2.0

import { describe, expect, it, vi } from 'vitest'
import { ApiError, createApiClient, readCsrfToken, toApiError } from '@wishlist/api-client'

describe('readCsrfToken', () => {
  it.each([
    ['__Host-wishlist_csrf=abc', 'abc'],
    ['a=1; wishlist_csrf=x%2By; b=2', 'x+y'],
    ['other=1', ''],
    ['', ''],
  ])('%j gives %j', (cookies, want) => {
    expect(readCsrfToken(cookies)).toBe(want)
  })
})

describe('toApiError', () => {
  it('keeps the code of a problem', () => {
    const error = toApiError(409, { type: 'about:blank', title: 'taken', status: 409, code: 'email_taken' })
    expect(error).toBeInstanceOf(ApiError)
    expect(error.code).toBe('email_taken')
    expect(error.status).toBe(409)
  })
  it('keeps an unknown code readable as unknown', () => {
    expect(toApiError(400, { type: 't', title: 'x', status: 400, code: 'new_code' }).code).toBe('unknown')
  })
  it('maps an answer without a problem to internal or unknown by status', () => {
    expect(toApiError(502, '<html>').code).toBe('internal')
    expect(toApiError(418, null).code).toBe('unknown')
  })
})

describe('createApiClient', () => {
  function client(answer: () => Response, cookies = '__Host-wishlist_csrf=tok') {
    const seen: Request[] = []
    const fake = (async (request: Request) => {
      seen.push(request)
      return answer()
    }) as unknown as typeof fetch
    const unauthenticated: string[] = []
    const api = createApiClient('https://wishes.example/', {
      fetch: fake,
      cookies: () => cookies,
      onUnauthenticated: (url) => unauthenticated.push(url),
    })
    return { api, seen, unauthenticated }
  }
  const json = (body: unknown, status = 200) =>
    new Response(JSON.stringify(body), { status, headers: { 'Content-Type': 'application/json' } })

  it('calls below /api of the configured host, with the cookies', async () => {
    const { api, seen } = client(() => json({ id: '1', email: 'a@b.c' }))
    await api.GET('/me')
    expect(seen[0]?.url).toBe('https://wishes.example/api/me')
    expect(seen[0]?.credentials).toBe('include')
    expect(seen[0]?.headers.get('X-CSRF-Token')).toBeNull()
  })

  it('calls below /api of the same host when no address is set', async () => {
    vi.stubGlobal('location', { origin: 'https://same.example' })
    const seen: Request[] = []
    const api = createApiClient('', {
      fetch: (async (request: Request) => {
        seen.push(request)
        return json({ items: [] })
      }) as unknown as typeof fetch,
    })
    await api.GET('/lists')
    expect(seen[0]?.url).toBe('https://same.example/api/lists')
    vi.unstubAllGlobals()
  })

  it.each(['POST', 'PATCH', 'DELETE'] as const)('sends the CSRF header on %s', async (method) => {
    const { api, seen } = client(() => new Response(null, { status: 204 }))
    if (method === 'POST') await api.POST('/auth/logout')
    if (method === 'DELETE') await api.DELETE('/lists/{list_id}', { params: { path: { list_id: 'x' } } })
    if (method === 'PATCH') {
      await api
        .PATCH('/lists/{list_id}', { params: { path: { list_id: 'x' } }, body: {} })
        .catch(() => undefined)
    }
    expect(seen[0]?.headers.get('X-CSRF-Token')).toBe('tok')
  })

  it('throws an ApiError with the code of the problem and reports an unauthenticated answer', async () => {
    const { api, unauthenticated } = client(() =>
      json({ type: 'about:blank', title: 'No', status: 401, code: 'unauthenticated' }, 401),
    )
    await expect(api.GET('/lists')).rejects.toMatchObject({ code: 'unauthenticated', status: 401 })
    expect(unauthenticated).toHaveLength(1)
  })
})
