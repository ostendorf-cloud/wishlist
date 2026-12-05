<script setup lang="ts">
// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

import { phoneHref, type Operator } from './operator'

defineProps<{ operator: Operator; locale: 'de' | 'en' }>()
</script>

<template>
  <p>
    <template v-if="operator.phone">
      {{ locale === 'de' ? 'Telefon:' : 'Phone:' }}
      <a
        v-if="phoneHref(operator.phone)"
        class="text-accent-text hover:underline"
        :href="phoneHref(operator.phone)"
        >{{ operator.phone }}</a><template v-else>{{ operator.phone }}</template
      ><br />
    </template>
    {{ locale === 'de' ? 'E-Mail:' : 'Email:' }}
    <a class="text-accent-text hover:underline" :href="`mailto:${operator.email}`">{{
      operator.email
    }}</a>
  </p>
</template>
