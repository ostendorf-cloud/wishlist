<script setup lang="ts">
// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

import { GovueButton, GovueLoginForm, GovuePage } from '@ostendorf-cloud/govue'
import { RouterLink, useRouter } from 'vue-router'

import { oidcLoginPath, useAuth } from '../api/auth'
import { useText } from '../i18n'
import { leaveTo } from '../navigate'
import { useOidcLanding } from '../oidcLanding'

const auth = useAuth()
const router = useRouter()
const { t } = useText()
useOidcLanding()

// The cookie is set by the server. The page asks who it is now, which also
// brings the CSRF token of the new session.
async function signedIn(): Promise<void> {
  await auth.refresh()
  if (auth.state.signedIn) {
    await router.push({ name: 'dashboard' })
  }
}
</script>

<template>
  <GovuePage width="reading" :title="t('auth.loginTitle')" :lead="t('auth.loginLead')">
    <GovueLoginForm :client="auth.client" @success="signedIn" />
    <!-- A page navigation: the server answers 303 to the provider, which sends
         the browser back to the callback and on to the dashboard. -->
    <GovueButton v-if="auth.state.oidcEnabled" class="mt-4" block @click="leaveTo(oidcLoginPath)">
      {{ t('auth.oidcSignIn') }}
    </GovueButton>
    <p v-if="auth.state.registrationOpen" class="mt-4 text-sm">
      <RouterLink :to="{ name: 'signup' }">{{ t('auth.signupLink') }}</RouterLink>
    </p>
  </GovuePage>
</template>
