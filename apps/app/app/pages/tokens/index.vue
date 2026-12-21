<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
const { t, locale } = useI18n()
const notify = useNotify()
useHead({ title: () => t('tokens.title') })

const tokens = useApiTokens()
const refusals = useMcpRefusals()
const { create, revoke } = useTokenMutations()

const name = ref('')
const scope = ref<Schemas['ApiTokenScope']>('read')
const failure = ref<Failure | null>(null)
const created = ref<Schemas['ApiTokenCreated'] | null>(null)
const revoking = ref<Schemas['ApiToken'] | null>(null)
const revokeOpen = computed({
  get: () => revoking.value !== null,
  set: (open: boolean) => {
    if (!open) revoking.value = null
  },
})

const scopeOptions = computed(() => [
  { value: 'read', label: t('tokens.scope.read') },
  { value: 'write', label: t('tokens.scope.write') },
])
const scopeKeys: Record<string, string> = {
  read: messageKey('tokens.scope.read'),
  write: messageKey('tokens.scope.write'),
}
const reasonKeys: Record<string, string> = {
  scope: messageKey('tokens.reason.scope'),
  not_found: messageKey('tokens.reason.not_found'),
  invalid_input: messageKey('tokens.reason.invalid_input'),
  limit: messageKey('tokens.reason.limit'),
}

const scopeText = (value: string) => t(scopeKeys[value] ?? messageKey('tokens.scope.read'))
const reasonText = (value: string) => t(reasonKeys[value] ?? messageKey('tokens.reason.unknown'))

async function submit() {
  failure.value = null
  try {
    created.value = await create.mutateAsync({ name: name.value.trim(), scope: scope.value })
    name.value = ''
  } catch (error) {
    failure.value = describeFailure(error)
  }
}
async function confirmRevoke() {
  const token = revoking.value
  if (!token) return
  try {
    await revoke.mutateAsync(token.id)
    notify.success(t('tokens.revoked'))
  } catch (error) {
    notify.failure(error)
  }
}
</script>

<template>
  <section class="flex flex-col gap-8">
    <div>
      <h1 tabindex="-1" class="text-2xl font-semibold outline-none">{{ t('tokens.title') }}</h1>
      <p class="text-muted-foreground">{{ t('tokens.lead') }}</p>
    </div>

    <NewTokenPanel v-if="created" :token="created" @done="created = null" />

    <form class="flex max-w-xl flex-col gap-5" novalidate @submit.prevent="submit">
      <h2 class="text-lg font-semibold">{{ t('tokens.createHeading') }}</h2>
      <UiAlert v-if="failure" variant="destructive" role="alert">
        <UiAlertDescription>{{ t(failure.messageKey) }}</UiAlertDescription>
      </UiAlert>
      <TextField
        v-model="name"
        :label="t('tokens.nameLabel')"
        :hint="t('tokens.nameHint')"
        :maxlength="60"
        required
        :error="failure?.fields.name"
      />
      <SelectField
        v-model="scope"
        :label="t('tokens.scopeLabel')"
        :hint="t('tokens.scopeHint')"
        :options="scopeOptions"
        required
        :error="failure?.fields.scope"
      />
      <div>
        <UiButton type="submit" :disabled="create.isLoading.value" class="min-h-11 md:min-h-9">
          {{ create.isLoading.value ? t('common.saving') : t('tokens.create') }}
        </UiButton>
      </div>
    </form>

    <section class="flex flex-col gap-3" aria-labelledby="tokens-list">
      <h2 id="tokens-list" class="text-lg font-semibold">{{ t('tokens.listHeading') }}</h2>
      <PageState
        :status="tokens.status.value"
        :error="tokens.error.value"
        :empty="(tokens.data.value ?? []).length === 0"
        :empty-title="t('tokens.emptyTitle')"
        :empty-text="t('tokens.emptyText')"
        @retry="tokens.refetch()"
      >
        <ul class="flex flex-col gap-3">
          <li v-for="token in tokens.data.value" :key="token.id">
            <UiCard>
              <UiCardHeader>
                <UiCardTitle class="text-base">{{ token.name }}</UiCardTitle>
                <UiCardDescription>
                  {{ scopeText(token.scope) }}
                </UiCardDescription>
              </UiCardHeader>
              <UiCardContent class="flex flex-wrap items-center justify-between gap-3 text-sm">
                <p class="text-muted-foreground">
                  {{ t('tokens.createdAt', { date: formatDateTime(token.created_at, locale) }) }}
                  ·
                  {{
                    token.last_used_at
                      ? t('tokens.lastUsed', { date: formatDateTime(token.last_used_at, locale) })
                      : t('tokens.neverUsed')
                  }}
                </p>
                <UiButton
                  variant="outline"
                  size="sm"
                  class="min-h-11 text-destructive md:min-h-8"
                  :aria-label="t('wish.forWish', { action: t('tokens.revoke'), title: token.name })"
                  @click="revoking = token"
                >
                  {{ t('tokens.revoke') }}
                </UiButton>
              </UiCardContent>
            </UiCard>
          </li>
        </ul>
      </PageState>
    </section>

    <section class="flex flex-col gap-3" aria-labelledby="tokens-refused">
      <div>
        <h2 id="tokens-refused" class="text-lg font-semibold">{{ t('tokens.refusedHeading') }}</h2>
        <p class="text-sm text-muted-foreground">{{ t('tokens.refusedText') }}</p>
      </div>
      <PageState
        :status="refusals.status.value"
        :error="refusals.error.value"
        :empty="(refusals.data.value ?? []).length === 0"
        :empty-title="t('tokens.refusedEmptyTitle')"
        :empty-text="t('tokens.refusedEmptyText')"
        @retry="refusals.refetch()"
      >
        <ul class="flex flex-col gap-2">
          <li
            v-for="item in refusals.data.value"
            :key="item.id"
            class="flex flex-col gap-1 rounded-lg border bg-card p-3 text-sm"
          >
            <p>
              <span class="font-mono">{{ item.tool }}</span>
              {{ t('tokens.refusedWith', { name: item.token_name }) }}
            </p>
            <p class="text-muted-foreground">
              {{ reasonText(item.reason) }}
              ·
              {{ formatDateTime(item.created_at, locale) }}
            </p>
          </li>
        </ul>
      </PageState>
    </section>

    <ConfirmDialog
      v-model:open="revokeOpen"
      :title="t('tokens.revokeTitle')"
      :description="t('tokens.revokeText', { name: revoking?.name ?? '' })"
      :confirm-label="t('tokens.revoke')"
      :cancel-label="t('common.cancel')"
      :busy="revoke.isLoading.value"
      @confirm="confirmRevoke"
    />
  </section>
</template>
