// SPDX-License-Identifier: Apache-2.0

/** Cents as a plain decimal for an input: 1990 becomes "19.90". */
export function centsToInput(cents: number | null): string {
  if (cents === null) return ''
  return `${Math.floor(cents / 100)}.${String(cents % 100).padStart(2, '0')}`
}

/**
 * What a person typed as an amount, in cents. Both "19.90" and "19,90" work.
 * Returns undefined for text that is not an amount and null for an empty field.
 */
export function inputToCents(raw: string): number | null | undefined {
  const text = raw.trim().replace(',', '.')
  if (text === '') return null
  if (!/^\d{1,9}(\.\d{1,2})?$/.test(text)) return undefined
  const [whole = '0', fraction = ''] = text.split('.')
  return Number(whole) * 100 + Number(fraction.padEnd(2, '0'))
}

/** An amount for display in the given locale, for example `19,90 €`. */
export function formatPrice(cents: number, currency: string, locale: string): string {
  try {
    return new Intl.NumberFormat(locale, { style: 'currency', currency }).format(cents / 100)
  } catch {
    return `${centsToInput(cents)} ${currency}`
  }
}

/** A date `YYYY-MM-DD` for display in the given locale. The day is not moved by the time zone. */
export function formatDate(value: string, locale: string): string {
  const [year, month, day] = value.split('-').map(Number)
  if (!year || !month || !day) return value
  return new Intl.DateTimeFormat(locale, { dateStyle: 'long', timeZone: 'UTC' }).format(
    new Date(Date.UTC(year, month - 1, day)),
  )
}

/** A moment for display in the given locale, in the time zone of the browser. */
export function formatDateTime(value: string, locale: string): string {
  const date = new Date(value)
  if (Number.isNaN(date.getTime())) return value
  return new Intl.DateTimeFormat(locale, { dateStyle: 'medium', timeStyle: 'short' }).format(date)
}
