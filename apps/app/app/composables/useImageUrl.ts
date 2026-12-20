// SPDX-License-Identifier: Apache-2.0

/** The address of the picture of a wish. A guest page passes the share token of its list. */
export function useImageUrl() {
  const { $settings } = useNuxtApp()
  return (id: string, token?: string) => imageUrl($settings.api_url, location.origin, id, token)
}
