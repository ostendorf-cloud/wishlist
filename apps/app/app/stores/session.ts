// SPDX-License-Identifier: Apache-2.0

import { defineStore } from 'pinia'
import { ref } from 'vue'
import { ApiError } from '@wishlist/api-client'

// Client state of the session. Filled from GET /me.
export const useSessionStore = defineStore('session', () => {
  const owner = ref<Owner | null>(null)
  const loaded = ref(false)
  let pending: Promise<Owner | null> | null = null

  async function fetchOwner(): Promise<Owner | null> {
    const { $api } = useNuxtApp()
    try {
      const { data } = await $api.GET('/me')
      owner.value = data ?? null
    } catch (error) {
      if (error instanceof ApiError && error.code === 'unauthenticated') {
        owner.value = null
      } else {
        throw error
      }
    }
    loaded.value = true
    return owner.value
  }

  /** Returns the owner. Asks the API once, then answers from memory. */
  function load(): Promise<Owner | null> {
    if (loaded.value) return Promise.resolve(owner.value)
    pending ??= fetchOwner().finally(() => {
      pending = null
    })
    return pending
  }

  /** Remembers the owner that a sign-in or a signup returned. */
  function set(value: Owner) {
    owner.value = value
    loaded.value = true
  }

  /** Forgets the session. The next navigation asks the API again. */
  function clear() {
    owner.value = null
    loaded.value = false
  }

  /** Ends the session on the server, then forgets it. Throws when the server does not answer. */
  async function signOut() {
    const { $api } = useNuxtApp()
    await $api.POST('/auth/logout')
    clear()
  }

  return { owner, loaded, load, set, clear, signOut }
})
