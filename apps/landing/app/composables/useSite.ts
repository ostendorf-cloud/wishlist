// SPDX-License-Identifier: Apache-2.0

import { siteLinks } from '../../shared/links'
import type { Settings } from '../../shared/settings'
import { shotsFor } from '../../shared/shots'

// The settings of the build: shared/settings.ts. They are written into every page. The file server
// writes the real addresses into the page when it starts, so the page a browser or a crawler gets
// is complete and the page the browser renders agrees with it.
export function useSiteSettings(): Settings {
  return useRuntimeConfig().public as unknown as Settings
}

export function useSiteLinks() {
  return siteLinks(useSiteSettings())
}

export function useShots() {
  const { locale } = useI18n()
  // The pictures are files of the site: their address starts with the base path.
  const base = useRuntimeConfig().app.baseURL.replace(/\/+$/, '')
  return computed(() => shotsFor(locale.value, base))
}
