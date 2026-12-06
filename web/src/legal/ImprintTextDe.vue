<script setup lang="ts">
// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

import OperatorAddress from './OperatorAddress.vue'
import OperatorContact from './OperatorContact.vue'
import OperatorUnavailable from './OperatorUnavailable.vue'
import OperatorLine from './OperatorLine.vue'
import { useOperator } from './operator'

// Read once when the page is set up. The prerender gets the tokens of operator.Fill.
const { operator, tokens } = useOperator()
</script>

<template>
  <div class="flex flex-col gap-6 text-text">
    <p class="text-text-muted">Rechtlich verbindlich ist die deutsche Fassung.</p>

    <OperatorUnavailable v-if="!operator" locale="de" />
    <template v-else>
      <section class="flex flex-col gap-3">
        <OperatorAddress :operator="operator" />
        <OperatorLine v-if="operator.representative" field="representative"
          ><p>Vertreten durch: {{ operator.representative }}</p></OperatorLine
        >
        <OperatorLine v-if="operator.register" field="register"
          ><p>Registereintrag: {{ operator.register }}</p></OperatorLine
        >
      </section>

      <section class="flex flex-col gap-3">
        <h2 class="text-xl font-semibold text-text">Kontakt</h2>
        <OperatorContact :operator="operator" locale="de" />
      </section>

      <OperatorLine v-if="operator.vatId" field="vatId"
        ><section class="flex flex-col gap-3">
          <h2 class="text-xl font-semibold text-text">Umsatzsteuer-ID</h2>
          <p>
            Umsatzsteuer-Identifikationsnummer gemäß §27a Umsatzsteuergesetz: {{ operator.vatId }}
          </p>
        </section></OperatorLine
      >

      <section class="flex flex-col gap-3">
        <h2 class="text-xl font-semibold text-text">
          Redaktionell verantwortlich nach § 18 Abs. 2 MStV
        </h2>
        <!-- Fill has no "else" line, so the prerender shows the address in both cases. -->
        <OperatorLine v-if="operator.contentResponsible" field="contentResponsible"
          ><p>{{ operator.contentResponsible }}</p></OperatorLine
        >
        <OperatorAddress v-if="tokens || !operator.contentResponsible" :operator="operator" />
      </section>
    </template>
  </div>
</template>
