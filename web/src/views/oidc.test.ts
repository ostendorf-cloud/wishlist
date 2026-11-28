// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

import { screen, waitFor } from '@testing-library/vue'
import userEvent from '@testing-library/user-event'
import { beforeEach, describe, expect, it, vi } from 'vitest'

import { useToasts } from '@ostendorf-cloud/govue'

import { createAuth, oidcLoginPath } from '../api/auth'
import { isWebAddress, leaveTo } from '../navigate'
import { fakeApi, fakeAuth, renderApp } from '../testing'

// jsdom does not navigate. The spy shows where the page would have gone.
// isWebAddress stays real, it is part of what the sign out tests prove.
vi.mock('../navigate', async (importOriginal) => {
  const real = await importOriginal<{ isWebAddress: (address: string) => boolean }>()
  return { isWebAddress: real.isWebAddress, leaveTo: vi.fn() }
})

beforeEach(() => {
  vi.mocked(leaveTo).mockClear()
  // The toasts are state of the module, so one test's message would show in the next.
  useToasts().dismissAll()
})

/** A sign out that ends the session and answers where the provider wants the browser next. */
function endsWith(auth: ReturnType<typeof fakeAuth>, target: string): void {
  auth.signOut.mockImplementation(() => {
    auth.state.signedIn = false
    return Promise.resolve(target)
  })
}

describe('the sign in page with a provider', () => {
  it('offers no second way in while no provider is configured', async () => {
    await renderApp(fakeApi(), '/login', fakeAuth({ signedIn: false, oidcEnabled: false }))

    expect(await screen.findByRole('heading', { name: 'Sign in', level: 1 })).toBeVisible()
    expect(screen.queryByRole('button', { name: 'Sign in with single sign on' })).toBeNull()
  })

  it('offers the provider next to the own account and starts it as a page navigation', async () => {
    await renderApp(fakeApi(), '/login', fakeAuth({ signedIn: false, oidcEnabled: true }))

    await userEvent.click(
      await screen.findByRole('button', { name: 'Sign in with single sign on' }),
    )

    expect(screen.getByLabelText(/Password/i)).toBeVisible()
    expect(leaveTo).toHaveBeenCalledExactlyOnceWith('/api/v1/account/oidc/login')
    expect(oidcLoginPath).toBe('/api/v1/account/oidc/login')
  })

  it('says one thing when the sign in through the provider failed, and clears the address', async () => {
    const { router } = await renderApp(
      fakeApi(),
      '/login?error=oidc',
      fakeAuth({ signedIn: false, oidcEnabled: true }),
    )

    expect(await screen.findByText('Sign in did not work')).toBeVisible()
    expect(screen.getByText(/Try again, or use your own account/)).toBeVisible()
    await waitFor(() => expect(router.currentRoute.value.fullPath).toBe('/login'))
  })

  it('says nothing on a plain visit', async () => {
    await renderApp(fakeApi(), '/login', fakeAuth({ signedIn: false, oidcEnabled: true }))

    await screen.findByRole('heading', { name: 'Sign in', level: 1 })
    expect(screen.queryByText('Sign in did not work')).toBeNull()
  })

  it('is the page the provider returns to after the end of its session', async () => {
    const { router } = await renderApp(
      fakeApi(),
      '/login',
      fakeAuth({ signedIn: false, oidcEnabled: true }),
    )

    expect(router.currentRoute.value.name).toBe('login')
    expect(await screen.findByRole('heading', { name: 'Sign in', level: 1 })).toBeVisible()
  })
})

describe('where the server lands the browser after the provider', () => {
  it('turns a finished link into a message on the dashboard and clears the address', async () => {
    const { router } = await renderApp(fakeApi(), '/lists?oidc=linked')

    expect(await screen.findByText('Identity linked')).toBeVisible()
    await waitFor(() => expect(router.currentRoute.value.fullPath).toBe('/'))
    expect(router.currentRoute.value.name).toBe('dashboard')
  })

  it('says so when a link did not work', async () => {
    const { router } = await renderApp(fakeApi(), '/lists?oidc=link-failed')

    expect(await screen.findByText('The identity was not linked')).toBeVisible()
    await waitFor(() => expect(router.currentRoute.value.fullPath).toBe('/'))
  })

  it('shows the dashboard without a message for a plain /lists', async () => {
    const { router } = await renderApp(fakeApi(), '/lists')

    expect(await screen.findByRole('heading', { name: 'Your lists', level: 1 })).toBeVisible()
    expect(router.currentRoute.value.name).toBe('dashboard')
    expect(screen.queryByText('Identity linked')).toBeNull()
    expect(screen.queryByText('The identity was not linked')).toBeNull()
  })

  it('ignores a marker it does not know', async () => {
    const { router } = await renderApp(fakeApi(), '/lists?oidc=something')

    expect(await screen.findByRole('heading', { name: 'Your lists', level: 1 })).toBeVisible()
    expect(router.currentRoute.value.query).toEqual({ oidc: 'something' })
  })
})

describe('sign out of a session that came from the provider', () => {
  it('visits the end session page of the provider', async () => {
    const auth = fakeAuth({ viaOidc: true })
    endsWith(auth, 'https://idp.example.invalid/logout?id_token_hint=x')
    await renderApp(fakeApi(), '/', auth)

    await userEvent.click(await screen.findByRole('button', { name: 'Sign out' }))

    await waitFor(() =>
      expect(leaveTo).toHaveBeenCalledExactlyOnceWith(
        'https://idp.example.invalid/logout?id_token_hint=x',
      ),
    )
  })

  it('stays in the app when the provider has no end session page', async () => {
    const auth = fakeAuth({ viaOidc: true })
    endsWith(auth, '')
    const { router } = await renderApp(fakeApi(), '/', auth)

    await userEvent.click(await screen.findByRole('button', { name: 'Sign out' }))

    await waitFor(() => expect(router.currentRoute.value.name).toBe('login'))
    expect(leaveTo).not.toHaveBeenCalled()
  })

  it.each(['javascript:alert(1)', 'data:text/html,x', '/relative', 'not a url'])(
    'never follows %s from the server',
    async (address) => {
      const auth = fakeAuth({ viaOidc: true })
      endsWith(auth, address)
      const { router } = await renderApp(fakeApi(), '/', auth)

      await userEvent.click(await screen.findByRole('button', { name: 'Sign out' }))

      await waitFor(() => expect(router.currentRoute.value.name).toBe('login'))
      expect(leaveTo).not.toHaveBeenCalled()
    },
  )
})

describe('isWebAddress', () => {
  it.each([
    ['https://idp.example.invalid/logout', true],
    ['http://127.0.0.1:8080/logout', true],
    ['javascript:alert(1)', false],
    ['data:text/html,x', false],
    ['/login', false],
    ['', false],
  ])('%s is %s', (address, want) => {
    expect(isWebAddress(address)).toBe(want)
  })
})

describe('the auth state with a provider', () => {
  const json = { 'Content-Type': 'application/json' }

  function session(body: Record<string, unknown>): Response {
    return new Response(JSON.stringify({ registration_open: false, ...body }), {
      status: 200,
      headers: json,
    })
  }

  it('learns from the session answer whether a provider is configured', async () => {
    const on = createAuth({
      fetch: vi.fn().mockResolvedValue(session({ signed_in: false, oidc_enabled: true })),
    })
    await on.refresh()
    expect(on.state.oidcEnabled).toBe(true)

    // A server from before the provider sends no flag: the button stays away.
    const off = createAuth({ fetch: vi.fn().mockResolvedValue(session({ signed_in: false })) })
    await off.refresh()
    expect(off.state.oidcEnabled).toBe(false)
  })

  it('ends a session from the provider through the provider route, with the CSRF token', async () => {
    const fetch = vi.fn().mockImplementation((url: string) =>
      Promise.resolve(
        url.endsWith('/account/session')
          ? session({
              signed_in: true,
              login: 'a@example.invalid',
              csrf_token: 'tok-1',
              oidc_enabled: true,
              via_oidc: true,
            })
          : new Response(JSON.stringify({ redirect: 'https://idp.example.invalid/end' }), {
              status: 200,
              headers: json,
            }),
      ),
    )
    const auth = createAuth({ fetch })
    await auth.refresh()
    expect(auth.state.viaOidc).toBe(true)

    const target = await auth.signOut()

    expect(target).toBe('https://idp.example.invalid/end')
    const urls = fetch.mock.calls.map(([url]) => String(url))
    expect(urls).toContain('/api/v1/account/oidc/logout')
    expect(urls).not.toContain('/api/v1/account/logout')
    const call = fetch.mock.calls.find(([url]) => String(url).endsWith('/oidc/logout'))
    expect(new Headers(call?.[1]?.headers).get('X-CSRF-Token')).toBe('tok-1')
    expect(auth.state).toMatchObject({ signedIn: false, viaOidc: false })
  })

  it('ends an own account session through the own route and has nowhere else to go', async () => {
    const fetch = vi
      .fn()
      .mockImplementation((url: string) =>
        Promise.resolve(
          url.endsWith('/account/session')
            ? session({ signed_in: true, login: 'a', csrf_token: 'tok-1', oidc_enabled: true })
            : new Response(null, { status: 204, headers: json }),
        ),
      )
    const auth = createAuth({ fetch })
    await auth.refresh()
    expect(auth.state.viaOidc).toBe(false)

    expect(await auth.signOut()).toBe('')

    const urls = fetch.mock.calls.map(([url]) => String(url))
    expect(urls).toContain('/api/v1/account/logout')
    expect(urls).not.toContain('/api/v1/account/oidc/logout')
  })

  it('does not call a session from the provider one when nobody is signed in', async () => {
    const auth = createAuth({
      fetch: vi.fn().mockResolvedValue(session({ signed_in: false, via_oidc: true })),
    })
    await auth.refresh()
    expect(auth.state.viaOidc).toBe(false)
  })
})
