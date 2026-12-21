<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
import { ArrowRight } from '@lucide/vue'

// The name on the left. On the right, in this order: the language control, the color mode control
// and the button to the app. On a phone the right side wraps below the name, so nothing scrolls sideways.
const { t } = useI18n()
const localePath = useLocalePath()
const links = useSiteLinks()
</script>

<template>
  <header class="sticky top-0 z-40 border-b bg-background">
    <div
      class="mx-auto flex w-full max-w-6xl flex-wrap items-center justify-between gap-x-6 gap-y-1 px-4 py-2 sm:px-6"
    >
      <NuxtLink
        :to="`${localePath('/')}/`"
        :aria-label="t('nav.home')"
        class="flex items-center gap-2 rounded-md font-semibold outline-none focus-visible:ring-[3px] focus-visible:ring-ring/50"
      >
        <GiftMark />
        {{ t('app.name') }}
      </NuxtLink>
      <nav :aria-label="t('nav.label')" class="ml-auto flex items-center gap-1">
        <LanguageMenu />
        <ThemeMenu />
        <UiButton v-if="links.app" as-child size="sm" class="ml-1">
          <a :href="links.app">{{ t('nav.app') }}<ArrowRight aria-hidden="true" /></a>
        </UiButton>
      </nav>
    </div>
  </header>
</template>
