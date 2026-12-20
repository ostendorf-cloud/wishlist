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

const { mutate, isLoading } = useMutation({
  mutation: async () => {
    const body = { email: email.value.trim(), password: password.value }
    const { data } =
      props.mode === 'login'
        ? await $api.POST('/auth/login', { body })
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
    failure.value = describeFailure(error)
    // The password stays out of the page after a failure; the email address stays for the next try.
    password.value = ''
  },
})

function submit() {
  failure.value = null
  mutate()
}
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
        :to="otherPath"
        class="inline-flex min-h-11 items-center text-sm underline underline-offset-4 md:min-h-9"
      >
        {{ mode === 'login' ? t('auth.login.toSignup') : t('auth.signup.toLogin') }}
      </NuxtLink>
    </div>
  </form>
</template>
