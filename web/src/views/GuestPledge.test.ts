// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

import userEvent from '@testing-library/user-event'
import { screen, waitFor, within } from '@testing-library/vue'
import { describe, expect, it } from 'vitest'

import { de } from '../i18n/de'
import { en } from '../i18n/en'
import {
  aGuestList,
  aGuestPledge,
  aGuestWish,
  apiError,
  fakeApi,
  fakeAuth,
  fakeGuestApi,
  renderApp,
} from '../testing'

const token = 'a'.repeat(32)

/** A wish of 100.00 with the pledges the test gives it. Any wish takes a pledge. */
function gift(overrides: Parameters<typeof aGuestWish>[0] = {}): ReturnType<typeof aGuestWish> {
  return aGuestWish({ title: 'Bike', price_cents: 10000, ...overrides })
}

async function open(
  guestApi: ReturnType<typeof fakeGuestApi>,
  options: { reserveOpen?: boolean } = {},
): Promise<void> {
  void options
  await renderApp(fakeApi(), `/s/${token}`, fakeAuth({ signedIn: false }), { guestApi })
  await screen.findByRole('heading', { name: 'Bike' })
}

// The comment form has a field with the same label, so look inside the pledge section.
function pledgeNameField(): HTMLElement {
  const section = screen.getByRole('region', { name: en.guest.pledgesHeading })
  return within(section).getByRole('textbox', { name: new RegExp(en.guest.pledgeName) })
}

function listOf(
  wish: ReturnType<typeof aGuestWish>,
  reserveOpen = true,
): ReturnType<typeof fakeGuestApi> {
  return fakeGuestApi({
    list: () => Promise.resolve(aGuestList({ reserve_open: reserveOpen, wishes: [wish] })),
  })
}

describe('pledging to a wish', () => {
  it('shows the sum, the names and the amounts of the pledges', async () => {
    await open(
      listOf(
        gift({
          pledged_cents: 4000,
          pledges: [
            aGuestPledge({ name: 'Carol', amount_cents: 2500 }),
            aGuestPledge({ name: '', amount_cents: 1500 }),
          ],
        }),
      ),
    )

    expect(screen.getByText('€40.00 pledged of €100.00')).toBeVisible()
    expect(screen.getByText('Carol')).toBeVisible()
    expect(screen.getByText('€25.00')).toBeVisible()
    expect(screen.getByText(en.guest.anonymous)).toBeVisible()
    expect(screen.getByText('€15.00')).toBeVisible()
    // Once a pledge exists, the wish cannot be reserved any more.
    expect(screen.queryByRole('button', { name: en.guest.reserve })).toBeNull()
    expect(screen.queryByText(/still open/)).toBeNull()
    expect(screen.queryByText(en.guest.taken)).toBeNull()
  })

  it('says nobody has chipped in yet', async () => {
    await open(listOf(gift()))

    expect(screen.getByText(en.guest.noPledges)).toBeVisible()
  })

  it('sends the amount in whole cents with the name and reads the list again', async () => {
    const guestApi = listOf(gift())
    await open(guestApi)

    await userEvent.type(screen.getByRole('textbox', { name: en.guest.pledgeAmount }), '25,50')
    await userEvent.type(pledgeNameField(), 'Dave')
    await userEvent.click(screen.getByRole('button', { name: en.guest.pledgeSend }))

    await waitFor(() =>
      expect(guestApi.pledge).toHaveBeenCalledWith(token, 10, { amount_cents: 2550, name: 'Dave' }),
    )
    await waitFor(() => expect(guestApi.list).toHaveBeenCalledTimes(2))
  })

  it('warns before sending when the amount passes the open rest, and still sends it', async () => {
    const guestApi = listOf(
      gift({ pledged_cents: 9000, pledges: [aGuestPledge({ amount_cents: 9000 })] }),
    )
    await open(guestApi)
    expect(screen.queryByText(/more than the price/)).toBeNull()

    await userEvent.type(screen.getByRole('textbox', { name: en.guest.pledgeAmount }), '30')

    expect(await screen.findByText(/€20\.00 more than the price/)).toBeVisible()

    await userEvent.click(screen.getByRole('button', { name: en.guest.pledgeSend }))
    await waitFor(() =>
      expect(guestApi.pledge).toHaveBeenCalledWith(token, 10, { amount_cents: 3000, name: '' }),
    )
  })

  it('shows no warning for an amount that fits the open rest', async () => {
    await open(
      listOf(gift({ pledged_cents: 9000, pledges: [aGuestPledge({ amount_cents: 9000 })] })),
    )

    await userEvent.type(screen.getByRole('textbox', { name: en.guest.pledgeAmount }), '10')

    expect(screen.queryByText(/more than the price/)).toBeNull()
  })

  it('shows a notice when the pledges already pass the price', async () => {
    await open(
      listOf(
        gift({
          pledged_cents: 12000,
          pledges: [
            aGuestPledge({ amount_cents: 7000 }),
            aGuestPledge({ name: 'Eve', amount_cents: 5000 }),
          ],
        }),
      ),
    )

    expect(screen.getByText(/€20\.00 more than the price/)).toBeVisible()
  })

  it('leaves the own pledge out of the sum the typed amount would make', async () => {
    await open(
      listOf(
        gift({
          mine: true,
          pledged_cents: 10000,
          pledges: [aGuestPledge({ mine: true, name: 'Me', amount_cents: 10000 })],
        }),
      ),
    )
    const field = screen.getByRole('textbox', { name: en.guest.pledgeAmount })
    expect(field).toHaveValue('100.00')

    await userEvent.clear(field)
    await userEvent.type(field, '90')

    expect(screen.queryByText(/more than the price/)).toBeNull()
  })

  it('sets the own pledge again and withdraws it', async () => {
    const guestApi = listOf(
      gift({
        mine: true,
        pledged_cents: 2500,
        pledges: [aGuestPledge({ mine: true, name: 'Me', amount_cents: 2500 })],
      }),
    )
    await open(guestApi)

    expect(screen.getByRole('textbox', { name: en.guest.pledgeAmount })).toHaveValue('25.00')
    expect(pledgeNameField()).toHaveValue('Me')
    expect(screen.getByText(en.guest.you, { selector: 'span' })).toBeVisible()

    await userEvent.click(screen.getByRole('button', { name: en.guest.pledgeChange }))
    await waitFor(() =>
      expect(guestApi.pledge).toHaveBeenCalledWith(token, 10, { amount_cents: 2500, name: 'Me' }),
    )

    await userEvent.click(screen.getByRole('button', { name: en.guest.pledgeWithdraw }))
    await waitFor(() => expect(guestApi.withdraw).toHaveBeenCalledWith(token, 10))
  })

  it('offers no way to pledge on a closed list, but still a way to withdraw', async () => {
    await open(
      listOf(
        gift({
          mine: true,
          pledged_cents: 2500,
          pledges: [aGuestPledge({ mine: true, amount_cents: 2500 })],
        }),
        false,
      ),
    )

    expect(screen.queryByRole('button', { name: en.guest.pledgeChange })).toBeNull()
    expect(screen.queryByRole('textbox', { name: en.guest.pledgeAmount })).toBeNull()
    expect(screen.getByRole('button', { name: en.guest.pledgeWithdraw })).toBeVisible()
  })

  it('offers a guest without a pledge no withdraw button', async () => {
    await open(listOf(gift()))

    expect(screen.queryByRole('button', { name: en.guest.pledgeWithdraw })).toBeNull()
  })

  it('names the sum without a target when the wish has no price', async () => {
    await open(
      listOf(
        gift({
          price_cents: null,
          pledged_cents: 99999,
          pledges: [aGuestPledge({ amount_cents: 99999 })],
        }),
      ),
    )

    expect(screen.getByText('€999.99 pledged')).toBeVisible()
    expect(screen.queryByText(/more than the price/)).toBeNull()
  })

  it('sends text that is no amount as 0 and shows the field error of the server', async () => {
    const guestApi = fakeGuestApi({
      list: () => Promise.resolve(aGuestList({ wishes: [gift()] })),
      pledge: () => Promise.reject(apiError('invalid_argument', 400, { amount_cents: 'invalid' })),
    })
    await open(guestApi)

    await userEvent.type(screen.getByRole('textbox', { name: en.guest.pledgeAmount }), 'lots')
    await userEvent.click(screen.getByRole('button', { name: en.guest.pledgeSend }))

    await waitFor(() =>
      expect(guestApi.pledge).toHaveBeenCalledWith(token, 10, { amount_cents: 0, name: '' }),
    )
    expect(await screen.findByText(en.fieldErrors.invalid)).toBeVisible()
  })

  it('shows the field error of a name that is too long', async () => {
    const guestApi = fakeGuestApi({
      list: () => Promise.resolve(aGuestList({ wishes: [gift()] })),
      pledge: () => Promise.reject(apiError('invalid_argument', 400, { name: 'too_long' })),
    })
    await open(guestApi)

    await userEvent.type(screen.getByRole('textbox', { name: en.guest.pledgeAmount }), '5')
    await userEvent.click(screen.getByRole('button', { name: en.guest.pledgeSend }))

    expect(await screen.findByText(en.fieldErrors.too_long)).toBeVisible()
  })

  it.each([
    ['has_reservation', en.guest.reasons.has_reservation, de.guest.reasons.has_reservation],
    ['closed', en.guest.reasons.closed, de.guest.reasons.closed],
  ])(
    'says why a pledge was refused with the reason %s, in either language',
    async (reason, english, german) => {
      const guestApi = fakeGuestApi({
        list: () => Promise.resolve(aGuestList({ wishes: [gift()] })),
        pledge: () => Promise.reject(apiError('conflict', 409, { reason })),
      })
      await open(guestApi)

      await userEvent.type(screen.getByRole('textbox', { name: en.guest.pledgeAmount }), '5')
      await userEvent.click(screen.getByRole('button', { name: en.guest.pledgeSend }))

      await waitFor(() => {
        const filled = screen.getAllByRole('alert').filter((node) => node.textContent?.trim())
        expect(filled).toHaveLength(1)
        expect(filled[0]).toHaveTextContent(english)
      })

      await userEvent.selectOptions(
        within(screen.getByRole('banner')).getByRole('combobox', { name: /Language|Sprache/ }),
        'de',
      )
      await waitFor(() => {
        const filled = screen.getAllByRole('alert').filter((node) => node.textContent?.trim())
        expect(filled[0]).toHaveTextContent(german)
      })
    },
  )

  it('words the pledge form and the notice in German', async () => {
    await open(
      listOf(gift({ pledged_cents: 12000, pledges: [aGuestPledge({ amount_cents: 12000 })] })),
    )

    await userEvent.selectOptions(
      within(screen.getByRole('banner')).getByRole('combobox', { name: /Language|Sprache/ }),
      'de',
    )

    expect(await screen.findByRole('button', { name: de.guest.pledgeSend })).toBeVisible()
    expect(screen.getByRole('heading', { name: de.guest.pledgesHeading })).toBeVisible()
    expect(screen.getByText(/20,00\s€ über dem Preis/)).toBeVisible()
  })

  it('names the sum without a target and no notice when the wish has no price', async () => {
    await open(
      listOf(
        gift({
          price_cents: null,
          pledged_cents: 500,
          pledges: [aGuestPledge({ amount_cents: 500 })],
        }),
      ),
    )
    await userEvent.type(screen.getByRole('textbox', { name: en.guest.pledgeAmount }), '9999')

    expect(screen.getByText('€5.00 pledged')).toBeVisible()
    expect(screen.queryByText(/more than the price/)).toBeNull()
  })
})

// A pledge and a full reservation exclude each other on one wish. The page offers
// both while neither exists and only the possible one after the first.
describe('the pledge and the reservation of one wish', () => {
  const reserveButton = (): HTMLElement | null =>
    screen.queryByRole('button', { name: en.guest.reserve })
  const pledgeButton = (): HTMLElement | null =>
    screen.queryByRole('button', { name: en.guest.pledgeSend })
  const pledgeSection = (): HTMLElement | null =>
    screen.queryByRole('region', { name: en.guest.pledgesHeading })

  it('offers both while neither exists', async () => {
    await open(listOf(aGuestWish({ title: 'Bike' })))

    expect(reserveButton()).toBeVisible()
    expect(pledgeButton()).toBeVisible()
    expect(screen.getByText(en.guest.noPledges)).toBeVisible()
  })

  it('offers only the pledge once a pledge exists, to a guest without one too', async () => {
    await open(
      listOf(
        gift({
          pledged_cents: 500,
          pledges: [aGuestPledge({ amount_cents: 500 })],
          // A pledge does not use up the quantity.
          open: 1,
          mine: false,
        }),
      ),
    )

    expect(reserveButton()).toBeNull()
    expect(screen.queryByRole('button', { name: en.guest.release })).toBeNull()
    expect(pledgeButton()).toBeVisible()
  })

  it('offers no release to the guest whose own pledge is on the wish', async () => {
    await open(
      listOf(
        gift({
          mine: true,
          pledged_cents: 500,
          pledges: [aGuestPledge({ mine: true, amount_cents: 500 })],
        }),
      ),
    )

    expect(reserveButton()).toBeNull()
    expect(screen.queryByRole('button', { name: en.guest.release })).toBeNull()
    expect(screen.queryByRole('button', { name: en.guest.change })).toBeNull()
    expect(screen.getByRole('button', { name: en.guest.pledgeChange })).toBeVisible()
  })

  it('offers only the reservation once somebody else reserved part of it', async () => {
    await open(listOf(aGuestWish({ title: 'Bike', quantity: 2, open: 1, mine: false })))

    expect(reserveButton()).toBeVisible()
    expect(pledgeSection()).toBeNull()
    expect(pledgeButton()).toBeNull()
  })

  it('offers only release and change to the guest who reserved it', async () => {
    await open(listOf(aGuestWish({ title: 'Bike', quantity: 2, open: 1, mine: true })))

    expect(screen.getByRole('button', { name: en.guest.change })).toBeVisible()
    expect(screen.getByRole('button', { name: en.guest.release })).toBeVisible()
    expect(pledgeSection()).toBeNull()
  })

  it('offers neither on a closed list while it holds nothing', async () => {
    await open(listOf(aGuestWish({ title: 'Bike' }), false))

    expect(reserveButton()).toBeNull()
    expect(pledgeSection()).toBeNull()
  })

  it('says why a reservation was refused when a pledge came in the meantime', async () => {
    const guestApi = fakeGuestApi({
      list: () => Promise.resolve(aGuestList({ wishes: [aGuestWish({ title: 'Bike' })] })),
      reserve: () => Promise.reject(apiError('conflict', 409, { reason: 'has_pledge' })),
    })
    await open(guestApi)

    await userEvent.click(reserveButton() as HTMLElement)

    expect(await screen.findByText(en.guest.reasons.has_pledge, { exact: false })).toBeVisible()
    // The list is read again, so the page shows what the server holds.
    expect(guestApi.list).toHaveBeenCalledTimes(2)
  })
})
