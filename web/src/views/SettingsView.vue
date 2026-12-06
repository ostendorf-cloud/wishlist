<script setup lang="ts">
// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

// The settings page: the MCP access of the owner's account. govue's
// GovueMcpAccess is the screen (endpoint, tools, token list, mint form, the
// secret once, the client blocks). It makes no request, so this view owns the
// calls and maps their errors. The secret lives in `secret` and nowhere else:
// no storage, no URL, no router state. It is dropped when the owner is done,
// when the page is left, and it is never read from the server again.
import {
  GovueBadge,
  GovueButton,
  GovueConfirmDialog,
  GovueErrorState,
  GovuePage,
  GovueSkeleton,
  isApiError,
  ErrorCode,
  useToasts,
  GovueMcpAccess,
  type McpBusy,
  type McpMint,
  type McpProblem,
  type McpScope,
  type McpToken,
  type McpTool,
} from '@ostendorf-cloud/govue'
import { computed, onMounted, onUnmounted, ref } from 'vue'

import { useOwnerApi } from '../api/owner'
import type { McpScopeName, McpTokenInfo } from '../api/types'
import { describeError, type Problem } from '../format'
import { useText } from '../i18n'

/** The most tokens an owner holds that are not revoked, expired ones included (the server's limit). */
const MAX_TOKENS = 10
/** The lifetimes a token can get, in days. The form starts on the middle one, 90. */
const LIFETIMES = [30, 90, 365] as const
const TOOLS = ['list_wishlists', 'list_items', 'add_item', 'change_item', 'remove_item'] as const
const SCOPES = ['read', 'write'] as const satisfies readonly McpScopeName[]

const api = useOwnerApi()
const { notify } = useToasts()
const { t, locale } = useText()

const tokens = ref<McpTokenInfo[]>([])
const loading = ref(true)
const problem = ref<Problem | null>(null)

async function load(): Promise<void> {
  loading.value = true
  problem.value = null
  try {
    tokens.value = (await api.mcpTokens()).tokens
  } catch (error) {
    problem.value = describeError(error)
  } finally {
    loading.value = false
  }
}

/** How often the page checks whether a listed token has expired since it was loaded. */
const CLOCK_MS = 30_000
const now = ref(Date.now())
let clock: ReturnType<typeof setInterval> | undefined

onMounted(() => {
  void load()
  clock = setInterval(() => {
    now.value = Date.now()
  }, CLOCK_MS)
})
onUnmounted(() => clearInterval(clock))

/** The server's flag, or an expiry that has passed while the page was open. */
function isExpired(token: McpTokenInfo): boolean {
  return token.expired || Date.parse(token.expires_at) <= now.value
}

// What the card shows. A token that is expired is listed apart, with its
// own revoke, because the card offers no revoke for it and the server still counts it.
const activeTokens = computed<McpToken[]>(() =>
  tokens.value
    .filter((token) => !isExpired(token))
    .map((token) => ({
      id: String(token.id),
      name: token.name,
      scope: token.scope,
      created: token.created_at,
      expires: token.expires_at,
    })),
)
const expiredTokens = computed(() => tokens.value.filter(isExpired))
// The server counts every token that is not revoked, an expired one included, and the
// list holds exactly those. The card makes no count of its own, so the view says when
// the form gives way to the limit text.
const limitReached = computed(() => tokens.value.length >= MAX_TOKENS)

const endpoint = computed(() => `${window.location.origin}/mcp`)

const tools = computed<McpTool[]>(() =>
  TOOLS.map((name) => ({ name, description: t(`settings.tools.${name}`) })),
)
const scopes = computed<McpScope[]>(() =>
  SCOPES.map((name) => ({
    name,
    label: t(`settings.scopes.${name}.label`),
    description: t(`settings.scopes.${name}.description`),
  })),
)

const busy = ref<McpBusy | undefined>(undefined)
const cardProblem = ref<McpProblem | undefined>(undefined)
/** The reason key the server gave for a refused mint, shown in the owner's words. */
const reason = ref<'token_limit' | ''>('')
/** The one time secret. It is set by a mint and dropped on `secret-hidden`. */
const secret = ref('')

function isScope(value: string): value is McpScopeName {
  return (SCOPES as readonly string[]).includes(value)
}

function problemOf(error: unknown): McpProblem {
  return isApiError(error) && error.code === ErrorCode.tooManyRequests ? 'rateLimited' : 'failed'
}

async function mint(request: McpMint): Promise<void> {
  if (!isScope(request.scope)) {
    return
  }
  busy.value = 'mint'
  cardProblem.value = undefined
  reason.value = ''
  try {
    const created = await api.mintMcpToken({
      name: request.name,
      scope: request.scope,
      expires_in_days: request.lifetime,
    })
    secret.value = created.secret
    notify({ kind: 'success', title: t('settings.minted') })
    await refreshTokens()
  } catch (error) {
    if (
      isApiError(error) &&
      error.code === ErrorCode.conflict &&
      error.details.reason === 'token_limit'
    ) {
      reason.value = 'token_limit'
      // The list the owner sees may be out of date: the limit is the server's count.
      await refreshTokens()
    } else {
      cardProblem.value = problemOf(error)
    }
  } finally {
    busy.value = undefined
  }
}

/** Reads the list again without the skeleton, so the page does not jump. */
async function refreshTokens(): Promise<void> {
  try {
    tokens.value = (await api.mcpTokens()).tokens
  } catch (error) {
    notifyFailure(error)
  }
}

/** Revokes one token and reads the list again. It throws for every failure but a token that is gone. */
async function revokeToken(id: number): Promise<void> {
  try {
    await api.revokeMcpToken(id)
  } catch (error) {
    // A token that is gone is what the owner wanted: only the list is stale.
    if (!(isApiError(error) && error.code === ErrorCode.notFound)) {
      throw error
    }
  }
  notify({ kind: 'success', title: t('settings.revoked') })
  await refreshTokens()
}

/** The card's own question was confirmed. */
async function revokeFromCard(id: string): Promise<void> {
  busy.value = 'revoke'
  cardProblem.value = undefined
  reason.value = ''
  try {
    await revokeToken(Number(id))
  } catch (error) {
    cardProblem.value = problemOf(error)
  } finally {
    busy.value = undefined
  }
}

function notifyFailure(error: unknown): void {
  notify({
    kind: 'error',
    title: t('errors.actionFailed'),
    message: t(describeError(error).messageKey),
  })
}

// An expired token is revoked through a question of this view.
const toRevoke = ref<McpTokenInfo | null>(null)
const asking = computed({
  get: () => toRevoke.value !== null,
  set: (open: boolean) => {
    if (!open) {
      toRevoke.value = null
    }
  },
})
const working = ref(false)

async function confirmRevoke(): Promise<void> {
  const token = toRevoke.value
  if (!token) {
    return
  }
  working.value = true
  try {
    await revokeToken(token.id)
  } catch (error) {
    notifyFailure(error)
  } finally {
    working.value = false
    toRevoke.value = null
  }
}

function formatDay(value: string): string {
  const date = new Date(value)
  if (Number.isNaN(date.getTime())) {
    return value
  }
  return new Intl.DateTimeFormat(locale.value, { dateStyle: 'medium' }).format(date)
}
</script>

<template>
  <GovuePage width="shell" :title="t('settings.title')" :lead="t('settings.lead')">
    <div
      v-if="loading && tokens.length === 0 && !problem"
      role="status"
      :aria-label="t('common.loading')"
    >
      <GovueSkeleton :lines="4" />
    </div>

    <GovueErrorState
      v-else-if="problem"
      :title="t(problem.titleKey)"
      :message="t(problem.messageKey)"
      :request-id="problem.requestId"
      :retry-label="t('common.retry')"
      @retry="load"
    />

    <template v-else>
      <div
        v-if="reason"
        role="alert"
        class="flex flex-col gap-1 rounded-md border border-border-strong bg-surface p-4"
      >
        <p class="text-base font-semibold text-text">{{ t('settings.reasonTitle') }}</p>
        <p class="text-base text-text">{{ t(`settings.reasons.${reason}`, { n: MAX_TOKENS }) }}</p>
      </div>

      <GovueMcpAccess
        :endpoint="endpoint"
        :tools="tools"
        :scopes="scopes"
        :tokens="activeTokens"
        :max-tokens="MAX_TOKENS"
        :limit-reached="limitReached"
        :lifetimes="LIFETIMES"
        :secret="secret"
        :busy="busy"
        :problem="cardProblem"
        @mint="mint"
        @revoke="revokeFromCard"
        @secret-hidden="secret = ''"
      />

      <section
        v-if="expiredTokens.length > 0"
        class="flex flex-col gap-3"
        aria-labelledby="expired-tokens"
      >
        <h2 id="expired-tokens" class="text-lg font-semibold text-text">
          {{ t('settings.expiredTitle') }}
        </h2>
        <p class="text-base text-text-muted">{{ t('settings.expiredText', { n: MAX_TOKENS }) }}</p>
        <ul class="flex flex-col divide-y divide-border">
          <li
            v-for="token in expiredTokens"
            :key="token.id"
            class="flex flex-wrap items-center justify-between gap-3 py-2"
          >
            <div class="flex min-w-0 flex-col gap-0.5">
              <span class="text-base font-medium text-text">{{ token.name }}</span>
              <span class="text-sm text-text-muted">
                {{ t(`settings.scopes.${token.scope}.label`) }}.
                {{ t('settings.expiredOn', { date: formatDay(token.expires_at) }) }}.
              </span>
            </div>
            <div class="flex items-center gap-3">
              <GovueBadge kind="warning">{{ t('settings.expiredBadge') }}</GovueBadge>
              <GovueButton
                variant="secondary"
                :aria-label="t('settings.revokeFor', { name: token.name })"
                @click="toRevoke = token"
              >
                {{ t('settings.revoke') }}
              </GovueButton>
            </div>
          </li>
        </ul>
      </section>
    </template>

    <GovueConfirmDialog
      v-model:open="asking"
      :title="t('settings.revokeTitle')"
      :message="t('settings.revokeText')"
      :subject="toRevoke?.name ?? ''"
      :confirm-label="t('settings.revokeConfirm')"
      :cancel-label="t('common.cancel')"
      :loading="working"
      @confirm="confirmRevoke"
    />
  </GovuePage>
</template>
