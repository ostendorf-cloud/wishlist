// SPDX-License-Identifier: Apache-2.0

import { preferredLocale } from '#ui/locale'

// Without a session every page except the login, the signup and a guest page goes to the login page.
// A bare /s/<token> link goes to the same page with the language of the visitor in front, and / goes to
// the start page in that language. The i18n module detects no language, and this middleware runs
// before the one of the module, which would send / to the default language.
// When the API cannot be reached, an error page replaces the page.
export default defineNuxtRouteMiddleware(async (to) => {
  const nuxtApp = useNuxtApp()
  // The settings failed to load. The error page of the app is already showing.
  if (!nuxtApp.$api) return
  const { $i18n } = nuxtApp
  const locales = $i18n.locales.value.map((l) => l.code)

  const token = bareSharePath(to.path, locales)
  if (token !== null) {
    const wanted = preferredLocale(locales, 'en-US')
    return navigateTo(`/${wanted}/s/${encodeURIComponent(token)}`, { replace: true })
  }
  if (to.path === '/') {
    const wanted = preferredLocale(locales, 'en-US')
    return navigateTo({ path: `/${wanted}`, query: to.query, hash: to.hash }, { replace: true })
  }

  const session = useSessionStore()
  const returnTo = typeof to.query.return_to === 'string' ? to.query.return_to : null
  const result = await guardSession({ path: to.path, fullPath: to.fullPath }, returnTo, {
    // The language of the path. The module has not switched to it yet when / led here.
    locale: locales.find((code) => pathBelowLocale(to.path, [code]) !== null) ?? $i18n.locale.value,
    locales,
    loadSession: () => session.load(),
  })
  if (result === null) return
  if ('redirect' in result) return navigateTo(result.redirect)
  throw createError({ fatal: true, statusCode: 503, statusMessage: 'unreachable' })
})
