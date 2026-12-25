// SPDX-License-Identifier: Apache-2.0

import { useQuery } from '@pinia/colada'

// Reads of the owner. Each query throws an ApiError for a failed call, which the view shows.

/** Whether the operator set up a provider for the sign-in, and its name. A failed call means off. */
export function useOidcSettings() {
  const { $api } = useNuxtApp()
  return useQuery({
    key: () => ['oidc'],
    query: async () => {
      try {
        const { data } = await $api.GET('/auth/oidc')
        return data ?? { enabled: false, name: '' }
      } catch {
        return { enabled: false, name: '' }
      }
    },
  })
}

/** Whether anyone may create an account. A failed call means closed. */
export async function fetchSignupSettings(api: ReturnType<typeof useNuxtApp>['$api']) {
  try {
    const { data } = await api.GET('/auth/signup')
    return data ?? { enabled: false }
  } catch {
    return { enabled: false }
  }
}

export function useSignupSettings() {
  const { $api } = useNuxtApp()
  return useQuery({ key: () => ['signup'], query: () => fetchSignupSettings($api) })
}

export function useLists() {
  const { $api } = useNuxtApp()
  return useQuery({
    key: () => ['lists'],
    query: async () => (await $api.GET('/lists')).data?.items ?? [],
  })
}

export function useList(id: () => string) {
  const { $api } = useNuxtApp()
  return useQuery({
    key: () => ['lists', id()],
    query: async () => {
      const { data } = await $api.GET('/lists/{list_id}', { params: { path: { list_id: id() } } })
      if (!data) throw new Error('empty answer')
      return data
    },
  })
}

export function useWishQuery(id: () => string) {
  const { $api } = useNuxtApp()
  return useQuery({
    key: () => ['wishes', id()],
    query: async () => {
      const { data } = await $api.GET('/wishes/{wish_id}', { params: { path: { wish_id: id() } } })
      if (!data) throw new Error('empty answer')
      return data
    },
  })
}

export function useListComments(listId: () => string) {
  const { $api } = useNuxtApp()
  return useQuery({
    key: () => ['comments', listId()],
    query: async () => {
      const { data } = await $api.GET('/lists/{list_id}/comments', {
        params: { path: { list_id: listId() } },
      })
      return { items: data?.items ?? [], truncated: data?.truncated ?? false }
    },
  })
}

export function useSharedList(token: () => string) {
  const { $api } = useNuxtApp()
  return useQuery({
    key: () => ['shared', token()],
    // The guest sees what others take, so the answer is never old for long.
    staleTime: 0,
    query: async () => {
      const { data } = await $api.GET('/shared/{token}', { params: { path: { token: token() } } })
      if (!data) throw new Error('empty answer')
      return data
    },
  })
}

export function useApiTokens() {
  const { $api } = useNuxtApp()
  return useQuery({
    key: () => ['tokens'],
    query: async () => (await $api.GET('/tokens')).data?.items ?? [],
  })
}

export function useMcpRefusals() {
  const { $api } = useNuxtApp()
  return useQuery({
    key: () => ['refusals'],
    // A refused call can come in while the page is open.
    staleTime: 0,
    query: async () => (await $api.GET('/mcp/refusals')).data?.items ?? [],
  })
}
