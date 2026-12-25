<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
import { useMutation } from '@pinia/colada'
import { CircleAlert } from '@lucide/vue'

// The settings of the owner: the second factor, which is a code from an authenticator app, the change
// of the password and the deletion of the account.
const { t } = useI18n()
const { $api } = useNuxtApp()
const session = useSessionStore()
const notify = useNotify()
useHead({ title: () => t('settings.title') })

const enabled = computed(() => session.owner?.totp_enabled ?? false)
const failure = ref<Failure | null>(null)

// Turning on: the secret of the setup, then the code, then the recovery codes that are shown once.
const setup = ref<{ secret: string; uri: string } | null>(null)
const recoveryCodes = ref<string[] | null>(null)
const code = ref('')

const start = useMutation({
  mutation: async () => {
    const { data } = await $api.POST('/me/totp/setup')
    if (!data) throw new Error('empty answer')
    return data
  },
  onSuccess: (data) => {
    setup.value = data
    code.value = ''
  },
  onError: (error) => (failure.value = describeFailure(error)),
})
const confirm = useMutation({
  mutation: async () => {
    const { data } = await $api.POST('/me/totp/confirm', { body: { code: code.value.trim() } })
    if (!data) throw new Error('empty answer')
    return data
  },
  onSuccess: (data) => {
    recoveryCodes.value = data.codes
    setup.value = null
    code.value = ''
    if (session.owner) session.set({ ...session.owner, totp_enabled: true })
    notify.success(t('settings.totp.enabledToast'))
  },
  onError: (error) => {
    failure.value = describeFailure(error)
    code.value = ''
  },
})

// Turning off needs the password and a code or a recovery code.
const offOpen = ref(false)
const offPassword = ref('')
const offCode = ref('')
const offRecovery = ref(false)
const disable = useMutation({
  mutation: async () => {
    const value = offCode.value.trim()
    await $api.POST('/me/totp/disable', {
      body: {
        password: offPassword.value,
        ...(offRecovery.value ? { recovery_code: value } : { code: value }),
      },
    })
  },
  onSuccess: () => {
    if (session.owner) session.set({ ...session.owner, totp_enabled: false })
    offOpen.value = false
    offPassword.value = ''
    offCode.value = ''
    notify.success(t('settings.totp.disabledToast'))
  },
  onError: (error) => {
    failure.value = describeFailure(error)
    offPassword.value = ''
    offCode.value = ''
  },
})

function turnOn() {
  failure.value = null
  start.mutate()
}
function submitConfirm() {
  failure.value = null
  confirm.mutate()
}
function submitDisable() {
  failure.value = null
  disable.mutate()
}
function toggleOffRecovery() {
  offRecovery.value = !offRecovery.value
  offCode.value = ''
}

// The secret in blocks of four, so it is easy to type.
const groupedSecret = computed(() => setup.value?.secret.match(/.{1,4}/g)?.join(' ') ?? '')

async function copyCodes() {
  try {
    await navigator.clipboard.writeText((recoveryCodes.value ?? []).join('\n'))
    notify.success(t('settings.totp.copied'))
  } catch {
    notify.error(t('settings.totp.copyFailed'))
  }
}
function downloadCodes() {
  const url = URL.createObjectURL(
    new Blob([`${(recoveryCodes.value ?? []).join('\n')}\n`], { type: 'text/plain' }),
  )
  const link = document.createElement('a')
  link.href = url
  link.download = t('settings.totp.fileName')
  link.click()
  URL.revokeObjectURL(url)
}
</script>

<template>
  <section class="flex max-w-xl flex-col gap-5">
    <h1 tabindex="-1" class="text-2xl font-semibold outline-none">{{ t('settings.title') }}</h1>
    <UiCard>
      <UiCardHeader>
        <UiCardTitle class="text-lg">{{ t('settings.totp.heading') }}</UiCardTitle>
        <UiCardDescription>
          {{ enabled || recoveryCodes ? t('settings.totp.onText') : t('settings.totp.offText') }}
        </UiCardDescription>
      </UiCardHeader>
      <UiCardContent class="flex flex-col gap-5">
        <UiAlert v-if="failure" variant="destructive" role="alert">
          <CircleAlert />
          <UiAlertDescription>{{ t(failure.messageKey) }}</UiAlertDescription>
        </UiAlert>

        <!-- The recovery codes, shown once after the code was confirmed. -->
        <div v-if="recoveryCodes" class="flex flex-col gap-3">
          <h2 class="font-semibold">{{ t('settings.totp.recoveryTitle') }}</h2>
          <p class="text-muted-foreground">{{ t('settings.totp.recoveryText') }}</p>
          <ul class="grid grid-cols-2 gap-2 font-mono text-sm" data-testid="recovery-codes">
            <li v-for="c in recoveryCodes" :key="c">{{ c }}</li>
          </ul>
          <div class="flex flex-wrap gap-3">
            <UiButton variant="outline" class="min-h-11 md:min-h-9" @click="copyCodes">
              {{ t('settings.totp.copy') }}
            </UiButton>
            <UiButton variant="outline" class="min-h-11 md:min-h-9" @click="downloadCodes">
              {{ t('settings.totp.download') }}
            </UiButton>
            <UiButton class="min-h-11 md:min-h-9" @click="recoveryCodes = null">
              {{ t('settings.totp.saved') }}
            </UiButton>
          </div>
        </div>

        <!-- Off, with a setup under way. -->
        <form
          v-else-if="!enabled && setup"
          class="flex flex-col gap-4"
          novalidate
          @submit.prevent="submitConfirm"
        >
          <p>{{ t('settings.totp.setupText') }}</p>
          <TotpQrCode :value="setup.uri" :label="t('settings.totp.qrLabel')" />
          <div class="flex flex-col gap-1">
            <span class="text-sm font-medium">{{ t('settings.totp.secretLabel') }}</span>
            <code class="break-all font-mono text-sm">{{ groupedSecret }}</code>
            <a :href="setup.uri" class="text-sm underline underline-offset-4">
              {{ t('settings.totp.openInApp') }}
            </a>
          </div>
          <TextField
            v-model="code"
            :label="t('settings.totp.codeLabel')"
            inputmode="numeric"
            autocomplete="one-time-code"
            :maxlength="8"
            mono
            required
          />
          <div>
            <UiButton type="submit" :disabled="confirm.isLoading.value" class="min-h-11 md:min-h-9">
              {{ t('settings.totp.confirm') }}
            </UiButton>
          </div>
        </form>

        <!-- Off, and no password to sign in with: the second factor guards the password login. -->
        <p v-else-if="!enabled && session.owner && !session.owner.has_password" class="text-muted-foreground">
          {{ t('settings.totp.noPassword') }}
        </p>

        <!-- Off. -->
        <div v-else-if="!enabled">
          <UiButton :disabled="start.isLoading.value" class="min-h-11 md:min-h-9" @click="turnOn">
            {{ t('settings.totp.turnOn') }}
          </UiButton>
        </div>

        <!-- On, with the form to turn it off. -->
        <form v-else-if="offOpen" class="flex flex-col gap-4" novalidate @submit.prevent="submitDisable">
          <p>{{ t('settings.totp.turnOffText') }}</p>
          <TextField
            v-model="offPassword"
            type="password"
            :label="t('fields.password')"
            autocomplete="current-password"
            :maxlength="200"
            required
          />
          <TextField
            :key="offRecovery ? 'recovery' : 'code'"
            v-model="offCode"
            :label="offRecovery ? t('auth.totp.recoveryCode') : t('auth.totp.code')"
            :inputmode="offRecovery ? 'text' : 'numeric'"
            :autocomplete="offRecovery ? 'off' : 'one-time-code'"
            :maxlength="offRecovery ? 20 : 8"
            mono
            required
          />
          <div class="flex flex-wrap items-center gap-4">
            <UiButton
              type="submit"
              variant="destructive"
              :disabled="disable.isLoading.value"
              class="min-h-11 md:min-h-9"
            >
              {{ t('settings.totp.turnOffConfirm') }}
            </UiButton>
            <button
              type="button"
              class="inline-flex min-h-11 items-center text-sm underline underline-offset-4 md:min-h-9"
              @click="toggleOffRecovery"
            >
              {{ offRecovery ? t('auth.totp.useCode') : t('auth.totp.useRecovery') }}
            </button>
            <button
              type="button"
              class="inline-flex min-h-11 items-center text-sm underline underline-offset-4 md:min-h-9"
              @click="offOpen = false"
            >
              {{ t('settings.totp.cancel') }}
            </button>
          </div>
        </form>
        <div v-else>
          <UiButton variant="outline" class="min-h-11 md:min-h-9" @click="offOpen = true">
            {{ t('settings.totp.turnOff') }}
          </UiButton>
        </div>
      </UiCardContent>
    </UiCard>
    <ChangePasswordCard v-if="session.owner?.has_password" />
    <DeleteAccountCard />
  </section>
</template>
