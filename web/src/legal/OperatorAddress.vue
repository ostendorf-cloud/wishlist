<script setup lang="ts">
// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

import OperatorLine from './OperatorLine.vue'
import type { Operator } from './operator'

defineProps<{ operator: Operator }>()
</script>

<template>
  <p>
    {{ operator.name }}<br />{{ operator.street }}<br />{{ operator.postalCode }}
    {{ operator.city
    }}<OperatorLine v-if="operator.country" field="country"
      ><br />{{ operator.country }}</OperatorLine
    >
  </p>
</template>
