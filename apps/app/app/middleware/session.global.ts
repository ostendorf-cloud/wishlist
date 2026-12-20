// SPDX-License-Identifier: Apache-2.0

// Without a session every page except the login, the signup and a guest page goes to the login page.
// An address without a locale (a bare /s/<token> link) or with an old one (/en, /de) goes to the same
// page under the locale of the visitor, for example /en-US.
// When the API cannot be reached, an error page replaces the page.
export default defineNuxtRouteMiddleware(async (to) => {
  const nuxtApp = useNuxtApp()
  // The settings failed to load. The error page of the app is already showing.
  if (!nuxtApp.$api) return
  const { $i18n } = nuxtApp
  const locales = $i18n.locales.value.map((l) => l.code)

  // An address without a locale or with an old one (/en, /de) goes to the new address in the
  // browser: the static server has no redirect. `replace` keeps the old address out of the history.
  const stored = useCookie('wishlist_locale', {
    path: '/',
    sameSite: 'lax',
    secure: !import.meta.dev,
    maxAge: 31536000,
  })
  const wanted = pickLocale(stored.value, navigator.languages, locales, $i18n.defaultLocale)
  if (migrateStoredLocale(stored.value, locales)) stored.value = wanted
  const forward = legacyLocalePath(to.fullPath, locales, wanted)
  if (forward !== null) return navigateTo(forward, { replace: true })

  const session = useSessionStore()
  const returnTo = typeof to.query.return_to === 'string' ? to.query.return_to : null
  const result = await guardSession({ path: to.path, fullPath: to.fullPath }, returnTo, {
    locale: $i18n.locale.value,
    locales,
    loadSession: () => session.load(),
  })
  if (result === null) return
  if ('redirect' in result) return navigateTo(result.redirect)
  throw createError({ fatal: true, statusCode: 503, statusMessage: 'unreachable' })
})
