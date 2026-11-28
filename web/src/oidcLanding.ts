// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

import { useToasts } from '@ostendorf-cloud/govue'
import { onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'

import { useText } from './i18n'

/**
 * Where the server sends the browser after the identity provider
 * (internal/auth/oidc.go): `/login?error=oidc` for a sign in that failed, and
 * `/lists?oidc=linked` or `/lists?oidc=link-failed` for a link. The page says
 * what happened once and takes the marker out of the address, so a reload does
 * not say it again. The server gives one answer for every reason, so there is
 * one text per outcome.
 */
export function useOidcLanding(): void {
  const route = useRoute()
  const router = useRouter()
  const { notify } = useToasts()
  const { t } = useText()

  onMounted(() => {
    const { error, oidc, ...rest } = route.query
    if (error === 'oidc') {
      notify({
        kind: 'error',
        title: t('auth.oidcFailed'),
        message: t('auth.oidcFailedText'),
      })
    } else if (oidc === 'linked') {
      notify({
        kind: 'success',
        title: t('auth.oidcLinked'),
        message: t('auth.oidcLinkedText'),
      })
    } else if (oidc === 'link-failed') {
      notify({
        kind: 'error',
        title: t('auth.oidcLinkFailed'),
        message: t('auth.oidcLinkFailedText'),
      })
    } else {
      return
    }
    void router.replace({ query: rest })
  })
}
