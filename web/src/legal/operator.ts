// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

/**
 * The operator of this site: the facts the imprint and the privacy page both name. They come
 * from the deployment, never from this repository. The server (cmd/wishlist, govue's operator
 * package) writes them as JSON into the content of one meta tag when it starts, and the pages
 * read them back here, so the two pages cannot disagree.
 */

import { inject, type InjectionKey } from 'vue'

/** The meta tag index.html carries the placeholder in. cmd/wishlist/operator.go names it. */
export const OPERATOR_META = 'wishlist-operator'

/**
 * Who the imprint and the privacy page name. The field names are the JSON tags of govue's
 * operator.Operator. The five required fields are always set on a served page, because the
 * server refuses to start without them.
 */
export interface Operator {
  name: string
  street: string
  postalCode: string
  city: string
  email: string
  country?: string
  phone?: string
  representative?: string
  register?: string
  vatId?: string
  contentResponsible?: string
  dataProtection?: string
}

const REQUIRED = ['name', 'street', 'postalCode', 'city', 'email'] as const
const OPTIONAL = [
  'country',
  'phone',
  'representative',
  'register',
  'vatId',
  'contentResponsible',
  'dataProtection',
] as const

/**
 * Reads the operator out of the meta tag. It returns undefined when there is no document (the
 * prerender runs in Node), when the tag is missing, when it still holds the unsubstituted
 * placeholder (the Vite dev server and the prerendered files before the server starts), when it
 * is not JSON, or when a required field is missing or blank. A page then says the details are
 * not available instead of showing a blank name. An optional field that is empty or not a
 * string is left out.
 */
export function readOperator(doc?: Document): Operator | undefined {
  const source = doc ?? (typeof document === 'undefined' ? undefined : document)
  const content = source?.querySelector(`meta[name="${OPERATOR_META}"]`)?.getAttribute('content')
  if (!content) {
    return undefined
  }

  let parsed: unknown
  try {
    parsed = JSON.parse(content)
  } catch {
    return undefined
  }
  if (typeof parsed !== 'object' || parsed === null || Array.isArray(parsed)) {
    return undefined
  }
  const record = parsed as Record<string, unknown>

  const operator: Partial<Operator> = {}
  for (const field of REQUIRED) {
    const value = record[field]
    if (typeof value !== 'string' || value.trim() === '') {
      return undefined
    }
    operator[field] = value.trim()
  }
  for (const field of OPTIONAL) {
    const value = record[field]
    if (typeof value === 'string' && value.trim() !== '') {
      operator[field] = value.trim()
    }
  }
  return operator as Operator
}

/** The optional JSON names. Each has a line of its own between two tokens in the prerender. */
export type OptionalKey = (typeof OPTIONAL)[number]

const TOKEN_PREFIX = '__GOVUE_OPERATOR_'

/** upperSnake turns a JSON name such as vatId into VAT_ID, the name govue's Fill gives it. */
function upperSnake(name: string): string {
  return name.replace(/[A-Z]/g, (c) => `_${c}`).toUpperCase()
}

/** The token govue's operator.Fill replaces with the value of a field, for example vatId. */
export function fieldToken(name: keyof Operator): string {
  return `${TOKEN_PREFIX}${upperSnake(name)}__`
}

/** The two tokens around the line of an optional field. Fill removes both, and the line if empty. */
export function lineTokens(name: OptionalKey): { begin: string; end: string } {
  const key = upperSnake(name)
  return { begin: `${TOKEN_PREFIX}BEGIN_${key}__`, end: `${TOKEN_PREFIX}END_${key}__` }
}

/**
 * Whether a render writes tokens instead of values. The prerender provides true: the build has
 * no operator, and the server fills the tokens when it starts (cmd/wishlist, operator.Fill), so
 * the page names the operator without a script. Never provided in the browser.
 */
export const OPERATOR_TOKENS: InjectionKey<boolean> = Symbol('wishlist-operator-tokens')

/** An operator whose every field is its own token, so the same markup renders the prerender. */
export function tokenOperator(): Operator {
  const operator: Partial<Operator> = {}
  for (const field of [...REQUIRED, ...OPTIONAL]) {
    operator[field] = fieldToken(field)
  }
  return operator as Operator
}

/**
 * What a legal text renders. In a prerender (tokens) every field is set and carries its token.
 * In the browser it is the operator of the meta tag, or undefined for a page the server never
 * served. Call it in setup.
 */
export function useOperator(): { operator: Operator | undefined; tokens: boolean } {
  const tokens = inject(OPERATOR_TOKENS, false)
  return { tokens, operator: tokens ? tokenOperator() : readOperator() }
}

/**
 * The tel: link of a phone number, or undefined when the number holds no digit. Spaces and
 * punctuation are dropped, a leading plus stays.
 */
export function phoneHref(phone: string): string | undefined {
  const dialled = phone.replace(/(?!^\+)[^\d]/g, '')
  return /\d/.test(dialled) ? `tel:${dialled}` : undefined
}

/**
 * The keys and cookies of this site that the privacy text names. The language cookie and the
 * theme key are govue's. The three session and guest cookies are set by the server
 * (internal/auth and internal/guest).
 */
export const STORAGE = {
  languageCookie: 'govue-language',
  themeKey: 'govue-theme',
  sessionCookie: '__Host-session',
  loginCookie: '__Host-login',
  guestCookie: '__Host-guest',
} as const
