<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
definePageMeta({ layout: 'blank' })
const { t } = useI18n()
useHead({ title: () => t('auth.login.title') })
</script>

<template>
  <section class="flex max-w-md flex-col gap-5">
    <h1 tabindex="-1" class="text-2xl font-semibold outline-none">{{ t('auth.login.title') }}</h1>
    <p class="text-muted-foreground">{{ t('auth.login.lead') }}</p>
    <CredentialsForm mode="login" />
  </section>
</template>
