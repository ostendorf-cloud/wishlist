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
    <p class="text-text-muted">
      This English text is a convenience translation. The German version is the legally binding one.
      <a class="text-accent-text hover:underline" href="/de/imprint" lang="de" hreflang="de"
        >View the German version</a
      >
    </p>

    <OperatorUnavailable v-if="!operator" locale="en" />
    <template v-else>
      <section class="flex flex-col gap-3">
        <OperatorAddress :operator="operator" />
        <OperatorLine v-if="operator.representative" field="representative"
          ><p>Represented by: {{ operator.representative }}</p></OperatorLine
        >
        <OperatorLine v-if="operator.register" field="register"
          ><p>Register entry: {{ operator.register }}</p></OperatorLine
        >
      </section>

      <section class="flex flex-col gap-3">
        <h2 class="text-xl font-semibold text-text">Contact</h2>
        <OperatorContact :operator="operator" locale="en" />
      </section>

      <OperatorLine v-if="operator.vatId" field="vatId"
        ><section class="flex flex-col gap-3">
          <h2 class="text-xl font-semibold text-text">VAT ID</h2>
          <p>
            VAT identification number per Section 27a of the German VAT Act: {{ operator.vatId }}
          </p>
        </section></OperatorLine
      >

      <section class="flex flex-col gap-3">
        <h2 class="text-xl font-semibold text-text">
          Editorially responsible under Section 18(2) of the German Interstate Media Treaty (MStV)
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
