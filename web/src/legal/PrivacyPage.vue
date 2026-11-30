<script setup lang="ts">
// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

import { GovueLegalPage, useLanguage } from '@ostendorf-cloud/govue'

import PrivacyTextDe from './PrivacyTextDe.vue'
import PrivacyTextEn from './PrivacyTextEn.vue'

// The privacy text follows the ostendorf.tech text in sections and wording and states what this
// site does on top of it: accounts, sign in, lists, shared lists and guests. It may state only
// what the code does today, plus the operator's promises listed in AGENTS.md "Legal pages". The
// facts of the operator and the storage names live in operator.ts.
const { locale } = useLanguage()
</script>

<template>
  <GovueLegalPage page="privacy" back-href="/" :skip-link="false">
    <PrivacyTextDe v-if="locale === 'de'" lang="de" />
    <PrivacyTextEn v-else lang="en" />
  </GovueLegalPage>
</template>
