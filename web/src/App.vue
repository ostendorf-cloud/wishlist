<script setup lang="ts">
// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

import {
  GovueFooter,
  GovueHeader,
  GovueLanguageSwitch,
  GovueSkipLink,
  GovueToastHost,
  localizedPath,
  type LocaleCode,
} from '@ostendorf-cloud/govue'
import { computed } from 'vue'
import { RouterLink, RouterView, useRoute, useRouter } from 'vue-router'

import { useAuth } from './api/auth'
import SignOutButton from './components/SignOutButton.vue'
import { useText } from './i18n'
import { localeOfPath } from './legal/site'

const { t } = useText()
const auth = useAuth()
const route = useRoute()
const router = useRouter()

// A guest reads a shared list without an account. The owner's way out and the
// link to the owner's dashboard have no place there, even when the visitor
// happens to be signed in as an owner in the same browser. The language switch
// stays: a guest chooses a language like everyone else.
const onGuestPage = computed(() => route.name === 'guest-list')

// A legal page is one URL per language, so there the switch is a pair of links
// to the same page in the other language. Everywhere else it is a select that
// changes the language in place. The header shows it to everyone, signed in or
// not: the language never depends on an account.
const onLegalPage = computed(() => localeOfPath(route.path) !== undefined)
const linkFor = computed(() =>
  onLegalPage.value ? (code: string) => localizedPath(route.path, code as LocaleCode) : undefined,
)

function navigate(href: string): boolean {
  void router.push(href)
  return true
}
</script>

<template>
  <GovueSkipLink>{{ t('shell.skip') }}</GovueSkipLink>
  <GovueHeader theme-switch>
    <template #brand>
      <span v-if="onGuestPage" class="text-text">{{ t('shell.name') }}</span>
      <RouterLink v-else :to="{ name: 'dashboard' }" class="text-text">{{
        t('shell.name')
      }}</RouterLink>
    </template>
    <template #actions>
      <GovueLanguageSwitch :link-for="linkFor" :navigate="navigate" />
      <RouterLink
        v-if="auth.state.signedIn && !onGuestPage"
        :to="{ name: 'settings' }"
        class="text-sm font-medium text-text hover:underline"
      >
        {{ t('shell.settings') }}
      </RouterLink>
      <SignOutButton v-if="!onGuestPage" />
    </template>
  </GovueHeader>
  <RouterView />
  <GovueFooter :legal="['imprint', 'privacy']" />
  <GovueToastHost />
</template>
