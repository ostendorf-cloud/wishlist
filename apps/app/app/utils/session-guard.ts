// SPDX-License-Identifier: Apache-2.0

import type { Schemas } from '@wishlist/api-client'

export type Owner = Schemas['Owner']

export interface GuardDeps {
  /** The active locale code, for example `en-US`. */
  locale: string
  /** All locale codes the app serves. */
  locales: readonly string[]
  /** Returns the signed-in owner, or `null` without a session. Throws for other errors. */
  loadSession: () => Promise<Owner | null>
}

export interface GuardTarget {
  path: string
  fullPath: string
}

/** `null` lets the navigation pass. */
export type GuardResult = null | { redirect: string } | { unavailable: true }

export function loginPath(locale: string): string {
  return `/${locale}/login`
}

/** The path below the locale: `/en-US/login` gives `/login`, `/en-US` gives `/`. */
export function pathBelowLocale(path: string, locales: readonly string[]): string | null {
  const clean = path.replace(/\/+$/, '')
  for (const code of locales) {
    if (clean === `/${code}`) return '/'
    if (clean.startsWith(`/${code}/`)) return clean.slice(code.length + 1)
  }
  return null
}

/** The pages that a person without a session may open. A guest page is one of them. */
function isPublic(below: string): boolean {
  return below === '/login' || below === '/signup' || below.startsWith('/s/')
}

// eslint-disable-next-line no-control-regex
const controlCharacters = /[\u0000-\u001f\u007f]/
const base = 'http://app.invalid'

/**
 * A path of the app is safe to go to after the sign-in: one leading slash, no second slash or
 * backslash, no control character, and not a page for people who are not signed in.
 */
export function safeReturnPath(value: unknown, locales: readonly string[]): string | null {
  if (typeof value !== 'string' || value.length > 512) return null
  if (controlCharacters.test(value) || !/^\/([^/\\].*)?$/.test(value)) return null
  let url: URL
  try {
    url = new URL(value, base)
  } catch {
    return null
  }
  if (url.origin !== base) return null
  const below = pathBelowLocale(url.pathname, locales)
  if (below === null || isPublic(below)) return null
  return value
}

/**
 * Decides where a navigation goes. Without a session every page except the login, the signup and a
 * guest page goes to the login page, and the page the person wanted is kept as `return_to`. A person
 * with a session who opens the login or the signup page goes on to their lists. When the session
 * call fails for another reason than a missing session, the answer is `unavailable`.
 */
export async function guardSession(
  to: GuardTarget,
  returnTo: string | null,
  deps: GuardDeps,
): Promise<GuardResult> {
  const below = pathBelowLocale(to.path, deps.locales)
  // A path outside the locales is forwarded to a locale before this runs. It needs no session.
  if (below === null) return null
  // A guest page never asks the API who the visitor is.
  if (below.startsWith('/s/')) return null
  let owner: Owner | null
  try {
    owner = await deps.loadSession()
  } catch {
    return { unavailable: true }
  }
  if (below === '/login' || below === '/signup') {
    if (owner) return { redirect: safeReturnPath(returnTo, deps.locales) ?? `/${deps.locale}` }
    return null
  }
  if (owner) return null
  const back = safeReturnPath(to.fullPath, deps.locales)
  const query = back ? `?${new URLSearchParams({ return_to: back }).toString()}` : ''
  return { redirect: `${loginPath(deps.locale)}${query}` }
}

/** The language part of a locale code: `en-US` gives `en`. The old paths and the old cookie used it. */
function languagePart(code: string): string {
  return code.toLowerCase().split('-')[0] ?? ''
}

/** The code for an old stored value (`en`, `de`), or null when the value is not one. */
export function migrateStoredLocale(stored: unknown, locales: readonly string[]): string | null {
  if (typeof stored !== 'string' || locales.includes(stored)) return null
  return locales.find((code) => languagePart(code) === stored) ?? null
}

/**
 * The locale a visitor gets: the stored choice (an old `en` or `de` counts as `en-US` or `de-DE`),
 * then the browser languages (the full tag first, then the language part), then the fallback.
 */
export function pickLocale(
  stored: unknown,
  browserLanguages: readonly string[],
  locales: readonly string[],
  fallback: string,
): string {
  if (typeof stored === 'string' && locales.includes(stored)) return stored
  const migrated = migrateStoredLocale(stored, locales)
  if (migrated) return migrated
  for (const language of browserLanguages) {
    const tag = language.toLowerCase()
    const full = locales.find((code) => code.toLowerCase() === tag)
    if (full) return full
    const part = locales.find((code) => languagePart(code) === languagePart(tag))
    if (part) return part
  }
  return fallback
}

/**
 * The new address for an old one, or null when the address is fine. `/en/...` and `/de/...` get
 * the new code (`/en-US/...`), `/s/<token>` and every other path without a locale get the wanted
 * locale in front. The query and the hash stay. The old prefix matches only as a whole segment.
 */
export function legacyLocalePath(
  fullPath: string,
  locales: readonly string[],
  wanted: string,
): string | null {
  const cut = fullPath.search(/[?#]/)
  const path = cut === -1 ? fullPath : fullPath.slice(0, cut)
  const rest = cut === -1 ? '' : fullPath.slice(cut)
  if (path === '/' || path === '' || pathBelowLocale(path, locales) !== null) return null
  const segment = path.split('/')[1] ?? ''
  const code = locales.find((candidate) => languagePart(candidate) === segment)
  if (code) return `/${code}${path.slice(segment.length + 1)}${rest}`
  return `/${wanted}${path}${rest}`
}
