<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
// The four states of a view that loads data: a skeleton while it loads, an error with a retry button,
// the empty state with its next step, and the content.
const props = defineProps<{
  status: 'pending' | 'error' | 'success'
  error?: unknown
  empty?: boolean
  emptyTitle?: string
  emptyText?: string
}>()
const emit = defineEmits<{ retry: [] }>()
const { t } = useI18n()
const failure = computed(() => describeFailure(props.error))
</script>

<template>
  <div
    v-if="status === 'pending'"
    class="flex flex-col gap-3"
    role="status"
    :aria-label="t('common.loading')"
  >
    <UiSkeleton class="h-24 w-full" />
    <UiSkeleton class="h-24 w-full" />
    <UiSkeleton class="h-24 w-full" />
  </div>
  <UiAlert v-else-if="status === 'error'" variant="destructive" role="alert">
    <UiAlertTitle>{{ t('errors.loadTitle') }}</UiAlertTitle>
    <UiAlertDescription>
      <p>{{ t(failure.messageKey) }}</p>
      <UiButton class="mt-3" variant="outline" size="sm" @click="emit('retry')">{{
        t('common.retry')
      }}</UiButton>
    </UiAlertDescription>
  </UiAlert>
  <div v-else-if="empty" class="flex flex-col items-start gap-2 rounded-lg border border-dashed p-6">
    <h2 class="text-lg font-semibold">{{ emptyTitle }}</h2>
    <p class="text-muted-foreground">{{ emptyText }}</p>
    <slot name="empty" />
  </div>
  <slot v-else />
</template>
