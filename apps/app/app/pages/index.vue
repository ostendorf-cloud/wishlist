<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
import { Plus } from '@lucide/vue'

const { t, n, locale } = useI18n()
const localePath = useLocalePath()
useHead({ title: () => t('dashboard.title') })

const { data, status, error, refetch } = useLists()
const showArchived = ref(false)
const lists = computed(() => (data.value ?? []).filter((list) => showArchived.value || !list.archived))
const hasArchived = computed(() => (data.value ?? []).some((list) => list.archived))
</script>

<template>
  <section class="flex flex-col gap-6">
    <div class="flex flex-wrap items-end justify-between gap-3">
      <div>
        <h1 tabindex="-1" class="text-2xl font-semibold outline-none">{{ t('dashboard.title') }}</h1>
        <p class="text-muted-foreground">{{ t('dashboard.lead') }}</p>
      </div>
      <UiButton as-child class="min-h-11 md:min-h-9">
        <NuxtLink :to="localePath('/lists/new')"
          ><Plus aria-hidden="true" />{{ t('dashboard.newList') }}</NuxtLink
        >
      </UiButton>
    </div>

    <div v-if="hasArchived" class="flex items-center gap-2">
      <UiCheckbox id="show-archived" v-model="showArchived" />
      <UiLabel for="show-archived">{{ t('dashboard.showArchived') }}</UiLabel>
    </div>

    <PageState
      :status="status"
      :error="error"
      :empty="lists.length === 0"
      :empty-title="t('dashboard.emptyTitle')"
      :empty-text="t('dashboard.emptyText')"
      @retry="refetch()"
    >
      <ul class="grid gap-3 sm:grid-cols-2">
        <li v-for="list in lists" :key="list.id">
          <UiCard
            class="relative h-full transition-colors focus-within:ring-[3px] focus-within:ring-ring/50 hover:bg-accent"
          >
            <UiCardHeader>
              <UiCardTitle class="text-lg">
                <NuxtLink
                  :to="localePath(`/lists/${list.id}`)"
                  class="after:absolute after:inset-0 focus-visible:outline-none"
                >
                  {{ list.title }}
                </NuxtLink>
              </UiCardTitle>
              <UiCardDescription v-if="list.occasion">{{ list.occasion }}</UiCardDescription>
            </UiCardHeader>
            <UiCardContent class="flex flex-wrap items-center gap-2 text-sm">
              <span>{{ t('dashboard.wishCount', { n: n(list.wish_count) }, list.wish_count) }}</span>
              <span v-if="list.event_date" class="text-muted-foreground">
                {{ t('dashboard.on', { date: formatDate(list.event_date, locale) }) }}
              </span>
              <UiBadge v-if="list.share_token" variant="secondary">{{ t('dashboard.sharedBadge') }}</UiBadge>
              <UiBadge v-if="list.archived" variant="outline">{{ t('dashboard.archivedBadge') }}</UiBadge>
            </UiCardContent>
          </UiCard>
        </li>
      </ul>
    </PageState>
  </section>
</template>
