<script setup lang="ts">
// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

import {
  GovueBadge,
  GovueButton,
  GovueField,
  GovueInput,
  GovueTextarea,
  useToasts,
} from '@ostendorf-cloud/govue'
import { computed, ref } from 'vue'

import { useGuestApi } from '../api/guest'
import type { GuestField, GuestWish } from '../api/types'
import {
  centsToInput,
  describeGuestFailure,
  formatDate,
  formatPrice,
  inputToCents,
  type GuestFailure,
} from '../format'
import { useText, type MessageKey } from '../i18n'

// What a guest can do with one wish: take it, give it back, read and write
// comments. The page reloads the list after each change, so what is shown is
// what the server holds. A failure is kept as keys, so a language switch
// rewords it.
const props = defineProps<{ token: string; wish: GuestWish; reserveOpen: boolean }>()
const emit = defineEmits<{ changed: [] }>()

const api = useGuestApi()
const { notify } = useToasts()
const { t, locale } = useText()

const busy = ref(false)
const failure = ref<GuestFailure | null>(null)
const quantity = ref('1')
const body = ref('')
const author = ref('')

// The own pledge, if any. The form starts with it, so a change is an edit of
// what the guest sees.
const own = computed(() => props.wish.pledges.find((pledge) => pledge.mine))
const amount = ref(own.value ? centsToInput(own.value.amount_cents) : '')
const pledgeName = ref(own.value?.name ?? '')

// A pledge and a full reservation exclude each other on one wish. A pledge
// does not use up the quantity, so a reservation exists when part of it is
// gone. `mine` is true for either kind, so a pledge on the wish rules it out.
const hasPledges = computed(() => props.wish.pledges.length > 0)
const hasReservation = computed(() => props.wish.open < props.wish.quantity)
const ownReservation = computed(() => props.wish.mine && !hasPledges.value)

// While neither exists, a guest may do either. After the first one only it stays.
const takeable = computed(() => props.reserveOpen && !hasPledges.value)
const pledgeable = computed(() => props.reserveOpen && !hasReservation.value)

function money(cents: number): string {
  return formatPrice(cents, props.wish.currency, locale.value)
}

// How far the pledges, with the amount typed in place of the own one, pass the
// price. A wish without a price has no target, so nothing is over.
function overBy(sum: number): number {
  const target = props.wish.price_cents
  return target !== null && sum > target ? sum - target : 0
}

const summary = computed(() => {
  const pledged = money(props.wish.pledged_cents)
  const target = props.wish.price_cents
  return target === null
    ? t('guest.pledgeSummaryNoTarget', { pledged })
    : t('guest.pledgeSummary', { pledged, target: money(target) })
})

// The notice shows before the guest sends: what the typed amount would add up
// to, else what the pledges add up to now. It never blocks the pledge.
const overNotice = computed(() => {
  const typed = inputToCents(amount.value)
  if (typeof typed === 'number' && typed > 0) {
    const over = overBy(props.wish.pledged_cents - (own.value?.amount_cents ?? 0) + typed)
    if (over > 0) {
      return t('guest.pledgeOverTyped', { over: money(over) })
    }
  }
  const over = overBy(props.wish.pledged_cents)
  return over > 0 ? t('guest.pledgeOver', { over: money(over) }) : ''
})
// Everything is taken by somebody else: nothing is left to take.
const allTaken = computed(() => props.wish.open === 0 && !ownReservation.value)
const askQuantity = computed(() => props.wish.quantity > 1)

function fieldError(field: GuestField): string | undefined {
  const key = failure.value?.fields[field]
  return key ? t(key) : undefined
}

/** Runs one write, then reloads the list. A failure stays on the wish as keys. */
async function run(call: () => Promise<void>, done: MessageKey): Promise<boolean> {
  busy.value = true
  failure.value = null
  try {
    await call()
  } catch (error) {
    failure.value = describeGuestFailure(error)
    // The page may be out of date, so show what the server holds now.
    emit('changed')
    return false
  } finally {
    busy.value = false
  }
  notify({ kind: 'success', title: t(done) })
  emit('changed')
  return true
}

function wanted(): number | undefined {
  if (!askQuantity.value) {
    return undefined
  }
  const text = quantity.value.trim()
  // A value that is not a whole number goes to the server as it is, so the
  // answer names the field the same way for every kind of mistake.
  return /^\d+$/.test(text) ? Number(text) : Number.NaN
}

async function reserve(): Promise<void> {
  const count = wanted()
  await run(
    // NaN cannot travel in JSON: send 0, which the server refuses with a field error.
    () => api.reserve(props.token, props.wish.id, Number.isNaN(count) ? 0 : count),
    'guest.reservedToast',
  )
}

async function release(): Promise<void> {
  await run(() => api.release(props.token, props.wish.id), 'guest.releasedToast')
}

async function pledge(): Promise<void> {
  const cents = inputToCents(amount.value)
  await run(
    // Text that is no amount, and an empty field, go as 0, which the server
    // refuses with a field error, the same way for every kind of mistake.
    () =>
      api.pledge(props.token, props.wish.id, {
        amount_cents: typeof cents === 'number' ? cents : 0,
        name: pledgeName.value,
      }),
    'guest.pledgedToast',
  )
}

async function withdraw(): Promise<void> {
  const ok = await run(() => api.withdraw(props.token, props.wish.id), 'guest.withdrawnToast')
  if (ok) {
    amount.value = ''
    pledgeName.value = ''
  }
}

async function send(): Promise<void> {
  const ok = await run(
    () => api.addComment(props.token, props.wish.id, { body: body.value, author: author.value }),
    'guest.commentPosted',
  )
  if (ok) {
    body.value = ''
  }
}

async function remove(id: number): Promise<void> {
  await run(() => api.deleteComment(props.token, id), 'guest.commentDeleted')
}

function writer(name: string): string {
  return name === '' ? t('guest.anonymous') : name
}

function day(createdAt: string): string {
  return formatDate(createdAt.slice(0, 10), locale.value)
}
</script>

<template>
  <div class="flex flex-col gap-4">
    <div class="flex flex-col gap-2">
      <p v-if="allTaken" class="text-text-muted">{{ t('guest.takenNote') }}</p>

      <div v-if="takeable && (ownReservation || !allTaken)" class="flex flex-wrap items-end gap-2">
        <GovueField v-if="askQuantity" :label="t('guest.quantity')" :error="fieldError('quantity')">
          <GovueInput v-model="quantity" inputmode="numeric" />
        </GovueField>
        <GovueButton variant="primary" :loading="busy" @click="reserve">
          {{ ownReservation ? t('guest.change') : t('guest.reserve') }}
        </GovueButton>
      </div>

      <div v-if="ownReservation">
        <GovueButton :loading="busy" @click="release">{{ t('guest.release') }}</GovueButton>
      </div>

      <p
        v-if="failure && Object.keys(failure.fields).length === 0"
        role="alert"
        class="text-danger-text"
      >
        {{ t('guest.actionFailed') }}: {{ t(failure.messageKey) }}
      </p>
    </div>

    <section
      v-if="hasPledges || pledgeable"
      class="flex flex-col gap-3"
      :aria-label="t('guest.pledgesHeading')"
    >
      <h3 class="text-lg font-semibold">{{ t('guest.pledgesHeading') }}</h3>
      <p v-if="hasPledges" class="font-medium">{{ summary }}</p>
      <p v-if="overNotice" role="status" class="text-warning-text">{{ overNotice }}</p>

      <p v-if="!hasPledges" class="text-text-muted">{{ t('guest.noPledges') }}</p>
      <ul v-else class="flex flex-col gap-1">
        <li
          v-for="(entry, index) in wish.pledges"
          :key="index"
          class="flex flex-wrap items-center gap-2"
        >
          <span class="font-medium text-text">{{ writer(entry.name) }}</span>
          <GovueBadge v-if="entry.mine" kind="info">{{ t('guest.you') }}</GovueBadge>
          <span class="text-text-muted">{{ money(entry.amount_cents) }}</span>
        </li>
      </ul>

      <form v-if="pledgeable" class="flex flex-col gap-3" @submit.prevent="pledge">
        <GovueField
          :label="t('guest.pledgeAmount')"
          :hint="t('guest.pledgeAmountHint')"
          :error="fieldError('amount_cents')"
        >
          <GovueInput v-model="amount" inputmode="decimal" />
        </GovueField>
        <GovueField
          :label="`${t('guest.pledgeName')} (${t('common.optional')})`"
          :hint="t('guest.pledgeNameHint')"
          :error="fieldError('name')"
        >
          <GovueInput v-model="pledgeName" autocomplete="nickname" />
        </GovueField>
        <div class="flex flex-wrap gap-2">
          <GovueButton type="submit" variant="primary" :loading="busy">
            {{ own ? t('guest.pledgeChange') : t('guest.pledgeSend') }}
          </GovueButton>
        </div>
      </form>
      <!-- Withdrawing stays possible on a closed list: it only gives back. -->
      <div v-if="own">
        <GovueButton :loading="busy" @click="withdraw">{{ t('guest.pledgeWithdraw') }}</GovueButton>
      </div>
    </section>

    <section class="flex flex-col gap-3" :aria-label="t('guest.commentsHeading')">
      <h3 class="text-lg font-semibold">{{ t('guest.commentsHeading') }}</h3>

      <p v-if="wish.comments.length === 0" class="text-text-muted">{{ t('guest.noComments') }}</p>
      <ul v-else class="flex flex-col gap-3">
        <li v-for="comment in wish.comments" :key="comment.id" class="flex flex-col gap-1">
          <div class="flex flex-wrap items-center gap-2 text-text-muted">
            <span v-if="!comment.from_owner" class="font-medium text-text">{{
              writer(comment.author)
            }}</span>
            <GovueBadge v-if="comment.from_owner" kind="success">
              {{ t('guest.fromOwner') }}
            </GovueBadge>
            <GovueBadge v-else-if="comment.mine" kind="info">{{ t('guest.you') }}</GovueBadge>
            <span>{{ day(comment.created_at) }}</span>
          </div>
          <p class="whitespace-pre-line">{{ comment.body }}</p>
          <div v-if="comment.mine">
            <GovueButton
              variant="quiet"
              :disabled="busy"
              :aria-label="t('guest.commentDeleteFor', { name: writer(comment.author) })"
              @click="remove(comment.id)"
            >
              {{ t('guest.commentDelete') }}
            </GovueButton>
          </div>
        </li>
      </ul>

      <form class="flex flex-col gap-3" @submit.prevent="send">
        <div role="note" class="rounded-md border border-warning-text bg-warning-subtle p-3">
          <p class="font-semibold text-warning-text">{{ t('guest.commentWarning') }}</p>
          <p class="text-text-muted">{{ t('guest.commentNote') }}</p>
        </div>
        <GovueField :label="t('guest.commentBody')" :error="fieldError('body')">
          <GovueTextarea v-model="body" :rows="3" :maxlength="2000" />
        </GovueField>
        <GovueField
          :label="`${t('guest.commentAuthor')} (${t('common.optional')})`"
          :hint="t('guest.commentAuthorHint')"
          :error="fieldError('author')"
        >
          <GovueInput v-model="author" autocomplete="nickname" />
        </GovueField>
        <div>
          <GovueButton type="submit" :loading="busy">{{ t('guest.commentSend') }}</GovueButton>
        </div>
      </form>
    </section>
  </div>
</template>
