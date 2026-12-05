<script setup lang="ts">
// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

import OperatorAddress from './OperatorAddress.vue'
import OperatorContact from './OperatorContact.vue'
import OperatorUnavailable from './OperatorUnavailable.vue'
import { readOperator } from './operator'

// Read once when the page is set up. The prerender has no document and gets undefined.
const operator = readOperator()
</script>

<template>
  <div class="flex flex-col gap-6 text-text">
    <p class="text-text-muted">Rechtlich verbindlich ist die deutsche Fassung.</p>

    <OperatorUnavailable v-if="!operator" locale="de" />
    <template v-else>
      <section class="flex flex-col gap-3">
        <OperatorAddress :operator="operator" />
        <p v-if="operator.representative">Vertreten durch: {{ operator.representative }}</p>
        <p v-if="operator.register">Registereintrag: {{ operator.register }}</p>
      </section>

      <section class="flex flex-col gap-3">
        <h2 class="text-xl font-semibold text-text">Kontakt</h2>
        <OperatorContact :operator="operator" locale="de" />
      </section>

      <section v-if="operator.vatId" class="flex flex-col gap-3">
        <h2 class="text-xl font-semibold text-text">Umsatzsteuer-ID</h2>
        <p>
          Umsatzsteuer-Identifikationsnummer gemäß §27a Umsatzsteuergesetz: {{ operator.vatId }}
        </p>
      </section>

      <section class="flex flex-col gap-3">
        <h2 class="text-xl font-semibold text-text">
          Redaktionell verantwortlich nach § 18 Abs. 2 MStV
        </h2>
        <p v-if="operator.contentResponsible">{{ operator.contentResponsible }}</p>
        <OperatorAddress v-else :operator="operator" />
      </section>
    </template>
  </div>
</template>
