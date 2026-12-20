<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
// A page without the shell: sign-in, signup and the page of a guest. Language and theme float small
// at the top right, with no bar.
const { t } = useI18n()
useFocusMainHeading()
</script>

<template>
  <div class="flex min-h-dvh flex-col">
    <SkipLink />
    <div class="fixed top-3 right-3 z-50 sm:top-4 sm:right-4">
      <ControlBar />
    </div>
    <main id="main" tabindex="-1" class="mx-auto w-full max-w-2xl flex-1 p-4 pt-16 outline-none md:pt-24">
      <p class="mb-8 flex items-center gap-2 font-semibold">
        <HeartMark />
        {{ t('app.name') }}
      </p>
      <slot />
    </main>
    <footer class="p-4">
      <div class="mx-auto max-w-2xl"><LegalLinks /></div>
    </footer>
    <UiToaster />
  </div>
</template>
