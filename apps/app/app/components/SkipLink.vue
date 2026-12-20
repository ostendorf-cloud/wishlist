<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
// The first stop of the keyboard: jumps over the navigation to the content.
const { t } = useI18n()
</script>

<template>
  <UiButton
    as-child
    variant="outline"
    class="fixed top-2 left-2 z-50 -translate-y-16 focus-visible:translate-y-0"
  >
    <a href="#main">{{ t('app.skip') }}</a>
  </UiButton>
</template>
