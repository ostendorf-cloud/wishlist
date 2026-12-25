// SPDX-License-Identifier: Apache-2.0

// The sign-up page exists only while the server takes new accounts. The API is asked before the page renders, so a
// closed server never shows the form.
export default defineNuxtRouteMiddleware(async (to) => {
  const { $api } = useNuxtApp()
  // The settings failed to load. The error page of the app is already showing.
  if (!$api) return
  const localePath = useLocalePath()
  if ((await fetchSignupSettings($api)).enabled) return
  const { return_to } = to.query
  return navigateTo({ path: localePath('/login'), query: return_to ? { return_to } : {} }, { replace: true })
})
