<script setup lang="ts">
// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

defineProps<{ locale: 'de' | 'en' }>()
</script>

<template>
  <p v-if="locale === 'de'">
    Die Angaben zum Betreiber erscheinen, sobald die Seite geladen ist. Dafür muss JavaScript
    aktiviert sein.
  </p>
  <p v-else>
    The details of the operator appear once the page has loaded. JavaScript must be enabled for
    that.
  </p>
</template>
