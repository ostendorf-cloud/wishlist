<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
import { CircleAlert } from '@lucide/vue'

definePageMeta({ layout: 'blank' })
const { t, locale } = useI18n()
const route = useRoute()
const { $settings } = useNuxtApp()
useHead({ title: () => t('auth.login.title') })

const { data: oidc } = useOidcSettings()
const href = computed(() => oidcLoginHref($settings.api_url, locale.value))

// The API sends the browser back with ?error=oidc. The notice stays, and the query goes, so a reload is clean.
const oidcFailed = ref(hasOidcError(route.query))
onMounted(async () => {
  if (hasOidcError(route.query)) {
    await navigateTo({ path: route.path, query: withoutOidcError(route.query) }, { replace: true })
  }
})
</script>

<template>
  <section class="flex max-w-md flex-col gap-5">
    <h1 tabindex="-1" class="text-2xl font-semibold outline-none">{{ t('auth.login.title') }}</h1>
    <p class="text-muted-foreground">{{ t('auth.login.lead') }}</p>
    <UiAlert v-if="oidcFailed" variant="destructive" role="alert">
      <CircleAlert />
      <UiAlertDescription>{{ t('auth.login.oidcFailed') }}</UiAlertDescription>
    </UiAlert>
    <CredentialsForm mode="login" />
    <template v-if="oidc?.enabled">
      <p class="text-center text-sm text-muted-foreground">{{ t('auth.login.or') }}</p>
      <!-- A plain link: the browser leaves the app for the provider, and no script calls the API. -->
      <UiButton as-child variant="outline" class="min-h-11 md:min-h-9">
        <a :href="href">{{ t('auth.login.oidc', { name: oidc.name }) }}</a>
      </UiButton>
    </template>
  </section>
</template>
