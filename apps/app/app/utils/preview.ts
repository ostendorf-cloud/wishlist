// SPDX-License-Identifier: Apache-2.0

import { centsToInput } from './money'

/** The fields of the wish form that a preview can fill. */
export interface FillFields {
  title: string
  shop: string
  url: string
  price: string
  currency: string
}

/**
 * What a preview says, as the values of the form fields. A field that the page did not name is left
 * out, so filling never empties a field. The currency follows the price.
 */
export function previewFields(preview: Schemas['WishPreview']): Partial<FillFields> {
  const fields: Partial<FillFields> = {}
  if (preview.title.trim()) fields.title = preview.title.trim()
  if (preview.shop.trim()) fields.shop = preview.shop.trim()
  if (preview.url.trim()) fields.url = preview.url.trim()
  if (preview.price_cents !== null) {
    fields.price = centsToInput(preview.price_cents)
    if (preview.currency !== null) fields.currency = preview.currency
  }
  return fields
}

/**
 * Whether filling would replace something the person typed: a field with text whose value differs from
 * the new one. The currency does not count, because the form starts with a default.
 */
export function replacesInput(current: FillFields, next: Partial<FillFields>): boolean {
  return (['title', 'shop', 'url', 'price'] as const).some((key) => {
    const value = next[key]
    const typed = current[key].trim()
    return value !== undefined && typed !== '' && typed !== value
  })
}

/** The part of an update body that moves a wish from one picture to another. */
export function imageChange(
  current: string | null,
  next: string | null,
): { image_id: string } | { clear_image: true } | Record<string, never> {
  if (next === current) return {}
  return next === null ? { clear_image: true } : { image_id: next }
}

/** The address of a picture of the owner. An empty `apiUrl` is the host of the page. */
export function imageUrl(apiUrl: string, origin: string, id: string, token?: string): string {
  const base = `${apiUrl.replace(/\/+$/, '') || origin}/api`
  return token === undefined
    ? `${base}/images/${encodeURIComponent(id)}`
    : `${base}/shared/${encodeURIComponent(token)}/images/${encodeURIComponent(id)}`
}
