// SPDX-License-Identifier: Apache-2.0

/** The part of a shared wish that decides what a guest can pledge. */
export interface PledgeWish {
  quantity: number
  price_cents: number | null
  available: number
  mine: unknown
  pledged_cents: number
  pledges: readonly { amount_cents: number; mine: boolean }[]
}

export interface PledgeState {
  /** Whether the wish can take new pledges: one piece, a price, and no reservation by anybody. */
  pledgeable: boolean
  /** What is still missing to the price. */
  open: number
  /** Whether the pledges reach the price. */
  funded: boolean
  /** The pledge of this guest in cents, or null. */
  own: number | null
  /** The highest amount this guest may enter: the open rest plus their own pledge. */
  max: number
}

/**
 * What the page shows for the pledges of a wish. The server stays the authority: this only shapes
 * the buttons and the check of the form.
 */
export function pledgeState(wish: PledgeWish): PledgeState {
  const price = wish.price_cents
  const pledgeable = wish.quantity === 1 && price !== null && price > 0 && wish.available === 1 && !wish.mine
  const own = wish.pledges.find((p) => p.mine)?.amount_cents ?? null
  const open = price === null ? 0 : Math.max(price - wish.pledged_cents, 0)
  const funded = price !== null && price > 0 && wish.pledged_cents >= price
  // Lowering always works, raising only while the wish takes pledges.
  const max = pledgeable ? open + (own ?? 0) : (own ?? 0)
  return { pledgeable, open, funded, own, max }
}
