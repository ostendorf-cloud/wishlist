// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

import { ApiError, ErrorCode, isApiError } from '@ostendorf-cloud/govue'

import type { GuestField, LinkPreview } from './api/types'
import { en } from './i18n/en'
import type { MessageKey } from './i18n'

/** Cents as a plain decimal for an input: 1990 becomes "19.90". */
export function centsToInput(cents: number | null): string {
  if (cents === null) {
    return ''
  }
  return `${Math.floor(cents / 100)}.${String(cents % 100).padStart(2, '0')}`
}

/**
 * What a person typed as an amount, in cents. Both "19.90" and "19,90" work.
 * Returns undefined for text that is not an amount and null for an empty field.
 */
export function inputToCents(raw: string): number | null | undefined {
  const text = raw.trim().replace(',', '.')
  if (text === '') {
    return null
  }
  if (!/^\d{1,9}(\.\d{1,2})?$/.test(text)) {
    return undefined
  }
  const [whole, fraction = ''] = text.split('.')
  return Number(whole) * 100 + Number(fraction.padEnd(2, '0'))
}

/** The form fields a link preview can fill. */
export interface PreviewTarget {
  title: string
  description: string
  shop: string
  price: string
  currency: string
  /** The shop's picture address. It has no input: the form carries it to the save. */
  image_url: string
}

/**
 * Puts what a product page said into the fields that are still empty and
 * returns whether it changed any. What the owner typed is never overwritten.
 * The price comes with its currency, so a price that is filled in replaces the
 * currency's default too. Everything goes in as plain text. The picture
 * address is carried along but is not shown, so it does not count as a change
 * the owner would see.
 */
export function fillFromPreview(target: PreviewTarget, preview: LinkPreview): boolean {
  let filled = false
  const fill = (field: 'title' | 'description' | 'shop', value: string): void => {
    if (target[field].trim() === '' && value.trim() !== '') {
      target[field] = value
      filled = true
    }
  }
  fill('title', preview.title)
  fill('description', preview.description)
  fill('shop', preview.shop)
  if (target.image_url.trim() === '') {
    target.image_url = preview.image_url
  }
  if (target.price.trim() === '' && preview.price_cents !== null) {
    target.price = centsToInput(preview.price_cents)
    if (preview.currency !== '') {
      target.currency = preview.currency
    }
    filled = true
  }
  return filled
}

/** An amount for display, in the currency of the wish and the language of the page. */
export function formatPrice(cents: number, currency: string, locale: string): string {
  try {
    return new Intl.NumberFormat(locale, { style: 'currency', currency }).format(cents / 100)
  } catch {
    return `${centsToInput(cents)} ${currency}`
  }
}

/** A YYYY-MM-DD date for display, in the language of the page. */
export function formatDate(day: string, locale: string): string {
  const parsed = new Date(`${day}T00:00:00Z`)
  if (Number.isNaN(parsed.getTime())) {
    return day
  }
  return new Intl.DateTimeFormat(locale, { dateStyle: 'long', timeZone: 'UTC' }).format(parsed)
}

/**
 * The key of the text for an error code of the API or of the client. A code
 * this build does not know, from a newer server, gets the generic text.
 */
export function errorKey(code: string): MessageKey {
  return Object.hasOwn(en.apiErrors, code) ? (`apiErrors.${code}` as MessageKey) : 'errors.generic'
}

/** The key of the words for a code the server put under a field, or a client check did. */
export function fieldErrorKey(code: string | undefined): MessageKey | undefined {
  if (!code) {
    return undefined
  }
  return Object.hasOwn(en.fieldErrors, code)
    ? (`fieldErrors.${code}` as MessageKey)
    : 'errors.generic'
}

/**
 * The key of the words for a picture that was refused: by the check in the
 * page ('invalid' or 'too_long') or by the server, whose field code sits under
 * `picture`. A 404 on an upload means pictures are off, or the wish is gone.
 */
export function pictureErrorKey(problem: unknown): MessageKey {
  let code: string | undefined = typeof problem === 'string' ? problem : undefined
  if (isApiError(problem)) {
    code = problem.details.picture
    if (code === undefined) {
      if (problem.code === ErrorCode.requestTooLarge) {
        code = 'too_long'
      } else if (problem.code === ErrorCode.unsupportedMediaType) {
        code = 'invalid'
      } else if (problem.code === ErrorCode.notFound) {
        return 'wishForm.pictureUnavailable'
      } else {
        return errorKey(problem.code)
      }
    }
  }
  switch (code) {
    case 'too_long':
      return 'wishForm.pictureTooLarge'
    case 'invalid':
      return 'wishForm.pictureInvalid'
    case 'required':
      return 'wishForm.pictureEmpty'
    default:
      return 'errors.generic'
  }
}

/**
 * The key of the words for a reason an import found nothing. A reason this
 * build does not know gets the text of a failed import.
 */
export function importReasonKey(reason: string): MessageKey {
  return Object.hasOwn(en.wishForm.importReasons, reason)
    ? (`wishForm.importReasons.${reason}` as MessageKey)
    : 'wishForm.importReasons.failed'
}

/**
 * What a view shows for a failure. It holds keys, not texts, so the words
 * follow the language when the visitor switches it while the problem is shown.
 */
export interface Problem {
  titleKey: MessageKey
  messageKey: MessageKey
  requestId: string
  signedOut: boolean
  notFound: boolean
}

/** One shape for whatever a call threw, so a view never shows a raw error. */
export function describeError(error: unknown): Problem {
  if (isApiError(error)) {
    const signedOut = error.code === ErrorCode.unauthenticated
    const notFound = error.code === ErrorCode.notFound
    return {
      titleKey: signedOut
        ? 'errors.signedOutTitle'
        : notFound
          ? 'errors.notFoundTitle'
          : 'errors.loadTitle',
      messageKey: errorKey(error.code),
      requestId: error.requestId,
      signedOut,
      notFound,
    }
  }
  return {
    titleKey: 'errors.loadTitle',
    messageKey: 'errors.generic',
    requestId: '',
    signedOut: false,
    notFound: false,
  }
}

/** What a form keeps of a failed save: the key of its words and the error for useForm. */
export interface SaveFailure {
  /** The key of the words for the failure. The view translates it when it renders. */
  messageKey: MessageKey
  /** What the submit callback throws, so useForm sets the field errors and the request id. */
  error: ApiError
}

/**
 * What a form needs from a failed save. useForm keeps the message of the error
 * it is given as a string, and the server's message is an English sentence for
 * developers. A string made at the time of the failure would also keep its
 * language when the visitor switches, so the words stay out of it: the failure
 * holds the key of the text for the code, and the view translates the key at
 * render time. The message of the error is the key too, never shown. The
 * details, the status and the request id stay as they were.
 */
export function describeSaveError(error: unknown): SaveFailure {
  if (isApiError(error)) {
    const messageKey = errorKey(error.code)
    return {
      messageKey,
      error: new ApiError({
        code: error.code,
        message: messageKey,
        status: error.status,
        details: error.details,
        requestId: error.requestId,
        retryAfter: error.retryAfter,
        cause: error,
      }),
    }
  }
  // Not an API failure: a bug in the page. useForm would show its own English
  // fallback for it, so it goes in as the generic error instead.
  return {
    messageKey: 'errors.generic',
    error: new ApiError({ code: ErrorCode.internal, message: 'errors.generic', cause: error }),
  }
}

/**
 * The key of the words for a reason a guest write was refused with a conflict.
 * A reason this build does not know gets the text of a conflict.
 */
export function conflictReasonKey(reason: string): MessageKey {
  return Object.hasOwn(en.guest.reasons, reason)
    ? (`guest.reasons.${reason}` as MessageKey)
    : errorKey(ErrorCode.conflict)
}

/** What a view keeps of a failed guest action: keys, so a language switch rewords it. */
export interface GuestFailure {
  /** The words for the whole action. */
  messageKey: MessageKey
  /** The words under a field, by the name the server gave it. */
  fields: Partial<Record<GuestField, MessageKey>>
}

const guestFields: readonly GuestField[] = ['quantity', 'body', 'author', 'amount_cents', 'name']

/**
 * What a guest action that failed shows. A conflict says why through its
 * reason. A refused link or wish, which the server cannot tell apart, has one
 * text. A field error is kept under its field, and a field this build does
 * not know is ignored rather than shown.
 */
export function describeGuestFailure(error: unknown): GuestFailure {
  if (!isApiError(error)) {
    return { messageKey: 'errors.generic', fields: {} }
  }
  if (error.code === ErrorCode.notFound) {
    return { messageKey: 'guest.gone', fields: {} }
  }
  if (error.code === ErrorCode.conflict) {
    return { messageKey: conflictReasonKey(error.details.reason ?? ''), fields: {} }
  }
  const fields: GuestFailure['fields'] = {}
  for (const field of guestFields) {
    const key = fieldErrorKey(error.details[field])
    if (key) {
      fields[field] = key
    }
  }
  return { messageKey: errorKey(error.code), fields }
}

/** The fields of a server refusal under their form names: price_cents is price. */
export function renameDetails(error: unknown, renames: Record<string, string>): unknown {
  if (!(error instanceof ApiError)) {
    return error
  }
  const details: Record<string, string> = {}
  for (const [field, code] of Object.entries(error.details)) {
    details[renames[field] ?? field] = code
  }
  return new ApiError({
    code: error.code,
    message: error.message,
    status: error.status,
    details,
    requestId: error.requestId,
    cause: error,
  })
}
