// SPDX-License-Identifier: Apache-2.0

import { describe, expect, it } from 'vitest'
import { pledgeState, type PledgeWish } from '../app/utils/pledge'

const wish = (over: Partial<PledgeWish> = {}): PledgeWish => ({
  quantity: 1,
  price_cents: 5000,
  available: 1,
  mine: null,
  pledged_cents: 0,
  pledges: [],
  ...over,
})

describe('pledgeState', () => {
  it('takes no pledge for a wish without a price', () => {
    expect(pledgeState(wish({ price_cents: null }))).toMatchObject({
      pledgeable: false,
      open: 0,
      funded: false,
    })
  })

  it('takes no pledge for a price of 0', () => {
    expect(pledgeState(wish({ price_cents: 0 }))).toMatchObject({ pledgeable: false, funded: false })
  })

  it('takes no pledge for a wish of two pieces', () => {
    expect(pledgeState(wish({ quantity: 2, available: 2 }))).toMatchObject({ pledgeable: false })
  })

  it('takes no pledge for a wish that somebody reserved', () => {
    expect(pledgeState(wish({ available: 0 })).pledgeable).toBe(false)
    expect(pledgeState(wish({ available: 0, mine: { quantity: 1 } })).pledgeable).toBe(false)
  })

  it('shows the open rest of a wish with pledges', () => {
    const state = pledgeState(wish({ pledged_cents: 2000, pledges: [{ amount_cents: 2000, mine: false }] }))
    expect(state).toEqual({ pledgeable: true, open: 3000, funded: false, own: null, max: 3000 })
  })

  it('is funded once the pledges reach the price', () => {
    const state = pledgeState(wish({ pledged_cents: 5000, pledges: [{ amount_cents: 5000, mine: false }] }))
    expect(state).toMatchObject({ funded: true, open: 0, max: 0, own: null })
  })

  it('lets the guest with a pledge on a funded wish go down to nothing but not up', () => {
    const state = pledgeState(
      wish({
        pledged_cents: 5000,
        pledges: [
          { amount_cents: 2000, mine: true },
          { amount_cents: 3000, mine: false },
        ],
      }),
    )
    expect(state).toEqual({ pledgeable: true, open: 0, funded: true, own: 2000, max: 2000 })
  })

  it('adds the own pledge to the highest amount while there is a rest', () => {
    const state = pledgeState(
      wish({
        pledged_cents: 3000,
        pledges: [
          { amount_cents: 1000, mine: true },
          { amount_cents: 2000, mine: false },
        ],
      }),
    )
    expect(state).toMatchObject({ open: 2000, own: 1000, max: 3000 })
  })

  it('keeps the own pledge as the highest amount when the wish no longer takes pledges', () => {
    const state = pledgeState(
      wish({ quantity: 2, available: 2, pledged_cents: 1000, pledges: [{ amount_cents: 1000, mine: true }] }),
    )
    expect(state).toMatchObject({ pledgeable: false, own: 1000, max: 1000 })
  })
})
