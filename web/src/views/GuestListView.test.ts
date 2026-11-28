// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

import userEvent from '@testing-library/user-event'
import { screen, waitFor, within } from '@testing-library/vue'
import { describe, expect, it } from 'vitest'

import { de } from '../i18n/de'
import { en } from '../i18n/en'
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

/** Switches the language of the page with the switch in the header. */
async function switchLanguageTo(code: string): Promise<void> {
  await userEvent.selectOptions(
    within(screen.getByRole('banner')).getByRole('combobox', { name: /Language|Sprache/ }),
    code,
  )
}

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
    await renderApp(owner, `/s/${token}`, fakeAuth({ signedIn: false }), { guestApi })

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

  it('shows the picture of a wish through the share token, never the owner route', async () => {
    const guestApi = fakeGuestApi({
      list: () =>
        Promise.resolve(
          aGuestList({
            wishes: [
              aGuestWish({ id: 10, title: 'Book', has_picture: true }),
              aGuestWish({ id: 11, title: 'Lamp' }),
            ],
          }),
        ),
    })
    await renderApp(fakeApi(), `/s/${token}`, fakeAuth({ signedIn: false }), { guestApi })

    const image = await screen.findByRole('img', { name: 'Picture of Book' })
    expect(image).toHaveAttribute('src', `/api/v1/guest/lists/${token}/wishes/10/picture`)
    expect(screen.queryByRole('img', { name: 'Picture of Lamp' })).toBeNull()
    expect(screen.getAllByRole('img')).toHaveLength(1)
  })

  it('words the picture in German', async () => {
    const guestApi = fakeGuestApi({
      list: () =>
        Promise.resolve(aGuestList({ wishes: [aGuestWish({ title: 'Book', has_picture: true })] })),
    })
    await renderApp(fakeApi(), `/s/${token}`, fakeAuth({ signedIn: false }), { guestApi })
    await screen.findByRole('img', { name: 'Picture of Book' })

    await switchLanguageTo('de')

    expect(await screen.findByRole('img', { name: 'Bild zu Book' })).toBeVisible()
  })

  it('shows no owner navigation, even to a visitor who is signed in as an owner', async () => {
    const guestApi = fakeGuestApi({ list: () => Promise.resolve(aGuestList()) })
    await renderApp(fakeApi(), `/s/${token}`, fakeAuth({ signedIn: true }), { guestApi })

    await screen.findByRole('heading', { name: 'Birthday', level: 1 })
    expect(screen.queryByRole('button', { name: 'Sign out' })).toBeNull()
    expect(within(screen.getByRole('banner')).queryByRole('link')).toBeNull()
  })

  it('greets a guest who is recognised', async () => {
    const guestApi = fakeGuestApi({
      list: () => Promise.resolve(aGuestList({ returning: true })),
    })
    await renderApp(fakeApi(), `/s/${token}`, fakeAuth({ signedIn: false }), { guestApi })

    expect(await screen.findByText('Welcome back.')).toBeVisible()
  })

  it('says one thing for a link that opens nothing', async () => {
    const guestApi = fakeGuestApi({ list: () => Promise.reject(notFound()) })
    await renderApp(fakeApi(), `/s/${token}`, fakeAuth({ signedIn: false }), { guestApi })

    expect(await screen.findByText('This list is not available')).toBeVisible()
    expect(screen.getByText('The link is not valid any more, or it never was.')).toBeVisible()
    expect(screen.queryByRole('button', { name: 'Try again' })).toBeNull()
  })

  it('offers a retry on a failure that is not a refusal', async () => {
    const guestApi = fakeGuestApi({
      list: () => Promise.reject(apiError('internal', 500)),
    })
    await renderApp(fakeApi(), `/s/${token}`, fakeAuth({ signedIn: false }), { guestApi })

    expect(await screen.findByRole('button', { name: 'Try again' })).toBeVisible()
  })
})

describe('the words of the guest page', () => {
  it('are German for a visitor who starts in German', async () => {
    const guestApi = fakeGuestApi({
      list: () =>
        Promise.resolve(
          aGuestList({
            returning: true,
            wishes: [aGuestWish({ title: 'Lamp', quantity: 3, open: 2, mine: true })],
          }),
        ),
    })
    await renderApp(fakeApi(), `/s/${token}`, fakeAuth({ signedIn: false }), {
      guestApi,
      locale: 'de',
    })

    expect(await screen.findByRole('heading', { name: 'Lamp' })).toBeVisible()
    expect(screen.getByText('Eine Liste von Alice')).toBeVisible()
    expect(screen.getByText(de.guest.returning)).toBeVisible()
    expect(screen.getByText('Noch 2 offen')).toBeVisible()
    expect(screen.getByText(de.guest.mine)).toBeVisible()
  })

  it('follow a language switch on the list', async () => {
    const guestApi = fakeGuestApi({
      list: () => Promise.resolve(aGuestList({ returning: true, reserve_open: false, wishes: [] })),
    })
    await renderApp(fakeApi(), `/s/${token}`, fakeAuth({ signedIn: false }), { guestApi })

    expect(await screen.findByText(en.guest.emptyTitle)).toBeVisible()
    expect(screen.getByText(en.guest.closed)).toBeVisible()

    await switchLanguageTo('de')

    await waitFor(() => expect(screen.getByText(de.guest.emptyTitle)).toBeVisible())
    expect(screen.getByText(de.guest.emptyText)).toBeVisible()
    expect(screen.getByText(de.guest.closed)).toBeVisible()
    expect(screen.getByText(de.guest.returning)).toBeVisible()
    expect(screen.queryByText(en.guest.emptyTitle)).toBeNull()
    // The list is not fetched again for a change of words.
    expect(guestApi.list).toHaveBeenCalledTimes(1)
  })

  it('follow a language switch on the page of an unknown link', async () => {
    const guestApi = fakeGuestApi({ list: () => Promise.reject(notFound()) })
    await renderApp(fakeApi(), `/s/${token}`, fakeAuth({ signedIn: false }), { guestApi })

    expect(await screen.findByText(en.guest.notFoundTitle)).toBeVisible()

    await switchLanguageTo('de')

    await waitFor(() => expect(screen.getByText(de.guest.notFoundTitle)).toBeVisible())
    expect(screen.getByText(de.guest.notFound)).toBeVisible()
    expect(screen.queryByText(en.guest.notFoundTitle)).toBeNull()
  })

  it('follow a language switch on a failure that is not a refusal', async () => {
    const guestApi = fakeGuestApi({ list: () => Promise.reject(apiError('internal', 500)) })
    await renderApp(fakeApi(), `/s/${token}`, fakeAuth({ signedIn: false }), { guestApi })

    expect(await screen.findByRole('button', { name: en.common.retry })).toBeVisible()
    expect(screen.getByText(en.apiErrors.internal)).toBeVisible()

    await switchLanguageTo('de')

    await waitFor(() => expect(screen.getByText(de.apiErrors.internal)).toBeVisible())
    expect(screen.getByRole('button', { name: de.common.retry })).toBeVisible()
    expect(screen.queryByText(en.apiErrors.internal)).toBeNull()
  })

  it('keep the language switch in the header of a guest page', async () => {
    const guestApi = fakeGuestApi()
    await renderApp(fakeApi(), `/s/${token}`, fakeAuth({ signedIn: false }), { guestApi })

    await screen.findByRole('heading', { name: 'Birthday', level: 1 })
    expect(
      within(screen.getByRole('banner')).getByRole('combobox', { name: /Language|Sprache/ }),
    ).toBeVisible()
  })
})
