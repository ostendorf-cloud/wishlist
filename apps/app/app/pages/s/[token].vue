<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
import { ApiError } from '@wishlist/api-client'

// The page of a guest, behind the secret token in the link. It needs no account.
definePageMeta({ layout: 'blank' })
const { t, locale } = useI18n()
const route = useRoute()
const notify = useNotify()

const token = computed(() => String(route.params.token))
const { data, status, error, refetch } = useSharedList(() => token.value)
useHead({ title: () => data.value?.title ?? t('guest.notFoundTitle') })

const gone = computed(() => error.value instanceof ApiError && error.value.code === 'not_found')
const { reserve, release, pledge, withdraw, comment, removeComment } = useGuestMutations(() => token.value)
const busy = computed(
  () =>
    reserve.isLoading.value ||
    release.isLoading.value ||
    pledge.isLoading.value ||
    withdraw.isLoading.value ||
    comment.isLoading.value ||
    removeComment.isLoading.value,
)
// The field errors of the last comment that failed, with the wish it was for.
const commentFailure = ref<{ wishId: string; failure: Failure } | null>(null)

async function take(wishId: string, quantity: number, name: string) {
  try {
    await reserve.mutateAsync({ wishId, quantity, name })
    notify.success(t('guest.reservedToast'))
  } catch (e) {
    notify.failure(e)
  }
}
async function giveBack(wishId: string) {
  try {
    await release.mutateAsync(wishId)
    notify.success(t('guest.releasedToast'))
  } catch (e) {
    notify.failure(e)
  }
}
async function sendComment(wishId: string, body: string, name: string): Promise<boolean> {
  commentFailure.value = null
  try {
    await comment.mutateAsync({ wishId, body, name })
    notify.success(t('guest.comments.sentToast'))
    return true
  } catch (e) {
    const failure = describeFailure(e)
    if (failure.code === 'validation_failed') commentFailure.value = { wishId, failure }
    else notify.failure(e)
    return false
  }
}
async function deleteComment(wishId: string, commentId: string) {
  try {
    await removeComment.mutateAsync({ wishId, commentId })
    notify.success(t('guest.comments.deletedToast'))
  } catch (e) {
    notify.failure(e)
  }
}
async function chipIn(wishId: string, amountCents: number, name: string) {
  try {
    await pledge.mutateAsync({ wishId, amountCents, name })
    notify.success(t('guest.pledgeToast'))
  } catch (e) {
    notify.failure(e)
  }
}
async function takeBack(wishId: string) {
  try {
    await withdraw.mutateAsync(wishId)
    notify.success(t('guest.withdrawnToast'))
  } catch (e) {
    notify.failure(e)
  }
}
</script>

<template>
  <section v-if="gone" class="flex flex-col gap-3">
    <h1 tabindex="-1" class="text-2xl font-semibold outline-none">{{ t('guest.notFoundTitle') }}</h1>
    <p class="text-muted-foreground">{{ t('guest.notFound') }}</p>
  </section>
  <PageState v-else :status="status" :error="error" @retry="refetch()">
    <section v-if="data" class="flex flex-col gap-6">
      <div class="flex flex-col gap-2">
        <h1 tabindex="-1" class="text-2xl font-semibold outline-none">{{ data.title }}</h1>
        <p v-if="data.occasion || data.event_date" class="text-muted-foreground">
          {{
            [data.occasion, data.event_date ? formatDate(data.event_date, locale) : '']
              .filter(Boolean)
              .join(' · ')
          }}
        </p>
        <p v-if="data.greeting" class="whitespace-pre-line">{{ data.greeting }}</p>
        <UiAlert v-if="!data.reserve_open" role="status">
          <UiAlertDescription>{{ t('guest.closed') }}</UiAlertDescription>
        </UiAlert>
      </div>
      <div class="flex flex-col gap-3">
        <h2 class="text-xl font-semibold">{{ t('guest.wishesHeading') }}</h2>
        <div v-if="data.wishes.length === 0" class="rounded-lg border border-dashed p-6">
          <h3 class="text-lg font-semibold">{{ t('guest.emptyTitle') }}</h3>
          <p class="text-muted-foreground">{{ t('guest.emptyText') }}</p>
        </div>
        <ul v-else class="flex flex-col gap-3">
          <li v-for="wish in data.wishes" :key="wish.id">
            <SharedWishItem
              :wish="wish"
              :open="data.reserve_open"
              :busy="busy"
              :token="token"
              :comment-failure="commentFailure?.wishId === wish.id ? commentFailure.failure : null"
              :send-comment="(body, name) => sendComment(wish.id, body, name)"
              @reserve="(quantity, name) => take(wish.id, quantity, name)"
              @release="giveBack(wish.id)"
              @remove-comment="(id) => deleteComment(wish.id, id)"
              @pledge="(amountCents, name) => chipIn(wish.id, amountCents, name)"
              @withdraw="takeBack(wish.id)"
            />
          </li>
        </ul>
      </div>
    </section>
  </PageState>
</template>
