<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
import { useMutation, useQueryCache } from '@pinia/colada'
import { CircleAlert } from '@lucide/vue'

// Deleting the account. The texts depend only on the kind of account and on whether sign-up is open,
// never on lists or guests, so they say nothing about what a guest did.
const { t } = useI18n()
const { $api } = useNuxtApp()
const localePath = useLocalePath()
const session = useSessionStore()
const cache = useQueryCache()
const notify = useNotify()
const { data: signup } = useSignupSettings()

const email = computed(() => session.owner?.email ?? '')
const hasPassword = computed(() => session.owner?.has_password ?? false)
const secondFactor = computed(() => session.owner?.totp_enabled ?? false)

const open = ref(false)
const asking = ref(false)
const password = ref('')
const code = ref('')
const recovery = ref(false)
const typedEmail = ref('')
const failure = ref<Failure | null>(null)
// The fields that were empty when the person submitted.
const missing = ref<Record<string, string>>({})

const codeField = computed(() => (recovery.value ? 'recovery_code' : 'code'))
const errors = computed<Record<string, string>>(() => {
  const fields = { ...failure.value?.fields, ...missing.value }
  if (fields.email === 'errors.field.invalid_format') fields.email = 'settings.deleteAccount.wrongEmail'
  return fields
})

const remove = useMutation({
  mutation: async () => {
    const factor = secondFactor.value ? { [codeField.value]: code.value.trim() } : {}
    await $api.POST('/me/delete', {
      body: hasPassword.value ? { password: password.value, ...factor } : { email: typedEmail.value },
    })
  },
  onSuccess: async () => {
    const message = t('settings.deleteAccount.deletedToast')
    for (const key of ['lists', 'wishes', 'comments', 'tokens', 'refusals']) {
      for (const entry of cache.getEntries({ key: [key] })) cache.remove(entry)
    }
    session.clear()
    await navigateTo(localePath('/login'))
    // After the navigation: the login page has another layout with its own toaster.
    notify.success(message)
  },
  onError: (error) => {
    failure.value = describeFailure(error)
    password.value = ''
    code.value = ''
  },
})

function submit() {
  failure.value = null
  const required: Record<string, string> = hasPassword.value
    ? { password: password.value, ...(secondFactor.value ? { [codeField.value]: code.value.trim() } : {}) }
    : { email: typedEmail.value.trim() }
  missing.value = Object.fromEntries(
    Object.entries(required)
      .filter(([, value]) => !value)
      .map(([field]) => [field, 'errors.field.required']),
  )
  if (Object.keys(missing.value).length === 0) asking.value = true
}
function toggleRecovery() {
  recovery.value = !recovery.value
  code.value = ''
  missing.value = {}
}
function cancel() {
  open.value = false
  password.value = ''
  code.value = ''
  recovery.value = false
  typedEmail.value = ''
  failure.value = null
  missing.value = {}
}
</script>

<template>
  <UiCard v-if="session.owner" data-testid="delete-account">
    <UiCardHeader>
      <UiCardTitle class="text-lg">{{ t('settings.deleteAccount.heading') }}</UiCardTitle>
    </UiCardHeader>
    <UiCardContent class="flex flex-col gap-4">
      <p class="break-words">{{ t('settings.deleteAccount.text', { email }) }}</p>
      <p>{{ t('settings.deleteAccount.guestsText') }}</p>
      <p v-if="!hasPassword">{{ t('settings.deleteAccount.againProvider') }}</p>
      <p v-else-if="signup?.enabled === false">{{ t('settings.deleteAccount.signupClosed') }}</p>

      <div v-if="!open">
        <UiButton variant="outline" class="min-h-11 md:min-h-9" @click="open = true">
          {{ t('settings.deleteAccount.open') }}
        </UiButton>
      </div>
      <form v-else class="flex flex-col gap-4" novalidate @submit.prevent="submit">
        <UiAlert v-if="failure" variant="destructive" role="alert">
          <CircleAlert />
          <UiAlertDescription>{{ t(failure.messageKey) }}</UiAlertDescription>
        </UiAlert>
        <template v-if="hasPassword">
          <p>
            {{
              secondFactor ? t('settings.deleteAccount.codeText') : t('settings.deleteAccount.passwordText')
            }}
          </p>
          <TextField
            v-model="password"
            type="password"
            :label="t('fields.password')"
            :error="errors.password"
            autocomplete="current-password"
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
        </template>
        <TextField
          v-else
          v-model="typedEmail"
          type="email"
          :label="t('fields.email')"
          :hint="t('settings.deleteAccount.emailHint', { email })"
          :error="errors.email"
          :maxlength="254"
          required
        />
        <div class="flex flex-wrap items-center gap-4">
          <UiButton
            type="submit"
            variant="destructive"
            :disabled="remove.isLoading.value"
            class="min-h-11 md:min-h-9"
          >
            {{ t('settings.deleteAccount.submit') }}
          </UiButton>
          <button
            v-if="hasPassword && secondFactor"
            type="button"
            class="inline-flex min-h-11 items-center text-sm underline underline-offset-4 md:min-h-9"
            @click="toggleRecovery"
          >
            {{ recovery ? t('auth.totp.useCode') : t('auth.totp.useRecovery') }}
          </button>
          <button
            type="button"
            class="inline-flex min-h-11 items-center text-sm underline underline-offset-4 md:min-h-9"
            @click="cancel"
          >
            {{ t('common.cancel') }}
          </button>
        </div>
      </form>

      <ConfirmDialog
        v-model:open="asking"
        :title="t('settings.deleteAccount.dialogTitle')"
        :description="t('settings.deleteAccount.dialogText')"
        :confirm-label="t('settings.deleteAccount.dialogConfirm')"
        :cancel-label="t('common.cancel')"
        :busy="remove.isLoading.value"
        @confirm="remove.mutate()"
      />
    </UiCardContent>
  </UiCard>
</template>
