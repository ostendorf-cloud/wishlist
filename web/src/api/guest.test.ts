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
