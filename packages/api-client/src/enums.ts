// SPDX-License-Identifier: Apache-2.0

import type { components } from './schema'

// The value lists of the contract, one source for the whole app. Each list is built from a
// `Record<Enum, true>`, so a new value in the contract fails the type check until it is added here.

type Schemas = components['schemas']

function listOf<T extends string>(record: Record<T, true>): T[] {
  return Object.keys(record) as T[]
}

export const errorCodes = listOf<Schemas['ErrorCode']>({
  unauthenticated: true,
  forbidden: true,
  origin_not_allowed: true,
  not_found: true,
  validation_failed: true,
  conflict: true,
  answer_limit: true,
  email_taken: true,
  signup_closed: true,
  list_closed: true,
  not_available: true,
  has_reservation: true,
  has_pledge: true,
  not_pledgeable: true,
  comment_limit: true,
  preview_failed: true,
  payload_too_large: true,
  rate_limited: true,
  pictures_off: true,
  totp_required: true,
  totp_invalid: true,
  totp_not_pending: true,
  totp_enabled: true,
  internal: true,
})

export const fieldErrorCodes = listOf<Schemas['FieldErrorCode']>({
  required: true,
  invalid_format: true,
  too_long: true,
  too_short: true,
  out_of_range: true,
  unsupported_type: true,
})
