<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
import { storeLocale } from '#ui/locale'

// The language and the color mode, small, in the corner of a page: the switches of the shared library.
// The app has no shared header, so it stores the language the person picks here.
const { t, locale, locales, setLocale } = useI18n()

const languages = computed(() =>
  locales.value.map((item) => ({ code: item.code, name: item.name ?? item.code })),
)
const languageLabel = computed(() =>
  t('preferences.languageNow', {
    name: languages.value.find((item) => item.code === locale.value)?.name ?? locale.value,
  }),
)

function choose(code: string) {
  storeLocale(code)
  void setLocale(code as typeof locale.value)
}
</script>

<template>
  <CustomHeaderControls
    :model-value="locale"
    :locales="languages"
    :language-label="languageLabel"
    :theme-label="t('preferences.theme')"
    :light-label="t('theme.light')"
    :dark-label="t('theme.dark')"
    :system-label="t('theme.system')"
    @update:model-value="choose"
  />
</template>
