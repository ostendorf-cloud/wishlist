<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
import { useMutation } from '@pinia/colada'
import { CircleAlert } from '@lucide/vue'

// The form of the sign-in and of the signup: an email address and a password.
const props = defineProps<{ mode: 'login' | 'signup' }>()
const { t, locales } = useI18n()
const localePath = useLocalePath()
const route = useRoute()
const { $api } = useNuxtApp()
const session = useSessionStore()

const email = ref('')
const password = ref('')
const failure = ref<Failure | null>(null)
// The second step of the sign-in: email and password stay in memory while the person enters a code.
const needsCode = ref(false)
const useRecovery = ref(false)
const code = ref('')

const { mutate, isLoading } = useMutation({
  mutation: async () => {
    const body = { email: email.value.trim(), password: password.value }
    const { data } =
      props.mode === 'login'
        ? await $api.POST('/auth/login', {
            body: {
              ...body,
              ...(needsCode.value && code.value.trim()
                ? useRecovery.value
                  ? { recovery_code: code.value.trim() }
                  : { code: code.value.trim() }
                : {}),
            },
          })
        : await $api.POST('/auth/signup', { body })
    if (!data) throw new Error('empty answer')
    return data
  },
  onSuccess: async (owner) => {
    session.set(owner)
    const back = safeReturnPath(
      route.query.return_to,
      locales.value.map((l) => l.code),
    )
    await navigateTo(back ?? localePath('/'))
  },
  onError: (error) => {
    const described = describeFailure(error)
    if (props.mode === 'login' && described.code === 'totp_required' && !needsCode.value) {
      // The password was right. Ask for the code, and keep the password for that request.
      needsCode.value = true
      failure.value = null
      return
    }
    failure.value = described
    if (needsCode.value && ['totp_invalid', 'totp_required', 'rate_limited'].includes(described.code)) {
      code.value = ''
      return
    }
    // The password stays out of the page after a failure; the email address stays for the next try.
    password.value = ''
    needsCode.value = false
  },
})

function submit() {
  failure.value = null
  mutate()
}
function back() {
  needsCode.value = false
  useRecovery.value = false
  code.value = ''
  password.value = ''
  failure.value = null
}
function toggleRecovery() {
  useRecovery.value = !useRecovery.value
  code.value = ''
  failure.value = null
}
// The link to the sign-up shows only once the API said that it is open, so it never flashes.
const { data: signup } = useSignupSettings()
// A link to the other form keeps the page the person wanted.
const otherPath = computed(() => ({
  path: localePath(props.mode === 'login' ? '/signup' : '/login'),
  query: route.query.return_to ? { return_to: String(route.query.return_to) } : {},
}))
</script>

<template>
  <form class="flex flex-col gap-5" novalidate @submit.prevent="submit">
    <UiAlert v-if="failure" variant="destructive" role="alert">
      <CircleAlert />
      <UiAlertDescription>{{ t(failure.messageKey) }}</UiAlertDescription>
    </UiAlert>
    <template v-if="needsCode">
      <p class="text-muted-foreground">
        {{ useRecovery ? t('auth.totp.leadRecovery') : t('auth.totp.lead') }}
      </p>
      <TextField
        :key="useRecovery ? 'recovery' : 'code'"
        v-model="code"
        :label="useRecovery ? t('auth.totp.recoveryCode') : t('auth.totp.code')"
        :inputmode="useRecovery ? 'text' : 'numeric'"
        :autocomplete="useRecovery ? 'off' : 'one-time-code'"
        :maxlength="useRecovery ? 20 : 8"
        mono
        required
      />
      <div class="flex flex-wrap items-center gap-4">
        <UiButton type="submit" :disabled="isLoading" class="min-h-11 md:min-h-9">
          {{ t('auth.login.submit') }}
        </UiButton>
        <button
          type="button"
          class="inline-flex min-h-11 items-center text-sm underline underline-offset-4 md:min-h-9"
          @click="toggleRecovery"
        >
          {{ useRecovery ? t('auth.totp.useCode') : t('auth.totp.useRecovery') }}
        </button>
        <button
          type="button"
          class="inline-flex min-h-11 items-center text-sm underline underline-offset-4 md:min-h-9"
          @click="back"
        >
          {{ t('auth.totp.back') }}
        </button>
      </div>
    </template>
    <template v-else>
      <TextField
        v-model="email"
        type="email"
        :label="t('fields.email')"
        autocomplete="email"
        :maxlength="254"
        required
        :error="failure?.fields.email"
      />
      <TextField
        v-model="password"
        type="password"
        :label="t('fields.password')"
        :hint="mode === 'signup' ? t('fields.passwordHint') : undefined"
        :autocomplete="mode === 'signup' ? 'new-password' : 'current-password'"
        :maxlength="200"
        required
        :error="failure?.fields.password"
      />
      <div class="flex flex-wrap items-center gap-4">
        <UiButton type="submit" :disabled="isLoading" class="min-h-11 md:min-h-9">
          {{ mode === 'login' ? t('auth.login.submit') : t('auth.signup.submit') }}
        </UiButton>
        <NuxtLink
          v-if="mode === 'signup' || signup?.enabled"
          :to="otherPath"
          class="inline-flex min-h-11 items-center text-sm underline underline-offset-4 md:min-h-9"
        >
          {{ mode === 'login' ? t('auth.login.toSignup') : t('auth.signup.toLogin') }}
        </NuxtLink>
      </div>
    </template>
  </form>
</template>
