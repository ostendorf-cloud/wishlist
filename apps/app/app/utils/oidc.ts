// SPDX-License-Identifier: Apache-2.0

/** The query of the login page after a failed sign-in at the provider. */
export const oidcErrorQuery = 'oidc'

const oidcLocales = ['de-DE', 'en-US']

/**
 * The address the "Sign in with" button leads to. It is a page navigation: the API answers with a
 * redirect to the provider. `apiUrl` is the origin of the API from the runtime settings, empty for the host of the page.
 */
export function oidcLoginHref(apiUrl: string, locale: string): string {
  const base = apiUrl.replace(/\/+$/, '')
  const language = oidcLocales.includes(locale) ? locale : 'en-US'
  return `${base}/api/auth/oidc/login?locale=${language}`
}

/** Whether the API sent the browser back with a failed sign-in. */
export function hasOidcError(query: Record<string, unknown>): boolean {
  const value = query.error
  return (Array.isArray(value) ? value[0] : value) === oidcErrorQuery
}

/** The query without the error, so a reload does not show the notice again. */
export function withoutOidcError<T extends Record<string, unknown>>(query: T): Omit<T, 'error'> {
  const { error: _error, ...rest } = query
  return rest
}
