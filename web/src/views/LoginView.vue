<script setup lang="ts">
// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

import { GovueButton, GovueLoginForm, GovuePage } from '@ostendorf-cloud/govue'
import { RouterLink, useRouter } from 'vue-router'

import { oidcLoginPath, useAuth } from '../api/auth'
import { messages } from '../messages'
import { leaveTo } from '../navigate'
import { useOidcLanding } from '../oidcLanding'

const auth = useAuth()
const router = useRouter()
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
  <GovuePage width="reading" :title="messages.auth.loginTitle" :lead="messages.auth.loginLead">
    <GovueLoginForm :client="auth.client" @success="signedIn" />
    <!-- A page navigation: the server answers 303 to the provider, which sends
         the browser back to the callback and on to the dashboard. -->
    <GovueButton v-if="auth.state.oidcEnabled" class="mt-4" block @click="leaveTo(oidcLoginPath)">
      {{ messages.auth.oidcSignIn }}
    </GovueButton>
    <p v-if="auth.state.registrationOpen" class="mt-4 text-sm">
      <RouterLink :to="{ name: 'signup' }">{{ messages.auth.signupLink }}</RouterLink>
    </p>
  </GovuePage>
</template>
