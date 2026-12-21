<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
import { ArrowRight, ListChecks } from '@lucide/vue'

const { t } = useI18n()
const links = useSiteLinks()
</script>

<template>
  <section class="hero px-4 pt-14 pb-16 sm:px-6 sm:pt-20 sm:pb-24">
    <div class="hero-backdrop" aria-hidden="true" />
    <div class="mx-auto max-w-3xl text-center">
      <h1 class="text-4xl font-semibold tracking-tighter text-balance sm:text-5xl lg:text-6xl">
        {{ t('hero.title') }}
      </h1>
      <p class="mx-auto mt-6 max-w-2xl text-lg text-muted-foreground text-pretty sm:text-xl">
        {{ t('hero.lead') }}
      </p>
      <div class="mt-8 flex flex-wrap items-center justify-center gap-3">
        <UiButton v-if="links.app" as-child size="lg">
          <a :href="links.app">{{ t('hero.open') }}<ArrowRight aria-hidden="true" /></a>
        </UiButton>
        <UiButton as-child size="lg" variant="outline" class="bg-background/70">
          <a href="#how"><ListChecks aria-hidden="true" />{{ t('hero.how') }}</a>
        </UiButton>
      </div>
    </div>
    <div class="mx-auto mt-14 max-w-6xl sm:mt-16">
      <ProductPicture />
    </div>
  </section>
</template>
