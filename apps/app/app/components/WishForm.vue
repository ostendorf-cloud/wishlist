<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
// The form of a wish: new or edit. The parent sends the request and reports the failure back.
const props = defineProps<{
  wish?: Schemas['Wish']
  listId: string
  busy: boolean
  failure: Failure | null
}>()
const emit = defineEmits<{
  submit: [
    values: {
      title: string
      description: string
      url: string
      shop: string
      price_cents: number | null
      currency: string
      priority: number
      quantity: number
    },
    picture: PictureChange,
  ]
}>()
const { t } = useI18n()
const { $settings } = useNuxtApp()

const title = ref(props.wish?.title ?? '')
const description = ref(props.wish?.description ?? '')
const url = ref(props.wish?.url ?? '')
const shop = ref(props.wish?.shop ?? '')
const price = ref(centsToInput(props.wish?.price_cents ?? null))
const currency = ref(props.wish?.currency ?? 'EUR')
const priority = ref(String(props.wish?.priority ?? 1))
const quantity = ref(String(props.wish?.quantity ?? 1))
const priceInvalid = ref(false)

// The picture is a separate request. The form only says what the owner chose.
const pictureId = useId()
const file = ref<File | null>(null)
const removeCurrent = ref(false)
const pictureProblemKey = ref<string | null>(null)
const currentSrc = computed(() =>
  props.wish?.has_picture ? ownerPictureUrl($settings.api_url, props.wish.id, props.wish.updated_at) : null,
)
const pictureError = computed(
  () =>
    pictureProblemKey.value ??
    (props.failure?.code === 'payload_too_large' ? 'wishForm.pictureTooBig' : undefined) ??
    props.failure?.fields.picture,
)
function pick(event: Event) {
  const input = event.target as HTMLInputElement
  const chosen = input.files?.[0] ?? null
  pictureProblemKey.value = chosen ? pictureProblem(chosen) : null
  if (pictureProblemKey.value) {
    input.value = ''
    file.value = null
    return
  }
  file.value = chosen
  if (chosen) removeCurrent.value = false
}

const priorities = computed(() => [
  { value: '0', label: t('wishForm.priorityIdea') },
  { value: '1', label: t('wishForm.priorityNormal') },
  { value: '2', label: t('wishForm.priorityMost') },
])

function submit() {
  const cents = inputToCents(price.value)
  priceInvalid.value = cents === undefined
  if (cents === undefined) return
  emit(
    'submit',
    {
      title: title.value.trim(),
      description: description.value.trim(),
      url: url.value.trim(),
      shop: shop.value.trim(),
      price_cents: cents,
      currency: currency.value.trim().toUpperCase() || 'EUR',
      priority: Number(priority.value),
      quantity: Math.max(1, Math.min(999, Math.trunc(Number(quantity.value)) || 1)),
    },
    { file: file.value, remove: removeCurrent.value },
  )
}
const priceError = computed(() =>
  priceInvalid.value ? 'errors.field.invalid_format' : failure_(props.failure, 'price_cents'),
)
function failure_(failure: Failure | null, field: string): string | undefined {
  return failure?.fields[field]
}
</script>

<template>
  <form class="flex flex-col gap-5" novalidate @submit.prevent="submit">
    <UiAlert v-if="failure" variant="destructive" role="alert">
      <UiAlertDescription>{{ t(failure.messageKey) }}</UiAlertDescription>
    </UiAlert>
    <TextField
      v-model="title"
      :label="t('fields.title')"
      :maxlength="200"
      required
      :error="failure?.fields.title"
    />
    <TextAreaField
      v-model="description"
      :label="t('fields.description')"
      :maxlength="4000"
      :error="failure?.fields.description"
    />
    <TextField
      v-model="url"
      type="url"
      :label="t('fields.url')"
      :hint="t('fields.urlHint')"
      :maxlength="2000"
      :error="failure?.fields.url"
    />
    <TextField v-model="shop" :label="t('fields.shop')" :maxlength="200" :error="failure?.fields.shop" />
    <div class="grid gap-5 sm:grid-cols-2">
      <TextField
        v-model="price"
        :label="t('fields.price')"
        :hint="t('fields.priceHint')"
        :error="priceError"
      />
      <TextField
        v-model="currency"
        :label="t('fields.currency')"
        :hint="t('fields.currencyHint')"
        :maxlength="3"
        :error="failure?.fields.currency"
      />
      <SelectField v-model="priority" :label="t('fields.priority')" :options="priorities" />
      <TextField
        v-model="quantity"
        type="number"
        :min="1"
        :max="999"
        :label="t('fields.quantity')"
        :error="failure?.fields.quantity"
      />
    </div>
    <UiField :data-invalid="!!pictureError">
      <UiFieldLabel :for="pictureId">{{ t('fields.picture') }}</UiFieldLabel>
      <WishPicture v-if="currentSrc && !removeCurrent" :src="currentSrc" :title="wish?.title ?? ''" />
      <p v-if="removeCurrent" class="text-sm" role="status">{{ t('wishForm.pictureRemoved') }}</p>
      <!-- A plain input: the library input binds its value, which a file input refuses. -->
      <input
        :id="pictureId"
        type="file"
        :accept="pictureAccept"
        :aria-invalid="!!pictureError"
        :aria-describedby="`${pictureId}-hint${pictureError ? ` ${pictureId}-error` : ''}`"
        class="border-input file:text-foreground focus-visible:border-ring focus-visible:ring-ring/50 aria-invalid:border-destructive aria-invalid:ring-destructive/20 h-9 w-full min-w-0 rounded-md border bg-transparent px-3 py-1 text-base shadow-xs outline-none file:inline-flex file:h-7 file:border-0 file:bg-transparent file:text-sm file:font-medium focus-visible:ring-3 md:text-sm"
        @change="pick"
      />
      <UiFieldDescription :id="`${pictureId}-hint`">{{ t('fields.pictureHint') }}</UiFieldDescription>
      <UiFieldError :id="`${pictureId}-error`" :errors="pictureError ? [t(pictureError)] : []" />
      <div v-if="currentSrc" class="flex flex-wrap gap-2">
        <UiButton
          v-if="!removeCurrent"
          type="button"
          variant="outline"
          size="sm"
          class="min-h-11 md:min-h-8"
          @click="removeCurrent = true"
        >
          {{ t('wishForm.pictureRemove') }}
        </UiButton>
        <UiButton
          v-else
          type="button"
          variant="outline"
          size="sm"
          class="min-h-11 md:min-h-8"
          @click="removeCurrent = false"
        >
          {{ t('wishForm.pictureKeep') }}
        </UiButton>
      </div>
    </UiField>
    <div class="flex flex-wrap gap-3">
      <UiButton type="submit" :disabled="busy" class="min-h-11 md:min-h-9">
        {{ busy ? t('common.saving') : t('common.save') }}
      </UiButton>
      <UiButton as-child variant="outline" class="min-h-11 md:min-h-9">
        <NuxtLink :to="$localePath(`/lists/${listId}`)">{{ t('common.cancel') }}</NuxtLink>
      </UiButton>
    </div>
  </form>
</template>
