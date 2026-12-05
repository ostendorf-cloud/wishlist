<script setup lang="ts">
// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

import { addressLines, type Operator } from './operator'

defineProps<{ operator: Operator }>()
</script>

<template>
  <p>
    {{ operator.name
    }}<template v-for="line in addressLines(operator)" :key="line"><br />{{ line }}</template>
  </p>
</template>
