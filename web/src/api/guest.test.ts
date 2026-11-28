// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

import { createClient } from '@ostendorf-cloud/govue'
import { describe, expect, it } from 'vitest'

import { createGuestApi } from './guest'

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
