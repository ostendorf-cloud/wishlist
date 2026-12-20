<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
// The form of a list: new or edit. The parent sends the request and reports the failure back.
const props = defineProps<{
  list?: Schemas['List']
  busy: boolean
  failure: Failure | null
}>()
const emit = defineEmits<{
  submit: [
    values: { title: string; occasion: string; event_date: string; greeting: string; reserve_open: boolean },
  ]
}>()
const { t } = useI18n()

const title = ref(props.list?.title ?? '')
const occasion = ref(props.list?.occasion ?? '')
const eventDate = ref(props.list?.event_date ?? '')
const greeting = ref(props.list?.greeting ?? '')
const reserveOpen = ref(props.list?.reserve_open ?? true)
const switchId = useId()

function submit() {
  emit('submit', {
    title: title.value.trim(),
    occasion: occasion.value.trim(),
    event_date: eventDate.value,
    greeting: greeting.value.trim(),
    reserve_open: reserveOpen.value,
  })
}
</script>

<template>
  <form class="flex flex-col gap-5" novalidate @submit.prevent="submit">
    <UiAlert v-if="failure" variant="destructive" role="alert">
      <UiAlertDescription>{{ t(failure.messageKey) }}</UiAlertDescription>
    </UiAlert>
    <TextField
      v-model="title"
      :label="t('fields.title')"
      :maxlength="200"
      required
      :error="failure?.fields.title"
    />
    <TextField
      v-model="occasion"
      :label="t('fields.occasion')"
      :maxlength="200"
      :error="failure?.fields.occasion"
    />
    <TextField
      v-model="eventDate"
      type="date"
      :label="t('fields.eventDate')"
      :hint="t('fields.eventDateHint')"
      :error="failure?.fields.event_date"
    />
    <TextAreaField
      v-model="greeting"
      :label="t('fields.greeting')"
      :hint="t('fields.greetingHint')"
      :maxlength="2000"
      :error="failure?.fields.greeting"
    />
    <div v-if="list" class="flex items-start gap-3">
      <UiSwitch :id="switchId" v-model="reserveOpen" class="mt-1" />
      <div class="flex flex-col">
        <UiLabel :for="switchId">{{ t('listForm.reserveOpen') }}</UiLabel>
        <p class="text-sm text-muted-foreground">{{ t('listForm.reserveOpenHint') }}</p>
      </div>
    </div>
    <div class="flex flex-wrap gap-3">
      <UiButton type="submit" :disabled="busy" class="min-h-11 md:min-h-9">
        {{ busy ? t('common.saving') : t('common.save') }}
      </UiButton>
      <UiButton as-child variant="outline" class="min-h-11 md:min-h-9">
        <NuxtLink :to="$localePath(list ? `/lists/${list.id}` : '/')">{{ t('common.cancel') }}</NuxtLink>
      </UiButton>
    </div>
  </form>
</template>
