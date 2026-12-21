<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
import { MessageSquareWarning, Plus } from '@lucide/vue'

const { t, locale } = useI18n()
const localePath = useLocalePath()
const route = useRoute()
const notify = useNotify()

const id = computed(() => String(route.params.id))
const { data, status, error, refetch } = useList(() => id.value)
useHead({ title: () => data.value?.list.title ?? t('nav.lists') })

const { data: comments } = useListComments(() => id.value)
const commentsByWish = computed(() => {
  const byWish = new Map<string, Schemas['Comment'][]>()
  for (const comment of comments.value?.items ?? []) {
    byWish.set(comment.wish_id, [...(byWish.get(comment.wish_id) ?? []), comment])
  }
  return byWish
})

const lists = useListMutations()
const wishes = useWishMutations()
const commentMutations = useCommentMutations()
const showArchived = ref(false)
const deleteOpen = ref(false)

const visible = computed(() =>
  (data.value?.wishes ?? []).filter((wish) => showArchived.value || !wish.archived),
)
const hasArchived = computed(() => (data.value?.wishes ?? []).some((wish) => wish.archived))

async function setListArchived(archived: boolean) {
  try {
    await lists.update.mutateAsync({ id: id.value, body: { archived } })
    notify.success(archived ? t('list.archived') : t('list.unarchived'))
  } catch (e) {
    notify.failure(e)
  }
}
async function removeList() {
  try {
    await lists.remove.mutateAsync(id.value)
    notify.success(t('list.deleted'))
    await navigateTo(localePath('/'))
  } catch (e) {
    notify.failure(e)
  }
}
async function setWishArchived(wishId: string, archived: boolean) {
  try {
    await wishes.update.mutateAsync({ id: wishId, body: { archived } })
    notify.success(archived ? t('wish.archived') : t('wish.unarchived'))
  } catch (e) {
    notify.failure(e)
  }
}
async function removeWish(wishId: string) {
  try {
    await wishes.remove.mutateAsync(wishId)
    notify.success(t('wish.deleted'))
  } catch (e) {
    notify.failure(e)
  }
}
async function answer(commentId: string, body: string): Promise<boolean> {
  try {
    await commentMutations.answerComment.mutateAsync({ commentId, body })
    notify.success(t('comments.answeredToast'))
    return true
  } catch (e) {
    notify.failure(e)
    return false
  }
}
async function removeComment(commentId: string) {
  try {
    await commentMutations.deleteComment.mutateAsync(commentId)
    notify.success(t('comments.deletedToast'))
  } catch (e) {
    notify.failure(e)
  }
}
</script>

<template>
  <PageState :status="status" :error="error" @retry="refetch()">
    <section v-if="data" class="flex flex-col gap-6">
      <div class="flex flex-col gap-2">
        <h1 tabindex="-1" class="text-2xl font-semibold outline-none">{{ data.list.title }}</h1>
        <p v-if="data.list.occasion || data.list.event_date" class="text-muted-foreground">
          {{
            [data.list.occasion, data.list.event_date ? formatDate(data.list.event_date, locale) : '']
              .filter(Boolean)
              .join(' · ')
          }}
        </p>
        <p v-if="data.list.greeting" class="whitespace-pre-line">{{ data.list.greeting }}</p>
        <div class="flex flex-wrap items-center gap-2">
          <UiBadge v-if="data.list.archived" variant="outline">{{ t('list.archivedBadge') }}</UiBadge>
          <span v-if="!data.list.reserve_open" class="text-sm text-muted-foreground">{{
            t('list.guestsClosed')
          }}</span>
        </div>
        <div class="flex flex-wrap gap-2">
          <UiButton as-child variant="outline" size="sm" class="min-h-11 md:min-h-8">
            <NuxtLink :to="localePath(`/lists/${data.list.id}/edit`)">{{ t('list.editList') }}</NuxtLink>
          </UiButton>
          <UiButton
            variant="outline"
            size="sm"
            class="min-h-11 md:min-h-8"
            @click="setListArchived(!data.list.archived)"
          >
            {{ data.list.archived ? t('list.unarchiveList') : t('list.archiveList') }}
          </UiButton>
          <UiButton
            variant="outline"
            size="sm"
            class="min-h-11 text-destructive md:min-h-8"
            @click="deleteOpen = true"
          >
            {{ t('list.deleteList') }}
          </UiButton>
        </div>
      </div>

      <SharePanel :list="data.list" />

      <UiAlert v-if="comments?.truncated" role="status">
        <MessageSquareWarning aria-hidden="true" />
        <UiAlertDescription>{{ t('comments.truncated') }}</UiAlertDescription>
      </UiAlert>

      <div class="flex flex-col gap-3">
        <div class="flex flex-wrap items-center justify-between gap-3">
          <h2 class="text-xl font-semibold">{{ t('list.wishesHeading') }}</h2>
          <UiButton as-child class="min-h-11 md:min-h-9">
            <NuxtLink :to="localePath(`/lists/${data.list.id}/wishes/new`)"
              ><Plus aria-hidden="true" />{{ t('list.addWish') }}</NuxtLink
            >
          </UiButton>
        </div>
        <div v-if="hasArchived" class="flex items-center gap-2">
          <UiCheckbox id="show-archived-wishes" v-model="showArchived" />
          <UiLabel for="show-archived-wishes">{{ t('list.showArchived') }}</UiLabel>
        </div>
        <div v-if="visible.length === 0" class="rounded-lg border border-dashed p-6">
          <h3 class="text-lg font-semibold">{{ t('list.emptyTitle') }}</h3>
          <p class="text-muted-foreground">{{ t('list.emptyText') }}</p>
        </div>
        <ul v-else class="flex flex-col gap-3">
          <li v-for="wish in visible" :key="wish.id">
            <WishItem
              :wish="wish"
              :busy="
                wishes.update.isLoading.value ||
                wishes.remove.isLoading.value ||
                commentMutations.answerComment.isLoading.value ||
                commentMutations.deleteComment.isLoading.value
              "
              :comments="commentsByWish.get(wish.id) ?? []"
              :send-answer="answer"
              @remove-comment="removeComment"
              @archive="setWishArchived(wish.id, true)"
              @unarchive="setWishArchived(wish.id, false)"
              @remove="removeWish(wish.id)"
            />
          </li>
        </ul>
      </div>

      <ConfirmDialog
        v-model:open="deleteOpen"
        :title="t('list.deleteTitle')"
        :description="t('list.deleteText')"
        :confirm-label="t('common.delete')"
        :cancel-label="t('common.cancel')"
        @confirm="removeList"
      />
    </section>
  </PageState>
</template>
