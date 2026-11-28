<script setup lang="ts">
// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

import { GovueButton, useToasts } from '@ostendorf-cloud/govue'
import { useRouter } from 'vue-router'

import { useAuth } from '../api/auth'
import { useText } from '../i18n'
import { isWebAddress, leaveTo } from '../navigate'

const auth = useAuth()
const router = useRouter()
const { notify } = useToasts()
const { t } = useText()

async function signOut(): Promise<void> {
  let providerPage = ''
  try {
    providerPage = (await auth.signOut()) ?? ''
  } catch {
    // The server may still hold the session: say so instead of pretending.
    notify({
      kind: 'error',
      title: t('auth.signOutFailed'),
      message: t('auth.signOutFailedText'),
    })
    return
  }
  // The provider ends its own session and sends the browser back to /login.
  if (isWebAddress(providerPage)) {
    leaveTo(providerPage)
    return
  }
  await router.push({ name: 'login' })
}
</script>

<template>
  <GovueButton v-if="auth.state.signedIn" variant="quiet" @click="signOut">
    {{ t('auth.signOut') }}
  </GovueButton>
</template>
