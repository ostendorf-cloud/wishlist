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
        <p v-if="operator.representative">Represented by: {{ operator.representative }}</p>
        <p v-if="operator.register">Register entry: {{ operator.register }}</p>
      </section>

      <section class="flex flex-col gap-3">
        <h2 class="text-xl font-semibold text-text">Contact</h2>
        <OperatorContact :operator="operator" locale="en" />
      </section>

      <section v-if="operator.vatId" class="flex flex-col gap-3">
        <h2 class="text-xl font-semibold text-text">VAT ID</h2>
        <p>VAT identification number per Section 27a of the German VAT Act: {{ operator.vatId }}</p>
      </section>

      <section class="flex flex-col gap-3">
        <h2 class="text-xl font-semibold text-text">
          Editorially responsible under Section 18(2) of the German Interstate Media Treaty (MStV)
        </h2>
        <p v-if="operator.contentResponsible">{{ operator.contentResponsible }}</p>
        <OperatorAddress v-else :operator="operator" />
      </section>
    </template>
  </div>
</template>
