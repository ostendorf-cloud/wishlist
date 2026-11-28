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
import type { GuestList, GuestWish } from '../api/types'
import { describeError, formatDate, formatPrice, type Problem } from '../format'
import { messages } from '../messages'

const props = defineProps<{ token: string }>()

const api = useGuestApi()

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
    problem.value = describeError(error)
  } finally {
    loading.value = false
  }
}

onMounted(load)
watch(() => props.token, load)

function shopAndPrice(wish: GuestWish): string {
  const price = wish.price_cents === null ? '' : formatPrice(wish.price_cents, wish.currency)
  return [wish.shop, price].filter(Boolean).join(' · ')
}

function priorityLabel(priority: number): string | null {
  if (priority === 2) {
    return messages.wish.mostWanted
  }
  return priority === 0 ? messages.wish.idea : null
}
</script>

<template>
  <GovuePage
    width="shell"
    :title="list?.title ?? messages.common.loading"
    :lead="list?.occasion || undefined"
  >
    <div v-if="loading" role="status" :aria-label="messages.common.loading">
      <GovueSkeleton :lines="4" />
    </div>

    <!-- One text for every refusal: the page cannot tell an unknown link from a revoked one. -->
    <!-- An empty state, not an error state: a retry cannot make the link valid. -->
    <GovueEmptyState
      v-else-if="problem?.notFound"
      :title="messages.guest.notFoundTitle"
      :description="messages.guest.notFound"
    />

    <GovueErrorState
      v-else-if="problem"
      :title="problem.title"
      :message="problem.message"
      :request-id="problem.requestId"
      :retry-label="messages.common.retry"
      @retry="load()"
    />

    <template v-else-if="list">
      <div class="flex flex-wrap items-center gap-2">
        <GovueBadge v-if="list.owner_name">{{ messages.guest.from(list.owner_name) }}</GovueBadge>
        <GovueBadge v-if="list.event_date">
          {{ messages.dashboard.on(formatDate(list.event_date)) }}
        </GovueBadge>
        <GovueBadge v-if="!list.reserve_open">{{ messages.guest.closed }}</GovueBadge>
      </div>
      <p v-if="list.returning" class="text-text-muted">{{ messages.guest.returning }}</p>
      <p v-if="list.greeting" class="text-text-muted">{{ list.greeting }}</p>

      <GovueEmptyState
        v-if="list.wishes.length === 0"
        :title="messages.guest.emptyTitle"
        :description="messages.guest.emptyText"
      />

      <ul v-else class="flex flex-col gap-4" :aria-label="messages.guest.wishesHeading">
        <li v-for="wish in list.wishes" :key="wish.id">
          <GovueCard as="article" :title="wish.title">
            <div class="flex flex-col gap-2">
              <p v-if="wish.description" class="text-text-muted">{{ wish.description }}</p>
              <p v-if="shopAndPrice(wish)" class="text-text-muted">{{ shopAndPrice(wish) }}</p>
              <a
                v-if="wish.url"
                :href="wish.url"
                target="_blank"
                rel="noopener noreferrer"
                class="text-accent-text underline"
              >
                {{ messages.wish.visit }}
              </a>
              <div class="flex flex-wrap gap-2">
                <GovueBadge v-if="priorityLabel(wish.priority)" kind="info">
                  {{ priorityLabel(wish.priority) }}
                </GovueBadge>
                <GovueBadge v-if="wish.quantity > 1">{{
                  messages.wish.quantity(wish.quantity)
                }}</GovueBadge>
                <GovueBadge v-if="wish.group_gift">{{ messages.wish.groupGift }}</GovueBadge>
                <GovueBadge v-if="wish.open === 0" kind="success">{{
                  messages.guest.taken
                }}</GovueBadge>
                <GovueBadge v-else-if="wish.quantity > 1">{{
                  messages.guest.open(wish.open)
                }}</GovueBadge>
                <GovueBadge v-if="wish.mine" kind="info">{{ messages.guest.mine }}</GovueBadge>
              </div>
            </div>
          </GovueCard>
        </li>
      </ul>
    </template>
  </GovuePage>
</template>
