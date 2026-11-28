<script setup lang="ts">
// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

import { ref, watch } from 'vue'

import { useText } from '../i18n'

// The picture comes from this site only (the page policy allows no other
// origin). A picture that does not load, for example because the object store
// is off, leaves no broken image: the slot is dropped and the card stays whole.
const props = defineProps<{ src: string; title: string }>()

const { t } = useText()
const failed = ref(false)

watch(
  () => props.src,
  () => {
    failed.value = false
  },
)
</script>

<template>
  <img
    v-if="!failed"
    :src="src"
    :alt="t('wish.pictureAlt', { title })"
    loading="lazy"
    decoding="async"
    class="max-h-64 w-full rounded-md border border-border bg-bg-subtle object-contain"
    @error="failed = true"
  />
</template>
