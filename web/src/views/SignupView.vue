<script setup lang="ts">
// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

import {
  GovuePage,
  GovueSignupForm,
  GovueTotpEnrolment,
  type SignupResult,
} from '@ostendorf-cloud/govue'
import { ref } from 'vue'
import { RouterLink, useRouter } from 'vue-router'

import { useAuth } from '../api/auth'
import { useText } from '../i18n'

const auth = useAuth()
const router = useRouter()
const { t } = useText()

// The secret is shown once. It lives here until the code confirmed it and is
// dropped after that.
const signup = ref<SignupResult | null>(null)

async function confirmed(): Promise<void> {
  signup.value = null
  await auth.refresh()
  if (auth.state.signedIn) {
    await router.push({ name: 'dashboard' })
  }
}
</script>

<template>
  <GovuePage
    v-if="!auth.state.registrationOpen && !signup"
    width="reading"
    :title="t('auth.signupClosedTitle')"
    :lead="t('auth.signupClosed')"
  >
    <p class="text-sm">
      <RouterLink :to="{ name: 'login' }">{{ t('auth.loginLink') }}</RouterLink>
    </p>
  </GovuePage>

  <GovuePage
    v-else-if="signup"
    width="reading"
    :title="t('auth.enrolTitle')"
    :lead="t('auth.enrolLead')"
  >
    <GovueTotpEnrolment
      :client="auth.client"
      :login="signup.login"
      :enrolment="signup.enrolment"
      @confirmed="confirmed"
    />
  </GovuePage>

  <GovuePage v-else width="reading" :title="t('auth.signupTitle')" :lead="t('auth.signupLead')">
    <GovueSignupForm
      :client="auth.client"
      @signed-up="(result: SignupResult) => (signup = result)"
    />
    <p class="mt-4 text-sm">
      <RouterLink :to="{ name: 'login' }">{{ t('auth.loginLink') }}</RouterLink>
    </p>
  </GovuePage>
</template>
