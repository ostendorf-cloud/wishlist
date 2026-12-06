// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

import { ErrorCode } from '@ostendorf-cloud/govue'
import { fireEvent, screen, waitFor, within } from '@testing-library/vue'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'

import type { McpTokenInfo } from '../api/types'
import { aMcpToken, apiError, fakeApi, fakeAuth, renderApp } from '../testing'

const SECRET = 'wl_secret-value'

/**
 * An API that keeps the token list like the server does: a mint adds a token, a revoke removes
 * one, and the list call answers with what is left.
 */
function withTokens(initial: McpTokenInfo[] = []) {
  let tokens = [...initial]
  const api = fakeApi({
    mcpTokens: () => Promise.resolve({ tokens: [...tokens] }),
    mintMcpToken: (request) => {
      const token = aMcpToken({ id: 100 + tokens.length, name: request.name, scope: request.scope })
      tokens = [...tokens, token]
      return Promise.resolve({ secret: SECRET, token })
    },
    revokeMcpToken: (id) => {
      tokens = tokens.filter((token) => token.id !== id)
      return Promise.resolve()
    },
  })
  return { api }
}

/** Picks an option of govue's select: it is a combobox with a listbox, not a native select. */
async function choose(trigger: HTMLElement, option: string): Promise<void> {
  await fireEvent.keyDown(trigger, { key: 'ArrowDown' })
  const item = screen.getByRole('option', { name: option })
  item.focus()
  await fireEvent.keyDown(item, { key: 'Enter' })
  // While the list is open the rest of the page is hidden from the accessibility tree.
  await waitFor(() => expect(screen.queryByRole('listbox')).toBeNull())
}

async function openSettings(api = fakeApi(), options: Parameters<typeof renderApp>[3] = {}) {
  const rendered = await renderApp(api, '/settings', fakeAuth(), options)
  await screen.findByRole('heading', { name: /^(Settings|Einstellungen)$/, level: 1 })
  return rendered
}

describe('SettingsView', () => {
  it('lists each token with its scope and expiry, and the expired one apart with a marker', async () => {
    const { api } = withTokens([
      aMcpToken({ id: 1, name: 'Laptop', scope: 'read', expires_at: '2099-03-04T00:00:00Z' }),
      aMcpToken({
        id: 2,
        name: 'Old phone',
        scope: 'write',
        expires_at: '2020-01-02T00:00:00Z',
        expired: true,
      }),
    ])
    await openSettings(api)

    expect(await screen.findByText('Laptop')).toBeVisible()
    expect(screen.getByText(/Expires Mar 4, 2099/)).toBeVisible()
    const expired = screen.getByRole('region', { name: 'Expired tokens' })
    expect(within(expired).getByText('Old phone')).toBeVisible()
    expect(within(expired).getByText('Expired')).toBeVisible()
    // The scope is the catalogue label, not the raw key.
    expect(within(expired).getByText('Write. Expired Jan 2, 2020.')).toBeVisible()
    // The expired token is not in the card's list a second time.
    expect(screen.getAllByText('Old phone')).toHaveLength(1)
  })

  it('words the scope of an expired token in German', async () => {
    const { api } = withTokens([
      aMcpToken({
        id: 2,
        name: 'Altes Telefon',
        scope: 'write',
        expires_at: '2020-01-02T00:00:00Z',
        expired: true,
      }),
    ])
    await openSettings(api, { locale: 'de' })

    const expired = await screen.findByRole('region', { name: 'Abgelaufene Token' })
    expect(within(expired).getByText(/^Schreiben\. /)).toBeVisible()
    expect(within(expired).queryByText(/^write/)).toBeNull()
  })

  it('moves a token to the expired section when its expiry passes while the page is open', async () => {
    vi.useFakeTimers({ toFake: ['Date', 'setInterval', 'clearInterval'] })
    try {
      vi.setSystemTime(new Date('2030-06-01T12:00:00Z'))
      const { api } = withTokens([
        aMcpToken({ id: 1, name: 'Laptop', expires_at: '2030-06-01T12:00:45Z' }),
      ])
      await openSettings(api)

      expect(await screen.findByText('Laptop')).toBeVisible()
      expect(screen.queryByRole('region', { name: 'Expired tokens' })).toBeNull()

      await vi.advanceTimersByTimeAsync(60_000)

      const expired = await screen.findByRole('region', { name: 'Expired tokens' })
      expect(within(expired).getByText('Laptop')).toBeVisible()
      expect(within(expired).getByRole('button', { name: 'Revoke Laptop' })).toBeVisible()
      expect(screen.getAllByText('Laptop')).toHaveLength(1)
    } finally {
      vi.useRealTimers()
    }
  })

  it('shows an empty list and no expired section when the owner holds no token', async () => {
    await openSettings()

    expect(await screen.findByText('No token yet.')).toBeVisible()
    expect(screen.queryByRole('region', { name: 'Expired tokens' })).toBeNull()
  })

  it('names the endpoint of this origin and the tools and scopes in the page language', async () => {
    await openSettings()

    expect(await screen.findByDisplayValue(`${window.location.origin}/mcp`)).toBeVisible()
    expect(screen.getByText('list_wishlists')).toBeVisible()
    expect(screen.getByText(/Reads the wishes of one list/)).toBeVisible()
    expect(screen.getByText(/Reads, and also adds, changes and removes wishes/)).toBeVisible()
  })

  it('offers exactly 30, 90 and 365 days and starts on 90', async () => {
    await openSettings()

    const lifetime = await screen.findByRole('combobox', { name: 'Lifetime' })
    expect(lifetime).toHaveTextContent('90 days')
    await fireEvent.keyDown(lifetime, { key: 'ArrowDown' })
    expect(screen.getAllByRole('option').map((o) => o.textContent?.trim())).toEqual([
      '30 days',
      '90 days',
      '365 days',
    ])
  })

  it('mints with the preselected lifetime and the first scope', async () => {
    const api = fakeApi()
    await openSettings(api)

    await userEvent.type(await screen.findByRole('textbox', { name: /^Name/ }), 'Laptop')
    await userEvent.click(screen.getByRole('button', { name: 'Create token' }))

    await waitFor(() =>
      expect(api.mintMcpToken).toHaveBeenCalledWith({
        name: 'Laptop',
        scope: 'read',
        expires_in_days: 90,
      }),
    )
  })

  it('sends the chosen scope and lifetime', async () => {
    const api = fakeApi()
    await openSettings(api)

    await userEvent.type(await screen.findByRole('textbox', { name: /^Name/ }), 'CI')
    await choose(screen.getByRole('combobox', { name: 'Scope' }), 'Write')
    await choose(screen.getByRole('combobox', { name: 'Lifetime' }), '365 days')
    await userEvent.click(screen.getByRole('button', { name: 'Create token' }))

    await waitFor(() =>
      expect(api.mintMcpToken).toHaveBeenCalledWith({
        name: 'CI',
        scope: 'write',
        expires_in_days: 365,
      }),
    )
  })

  it('refuses an empty name without a request', async () => {
    const api = fakeApi()
    await openSettings(api)

    await userEvent.click(await screen.findByRole('button', { name: 'Create token' }))

    expect(api.mintMcpToken).not.toHaveBeenCalled()
  })

  it('shows the secret once with a copy action, then drops it', async () => {
    const user = userEvent.setup()
    const { api } = withTokens()
    await openSettings(api)

    await user.type(await screen.findByRole('textbox', { name: /^Name/ }), 'Laptop')
    await user.click(screen.getByRole('button', { name: 'Create token' }))

    expect(await screen.findByDisplayValue(SECRET)).toBeVisible()
    expect(screen.getByText(/shown once/)).toBeVisible()
    // The new token is in the list the server sent after the mint.
    expect(await screen.findByText('Laptop')).toBeVisible()

    await user.click(screen.getByRole('button', { name: 'Copy token' }))
    expect(await navigator.clipboard.readText()).toBe(SECRET)
    expect(await screen.findByText('Token copied')).toBeVisible()

    await user.click(screen.getByRole('button', { name: 'I have copied it' }))
    expect(screen.queryByDisplayValue(SECRET)).toBeNull()
    expect(document.body.textContent).not.toContain(SECRET)
  })

  it('keeps the secret out of storage, the address and the list the server sends again', async () => {
    const { api } = withTokens()
    const { router } = await openSettings(api)

    await userEvent.type(await screen.findByRole('textbox', { name: /^Name/ }), 'Laptop')
    await userEvent.click(screen.getByRole('button', { name: 'Create token' }))
    await screen.findByDisplayValue(SECRET)

    const stored = [window.localStorage, window.sessionStorage].flatMap((store) =>
      Array.from({ length: store.length }, (_, i) => {
        const key = store.key(i) ?? ''
        return `${key}=${store.getItem(key) ?? ''}`
      }),
    )
    expect(stored.join('\n')).not.toContain(SECRET)
    expect(router.currentRoute.value.fullPath).not.toContain(SECRET)
    expect(JSON.stringify(router.currentRoute.value.query)).not.toContain(SECRET)
    expect(JSON.stringify(history.state ?? {})).not.toContain(SECRET)
  })

  it('does not show the secret again after the page is left and opened again', async () => {
    const { api } = withTokens()
    const { router } = await openSettings(api)

    await userEvent.type(await screen.findByRole('textbox', { name: /^Name/ }), 'Laptop')
    await userEvent.click(screen.getByRole('button', { name: 'Create token' }))
    await screen.findByDisplayValue(SECRET)

    await router.push('/')
    await screen.findByRole('heading', { name: 'Your lists', level: 1 })
    await router.push('/settings')
    await screen.findByRole('heading', { name: 'Settings', level: 1 })

    expect(screen.queryByDisplayValue(SECRET)).toBeNull()
  })

  it('asks before it revokes and revokes the token that was asked about', async () => {
    const { api } = withTokens([
      aMcpToken({ id: 4, name: 'Laptop' }),
      aMcpToken({ id: 5, name: 'Server' }),
    ])
    await openSettings(api)

    const row = (await screen.findByText('Server')).closest('li') as HTMLElement
    await userEvent.click(within(row).getByRole('button', { name: 'Revoke' }))

    const dialog = await screen.findByRole('dialog', { name: 'Revoke this token?' })
    expect(api.revokeMcpToken).not.toHaveBeenCalled()
    await userEvent.click(within(dialog).getByRole('button', { name: 'Revoke token' }))

    await waitFor(() => expect(api.revokeMcpToken).toHaveBeenCalledWith(5))
    await waitFor(() => expect(screen.queryByText('Server')).toBeNull())
    expect(screen.getByText('Laptop')).toBeVisible()
  })

  it('revokes nothing when the question is cancelled', async () => {
    const api = fakeApi({
      mcpTokens: () => Promise.resolve({ tokens: [aMcpToken({ id: 4, name: 'Laptop' })] }),
    })
    await openSettings(api)

    await userEvent.click(await screen.findByRole('button', { name: 'Revoke' }))
    const dialog = await screen.findByRole('dialog', { name: 'Revoke this token?' })
    await userEvent.click(within(dialog).getByRole('button', { name: 'Cancel' }))

    expect(api.revokeMcpToken).not.toHaveBeenCalled()
  })

  it('revokes an expired token, which still holds a slot, after a question', async () => {
    const { api } = withTokens([
      aMcpToken({ id: 8, name: 'Old phone', expires_at: '2020-01-02T00:00:00Z', expired: true }),
    ])
    await openSettings(api)

    const expired = await screen.findByRole('region', { name: 'Expired tokens' })
    await userEvent.click(within(expired).getByRole('button', { name: 'Revoke Old phone' }))
    const dialog = await screen.findByRole('dialog', { name: 'Revoke this token?' })
    expect(api.revokeMcpToken).not.toHaveBeenCalled()
    await userEvent.click(within(dialog).getByRole('button', { name: 'Revoke token' }))

    await waitFor(() => expect(api.revokeMcpToken).toHaveBeenCalledWith(8))
    await waitFor(() => expect(screen.queryByRole('region', { name: 'Expired tokens' })).toBeNull())
  })

  it('tells the owner when a revoke fails and keeps the token', async () => {
    const api = fakeApi({
      mcpTokens: () => Promise.resolve({ tokens: [aMcpToken({ id: 4, name: 'Laptop' })] }),
      revokeMcpToken: () => Promise.reject(apiError(ErrorCode.internal, 500)),
    })
    await openSettings(api)

    await userEvent.click(await screen.findByRole('button', { name: 'Revoke' }))
    const dialog = await screen.findByRole('dialog', { name: 'Revoke this token?' })
    await userEvent.click(within(dialog).getByRole('button', { name: 'Revoke token' }))

    expect(await screen.findByText('The request failed. Try again.')).toBeVisible()
    expect(screen.getByText('Laptop')).toBeVisible()
  })

  it('replaces the form with the limit text when the list holds ten tokens, expired ones included', async () => {
    const tokens = [
      ...Array.from({ length: 9 }, (_, i) => aMcpToken({ id: i + 1, name: `Client ${i + 1}` })),
      aMcpToken({ id: 10, name: 'Old phone', expires_at: '2020-01-02T00:00:00Z', expired: true }),
    ]
    await openSettings(fakeApi({ mcpTokens: () => Promise.resolve({ tokens }) }))

    expect(await screen.findByText(/You have reached the limit of 10 tokens/)).toBeVisible()
    expect(screen.queryByRole('button', { name: 'Create token' })).toBeNull()
    // The expired token holds a slot and can be revoked right there.
    expect(screen.getByRole('button', { name: 'Revoke Old phone' })).toBeVisible()
  })

  it('keeps the form while the list holds nine tokens', async () => {
    const tokens = Array.from({ length: 9 }, (_, i) =>
      aMcpToken({ id: i + 1, name: `Client ${i + 1}` }),
    )
    await openSettings(fakeApi({ mcpTokens: () => Promise.resolve({ tokens }) }))

    expect(await screen.findByRole('button', { name: 'Create token' })).toBeVisible()
    expect(screen.queryByText(/You have reached the limit/)).toBeNull()
  })

  it('words the limit of a full list, expired tokens included, and offers no secret', async () => {
    // Nine live tokens and one expired one, listed before another client took the slots:
    // the card still offers the form, the server refuses.
    const tokens = [
      ...Array.from({ length: 8 }, (_, i) => aMcpToken({ id: i + 1, name: `Client ${i + 1}` })),
      aMcpToken({ id: 10, name: 'Old phone', expires_at: '2020-01-02T00:00:00Z', expired: true }),
    ]
    const api = fakeApi({
      mcpTokens: () => Promise.resolve({ tokens }),
      mintMcpToken: () =>
        Promise.reject(apiError(ErrorCode.conflict, 409, { reason: 'token_limit' })),
    })
    await openSettings(api)

    await userEvent.type(await screen.findByRole('textbox', { name: /^Name/ }), 'One more')
    await userEvent.click(screen.getByRole('button', { name: 'Create token' }))

    const title = await screen.findByText('The token was not created')
    const alert = title.closest('[role="alert"]')
    expect(alert).not.toBeNull()
    expect(alert).toHaveTextContent(
      'You hold 10 tokens that are not revoked, expired ones included',
    )
    expect(screen.queryByText('Your new token')).toBeNull()
    // The expired token that holds the slot can be revoked right there.
    expect(screen.getByRole('button', { name: 'Revoke Old phone' })).toBeVisible()
  })

  it('words the limit in German', async () => {
    const api = fakeApi({
      mintMcpToken: () =>
        Promise.reject(apiError(ErrorCode.conflict, 409, { reason: 'token_limit' })),
    })
    await openSettings(api, { locale: 'de' })

    await userEvent.type(await screen.findByRole('textbox', { name: /^Name/ }), 'Noch eins')
    await userEvent.click(screen.getByRole('button', { name: 'Token erstellen' }))

    const title = await screen.findByText('Das Token wurde nicht angelegt')
    expect(title.closest('[role="alert"]')).toHaveTextContent(
      'Du hast 10 Token, die nicht widerrufen sind',
    )
  })

  it('shows the generic failure of a mint and keeps the form', async () => {
    const api = fakeApi({
      mintMcpToken: () => Promise.reject(apiError(ErrorCode.internal, 500)),
    })
    await openSettings(api)

    await userEvent.type(await screen.findByRole('textbox', { name: /^Name/ }), 'Laptop')
    await userEvent.click(screen.getByRole('button', { name: 'Create token' }))

    expect(await screen.findByText('The request failed. Try again.')).toBeVisible()
    expect(screen.getByRole('button', { name: 'Create token' })).toBeEnabled()
  })

  it('words a rate limit on its own', async () => {
    const api = fakeApi({
      mintMcpToken: () => Promise.reject(apiError(ErrorCode.tooManyRequests, 429)),
    })
    await openSettings(api)

    await userEvent.type(await screen.findByRole('textbox', { name: /^Name/ }), 'Laptop')
    await userEvent.click(screen.getByRole('button', { name: 'Create token' }))

    expect(await screen.findByText('Too many requests. Wait a moment and try again.')).toBeVisible()
  })

  it('shows an error with a retry when the list cannot be loaded', async () => {
    let calls = 0
    const api = fakeApi({
      mcpTokens: () => {
        calls++
        return calls === 1
          ? Promise.reject(apiError(ErrorCode.internal, 500))
          : Promise.resolve({ tokens: [aMcpToken({ name: 'Laptop' })] })
      },
    })
    await openSettings(api)

    expect(await screen.findByText('This could not be loaded')).toBeVisible()
    await userEvent.click(screen.getByRole('button', { name: 'Try again' }))

    expect(await screen.findByText('Laptop')).toBeVisible()
  })

  it('words the page in German', async () => {
    await openSettings(fakeApi(), { locale: 'de' })

    expect(await screen.findByRole('heading', { name: 'Einstellungen', level: 1 })).toBeVisible()
    expect(screen.getByText(/Liest die Wünsche einer Liste/)).toBeVisible()
    expect(screen.getByRole('combobox', { name: 'Gültigkeit' })).toHaveTextContent('90 Tage')
  })
})

describe('the way to the settings page', () => {
  it('links to it from the header of a signed in owner', async () => {
    const { router } = await renderApp(fakeApi())

    await userEvent.click(await screen.findByRole('link', { name: 'Settings' }))

    await waitFor(() => expect(router.currentRoute.value.fullPath).toBe('/settings'))
  })

  it('has no link for a visitor without a session', async () => {
    await renderApp(fakeApi(), '/login', fakeAuth({ signedIn: false }))

    await screen.findByRole('heading', { name: 'Sign in', level: 1 })
    expect(screen.queryByRole('link', { name: 'Settings' })).toBeNull()
  })

  it('sends a visitor without a session to the sign in', async () => {
    const { router } = await renderApp(fakeApi(), '/settings', fakeAuth({ signedIn: false }))

    await waitFor(() => expect(router.currentRoute.value.name).toBe('login'))
  })
})
