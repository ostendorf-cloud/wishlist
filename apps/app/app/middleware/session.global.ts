// SPDX-License-Identifier: Apache-2.0

// Without a session every page except the login, the signup and a guest page goes to the login page.
// A bare /s/<token> link goes to the same page with the locale of the visitor in front.
// When the API cannot be reached, an error page replaces the page.
export default defineNuxtRouteMiddleware(async (to) => {
  const nuxtApp = useNuxtApp()
  // The settings failed to load. The error page of the app is already showing.
  if (!nuxtApp.$api) return
  const { $i18n } = nuxtApp
  const locales = $i18n.locales.value.map((l) => l.code)

  const token = bareSharePath(to.path, locales)
  if (token !== null) {
    const stored = useCookie('wishlist_locale').value
    const wanted = locales.find((code) => code === stored) ?? browserLocale(locales) ?? $i18n.defaultLocale
    return navigateTo(`/${wanted}/s/${encodeURIComponent(token)}`, { replace: true })
  }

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

function browserLocale(locales: readonly string[]): string | undefined {
  for (const language of navigator.languages) {
    const code = language.toLowerCase().split('-')[0]
    const hit = locales.find((candidate) => candidate === code)
    if (hit) return hit
  }
  return undefined
}
