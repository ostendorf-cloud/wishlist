// SPDX-License-Identifier: Apache-2.0

import type { Settings } from './settings'

export interface SiteLinks {
  app: string | null
  repository: string | null
  imprint: string | null
  privacy: string | null
}

/**
 * The links of the page. A link is null when its address is empty, and the page then renders no
 * element for it. The file server leaves no element in the HTML for it either.
 */
export function siteLinks(settings: Settings): SiteLinks {
  return {
    app: settings.appUrl || null,
    repository: settings.repositoryUrl || null,
    imprint: settings.imprintUrl || null,
    privacy: settings.privacyUrl || null,
  }
}
