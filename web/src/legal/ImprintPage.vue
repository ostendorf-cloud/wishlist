<script setup lang="ts">
// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

import { GovueLegalPage, useLanguage } from '@ostendorf-cloud/govue'

import ImprintTextDe from './ImprintTextDe.vue'
import ImprintTextEn from './ImprintTextEn.vue'

// The imprint follows the ostendorf.tech imprint section by section. The facts live in
// operator.ts. There is no section on consumer dispute resolution.
const { locale } = useLanguage()
</script>

<template>
  <GovueLegalPage page="imprint" back-href="/" :skip-link="false">
    <ImprintTextDe v-if="locale === 'de'" lang="de" />
    <ImprintTextEn v-else lang="en" />
  </GovueLegalPage>
</template>
