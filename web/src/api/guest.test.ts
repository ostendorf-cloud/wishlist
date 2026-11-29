// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

import { createClient } from '@ostendorf-cloud/govue'
import { describe, expect, it } from 'vitest'

import { createDefaultGuestApi, createGuestApi } from './guest'

describe('guest api', () => {
  it('reads a list by its token and sends no CSRF token', async () => {
    const seen: { method: string; url: string; headers: Record<string, string> }[] = []
    const fetch = (url: string | URL | Request, init?: RequestInit): Promise<Response> => {
      seen.push({
        method: init?.method ?? 'GET',
        url: url instanceof Request ? url.url : url.toString(),
        headers: { ...(init?.headers as Record<string, string>) },
      })
      return Promise.resolve(
        new Response('{}', { status: 200, headers: { 'Content-Type': 'application/json' } }),
      )
    }
    const api = createGuestApi(createClient({ baseUrl: '/api/v1', fetch }))

    await api.list('abc_DEF-123')

    expect(seen).toHaveLength(1)
    expect(seen[0]?.method).toBe('GET')
    expect(seen[0]?.url).toBe('/api/v1/guest/lists/abc_DEF-123')
    expect(seen[0]?.headers['X-CSRF-Token']).toBeUndefined()
  })

  describe('writes', () => {
    interface Seen {
      method: string
      url: string
      body: string | undefined
      headers: Record<string, string>
    }

    /** An API over a fetch that records the request and answers 204. */
    function recording(): { api: ReturnType<typeof createGuestApi>; seen: Seen[] } {
      const seen: Seen[] = []
      const fetch = (url: string | URL | Request, init?: RequestInit): Promise<Response> => {
        seen.push({
          method: init?.method ?? 'GET',
          url: url instanceof Request ? url.url : url.toString(),
          body: typeof init?.body === 'string' ? init.body : undefined,
          headers: { ...(init?.headers as Record<string, string>) },
        })
        return Promise.resolve(new Response(null, { status: 204 }))
      }
      return { api: createGuestApi(createClient({ baseUrl: '/api/v1', fetch })), seen }
    }

    it('takes a wish with PUT and no body field for one', async () => {
      const { api, seen } = recording()

      await api.reserve('abc', 7)

      expect(seen[0]?.method).toBe('PUT')
      expect(seen[0]?.url).toBe('/api/v1/guest/lists/abc/wishes/7/reservation')
      expect(JSON.parse(seen[0]?.body ?? 'null')).toEqual({})
    })

    it('sends the quantity a guest asked for', async () => {
      const { api, seen } = recording()

      await api.reserve('abc', 7, 3)

      expect(JSON.parse(seen[0]?.body ?? 'null')).toEqual({ quantity: 3 })
    })

    it('gives a wish back with DELETE', async () => {
      const { api, seen } = recording()

      await api.release('abc', 7)

      expect(seen[0]?.method).toBe('DELETE')
      expect(seen[0]?.url).toBe('/api/v1/guest/lists/abc/wishes/7/reservation')
    })

    it('posts a comment with a body and an author', async () => {
      const { api, seen } = recording()

      await api.addComment('abc', 7, { body: 'Nice', author: 'Bob' })

      expect(seen[0]?.method).toBe('POST')
      expect(seen[0]?.url).toBe('/api/v1/guest/lists/abc/wishes/7/comments')
      expect(JSON.parse(seen[0]?.body ?? 'null')).toEqual({ body: 'Nice', author: 'Bob' })
    })

    it('deletes a comment by its id under the token', async () => {
      const { api, seen } = recording()

      await api.deleteComment('abc', 9)

      expect(seen[0]?.method).toBe('DELETE')
      expect(seen[0]?.url).toBe('/api/v1/guest/lists/abc/comments/9')
    })

    it('never names a guest and sends no CSRF token', async () => {
      const { api, seen } = recording()

      await api.reserve('abc', 7, 2)
      await api.release('abc', 7)
      await api.addComment('abc', 7, { body: 'x', author: '' })
      await api.deleteComment('abc', 9)

      expect(seen).toHaveLength(4)
      for (const request of seen) {
        expect(request.headers['X-CSRF-Token']).toBeUndefined()
        expect(request.url).not.toMatch(/guest_?(key|id)|reserv(ed|er)/i)
        expect(request.body ?? '').not.toMatch(/guest_?(key|id)/i)
      }
    })

    it('keeps a token from changing the path of a write', async () => {
      const { api, seen } = recording()

      await api.release('../owner/lists', 7)

      expect(seen[0]?.url).toBe('/api/v1/guest/lists/..%2Fowner%2Flists/wishes/7/reservation')
    })
  })

  describe('a signed in owner as a guest', () => {
    interface Call {
      method: string
      url: string
      csrf: string | undefined
    }

    /** The default client over a fetch that answers the session read as given and 204 otherwise. */
    function withSession(session: () => Response): {
      api: ReturnType<typeof createDefaultGuestApi>
      calls: Call[]
    } {
      const calls: Call[] = []
      const fetch = (url: string | URL | Request, init?: RequestInit): Promise<Response> => {
        const target = url instanceof Request ? url.url : url.toString()
        calls.push({
          method: init?.method ?? 'GET',
          url: target,
          csrf: (init?.headers as Record<string, string> | undefined)?.['X-CSRF-Token'],
        })
        if (target === '/api/v1/account/session') return Promise.resolve(session())
        if (init?.method === undefined || init.method === 'GET') {
          return Promise.resolve(
            new Response('{}', { status: 200, headers: { 'Content-Type': 'application/json' } }),
          )
        }
        return Promise.resolve(new Response(null, { status: 204 }))
      }
      return { api: createDefaultGuestApi({ fetch }), calls }
    }

    const json = (body: unknown): Response =>
      new Response(JSON.stringify(body), {
        status: 200,
        headers: { 'Content-Type': 'application/json' },
      })

    it('sends the session token on every write', async () => {
      const { api, calls } = withSession(() => json({ signed_in: true, csrf_token: 'tok-1' }))

      await api.reserve('abc', 7)
      await api.release('abc', 7)
      await api.addComment('abc', 7, { body: 'x', author: '' })
      await api.deleteComment('abc', 9)

      const writes = calls.filter((c) => !c.url.endsWith('/account/session'))
      expect(writes.map((c) => c.method)).toEqual(['PUT', 'DELETE', 'POST', 'DELETE'])
      for (const write of writes) expect(write.csrf).toBe('tok-1')
      expect(calls.filter((c) => c.url.endsWith('/account/session'))).toHaveLength(4)
    })

    it('reads the session before the write and not for a read', async () => {
      const { api, calls } = withSession(() => json({ signed_in: true, csrf_token: 'tok-1' }))

      await api.list('abc')
      expect(calls.map((c) => c.url)).toEqual(['/api/v1/guest/lists/abc'])

      await api.reserve('abc', 7)
      expect(calls.map((c) => c.url)).toEqual([
        '/api/v1/guest/lists/abc',
        '/api/v1/account/session',
        '/api/v1/guest/lists/abc/wishes/7/reservation',
      ])
    })

    it('sends no token as an anonymous guest', async () => {
      const { api, calls } = withSession(() => json({ signed_in: false, csrf_token: '' }))

      await api.reserve('abc', 7)

      expect(calls.at(-1)?.method).toBe('PUT')
      expect(calls.at(-1)?.csrf).toBeUndefined()
    })

    it('sends no token when the session read fails', async () => {
      const { api, calls } = withSession(() => new Response(null, { status: 500 }))

      await api.addComment('abc', 7, { body: 'x', author: '' })

      expect(calls.at(-1)?.method).toBe('POST')
      expect(calls.at(-1)?.csrf).toBeUndefined()
    })

    it('forgets a token after a sign out', async () => {
      let signedIn = true
      const { api, calls } = withSession(() =>
        json(signedIn ? { signed_in: true, csrf_token: 'tok-1' } : { signed_in: false }),
      )

      await api.reserve('abc', 7)
      signedIn = false
      await api.release('abc', 7)

      const writes = calls.filter((c) => !c.url.endsWith('/account/session'))
      expect(writes[0]?.csrf).toBe('tok-1')
      expect(writes[1]?.csrf).toBeUndefined()
    })
  })

  it('keeps a token from changing the path', async () => {
    const seen: string[] = []
    const fetch = (url: string | URL | Request): Promise<Response> => {
      seen.push(url instanceof Request ? url.url : url.toString())
      return Promise.resolve(
        new Response('{}', { status: 200, headers: { 'Content-Type': 'application/json' } }),
      )
    }
    const api = createGuestApi(createClient({ baseUrl: '/api/v1', fetch }))

    await api.list('../owner/lists')

    expect(seen[0]).toBe('/api/v1/guest/lists/..%2Fowner%2Flists')
  })
})
