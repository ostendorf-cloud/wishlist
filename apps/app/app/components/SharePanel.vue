<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
// The guest link of a list: create it, copy it, replace it, revoke it.
const props = defineProps<{ list: Schemas['List'] }>()
const { t } = useI18n()
const notify = useNotify()
const { share, unshare } = useListMutations()
const revokeOpen = ref(false)

// The link has no locale: the page of the guest picks the language of the visitor.
const link = computed(() =>
  props.list.share_token
    ? `${location.origin}${useRuntimeConfig().app.baseURL}s/${props.list.share_token}`
    : null,
)

async function create(rotated: boolean) {
  try {
    await share.mutateAsync(props.list.id)
    notify.success(rotated ? t('list.shareRotated') : t('list.shareCreated'))
  } catch (error) {
    notify.failure(error)
  }
}
async function revoke() {
  try {
    await unshare.mutateAsync(props.list.id)
    notify.success(t('list.shareRevoked'))
  } catch (error) {
    notify.failure(error)
  }
}
async function copy() {
  if (!link.value) return
  try {
    await navigator.clipboard.writeText(link.value)
    notify.success(t('list.shareCopied'))
  } catch {
    notify.error(t('list.shareCopyFailed'))
  }
}
const inputId = useId()
</script>

<template>
  <UiCard>
    <UiCardHeader>
      <UiCardTitle class="text-lg">{{ t('list.shareHeading') }}</UiCardTitle>
      <UiCardDescription>{{ t('list.shareText') }}</UiCardDescription>
    </UiCardHeader>
    <UiCardContent class="flex flex-col gap-3">
      <template v-if="link">
        <UiLabel :for="inputId">{{ t('list.shareLinkLabel') }}</UiLabel>
        <UiInput
          :id="inputId"
          :model-value="link"
          readonly
          class="font-mono text-sm"
          @focus="($event.target as HTMLInputElement).select()"
        />
        <div class="flex flex-wrap gap-2">
          <UiButton size="sm" class="min-h-11 md:min-h-8" @click="copy">{{ t('list.shareCopy') }}</UiButton>
          <UiButton
            variant="outline"
            size="sm"
            class="min-h-11 md:min-h-8"
            :disabled="share.isLoading.value"
            @click="create(true)"
          >
            {{ t('list.shareNew') }}
          </UiButton>
          <UiButton
            variant="outline"
            size="sm"
            class="min-h-11 text-destructive md:min-h-8"
            :disabled="unshare.isLoading.value"
            @click="revokeOpen = true"
          >
            {{ t('list.shareRevoke') }}
          </UiButton>
        </div>
      </template>
      <div v-else>
        <UiButton class="min-h-11 md:min-h-9" :disabled="share.isLoading.value" @click="create(false)">
          {{ t('list.shareCreate') }}
        </UiButton>
      </div>
      <p class="text-sm text-muted-foreground">{{ t('list.blind') }}</p>
    </UiCardContent>
    <ConfirmDialog
      v-model:open="revokeOpen"
      :title="t('list.shareRevoke')"
      :description="t('list.shareText')"
      :confirm-label="t('list.shareRevoke')"
      :cancel-label="t('common.cancel')"
      @confirm="revoke"
    />
  </UiCard>
</template>
