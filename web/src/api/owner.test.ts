// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

import { createClient } from '@ostendorf-cloud/govue'
import { describe, expect, it } from 'vitest'

import { createAuth } from './auth'
import { createOwnerApi } from './owner'
import { aMcpToken } from '../testing'
import type { ListRequest, McpTokenRequest, WishRequest } from './types'

interface Seen {
  method: string
  url: string
  body: unknown
  headers: Record<string, string>
}

/** An API over a fetch that records every request and answers 200 with {}. */
function recorded(status = 200, payload: unknown = {}) {
  const seen: Seen[] = []
  const fetch = (url: string | URL | Request, init?: RequestInit): Promise<Response> => {
    seen.push({
      method: init?.method ?? 'GET',
      url: url instanceof Request ? url.url : url.toString(),
      body: typeof init?.body === 'string' ? JSON.parse(init.body) : undefined,
      headers: { ...(init?.headers as Record<string, string>) },
    })
    return Promise.resolve(
      status === 204
        ? new Response(null, { status })
        : new Response(JSON.stringify(payload), {
            status,
            headers: { 'Content-Type': 'application/json' },
          }),
    )
  }
  const upload = () => Promise.reject(new Error('this recorder has no upload'))
  const api = createOwnerApi(createClient({ fetch, csrfToken: () => 'token-1' }), upload)
  return { api, seen }
}

interface SeenUpload {
  method: string
  url: string
  body: unknown
  headers: Record<string, string>
  credentials: RequestCredentials | undefined
}

/**
 * The owner API over the real auth, so an upload goes through the same client
 * as every other call. The first request is the session read that hands out the
 * CSRF token.
 */
async function uploading(answer: (url: string) => Response) {
  const seen: SeenUpload[] = []
  const fetch = (url: string | URL | Request, init?: RequestInit): Promise<Response> => {
    const path = typeof url === 'string' ? url : url instanceof URL ? url.href : url.url
    if (path.endsWith('/account/session')) {
      return Promise.resolve(
        new Response(
          JSON.stringify({ signed_in: true, login: 'a@b.invalid', csrf_token: 'token-9' }),
          { status: 200, headers: { 'Content-Type': 'application/json' } },
        ),
      )
    }
    seen.push({
      method: init?.method ?? 'GET',
      url: path,
      body: init?.body,
      headers: { ...(init?.headers as Record<string, string>) },
      credentials: init?.credentials,
    })
    return Promise.resolve(answer(path))
  }
  const auth = createAuth({ fetch })
  await auth.refresh()
  return { api: createOwnerApi(auth.client, auth.upload), seen }
}

const json = (status: number, payload: unknown) =>
  new Response(JSON.stringify(payload), {
    status,
    headers: { 'Content-Type': 'application/json' },
  })

const listBody: ListRequest = {
  title: 'Birthday',
  occasion: '',
  greeting: '',
  event_date: '',
  reserve_open: true,
}
const wishBody: WishRequest = {
  title: 'Book',
  description: '',
  url: '',
  shop: '',
  price_cents: 1990,
  currency: 'EUR',
  image_url: '',
  priority: 1,
  quantity: 1,
}

describe('owner api', () => {
  it('maps every call to its endpoint, method and body', async () => {
    const { api, seen } = recorded()
    await api.lists()
    await api.lists({ archived: true })
    await api.list(3)
    await api.list(3, { archived: true })
    await api.createList(listBody)
    await api.updateList(3, listBody)
    await api.archiveList(3, true)
    await api.deleteList(3)
    await api.shareList(3)
    await api.unshareList(3)
    await api.wish(4)
    await api.createWish(3, wishBody)
    await api.updateWish(4, wishBody)
    await api.archiveWish(4, false)
    await api.deleteWish(4)
    await api.moveWish(4, 'up')
    await api.relocateWish(4, 7)
    await api.comments(4)
    await api.reply(9, 'Thank you')
    await api.previewLink('https://shop.example/p/1')
    await api.deletePicture(4)

    expect(seen.map((s) => [s.method, s.url, s.body])).toEqual([
      ['GET', '/api/v1/owner/lists', undefined],
      ['GET', '/api/v1/owner/lists?archived=true', undefined],
      ['GET', '/api/v1/owner/lists/3', undefined],
      ['GET', '/api/v1/owner/lists/3?archived=true', undefined],
      ['POST', '/api/v1/owner/lists', listBody],
      ['PUT', '/api/v1/owner/lists/3', listBody],
      ['PUT', '/api/v1/owner/lists/3/archived', { archived: true }],
      ['DELETE', '/api/v1/owner/lists/3', undefined],
      ['PUT', '/api/v1/owner/lists/3/share', undefined],
      ['DELETE', '/api/v1/owner/lists/3/share', undefined],
      ['GET', '/api/v1/owner/wishes/4', undefined],
      ['POST', '/api/v1/owner/lists/3/wishes', wishBody],
      ['PUT', '/api/v1/owner/wishes/4', wishBody],
      ['PUT', '/api/v1/owner/wishes/4/archived', { archived: false }],
      ['DELETE', '/api/v1/owner/wishes/4', undefined],
      ['POST', '/api/v1/owner/wishes/4/move', { direction: 'up' }],
      ['PUT', '/api/v1/owner/wishes/4/list', { list_id: 7 }],
      ['GET', '/api/v1/owner/wishes/4/comments', undefined],
      ['POST', '/api/v1/owner/comments/9/reply', { body: 'Thank you' }],
      ['POST', '/api/v1/owner/link-preview', { url: 'https://shop.example/p/1' }],
      ['DELETE', '/api/v1/owner/wishes/4/picture', undefined],
    ])
  })

  describe('mcp tokens', () => {
    const request: McpTokenRequest = { name: 'Laptop', scope: 'write', expires_in_days: 90 }

    it('maps the three calls to their endpoint, method and body', async () => {
      const { api, seen } = recorded()
      await api.mcpTokens()
      await api.mintMcpToken(request)
      await api.revokeMcpToken(7)

      expect(seen.map((s) => [s.method, s.url, s.body])).toEqual([
        ['GET', '/api/v1/owner/mcp-tokens', undefined],
        ['POST', '/api/v1/owner/mcp-tokens', request],
        ['DELETE', '/api/v1/owner/mcp-tokens/7', undefined],
      ])
      expect(seen[1]?.headers['X-CSRF-Token']).toBe('token-1')
    })

    it('hands back the list and the secret of a mint as the server sent them', async () => {
      const token = aMcpToken({ id: 3, expired: true })
      const list = recorded(200, { tokens: [token] })
      await expect(list.api.mcpTokens()).resolves.toEqual({ tokens: [token] })

      const minted = recorded(201, { secret: 'wl_abc', token })
      await expect(minted.api.mintMcpToken(request)).resolves.toEqual({ secret: 'wl_abc', token })
    })

    it('throws the 409 of a full list with its reason', async () => {
      const { api } = recorded(409, {
        error: {
          code: 'conflict',
          message: 'token limit reached',
          details: { reason: 'token_limit' },
          request_id: 'r3',
        },
      })

      await expect(api.mintMcpToken(request)).rejects.toMatchObject({
        status: 409,
        code: 'conflict',
        details: { reason: 'token_limit' },
      })
    })
  })

  describe('picture upload', () => {
    const png = () => new Blob([new Uint8Array([137, 80, 78, 71])], { type: 'image/png' })

    it('puts the file itself, with the session cookie and the CSRF token', async () => {
      const { api, seen } = await uploading(() => json(200, { id: 4, has_picture: true }))
      const file = png()

      await expect(api.uploadPicture(4, file)).resolves.toMatchObject({ has_picture: true })

      expect(seen).toHaveLength(1)
      expect(seen[0]).toMatchObject({
        method: 'PUT',
        url: '/api/v1/owner/wishes/4/picture',
        credentials: 'same-origin',
      })
      // The raw file, not a JSON string of it.
      expect(seen[0]?.body).toBe(file)
      expect(seen[0]?.headers['X-CSRF-Token']).toBe('token-9')
      expect(seen[0]?.headers['Content-Type']).toBe('image/png')
    })

    it('hands every upload its own file when two are in flight', async () => {
      const { api, seen } = await uploading(() => json(200, { has_picture: true }))
      const first = png()
      const second = new Blob(['x'], { type: 'image/gif' })

      await Promise.all([api.uploadPicture(4, first), api.uploadPicture(5, second)])

      const byUrl = Object.fromEntries(seen.map((s) => [s.url, s.body]))
      expect(byUrl['/api/v1/owner/wishes/4/picture']).toBe(first)
      expect(byUrl['/api/v1/owner/wishes/5/picture']).toBe(second)
    })

    it('throws the refusal of the server with its field code', async () => {
      const { api } = await uploading(() =>
        json(400, {
          error: {
            code: 'invalid_argument',
            message: 'bad',
            details: { picture: 'invalid' },
            request_id: 'r2',
          },
        }),
      )

      await expect(api.uploadPicture(4, png())).rejects.toMatchObject({
        code: 'invalid_argument',
        status: 400,
        details: { picture: 'invalid' },
        requestId: 'r2',
      })
    })

    it('throws the not found of a server without pictures', async () => {
      const { api } = await uploading(() =>
        json(404, { error: { code: 'not_found', message: 'not found', request_id: 'r3' } }),
      )

      await expect(api.uploadPicture(4, png())).rejects.toMatchObject({
        code: 'not_found',
        status: 404,
      })
    })
  })

  it('never names an owner, in a body or in a query', async () => {
    const { api, seen } = recorded()
    await api.lists({ archived: true })
    await api.createList(listBody)
    await api.createWish(3, wishBody)
    await api.relocateWish(4, 7)

    const text = JSON.stringify(seen).toLowerCase()
    expect(text).not.toMatch(/owner_?id|"owner"|[?&]owner/)
  })

  it('sends the CSRF token on writes and not on reads', async () => {
    const { api, seen } = recorded()
    await api.lists()
    await api.deleteList(3)

    expect(seen[0]?.headers['X-CSRF-Token']).toBeUndefined()
    expect(seen[1]?.headers['X-CSRF-Token']).toBe('token-1')
  })

  it('sends JSON as the content type of a body', async () => {
    const { api, seen } = recorded()
    await api.createList(listBody)

    expect(seen[0]?.headers['Content-Type']).toBe('application/json')
  })

  it('answers undefined for a 204', async () => {
    const { api } = recorded(204)
    await expect(api.deleteWish(4)).resolves.toBeUndefined()
  })

  it('turns an error answer into an ApiError with the field details', async () => {
    const { api } = recorded(400, {
      error: {
        code: 'invalid_argument',
        message: 'bad',
        details: { title: 'required' },
        request_id: 'r1',
      },
    })
    await expect(api.createList(listBody)).rejects.toMatchObject({
      code: 'invalid_argument',
      status: 400,
      details: { title: 'required' },
      requestId: 'r1',
    })
  })
})
