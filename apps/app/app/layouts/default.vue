<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
// The shell of the owner: the name of the app at the top left, the list of lists as the one page of
// navigation, and the language, the theme and the sign-out button on the right.
const { t } = useI18n()
const localePath = useLocalePath()
const session = useSessionStore()
const notify = useNotify()
useFocusMainHeading()

async function signOut() {
  try {
    await session.signOut()
    await navigateTo(localePath('/login'))
  } catch {
    notify.error(t('auth.signOutFailed'))
  }
}
</script>

<template>
  <div class="flex min-h-dvh flex-col">
    <SkipLink />
    <header class="border-b bg-card">
      <!-- Below md the links take a second row of their own, so the first one holds the name and the buttons. -->
      <div class="mx-auto flex max-w-4xl flex-wrap items-center gap-x-2 gap-y-2 p-3 md:gap-x-4">
        <NuxtLink :to="localePath('/')" class="flex items-center gap-2 font-semibold">
          <HeartMark />
          {{ t('app.name') }}
        </NuxtLink>
        <nav class="order-last w-full md:order-none md:w-auto md:flex-1" :aria-label="t('app.name')">
          <NuxtLink
            :to="localePath('/')"
            class="inline-flex min-h-11 items-center rounded-sm px-2 text-sm underline-offset-4 hover:underline md:min-h-9"
          >
            {{ t('nav.lists') }}
          </NuxtLink>
          <NuxtLink
            :to="localePath('/settings')"
            class="inline-flex min-h-11 items-center rounded-sm px-2 text-sm underline-offset-4 hover:underline md:min-h-9"
          >
            {{ t('nav.settings') }}
          </NuxtLink>
          <NuxtLink
            :to="localePath('/tokens')"
            class="inline-flex min-h-11 items-center rounded-sm px-2 text-sm underline-offset-4 hover:underline md:min-h-9"
          >
            {{ t('nav.tokens') }}
          </NuxtLink>
        </nav>
        <div class="ml-auto flex items-center gap-2 md:ml-0 md:gap-4">
          <ControlBar />
          <UiButton variant="outline" size="sm" class="min-h-11 md:min-h-8" @click="signOut">
            {{ t('auth.signOut') }}
          </UiButton>
        </div>
      </div>
    </header>
    <main id="main" tabindex="-1" class="mx-auto w-full max-w-4xl flex-1 p-4 outline-none md:py-8">
      <slot />
    </main>
    <footer class="border-t bg-card p-4">
      <div class="mx-auto max-w-4xl"><LegalLinks /></div>
    </footer>
    <UiToaster />
  </div>
</template>
