<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
import { ExternalLink } from '@lucide/vue'

// A wish in the view of a guest: what is still open, what this guest took, and the buttons to take or
// give back. The guest has no account: the API knows the browser by a cookie.
const props = defineProps<{
  wish: Schemas['SharedWish']
  open: boolean
  busy: boolean
  commentFailure: Failure | null
  sendComment: (body: string, name: string) => Promise<boolean>
}>()
const emit = defineEmits<{
  reserve: [quantity: number, name: string]
  release: []
  removeComment: [commentId: string]
}>()
const { t, locale } = useI18n()

const price = computed(() =>
  props.wish.price_cents === null
    ? null
    : formatPrice(props.wish.price_cents, props.wish.currency, locale.value),
)
const priorityLabel = computed(() => (props.wish.priority === 2 ? t('wish.mostWanted') : null))
const mine = computed(() => props.wish.mine)
const maxQuantity = computed(() => props.wish.available + (mine.value?.quantity ?? 0))

const editing = ref(false)
const quantity = ref(String(mine.value?.quantity ?? 1))
const name = ref(mine.value?.name ?? '')

function startEditing() {
  quantity.value = String(mine.value?.quantity ?? 1)
  name.value = mine.value?.name ?? ''
  editing.value = true
}
function submit() {
  const value = Math.max(1, Math.min(maxQuantity.value, Math.trunc(Number(quantity.value)) || 1))
  emit('reserve', value, name.value.trim())
  editing.value = false
}
const canTake = computed(() => props.open && maxQuantity.value > 0)
const label = (action: string) => t('wish.forWish', { action, title: props.wish.title })
</script>

<template>
  <UiCard>
    <UiCardHeader>
      <UiCardTitle class="text-lg">{{ wish.title }}</UiCardTitle>
      <UiCardDescription v-if="wish.description" class="whitespace-pre-line">{{
        wish.description
      }}</UiCardDescription>
    </UiCardHeader>
    <UiCardContent class="flex flex-col gap-3">
      <div class="flex flex-wrap items-center gap-2 text-sm">
        <span v-if="price" class="font-medium">{{ price }}</span>
        <span v-if="wish.shop" class="text-muted-foreground">{{ wish.shop }}</span>
        <UiBadge v-if="priorityLabel" variant="secondary">{{ priorityLabel }}</UiBadge>
        <UiBadge v-if="wish.available === 0" variant="outline">{{ t('guest.taken') }}</UiBadge>
        <span v-else>{{ t('guest.open', { n: wish.available }) }}</span>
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
      <p v-if="mine" class="text-sm font-medium" role="status">{{ t('guest.mine', { n: mine.quantity }) }}</p>

      <form v-if="editing" class="flex flex-col gap-4" novalidate @submit.prevent="submit">
        <TextField
          v-if="maxQuantity > 1"
          v-model="quantity"
          type="number"
          :min="1"
          :max="maxQuantity"
          :label="t('guest.quantity')"
        />
        <TextField
          v-model="name"
          :label="t('guest.name')"
          :hint="t('guest.nameHint')"
          :maxlength="60"
          autocomplete="nickname"
        />
        <div class="flex flex-wrap gap-2">
          <UiButton type="submit" size="sm" class="min-h-11 md:min-h-8" :disabled="busy">
            {{ mine ? t('common.save') : t('guest.reserve') }}
          </UiButton>
          <UiButton
            type="button"
            variant="outline"
            size="sm"
            class="min-h-11 md:min-h-8"
            @click="editing = false"
          >
            {{ t('common.cancel') }}
          </UiButton>
        </div>
      </form>
      <div v-else class="flex flex-wrap gap-2">
        <UiButton
          v-if="!mine && canTake"
          size="sm"
          class="min-h-11 md:min-h-8"
          :disabled="busy"
          :aria-label="label(t('guest.reserve'))"
          @click="startEditing"
        >
          {{ t('guest.reserve') }}
        </UiButton>
        <UiButton
          v-if="mine && canTake"
          variant="outline"
          size="sm"
          class="min-h-11 md:min-h-8"
          :disabled="busy"
          :aria-label="label(t('guest.change'))"
          @click="startEditing"
        >
          {{ t('guest.change') }}
        </UiButton>
        <UiButton
          v-if="mine"
          variant="outline"
          size="sm"
          class="min-h-11 md:min-h-8"
          :disabled="busy"
          :aria-label="label(t('guest.release'))"
          @click="emit('release')"
        >
          {{ t('guest.release') }}
        </UiButton>
      </div>
      <GuestComments
        :comments="wish.comments"
        :wish-title="wish.title"
        :busy="busy"
        :failure="commentFailure"
        :send="sendComment"
        @remove="(id: string) => emit('removeComment', id)"
      />
    </UiCardContent>
  </UiCard>
</template>
