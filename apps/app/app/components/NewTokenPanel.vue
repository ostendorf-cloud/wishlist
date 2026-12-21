<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
// Shows a token that was just created. It is the only time the token is on screen: the server keeps
// a hash, and the page forgets the token when the owner is done.
const props = defineProps<{ token: Schemas['ApiTokenCreated'] }>()
const emit = defineEmits<{ done: [] }>()
const { t } = useI18n()
const notify = useNotify()
const { $settings } = useNuxtApp()
const endpoint = computed(() => mcpEndpoint($settings.api_url, location.origin))
const tokenId = useId()
const endpointId = useId()

async function copy(text: string, done: string) {
  try {
    await navigator.clipboard.writeText(text)
    notify.success(done)
  } catch {
    notify.error(t('tokens.copyFailed'))
  }
}
</script>

<template>
  <UiCard role="region" :aria-label="t('tokens.newHeading')">
    <UiCardHeader>
      <UiCardTitle class="text-lg">{{ t('tokens.newHeading') }}</UiCardTitle>
      <UiCardDescription>{{ t('tokens.newText', { name: props.token.name }) }}</UiCardDescription>
    </UiCardHeader>
    <UiCardContent class="flex flex-col gap-4">
      <div class="flex flex-col gap-2">
        <UiLabel :for="tokenId">{{ t('tokens.tokenLabel') }}</UiLabel>
        <UiInput
          :id="tokenId"
          :model-value="props.token.token"
          readonly
          class="font-mono text-sm"
          @focus="($event.target as HTMLInputElement).select()"
        />
        <div>
          <UiButton
            size="sm"
            class="min-h-11 md:min-h-8"
            @click="copy(props.token.token, t('tokens.tokenCopied'))"
          >
            {{ t('tokens.copyToken') }}
          </UiButton>
        </div>
      </div>
      <div class="flex flex-col gap-2">
        <UiLabel :for="endpointId">{{ t('tokens.endpointLabel') }}</UiLabel>
        <UiInput
          :id="endpointId"
          :model-value="endpoint"
          readonly
          class="font-mono text-sm"
          @focus="($event.target as HTMLInputElement).select()"
        />
        <div>
          <UiButton
            variant="outline"
            size="sm"
            class="min-h-11 md:min-h-8"
            @click="copy(endpoint, t('tokens.endpointCopied'))"
          >
            {{ t('tokens.copyEndpoint') }}
          </UiButton>
        </div>
      </div>
      <p class="text-sm text-muted-foreground">{{ t('tokens.headerHint') }}</p>
      <div>
        <UiButton variant="outline" class="min-h-11 md:min-h-9" @click="emit('done')">
          {{ t('tokens.done') }}
        </UiButton>
      </div>
    </UiCardContent>
  </UiCard>
</template>
