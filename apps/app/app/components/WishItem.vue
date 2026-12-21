<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
import { ExternalLink } from '@lucide/vue'

// A wish in the view of the owner. It shows what the owner wrote and the comments on it. It shows nothing
// else that a guest did: the API does not send it, and this component has no place to show it.
const props = defineProps<{
  wish: Schemas['Wish']
  busy: boolean
  comments: Schemas['Comment'][]
  sendAnswer: (commentId: string, body: string) => Promise<boolean>
}>()
const emit = defineEmits<{ archive: []; unarchive: []; remove: []; removeComment: [commentId: string] }>()
const { t, locale } = useI18n()
const localePath = useLocalePath()
const { $settings } = useNuxtApp()

const price = computed(() =>
  props.wish.price_cents === null
    ? null
    : formatPrice(props.wish.price_cents, props.wish.currency, locale.value),
)
const priorityLabel = computed(() => {
  if (props.wish.priority === 2) return t('wish.mostWanted')
  if (props.wish.priority === 0) return t('wish.idea')
  return null
})
const pictureSrc = computed(() =>
  props.wish.has_picture ? ownerPictureUrl($settings.api_url, props.wish.id, props.wish.updated_at) : null,
)
const imageSrc = useImageUrl()
const confirmOpen = ref(false)
const label = (action: string) => t('wish.forWish', { action, title: props.wish.title })
</script>

<template>
  <UiCard>
    <img
      v-if="wish.image_id && !pictureSrc"
      :src="imageSrc(wish.image_id)"
      alt=""
      width="96"
      height="96"
      loading="lazy"
      class="mx-6 size-24 rounded-md border object-cover"
    />
    <UiCardHeader>
      <UiCardTitle class="text-lg">{{ wish.title }}</UiCardTitle>
      <UiCardDescription v-if="wish.description" class="whitespace-pre-line">{{
        wish.description
      }}</UiCardDescription>
    </UiCardHeader>
    <UiCardContent class="flex flex-col gap-3">
      <WishPicture v-if="pictureSrc" :src="pictureSrc" :title="wish.title" />
      <div class="flex flex-wrap items-center gap-2 text-sm">
        <span v-if="price" class="font-medium">{{ price }}</span>
        <span v-if="wish.shop" class="text-muted-foreground">{{ wish.shop }}</span>
        <span v-if="wish.quantity > 1">{{ t('wish.quantity', { n: wish.quantity }) }}</span>
        <UiBadge v-if="priorityLabel" variant="secondary">{{ priorityLabel }}</UiBadge>
        <UiBadge v-if="wish.archived" variant="outline">{{ t('wish.archivedBadge') }}</UiBadge>
      </div>
      <a
        v-if="wish.url"
        :href="wish.url"
        target="_blank"
        rel="noopener noreferrer"
        class="inline-flex min-h-6 w-fit items-center gap-1 text-sm underline underline-offset-4"
      >
        {{ t('wish.visit') }}<ExternalLink class="size-3.5" aria-hidden="true" />
        <span class="sr-only">{{ t('legal.newTab') }}</span>
      </a>
      <div class="flex flex-wrap gap-2">
        <UiButton as-child variant="outline" size="sm" class="min-h-11 md:min-h-8">
          <NuxtLink :to="localePath(`/wishes/${wish.id}/edit`)" :aria-label="label(t('common.edit'))">
            {{ t('common.edit') }}
          </NuxtLink>
        </UiButton>
        <UiButton
          v-if="!wish.archived"
          variant="outline"
          size="sm"
          class="min-h-11 md:min-h-8"
          :disabled="busy"
          :aria-label="label(t('common.archive'))"
          @click="emit('archive')"
        >
          {{ t('common.archive') }}
        </UiButton>
        <UiButton
          v-else
          variant="outline"
          size="sm"
          class="min-h-11 md:min-h-8"
          :disabled="busy"
          :aria-label="label(t('common.unarchive'))"
          @click="emit('unarchive')"
        >
          {{ t('common.unarchive') }}
        </UiButton>
        <UiButton
          variant="outline"
          size="sm"
          class="min-h-11 text-destructive md:min-h-8"
          :disabled="busy"
          :aria-label="label(t('common.delete'))"
          @click="confirmOpen = true"
        >
          {{ t('common.delete') }}
        </UiButton>
      </div>
      <WishComments
        :comments="comments"
        :wish-title="wish.title"
        :busy="busy"
        :send-answer="sendAnswer"
        @remove="(id: string) => emit('removeComment', id)"
      />
    </UiCardContent>
    <ConfirmDialog
      v-model:open="confirmOpen"
      :title="t('wish.deleteTitle')"
      :description="t('wish.deleteText')"
      :confirm-label="t('common.delete')"
      :cancel-label="t('common.cancel')"
      @confirm="emit('remove')"
    />
  </UiCard>
</template>
