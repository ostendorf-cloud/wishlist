<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
// The picture of a wish. The browser asks the API for it, never the object store. When the picture
// cannot be loaded the component shows nothing, so a wish never carries a broken image.
const props = defineProps<{ src: string; title: string }>()
const { t } = useI18n()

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
    class="max-h-64 w-fit max-w-full rounded-md border object-contain"
    @error="failed = true"
  />
</template>
