<script setup lang="ts">
// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

import { GovueFooter, GovueHeader, GovueSkipLink, GovueToastHost } from '@ostendorf-cloud/govue'
import { computed } from 'vue'
import { RouterLink, RouterView, useRoute } from 'vue-router'

import SignOutButton from './components/SignOutButton.vue'
import { messages } from './messages'

// A guest reads a shared list without an account. The owner's way out and the
// link to the owner's dashboard have no place there, even when the visitor
// happens to be signed in as an owner in the same browser.
const route = useRoute()
const onGuestPage = computed(() => route.name === 'guest-list')
</script>

<template>
  <GovueSkipLink>{{ messages.app.skip }}</GovueSkipLink>
  <GovueHeader theme-switch>
    <template #brand>
      <span v-if="onGuestPage" class="text-text">{{ messages.app.name }}</span>
      <RouterLink v-else :to="{ name: 'dashboard' }" class="text-text">{{
        messages.app.name
      }}</RouterLink>
    </template>
    <template v-if="!onGuestPage" #actions>
      <SignOutButton />
    </template>
  </GovueHeader>
  <RouterView />
  <GovueFooter :legal="['imprint', 'privacy']" />
  <GovueToastHost />
</template>
