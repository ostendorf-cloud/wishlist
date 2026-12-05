// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

// Helpers for tests only. Nothing in the app imports this file.

import { render } from '@testing-library/vue'
import { ApiError, ErrorCode, type LanguageStorageOption } from '@ostendorf-cloud/govue'
import { reactive } from 'vue'
import { vi, type Mock } from 'vitest'

import { authKey, type Auth, type AuthState } from './api/auth'
import { guestApiKey, type GuestApi } from './api/guest'
import { ownerApiKey, type OwnerApi } from './api/owner'
import type {
  GuestComment,
  GuestList,
  GuestPledge,
  GuestWish,
  List,
  McpTokenInfo,
  OwnerComment,
  Wish,
} from './api/types'
import App from './App.vue'
import { createAppI18n } from './i18n'
import { OPERATOR_META, type Operator } from './legal/operator'
import { localeOfPath } from './legal/site'
import { createTestRouter } from './router'

/** An operator with the optional facts a test reads set, in the shape of a real deployment. */
export const operatorFixture: Operator & Required<Pick<Operator, 'phone' | 'vatId' | 'country'>> = {
  name: 'Erika Mustermann',
  street: 'Musterstr. 12',
  postalCode: '12345',
  city: 'Musterstadt',
  country: 'Germany',
  email: 'kontakt@example.invalid',
  phone: '+49 30 1234567',
  vatId: 'DE123456789',
}

export function anOperator(overrides: Partial<Operator> = {}): Operator {
  return { ...operatorFixture, ...overrides }
}

/**
 * Puts the operator into the head the way the server does when it starts: as JSON in the content
 * of the meta tag. A string is written as it is, so a test can plant a broken value. Nothing
 * removes the tag after a test, so a test that needs none calls removeOperator.
 */
export function installOperator(operator: Operator | string = operatorFixture): void {
  removeOperator()
  const meta = document.createElement('meta')
  meta.setAttribute('name', OPERATOR_META)
  meta.setAttribute('content', typeof operator === 'string' ? operator : JSON.stringify(operator))
  document.head.appendChild(meta)
}

/** Takes the operator meta tag out of the head, as in a page the server never served. */
export function removeOperator(): void {
  document.head.querySelector(`meta[name="${OPERATOR_META}"]`)?.remove()
}

export function aList(overrides: Partial<List> = {}): List {
  return {
    id: 1,
    title: 'Birthday',
    occasion: 'Turning 40',
    greeting: '',
    event_date: '2030-05-01',
    reserve_open: true,
    archived: false,
    shared: false,
    share_token: '',
    wish_count: 2,
    created_at: '2030-01-01T00:00:00Z',
    updated_at: '2030-01-01T00:00:00Z',
    ...overrides,
  }
}

export function aWish(overrides: Partial<Wish> = {}): Wish {
  return {
    id: 10,
    list_id: 1,
    title: 'Book',
    description: '',
    url: '',
    shop: '',
    price_cents: null,
    currency: 'EUR',
    image_url: '',
    has_picture: false,
    priority: 1,
    quantity: 1,
    position: 0,
    archived: false,
    created_at: '2030-01-01T00:00:00Z',
    updated_at: '2030-01-01T00:00:00Z',
    ...overrides,
  }
}

export function anOwnerComment(overrides: Partial<OwnerComment> = {}): OwnerComment {
  return {
    id: 1,
    author: 'Bob',
    body: 'Which colour?',
    from_owner: false,
    reply_to: 0,
    created_at: '2030-02-03T10:00:00Z',
    ...overrides,
  }
}

export function aMcpToken(overrides: Partial<McpTokenInfo> = {}): McpTokenInfo {
  return {
    id: 1,
    name: 'Laptop',
    scope: 'read',
    expires_at: '2099-01-01T00:00:00Z',
    created_at: '2030-01-01T00:00:00Z',
    expired: false,
    ...overrides,
  }
}

/** A fake API whose every call is a spy that resolves to a sensible default. */
export function fakeApi(
  overrides: Partial<OwnerApi> = {},
): { [K in keyof OwnerApi]: ReturnType<typeof vi.fn> } & OwnerApi {
  const api = {
    lists: vi.fn().mockResolvedValue({ lists: [aList()] }),
    list: vi.fn().mockResolvedValue({ list: aList(), wishes: [aWish()] }),
    createList: vi.fn().mockResolvedValue(aList({ id: 5 })),
    updateList: vi.fn().mockResolvedValue(aList()),
    archiveList: vi.fn().mockResolvedValue(aList({ archived: true })),
    deleteList: vi.fn().mockResolvedValue(undefined),
    shareList: vi.fn().mockResolvedValue(aList({ shared: true, share_token: 'a'.repeat(32) })),
    unshareList: vi.fn().mockResolvedValue(undefined),
    wish: vi.fn().mockResolvedValue(aWish()),
    createWish: vi.fn().mockResolvedValue(aWish({ id: 11 })),
    updateWish: vi.fn().mockResolvedValue(aWish()),
    archiveWish: vi.fn().mockResolvedValue(aWish({ archived: true })),
    deleteWish: vi.fn().mockResolvedValue(undefined),
    moveWish: vi.fn().mockResolvedValue(undefined),
    relocateWish: vi.fn().mockResolvedValue(aWish({ list_id: 2 })),
    uploadPicture: vi.fn().mockResolvedValue(aWish({ has_picture: true })),
    deletePicture: vi.fn().mockResolvedValue(undefined),
    mcpTokens: vi.fn().mockResolvedValue({ tokens: [] }),
    mintMcpToken: vi
      .fn()
      .mockResolvedValue({ secret: 'wl_secret-value', token: aMcpToken({ id: 2, name: 'New' }) }),
    revokeMcpToken: vi.fn().mockResolvedValue(undefined),
    comments: vi.fn().mockResolvedValue({ comments: [] }),
    reply: vi.fn().mockResolvedValue(anOwnerComment({ id: 99, from_owner: true, reply_to: 1 })),
    previewLink: vi.fn().mockResolvedValue({
      fetched: false,
      reason: 'nothing_found',
      title: '',
      description: '',
      image_url: '',
      shop: '',
      price_cents: null,
      currency: '',
    }),
  }
  // An override is a spy too, so a test can assert on the call it replaced.
  const target: Record<string, unknown> = api
  for (const [name, impl] of Object.entries(overrides)) {
    target[name] = vi.fn(impl)
  }
  return api
}

export function aGuestList(overrides: Partial<GuestList> = {}): GuestList {
  return {
    title: 'Birthday',
    occasion: 'Turning 40',
    greeting: '',
    event_date: '2030-05-01',
    reserve_open: true,
    owner_name: 'Alice',
    returning: false,
    wishes: [aGuestWish()],
    ...overrides,
  }
}

export function aGuestWish(overrides: Partial<GuestWish> = {}): GuestWish {
  return {
    id: 10,
    title: 'Book',
    description: '',
    url: '',
    shop: '',
    price_cents: null,
    currency: 'EUR',
    priority: 1,
    quantity: 1,
    has_picture: false,
    open: 1,
    mine: false,
    comments: [],
    pledged_cents: 0,
    pledges: [],
    ...overrides,
  }
}

export function aGuestPledge(overrides: Partial<GuestPledge> = {}): GuestPledge {
  return { name: 'Carol', amount_cents: 2500, mine: false, ...overrides }
}

export function aGuestComment(overrides: Partial<GuestComment> = {}): GuestComment {
  return {
    id: 1,
    author: 'Bob',
    body: 'Nice idea',
    mine: false,
    from_owner: false,
    created_at: '2030-02-03T10:00:00Z',
    ...overrides,
  }
}

/** A fake guest API whose every call is a spy. The writes resolve to nothing. */
export function fakeGuestApi(
  overrides: Partial<GuestApi> = {},
): { [K in keyof GuestApi]: ReturnType<typeof vi.fn> } & GuestApi {
  return {
    list: vi.fn(overrides.list ?? (() => Promise.resolve(aGuestList()))),
    reserve: vi.fn(overrides.reserve ?? (() => Promise.resolve())),
    release: vi.fn(overrides.release ?? (() => Promise.resolve())),
    pledge: vi.fn(overrides.pledge ?? (() => Promise.resolve())),
    withdraw: vi.fn(overrides.withdraw ?? (() => Promise.resolve())),
    addComment: vi.fn(overrides.addComment ?? (() => Promise.resolve())),
    deleteComment: vi.fn(overrides.deleteComment ?? (() => Promise.resolve())),
  }
}

/** An error the way createClient throws it. */
export function apiError(
  code: string,
  status: number,
  details: Record<string, string> = {},
): ApiError {
  return new ApiError({ code, message: 'server text', status, details, requestId: 'req-1' })
}

export const notFound = (): ApiError => apiError(ErrorCode.notFound, 404)

/**
 * An Auth whose answers a test controls. The client is a bare object whose calls
 * are spies, so a form posts into it and a test reads what was sent.
 */
export function fakeAuth(
  options: {
    signedIn?: boolean
    registrationOpen?: boolean
    oidcEnabled?: boolean
    viaOidc?: boolean
  } = {},
): Auth & {
  client: { get: Mock; post: Mock; put: Mock; patch: Mock; del: Mock; upload: Mock }
  refresh: Mock
  signOut: Mock
  upload: Mock
} {
  const state = reactive<AuthState>({
    loaded: true,
    signedIn: options.signedIn ?? true,
    login: options.signedIn === false ? '' : 'alice@example.invalid',
    registrationOpen: options.registrationOpen ?? true,
    oidcEnabled: options.oidcEnabled ?? false,
    viaOidc: options.viaOidc ?? false,
  })
  return {
    state,
    client: {
      get: vi.fn(),
      head: vi.fn(),
      post: vi.fn(),
      put: vi.fn(),
      patch: vi.fn(),
      del: vi.fn(),
      upload: vi.fn(),
    },
    refresh: vi.fn().mockResolvedValue(undefined),
    upload: vi.fn(),
    signOut: vi.fn().mockImplementation(() => {
      state.signedIn = false
      return Promise.resolve('')
    }),
  }
}

/**
 * Renders the whole app at a route with a fake API, signed in unless told
 * otherwise, in English unless told otherwise.
 */
export async function renderApp(
  api: OwnerApi,
  route = '/',
  auth = fakeAuth(),
  {
    guestApi = fakeGuestApi(),
    locale = 'en',
    storage,
  }: {
    guestApi?: GuestApi
    /** A language to start in, or null to let the language layer decide as in production. */
    locale?: string | null
    storage?: LanguageStorageOption
  } = {},
) {
  const router = createTestRouter(auth)
  await router.push(route)
  // The language layer as main.ts installs it, without a stored choice: a legal
  // path names its language, any other page is English unless the test says so.
  const language = createAppI18n({
    locale: localeOfPath(route) ?? locale ?? undefined,
    storage: storage ?? { kind: 'none' },
  })
  const result = render(App, {
    global: {
      plugins: [router, language],
      provide: { [ownerApiKey]: api, [authKey]: auth, [guestApiKey]: guestApi },
    },
  })
  await router.isReady()
  return { router, auth, ...result }
}
