<script setup lang="ts">
// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

import {
  GovueBadge,
  GovueCard,
  GovueEmptyState,
  GovueErrorState,
  GovuePage,
  GovueSkeleton,
} from '@ostendorf-cloud/govue'
import { onMounted, ref, watch } from 'vue'

import { useGuestApi } from '../api/guest'
import { guestPictureUrl } from '../api/pictures'
import type { GuestList, GuestWish } from '../api/types'
import GuestWishActions from '../components/GuestWishActions.vue'
import WishPicture from '../components/WishPicture.vue'
import { describeError, formatDate, formatPrice, type Problem } from '../format'
import { useText } from '../i18n'

const props = defineProps<{ token: string }>()

const api = useGuestApi()
const { t, locale } = useText()

const list = ref<GuestList | null>(null)
const loading = ref(true)
const problem = ref<Problem | null>(null)

async function load(): Promise<void> {
  loading.value = true
  problem.value = null
  list.value = null
  try {
    list.value = await api.list(props.token)
  } catch (error) {
    // A problem holds keys, so the words follow the language switch.
    problem.value = describeError(error)
  } finally {
    loading.value = false
  }
}

/**
 * Reads the list again after a write, without blanking the page, so a typed
 * comment and a shown failure stay where they are. A refusal now means the
 * link stopped working meanwhile, and the page says so like a first load.
 */
async function refresh(): Promise<void> {
  try {
    list.value = await api.list(props.token)
    problem.value = null
  } catch (error) {
    problem.value = describeError(error)
  }
}

onMounted(load)
watch(() => props.token, load)

function shopAndPrice(wish: GuestWish): string {
  const price =
    wish.price_cents === null ? '' : formatPrice(wish.price_cents, wish.currency, locale.value)
  return [wish.shop, price].filter(Boolean).join(' · ')
}

function priorityLabel(priority: number): string | null {
  if (priority === 2) {
    return t('wish.mostWanted')
  }
  return priority === 0 ? t('wish.idea') : null
}
</script>

<template>
  <GovuePage
    width="shell"
    :title="list?.title ?? t('common.loading')"
    :lead="list?.occasion || undefined"
  >
    <div v-if="loading" role="status" :aria-label="t('common.loading')">
      <GovueSkeleton :lines="4" />
    </div>

    <!-- One text for every refusal: the page cannot tell an unknown link from a revoked one. -->
    <!-- An empty state, not an error state: a retry cannot make the link valid. -->
    <GovueEmptyState
      v-else-if="problem?.notFound"
      :title="t('guest.notFoundTitle')"
      :description="t('guest.notFound')"
    />

    <GovueErrorState
      v-else-if="problem"
      :title="t(problem.titleKey)"
      :message="t(problem.messageKey)"
      :request-id="problem.requestId"
      :retry-label="t('common.retry')"
      @retry="load()"
    />

    <template v-else-if="list">
      <div class="flex flex-wrap items-center gap-2">
        <GovueBadge v-if="list.owner_name">{{
          t('guest.from', { name: list.owner_name })
        }}</GovueBadge>
        <GovueBadge v-if="list.event_date">
          {{ t('dashboard.on', { date: formatDate(list.event_date, locale) }) }}
        </GovueBadge>
        <GovueBadge v-if="!list.reserve_open">{{ t('guest.closed') }}</GovueBadge>
      </div>
      <p v-if="list.returning" class="text-text-muted">{{ t('guest.returning') }}</p>
      <p v-if="list.greeting" class="text-text-muted">{{ list.greeting }}</p>

      <GovueEmptyState
        v-if="list.wishes.length === 0"
        :title="t('guest.emptyTitle')"
        :description="t('guest.emptyText')"
      />

      <ul v-else class="flex flex-col gap-4" :aria-label="t('guest.wishesHeading')">
        <li v-for="wish in list.wishes" :key="wish.id">
          <GovueCard as="article" :title="wish.title">
            <div class="flex flex-col gap-2">
              <WishPicture
                v-if="wish.has_picture"
                :src="guestPictureUrl(token, wish.id)"
                :title="wish.title"
              />
              <p v-if="wish.description" class="text-text-muted">{{ wish.description }}</p>
              <p v-if="shopAndPrice(wish)" class="text-text-muted">{{ shopAndPrice(wish) }}</p>
              <a
                v-if="wish.url"
                :href="wish.url"
                target="_blank"
                rel="noopener noreferrer"
                class="text-accent-text underline"
              >
                {{ t('wish.visit') }}
              </a>
              <div class="flex flex-wrap gap-2">
                <GovueBadge v-if="priorityLabel(wish.priority)" kind="info">
                  {{ priorityLabel(wish.priority) }}
                </GovueBadge>
                <GovueBadge v-if="wish.quantity > 1">{{
                  t('wish.quantity', { n: wish.quantity })
                }}</GovueBadge>
                <GovueBadge v-if="wish.group_gift">{{ t('wish.groupGift') }}</GovueBadge>
                <GovueBadge v-if="wish.open === 0" kind="success">{{
                  t('guest.taken')
                }}</GovueBadge>
                <GovueBadge v-else-if="wish.quantity > 1 && !wish.group_gift">{{
                  t('guest.open', { n: wish.open })
                }}</GovueBadge>
                <GovueBadge v-if="wish.mine" kind="info">{{ t('guest.mine') }}</GovueBadge>
              </div>
              <GuestWishActions
                :token="token"
                :wish="wish"
                :reserve-open="list.reserve_open"
                @changed="refresh"
              />
            </div>
          </GovueCard>
        </li>
      </ul>
    </template>
  </GovuePage>
</template>
