<script setup lang="ts">
// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

import {
  GovueButton,
  GovueCard,
  GovueCheckbox,
  GovueErrorState,
  GovueField,
  GovueInput,
  GovuePage,
  GovueSelect,
  GovueSkeleton,
  GovueTextarea,
  useForm,
  useToasts,
  type FieldErrors,
} from '@ostendorf-cloud/govue'
import { computed, onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'

import { useOwnerApi } from '../api/owner'
import type { WishField, WishRequest } from '../api/types'
import {
  centsToInput,
  describeError,
  describeSaveError,
  fieldErrorKey,
  fillFromPreview,
  importReasonKey,
  inputToCents,
  renameDetails,
  type Problem,
} from '../format'
import { useText, type MessageKey } from '../i18n'

// A new wish is added to listId, an existing one is edited by id.
const props = defineProps<{ listId?: string; id?: string }>()

const api = useOwnerApi()
const router = useRouter()
const { notify } = useToasts()
const { t } = useText()

const editing = computed(() => props.id !== undefined)
const loading = ref(editing.value)
const problem = ref<Problem | null>(null)
// The words of a failed save, kept as a key and translated in the template, so
// a language switch while the failure is shown rewords it.
const saveFailure = ref<MessageKey>('errors.generic')
// The list the wish is on, for the way back.
const listOfWish = ref(props.listId === undefined ? 0 : Number(props.listId))

interface Values {
  title: string
  description: string
  url: string
  shop: string
  price: string
  currency: string
  // No input: the address comes from the import or from the stored wish, and
  // goes back with the save so an edit does not drop it.
  image_url: string
  priority: string
  quantity: string
  group_gift: boolean
}

// A computed, so the labels follow the language when the visitor switches it.
const priorityOptions = computed(() => [
  { value: '0', label: t('wishForm.priorityIdea') },
  { value: '1', label: t('wishForm.priorityNormal') },
  { value: '2', label: t('wishForm.priorityMost') },
])

const maxPriceCents = 1_000_000_000

function isWebLink(raw: string): boolean {
  try {
    const url = new URL(raw)
    return (url.protocol === 'http:' || url.protocol === 'https:') && url.host !== ''
  } catch {
    return false
  }
}

// The same limits as internal/webapp/owner/validate.go; the server checks again.
function validate(values: Values): FieldErrors<Values> {
  const errors: FieldErrors<Values> = {}
  const title = values.title.trim()
  if (title === '') {
    errors.title = 'required'
  } else if ([...title].length > 300) {
    errors.title = 'too_long'
  }
  if ([...values.description.trim()].length > 4000) {
    errors.description = 'too_long'
  }
  if ([...values.shop.trim()].length > 200) {
    errors.shop = 'too_long'
  }
  const url = values.url.trim()
  if (url.length > 2000) {
    errors.url = 'too_long'
  } else if (url !== '' && !isWebLink(url)) {
    errors.url = 'invalid'
  }
  const cents = inputToCents(values.price)
  if (cents === undefined || (cents !== null && cents > maxPriceCents)) {
    errors.price = 'invalid'
  }
  const currency = values.currency.trim()
  if (currency !== '' && !/^[A-Za-z]{3}$/.test(currency)) {
    errors.currency = 'invalid'
  }
  const quantity = Number(values.quantity)
  if (!Number.isInteger(quantity) || quantity < 1 || quantity > 99) {
    errors.quantity = 'invalid'
  }
  return errors
}

function request(values: Values): WishRequest {
  return {
    title: values.title,
    description: values.description,
    url: values.url,
    shop: values.shop,
    price_cents: inputToCents(values.price) ?? null,
    currency: values.currency,
    image_url: values.image_url,
    priority: Number(values.priority),
    quantity: Number(values.quantity),
    group_gift: values.group_gift,
  }
}

const form = useForm<Values>({
  initial: {
    title: '',
    description: '',
    url: '',
    shop: '',
    price: '',
    currency: 'EUR',
    image_url: '',
    priority: '1',
    quantity: '1',
    group_gift: false,
  },
  validate,
  submit: async (values) => {
    try {
      if (props.id !== undefined) {
        const saved = await api.updateWish(Number(props.id), request(values))
        notify({ kind: 'success', title: t('wishForm.saved') })
        await router.push({ name: 'list', params: { id: saved.list_id } })
        return
      }
      const created = await api.createWish(Number(props.listId), request(values))
      notify({ kind: 'success', title: t('wishForm.created') })
      await router.push({ name: 'list', params: { id: created.list_id } })
    } catch (error) {
      // The server names the amount price_cents, the form calls it price. The
      // words are ours, kept as a key and translated in the template, not the
      // server's sentence.
      const failure = describeSaveError(renameDetails(error, { price_cents: 'price' }))
      saveFailure.value = failure.messageKey
      throw failure.error
    }
  },
})

async function load(): Promise<void> {
  if (props.id === undefined) {
    return
  }
  loading.value = true
  problem.value = null
  try {
    const wish = await api.wish(Number(props.id))
    listOfWish.value = wish.list_id
    Object.assign(form.values, {
      title: wish.title,
      description: wish.description,
      url: wish.url,
      shop: wish.shop,
      price: centsToInput(wish.price_cents),
      currency: wish.currency,
      image_url: wish.image_url,
      priority: String(wish.priority),
      quantity: String(wish.quantity),
      group_gift: wish.group_gift,
    })
  } catch (error) {
    problem.value = describeError(error)
  } finally {
    loading.value = false
  }
}

onMounted(load)

function errorOf(field: WishField): string | undefined {
  const key = fieldErrorKey(form.errorOf(field))
  return key === undefined ? undefined : t(key)
}

const importing = ref(false)

// Asks the server to read the product page and fills the empty fields. The
// form stays usable whatever happens: a page that gives nothing, with the
// reason the server names, or a failed call, only says so. The picture address is kept in the form and saved with
// the wish. It is not shown, because no view has an image slot yet and the
// policy of the page allows no remote image.
async function importFromLink(): Promise<void> {
  const link = form.values.url.trim()
  if (!isWebLink(link) || link.length > 2000) {
    notify({ kind: 'error', title: t('wishForm.importNeedsLink') })
    return
  }
  importing.value = true
  try {
    const preview = await api.previewLink(link)
    if (preview.fetched && fillFromPreview(form.values, preview)) {
      notify({
        kind: 'success',
        title: t('wishForm.importDone'),
        message: t('wishForm.importDoneMessage'),
      })
    } else if (!preview.fetched) {
      // The server says why. The form is left as it was.
      notify({
        kind: 'info',
        title:
          preview.reason === 'nothing_found'
            ? t('wishForm.importNothing')
            : t('wishForm.importFailed'),
        message: t(importReasonKey(preview.reason)),
      })
    } else {
      notify({
        kind: 'info',
        title: t('wishForm.importNothingNew'),
        message: t('wishForm.importNothingNewMessage'),
      })
    }
  } catch (error) {
    notify({
      kind: 'error',
      title: t('errors.actionFailed'),
      message: t(describeError(error).messageKey),
    })
  } finally {
    importing.value = false
  }
}

function cancel(): void {
  void (listOfWish.value > 0
    ? router.push({ name: 'list', params: { id: listOfWish.value } })
    : router.push({ name: 'dashboard' }))
}
</script>

<template>
  <GovuePage :title="editing ? t('wishForm.editTitle') : t('wishForm.newTitle')">
    <div v-if="loading" role="status" :aria-label="t('common.loading')">
      <GovueSkeleton :lines="6" />
    </div>

    <GovueErrorState
      v-else-if="problem"
      :title="t(problem.titleKey)"
      :message="t(problem.messageKey)"
      :request-id="problem.requestId"
      :retry-label="t('common.retry')"
      @retry="load"
    />

    <GovueCard v-else>
      <form class="flex flex-col gap-4" novalidate @submit.prevent="form.handleSubmit()">
        <GovueField :label="t('fields.title')" :error="errorOf('title')" required>
          <GovueInput v-model="form.values.title" @blur="form.blur('title')" />
        </GovueField>

        <GovueField :label="t('fields.description')" :error="errorOf('description')">
          <GovueTextarea v-model="form.values.description" @blur="form.blur('description')" />
        </GovueField>

        <GovueField :label="t('fields.url')" :hint="t('fields.urlHint')" :error="errorOf('url')">
          <GovueInput v-model="form.values.url" type="url" @blur="form.blur('url')" />
        </GovueField>

        <div>
          <GovueButton
            :loading="importing"
            :loading-label="t('wishForm.importing')"
            @click="importFromLink"
          >
            {{ t('wishForm.importLink') }}
          </GovueButton>
        </div>

        <GovueField :label="t('fields.shop')" :error="errorOf('shop')">
          <GovueInput v-model="form.values.shop" @blur="form.blur('shop')" />
        </GovueField>

        <div class="grid gap-4 sm:grid-cols-2">
          <GovueField
            :label="t('fields.price')"
            :hint="t('fields.priceHint')"
            :error="errorOf('price')"
          >
            <GovueInput
              v-model="form.values.price"
              inputmode="decimal"
              @blur="form.blur('price')"
            />
          </GovueField>

          <GovueField
            :label="t('fields.currency')"
            :hint="t('fields.currencyHint')"
            :error="errorOf('currency')"
          >
            <GovueInput v-model="form.values.currency" @blur="form.blur('currency')" />
          </GovueField>

          <GovueField :label="t('fields.priority')" :error="errorOf('priority')">
            <GovueSelect v-model="form.values.priority" :options="priorityOptions" />
          </GovueField>

          <GovueField :label="t('fields.quantity')" :error="errorOf('quantity')">
            <GovueInput
              v-model="form.values.quantity"
              inputmode="numeric"
              @blur="form.blur('quantity')"
            />
          </GovueField>
        </div>

        <GovueCheckbox
          v-model="form.values.group_gift"
          :label="t('wishForm.groupGift')"
          :hint="t('wishForm.groupGiftHint')"
        />

        <p v-if="form.problem.value" role="alert" class="text-danger-text">
          {{ t('errors.saveFailed') }}: {{ t(saveFailure) }}
          <span v-if="form.requestId.value" class="text-text-muted">
            ({{ form.requestId.value }})
          </span>
        </p>

        <div class="flex flex-wrap gap-2">
          <GovueButton
            type="submit"
            variant="primary"
            :loading="form.submitting.value"
            :loading-label="t('common.saving')"
          >
            {{ t('common.save') }}
          </GovueButton>
          <GovueButton @click="cancel">{{ t('common.cancel') }}</GovueButton>
        </div>
      </form>
    </GovueCard>
  </GovuePage>
</template>
