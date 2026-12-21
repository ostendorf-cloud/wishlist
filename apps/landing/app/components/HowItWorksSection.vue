<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
import { Route } from '@lucide/vue'

// The three steps. The keys are written out, so the check for unused keys sees them.
const { t } = useI18n()
const steps = [
  { title: 'how.steps.list.title', text: 'how.steps.list.text' },
  { title: 'how.steps.share.title', text: 'how.steps.share.text' },
  { title: 'how.steps.take.title', text: 'how.steps.take.text' },
]
</script>

<template>
  <section aria-labelledby="how" class="section-edge px-4 py-20 sm:px-6 sm:py-28">
    <SectionHeading
      id="how"
      :eyebrow="t('how.eyebrow')"
      :icon="Route"
      :title="t('how.title')"
      :intro="t('how.intro')"
    />
    <ol class="mx-auto mt-14 grid max-w-6xl gap-6 md:grid-cols-3">
      <li v-for="(step, index) in steps" :key="step.title">
        <UiCard class="h-full gap-4 shadow-none">
          <UiCardHeader class="gap-4">
            <span
              class="flex size-10 items-center justify-center rounded-full bg-primary text-base font-semibold text-primary-foreground tabular-nums"
              aria-hidden="true"
            >
              {{ index + 1 }}
            </span>
            <UiCardTitle class="text-lg leading-snug">{{ t(step.title) }}</UiCardTitle>
          </UiCardHeader>
          <UiCardContent class="text-muted-foreground">{{ t(step.text) }}</UiCardContent>
        </UiCard>
      </li>
    </ol>
  </section>
</template>
