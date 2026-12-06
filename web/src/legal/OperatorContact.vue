<script setup lang="ts">
// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

import { inject } from 'vue'

import OperatorLine from './OperatorLine.vue'
import { OPERATOR_TOKENS, phoneHref, type Operator } from './operator'

defineProps<{ operator: Operator; locale: 'de' | 'en' }>()

// A prerendered page writes the values as plain text, because a token never sits in an
// attribute and so cannot make a tel: or mailto: link. The browser renders the links.
const tokens = inject(OPERATOR_TOKENS, false)
</script>

<template>
  <p>
    <OperatorLine v-if="operator.phone" field="phone"
      >{{ locale === 'de' ? 'Telefon:' : 'Phone:' }}
      <template v-if="tokens">{{ operator.phone }}</template>
      <a
        v-else-if="phoneHref(operator.phone)"
        class="text-accent-text hover:underline"
        :href="phoneHref(operator.phone)"
        >{{ operator.phone }}</a
      ><template v-else>{{ operator.phone }}</template
      ><br
    /></OperatorLine>
    {{ locale === 'de' ? 'E-Mail:' : 'Email:' }}
    <template v-if="tokens">{{ operator.email }}</template>
    <a v-else class="text-accent-text hover:underline" :href="`mailto:${operator.email}`">{{
      operator.email
    }}</a>
  </p>
</template>
