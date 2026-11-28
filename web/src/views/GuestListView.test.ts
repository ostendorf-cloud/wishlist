// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

import { screen, within } from '@testing-library/vue'
import { describe, expect, it } from 'vitest'

import {
  aGuestList,
  aGuestWish,
  apiError,
  fakeApi,
  fakeAuth,
  fakeGuestApi,
  notFound,
  renderApp,
} from '../testing'

const token = 'a'.repeat(32)

describe('GuestListView', () => {
  it('shows the shared list to a visitor with no session', async () => {
    const guestApi = fakeGuestApi({
      list: () =>
        Promise.resolve(
          aGuestList({
            greeting: 'Hello guests',
            wishes: [
              aGuestWish({ title: 'Book', price_cents: 1990, shop: 'Shop' }),
              aGuestWish({ id: 11, title: 'Lamp', quantity: 3, open: 2, mine: true }),
            ],
          }),
        ),
    })
    const owner = fakeApi()
    await renderApp(owner, `/s/${token}`, fakeAuth({ signedIn: false }), guestApi)

    expect(await screen.findByRole('heading', { name: 'Book' })).toBeVisible()
    expect(screen.getByRole('heading', { name: 'Birthday', level: 1 })).toBeVisible()
    expect(screen.getByText('Hello guests')).toBeVisible()
    expect(screen.getByText('A list by Alice')).toBeVisible()
    expect(screen.getByText('Shop · €19.90')).toBeVisible()
    expect(screen.getByText('2 still open')).toBeVisible()
    expect(screen.getByText('You took a part of this')).toBeVisible()
    expect(guestApi.list).toHaveBeenCalledWith(token)
    // A guest page never calls the owner API.
    expect(owner.lists).not.toHaveBeenCalled()
  })

  it('shows no owner navigation, even to a visitor who is signed in as an owner', async () => {
    const guestApi = fakeGuestApi({ list: () => Promise.resolve(aGuestList()) })
    await renderApp(fakeApi(), `/s/${token}`, fakeAuth({ signedIn: true }), guestApi)

    await screen.findByRole('heading', { name: 'Birthday', level: 1 })
    expect(screen.queryByRole('button', { name: 'Sign out' })).toBeNull()
    expect(within(screen.getByRole('banner')).queryByRole('link')).toBeNull()
  })

  it('greets a guest who is recognised', async () => {
    const guestApi = fakeGuestApi({
      list: () => Promise.resolve(aGuestList({ returning: true })),
    })
    await renderApp(fakeApi(), `/s/${token}`, fakeAuth({ signedIn: false }), guestApi)

    expect(await screen.findByText('Welcome back.')).toBeVisible()
  })

  it('says one thing for a link that opens nothing', async () => {
    const guestApi = fakeGuestApi({ list: () => Promise.reject(notFound()) })
    await renderApp(fakeApi(), `/s/${token}`, fakeAuth({ signedIn: false }), guestApi)

    expect(await screen.findByText('This list is not available')).toBeVisible()
    expect(screen.getByText('The link is not valid any more, or it never was.')).toBeVisible()
    expect(screen.queryByRole('button', { name: 'Try again' })).toBeNull()
  })

  it('offers a retry on a failure that is not a refusal', async () => {
    const guestApi = fakeGuestApi({
      list: () => Promise.reject(apiError('internal', 500)),
    })
    await renderApp(fakeApi(), `/s/${token}`, fakeAuth({ signedIn: false }), guestApi)

    expect(await screen.findByRole('button', { name: 'Try again' })).toBeVisible()
  })
})
