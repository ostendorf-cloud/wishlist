<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
import { ArrowRight } from '@lucide/vue'

// The shared header of the library with the content of this site: the mark and the name, and the
// button to the app.
const { t, locale, locales, setLocale } = useI18n()
const localePath = useLocalePath()
const links = useSiteLinks()

const languages = computed(() =>
  locales.value.map((item) => ({ code: item.code, name: item.name ?? item.code })),
)
const choice = computed({
  get: () => locale.value as string,
  set: (code: string) => void setLocale(code as typeof locale.value),
})
const languageLabel = computed(() =>
  t('preferences.languageCurrent', {
    name: languages.value.find((item) => item.code === locale.value)?.name ?? locale.value,
  }),
)
// One entry or none. The file server removes the button of an empty address.
const app = links.app ? [links.app] : []
</script>

<template>
  <CustomSiteHeader
    v-model="choice"
    :home-to="`${localePath('/')}/`"
    :home-label="t('nav.home')"
    :nav-label="t('nav.label')"
    :locales="languages"
    :language-label="languageLabel"
    :theme-label="t('preferences.theme')"
    :light-label="t('theme.light')"
    :dark-label="t('theme.dark')"
    :system-label="t('theme.system')"
  >
    <template #logo>
      <span class="flex items-center gap-2">
        <GiftMark />
        {{ t('app.name') }}
      </span>
    </template>
    <template #controls>
      <!-- The element around the list keeps the slot in one shape when the server removes the
           button, so the page hydrates. -->
      <div class="contents">
        <UiButton v-for="address in app" :key="address" as-child size="sm" class="ml-1">
          <a :href="address">{{ t('nav.app') }}<ArrowRight aria-hidden="true" /></a>
        </UiButton>
      </div>
    </template>
  </CustomSiteHeader>
</template>
