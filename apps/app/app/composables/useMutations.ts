// SPDX-License-Identifier: Apache-2.0

import { useMutation, useQueryCache } from '@pinia/colada'

type ListCreate = Schemas['ListCreate']
type ListUpdate = Schemas['ListUpdate']
type WishCreate = Schemas['WishCreate']
type WishUpdate = Schemas['WishUpdate']
type ApiTokenCreate = Schemas['ApiTokenCreate']

// Writes of the owner. Each one refreshes the reads that it changes. The pages show the result and
// the failure, so the mutations only carry the call.

export function useListMutations() {
  const { $api } = useNuxtApp()
  const cache = useQueryCache()
  const refresh = () => cache.invalidateQueries({ key: ['lists'] })

  const create = useMutation({
    mutation: async (body: ListCreate) => {
      const { data } = await $api.POST('/lists', { body })
      if (!data) throw new Error('empty answer')
      return data
    },
    onSettled: refresh,
  })
  const update = useMutation({
    mutation: async (vars: { id: string; body: ListUpdate }) => {
      const { data } = await $api.PATCH('/lists/{list_id}', {
        params: { path: { list_id: vars.id } },
        body: vars.body,
      })
      if (!data) throw new Error('empty answer')
      return data
    },
    onSettled: refresh,
  })
  const remove = useMutation({
    mutation: async (id: string) => {
      await $api.DELETE('/lists/{list_id}', { params: { path: { list_id: id } } })
    },
    onSettled: refresh,
  })
  const share = useMutation({
    mutation: async (id: string) => {
      const { data } = await $api.POST('/lists/{list_id}/share', { params: { path: { list_id: id } } })
      if (!data) throw new Error('empty answer')
      return data
    },
    onSettled: refresh,
  })
  const unshare = useMutation({
    mutation: async (id: string) => {
      await $api.DELETE('/lists/{list_id}/share', { params: { path: { list_id: id } } })
    },
    onSettled: refresh,
  })
  return { create, update, remove, share, unshare }
}

export function useWishMutations() {
  const { $api } = useNuxtApp()
  const cache = useQueryCache()
  const refresh = () =>
    Promise.all([
      cache.invalidateQueries({ key: ['lists'] }),
      cache.invalidateQueries({ key: ['wishes'] }),
      cache.invalidateQueries({ key: ['comments'] }),
    ])

  const create = useMutation({
    mutation: async (vars: { listId: string; body: WishCreate }) => {
      const { data } = await $api.POST('/lists/{list_id}/wishes', {
        params: { path: { list_id: vars.listId } },
        body: vars.body,
      })
      if (!data) throw new Error('empty answer')
      return data
    },
    onSettled: refresh,
  })
  const update = useMutation({
    mutation: async (vars: { id: string; body: WishUpdate }) => {
      const { data } = await $api.PATCH('/wishes/{wish_id}', {
        params: { path: { wish_id: vars.id } },
        body: vars.body,
      })
      if (!data) throw new Error('empty answer')
      return data
    },
    onSettled: refresh,
  })
  const remove = useMutation({
    mutation: async (id: string) => {
      await $api.DELETE('/wishes/{wish_id}', { params: { path: { wish_id: id } } })
    },
    onSettled: refresh,
  })
  // The picture is the raw file as the body. The server decides the type from the bytes, so the type of
  // the request is only a label.
  const setPicture = useMutation({
    mutation: async (vars: { id: string; file: File }) => {
      const { data } = await $api.PUT('/wishes/{wish_id}/picture', {
        params: { path: { wish_id: vars.id } },
        body: vars.file as unknown as string,
        bodySerializer: (body) => body as unknown as BodyInit,
        headers: { 'Content-Type': 'application/octet-stream' },
      })
      if (!data) throw new Error('empty answer')
      return data
    },
    onSettled: refresh,
  })
  const removePicture = useMutation({
    mutation: async (id: string) => {
      const { data } = await $api.DELETE('/wishes/{wish_id}/picture', {
        params: { path: { wish_id: id } },
      })
      if (!data) throw new Error('empty answer')
      return data
    },
    onSettled: refresh,
  })
  return { create, update, remove, setPicture, removePicture }
}

/** Reads a product from a shop link. The server stores the picture and answers with its ID. */
export function useWishPreview() {
  const { $api } = useNuxtApp()
  return useMutation({
    mutation: async (url: string) => {
      const { data } = await $api.POST('/wish-previews', { body: { url } })
      if (!data) throw new Error('empty answer')
      return data
    },
  })
}

export function useCommentMutations() {
  const { $api } = useNuxtApp()
  const cache = useQueryCache()
  const refresh = () => cache.invalidateQueries({ key: ['comments'] })

  const answerComment = useMutation({
    mutation: async (vars: { commentId: string; body: string }) => {
      const { data } = await $api.POST('/comments/{comment_id}/answers', {
        params: { path: { comment_id: vars.commentId } },
        body: { body: vars.body },
      })
      if (!data) throw new Error('empty answer')
      return data
    },
    onSettled: refresh,
  })
  const deleteComment = useMutation({
    mutation: async (commentId: string) => {
      await $api.DELETE('/comments/{comment_id}', { params: { path: { comment_id: commentId } } })
    },
    onSettled: refresh,
  })
  return { answerComment, deleteComment }
}

export function useGuestMutations(token: () => string) {
  const { $api } = useNuxtApp()
  const cache = useQueryCache()
  const refresh = () => cache.invalidateQueries({ key: ['shared', token()] })

  const reserve = useMutation({
    mutation: async (vars: { wishId: string; quantity: number; name: string }) => {
      const { data } = await $api.PUT('/shared/{token}/wishes/{wish_id}/reservation', {
        params: { path: { token: token(), wish_id: vars.wishId } },
        body: { quantity: vars.quantity, ...(vars.name ? { name: vars.name } : {}) },
      })
      return data
    },
    onSettled: refresh,
  })
  const release = useMutation({
    mutation: async (wishId: string) => {
      await $api.DELETE('/shared/{token}/wishes/{wish_id}/reservation', {
        params: { path: { token: token(), wish_id: wishId } },
      })
    },
    onSettled: refresh,
  })
  const comment = useMutation({
    mutation: async (vars: { wishId: string; body: string; name: string }) => {
      const { data } = await $api.POST('/shared/{token}/wishes/{wish_id}/comments', {
        params: { path: { token: token(), wish_id: vars.wishId } },
        body: { body: vars.body, ...(vars.name ? { name: vars.name } : {}) },
      })
      return data
    },
    onSettled: refresh,
  })
  const pledge = useMutation({
    mutation: async (vars: { wishId: string; amountCents: number; name: string }) => {
      const { data } = await $api.PUT('/shared/{token}/wishes/{wish_id}/pledge', {
        params: { path: { token: token(), wish_id: vars.wishId } },
        body: { amount_cents: vars.amountCents, ...(vars.name ? { name: vars.name } : {}) },
      })
      return data
    },
    onSettled: refresh,
  })
  const removeComment = useMutation({
    mutation: async (vars: { wishId: string; commentId: string }) => {
      await $api.DELETE('/shared/{token}/wishes/{wish_id}/comments/{comment_id}', {
        params: { path: { token: token(), wish_id: vars.wishId, comment_id: vars.commentId } },
      })
    },
    onSettled: refresh,
  })
  const withdraw = useMutation({
    mutation: async (wishId: string) => {
      await $api.DELETE('/shared/{token}/wishes/{wish_id}/pledge', {
        params: { path: { token: token(), wish_id: wishId } },
      })
    },
    onSettled: refresh,
  })
  return { reserve, release, pledge, withdraw, comment, removeComment }
}

export function useTokenMutations() {
  const { $api } = useNuxtApp()
  const cache = useQueryCache()
  // A revoked token keeps its refused calls in the audit, so only the list of tokens is read again.
  const refresh = () => cache.invalidateQueries({ key: ['tokens'] })

  const create = useMutation({
    mutation: async (body: ApiTokenCreate) => {
      const { data } = await $api.POST('/tokens', { body })
      if (!data) throw new Error('empty answer')
      return data
    },
    onSettled: refresh,
  })
  const revoke = useMutation({
    mutation: async (id: string) => {
      await $api.DELETE('/tokens/{token_id}', { params: { path: { token_id: id } } })
    },
    onSettled: refresh,
  })
  return { create, revoke }
}
