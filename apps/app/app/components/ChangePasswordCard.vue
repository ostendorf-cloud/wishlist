<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
import { useMutation } from '@pinia/colada'
import { CircleAlert } from '@lucide/vue'

// Changing the password of an owner who has one. Every other session ends, API tokens stay valid.
const { t } = useI18n()
const { $api } = useNuxtApp()
const localePath = useLocalePath()
const session = useSessionStore()
const notify = useNotify()

const secondFactor = computed(() => session.owner?.totp_enabled ?? false)

const open = ref(false)
const current = ref('')
const next = ref('')
const repeated = ref('')
const code = ref('')
const recovery = ref(false)
const failure = ref<Failure | null>(null)
// What the app itself found wrong when the person submitted.
const found = ref<Record<string, string>>({})

const codeField = computed(() => (recovery.value ? 'recovery_code' : 'code'))
const errors = computed<Record<string, string>>(() => ({ ...failure.value?.fields, ...found.value }))
const alert = computed(() => {
  if (!failure.value) return ''
  return failure.value.code === 'unauthenticated' ? 'settings.password.refused' : failure.value.messageKey
})

const change = useMutation({
  mutation: async () => {
    const factor = secondFactor.value ? { [codeField.value]: code.value.trim() } : {}
    await $api.POST('/me/password', {
      body: { current_password: current.value, new_password: next.value, ...factor },
    })
  },
  onSuccess: () => {
    close()
    notify.success(t('settings.password.changedToast'))
  },
  onError: (error) => {
    failure.value = describeFailure(error)
    code.value = ''
    // The new password stays, so the person does not type everything again.
    if (failure.value.code === 'unauthenticated') current.value = ''
  },
})

function submit() {
  failure.value = null
  const required: Record<string, string> = {
    current_password: current.value,
    new_password: next.value,
    repeat: repeated.value,
    ...(secondFactor.value ? { [codeField.value]: code.value.trim() } : {}),
  }
  found.value = Object.fromEntries(
    Object.entries(required)
      .filter(([, value]) => !value)
      .map(([field]) => [field, 'errors.field.required']),
  )
  if (repeated.value && next.value !== repeated.value) found.value.repeat = 'settings.password.mismatch'
  if (Object.keys(found.value).length === 0) change.mutate()
}
function toggleRecovery() {
  recovery.value = !recovery.value
  code.value = ''
  found.value = {}
}
function close() {
  open.value = false
  current.value = ''
  next.value = ''
  repeated.value = ''
  code.value = ''
  recovery.value = false
  failure.value = null
  found.value = {}
}
</script>

<template>
  <UiCard data-testid="change-password">
    <UiCardHeader>
      <UiCardTitle class="text-lg">{{ t('settings.password.heading') }}</UiCardTitle>
      <UiCardDescription>{{ t('settings.password.text') }}</UiCardDescription>
    </UiCardHeader>
    <UiCardContent class="flex flex-col gap-4">
      <div v-if="!open">
        <UiButton variant="outline" class="min-h-11 md:min-h-9" @click="open = true">
          {{ t('settings.password.open') }}
        </UiButton>
      </div>
      <form v-else class="flex flex-col gap-4" novalidate @submit.prevent="submit">
        <UiAlert v-if="alert" variant="destructive" role="alert">
          <CircleAlert />
          <UiAlertDescription>{{ t(alert) }}</UiAlertDescription>
        </UiAlert>
        <TextField
          v-model="current"
          type="password"
          :label="t('settings.password.current')"
          :error="errors.current_password"
          autocomplete="current-password"
          :maxlength="200"
          required
        />
        <TextField
          v-model="next"
          type="password"
          :label="t('settings.password.new')"
          :hint="t('fields.passwordHint')"
          :error="errors.new_password"
          autocomplete="new-password"
          :maxlength="200"
          required
        />
        <TextField
          v-model="repeated"
          type="password"
          :label="t('settings.password.repeat')"
          :error="errors.repeat"
          autocomplete="new-password"
          :maxlength="200"
          required
        />
        <TextField
          v-if="secondFactor"
          :key="codeField"
          v-model="code"
          :label="recovery ? t('auth.totp.recoveryCode') : t('auth.totp.code')"
          :error="errors[codeField]"
          :inputmode="recovery ? 'text' : 'numeric'"
          :autocomplete="recovery ? 'off' : 'one-time-code'"
          :maxlength="recovery ? 20 : 8"
          mono
          required
        />
        <p>{{ t('settings.password.tokensText') }}</p>
        <NuxtLink :to="localePath('/tokens')" class="self-start text-sm underline underline-offset-4">
          {{ t('settings.password.tokensLink') }}
        </NuxtLink>
        <div class="flex flex-wrap items-center gap-4">
          <UiButton type="submit" :disabled="change.isLoading.value" class="min-h-11 md:min-h-9">
            {{ t('settings.password.submit') }}
          </UiButton>
          <button
            v-if="secondFactor"
            type="button"
            class="inline-flex min-h-11 items-center text-sm underline underline-offset-4 md:min-h-9"
            @click="toggleRecovery"
          >
            {{ recovery ? t('auth.totp.useCode') : t('auth.totp.useRecovery') }}
          </button>
          <button
            type="button"
            class="inline-flex min-h-11 items-center text-sm underline underline-offset-4 md:min-h-9"
            @click="close"
          >
            {{ t('common.cancel') }}
          </button>
        </div>
      </form>
    </UiCardContent>
  </UiCard>
</template>
