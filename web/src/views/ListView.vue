<script setup lang="ts">
// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

import {
  GovueBadge,
  GovueButton,
  GovueCard,
  GovueCheckbox,
  GovueConfirmDialog,
  GovueDialog,
  GovueEmptyState,
  GovueErrorState,
  GovueField,
  GovueInput,
  GovuePage,
  GovueSelect,
  GovueSkeleton,
  useToasts,
} from '@ostendorf-cloud/govue'
import { computed, onMounted, ref, watch } from 'vue'
import { useRouter } from 'vue-router'

import { useOwnerApi } from '../api/owner'
import { ownerPictureUrl } from '../api/pictures'
import type { Direction, List, Wish } from '../api/types'
import WishComments from '../components/WishComments.vue'
import WishPicture from '../components/WishPicture.vue'
import { describeError, formatDate, formatPrice, type Problem } from '../format'
import { useText, type MessageKey } from '../i18n'

const props = defineProps<{ id: string }>()

const api = useOwnerApi()
const router = useRouter()
const { notify } = useToasts()
const { t, locale } = useText()

const listId = computed(() => Number(props.id))
const list = ref<List | null>(null)
const wishes = ref<Wish[]>([])
const showArchived = ref(false)
const loading = ref(true)
const problem = ref<Problem | null>(null)

async function load(): Promise<void> {
  loading.value = true
  problem.value = null
  try {
    const detail = await api.list(listId.value, { archived: showArchived.value })
    list.value = detail.list
    wishes.value = detail.wishes
  } catch (error) {
    problem.value = describeError(error)
  } finally {
    loading.value = false
  }
}

onMounted(load)
watch([showArchived, listId], load)

/** Tells the owner that an action failed, in the words of the error's code. */
function notifyFailure(error: unknown): void {
  notify({
    kind: 'error',
    title: t('errors.actionFailed'),
    message: t(describeError(error).messageKey),
  })
}

/** Runs one action, tells the owner how it went and reports success. */
async function act(action: () => Promise<unknown>, done: MessageKey): Promise<boolean> {
  try {
    await action()
  } catch (error) {
    notifyFailure(error)
    return false
  }
  notify({ kind: 'success', title: t(done) })
  return true
}

async function toggleListArchive(): Promise<void> {
  if (!list.value) {
    return
  }
  const archived = !list.value.archived
  if (
    await act(
      () => api.archiveList(listId.value, archived),
      archived ? 'list.archived' : 'list.unarchived',
    )
  ) {
    await load()
  }
}

const confirmingList = ref(false)
const working = ref(false)

// The guest link. The token is the owner's own data: only the owner API sends it.
const shareUrl = computed(() =>
  list.value?.share_token ? `${window.location.origin}/s/${list.value.share_token}` : '',
)

/** Creates the guest link, or replaces it: the old link stops working at once. */
async function shareList(): Promise<void> {
  if (!list.value) {
    return
  }
  const rotating = list.value.shared
  working.value = true
  try {
    list.value = await api.shareList(listId.value)
    notify({
      kind: 'success',
      title: t(rotating ? 'list.shareRotated' : 'list.shareCreated'),
    })
  } catch (error) {
    notifyFailure(error)
  } finally {
    working.value = false
  }
}

async function unshareList(): Promise<void> {
  working.value = true
  const ok = await act(() => api.unshareList(listId.value), 'list.shareRevoked')
  working.value = false
  if (ok) {
    await load()
  }
}

async function copyShareUrl(): Promise<void> {
  try {
    await navigator.clipboard.writeText(shareUrl.value)
    notify({ kind: 'success', title: t('list.shareCopied') })
  } catch {
    notify({ kind: 'error', title: t('list.shareCopyFailed') })
  }
}

async function deleteList(): Promise<void> {
  working.value = true
  const ok = await act(() => api.deleteList(listId.value), 'list.deleted')
  working.value = false
  confirmingList.value = false
  if (ok) {
    await router.push({ name: 'dashboard' })
  }
}

const wishToDelete = ref<Wish | null>(null)
const confirmingWish = computed({
  get: () => wishToDelete.value !== null,
  set: (open: boolean) => {
    if (!open) {
      wishToDelete.value = null
    }
  },
})

async function deleteWish(): Promise<void> {
  const wish = wishToDelete.value
  if (!wish) {
    return
  }
  working.value = true
  const ok = await act(() => api.deleteWish(wish.id), 'wish.deleted')
  working.value = false
  wishToDelete.value = null
  if (ok) {
    await load()
  }
}

async function toggleWishArchive(wish: Wish): Promise<void> {
  const archived = !wish.archived
  if (
    await act(
      () => api.archiveWish(wish.id, archived),
      archived ? 'wish.archived' : 'wish.unarchived',
    )
  ) {
    await load()
  }
}

async function move(wish: Wish, direction: Direction): Promise<void> {
  try {
    await api.moveWish(wish.id, direction)
    await load()
  } catch (error) {
    notifyFailure(error)
  }
}

/** A wish moves among its own kind: live ones among live ones. */
function canMove(index: number, direction: Direction): boolean {
  const neighbour = wishes.value[index + (direction === 'up' ? -1 : 1)]
  return neighbour !== undefined && neighbour.archived === wishes.value[index]?.archived
}

// Moving a wish to another list.
const wishToMove = ref<Wish | null>(null)
const otherLists = ref<List[]>([])
const target = ref('')
const moveOpen = computed({
  get: () => wishToMove.value !== null,
  set: (open: boolean) => {
    if (!open) {
      wishToMove.value = null
    }
  },
})
const targetOptions = computed(() =>
  otherLists.value.map((other) => ({ value: String(other.id), label: other.title })),
)

async function openMove(wish: Wish): Promise<void> {
  try {
    otherLists.value = (await api.lists()).lists.filter((other) => other.id !== listId.value)
  } catch (error) {
    notifyFailure(error)
    return
  }
  target.value = otherLists.value[0] ? String(otherLists.value[0].id) : ''
  wishToMove.value = wish
}

async function confirmMove(): Promise<void> {
  const wish = wishToMove.value
  if (!wish || target.value === '') {
    return
  }
  working.value = true
  const ok = await act(() => api.relocateWish(wish.id, Number(target.value)), 'wish.moved')
  working.value = false
  wishToMove.value = null
  if (ok) {
    await load()
  }
}

function shopAndPrice(wish: Wish): string {
  const price =
    wish.price_cents === null ? '' : formatPrice(wish.price_cents, wish.currency, locale.value)
  return [wish.shop, price].filter(Boolean).join(' · ')
}

function priorityLabel(priority: number): string | null {
  if (priority === 2) {
    return t('wish.mostWanted')
  }
  return priority === 0 ? t('wish.idea') : null
}

/** The accessible name of a button on a wish: its visible text, then the wish. */
function forWish(action: MessageKey, wish: Wish): string {
  return t('wish.forWish', { action: t(action), title: wish.title })
}
</script>

<template>
  <GovuePage
    width="shell"
    :title="list?.title ?? t('common.loading')"
    :lead="list?.occasion || undefined"
  >
    <div v-if="loading && !list" role="status" :aria-label="t('common.loading')">
      <GovueSkeleton :lines="4" />
    </div>

    <GovueErrorState
      v-else-if="problem"
      :title="t(problem.titleKey)"
      :message="t(problem.messageKey)"
      :request-id="problem.requestId"
      :retry-label="problem.notFound ? t('common.back') : t('common.retry')"
      @retry="problem.notFound ? router.push({ name: 'dashboard' }) : load()"
    />

    <template v-else-if="list">
      <div class="flex flex-wrap items-center gap-2">
        <GovueBadge v-if="list.archived" kind="warning">{{ t('list.archivedBadge') }}</GovueBadge>
        <GovueBadge v-if="list.event_date">
          {{ t('dashboard.on', { date: formatDate(list.event_date, locale) }) }}
        </GovueBadge>
        <GovueBadge v-if="!list.reserve_open">{{ t('list.guestsClosed') }}</GovueBadge>
      </div>
      <p v-if="list.greeting" class="text-text-muted">{{ list.greeting }}</p>

      <div class="flex flex-wrap gap-2">
        <GovueButton
          variant="primary"
          @click="router.push({ name: 'wish-new', params: { listId: list.id } })"
        >
          {{ t('list.addWish') }}
        </GovueButton>
        <GovueButton @click="router.push({ name: 'list-edit', params: { id: list.id } })">
          {{ t('list.editList') }}
        </GovueButton>
        <GovueButton @click="toggleListArchive">
          {{ list.archived ? t('list.unarchiveList') : t('list.archiveList') }}
        </GovueButton>
        <GovueButton variant="danger" @click="confirmingList = true">
          {{ t('list.deleteList') }}
        </GovueButton>
      </div>

      <section class="flex flex-col gap-2" :aria-label="t('list.shareHeading')">
        <h2 class="text-lg font-semibold">{{ t('list.shareHeading') }}</h2>
        <p class="text-text-muted">{{ t('list.shareText') }}</p>
        <GovueField v-if="shareUrl" :label="t('list.shareLinkLabel')">
          <GovueInput :model-value="shareUrl" readonly />
        </GovueField>
        <div class="flex flex-wrap gap-2">
          <GovueButton v-if="!list.shared" :loading="working" @click="shareList">
            {{ t('list.shareCreate') }}
          </GovueButton>
          <template v-else>
            <GovueButton @click="copyShareUrl">{{ t('list.shareCopy') }}</GovueButton>
            <GovueButton :loading="working" @click="shareList">
              {{ t('list.shareNew') }}
            </GovueButton>
            <GovueButton variant="danger" :loading="working" @click="unshareList">
              {{ t('list.shareRevoke') }}
            </GovueButton>
          </template>
        </div>
      </section>

      <GovueCheckbox v-model="showArchived" :label="t('list.showArchived')" />

      <GovueEmptyState
        v-if="wishes.length === 0"
        :title="t('list.emptyTitle')"
        :description="t('list.emptyText')"
      >
        <template #action>
          <GovueButton
            variant="primary"
            @click="router.push({ name: 'wish-new', params: { listId: list.id } })"
          >
            {{ t('list.addWish') }}
          </GovueButton>
        </template>
      </GovueEmptyState>

      <ul v-else class="flex flex-col gap-4" :aria-label="t('list.wishesHeading')">
        <li v-for="(wish, index) in wishes" :key="wish.id">
          <GovueCard as="article" :title="wish.title">
            <div class="flex flex-col gap-2">
              <WishPicture
                v-if="wish.has_picture"
                :src="ownerPictureUrl(wish.id)"
                :title="wish.title"
              />
              <p v-if="wish.description" class="text-text-muted">{{ wish.description }}</p>
              <p v-if="shopAndPrice(wish)" class="text-text-muted">{{ shopAndPrice(wish) }}</p>
              <a
                v-if="wish.url"
                :href="wish.url"
                target="_blank"
                rel="noopener noreferrer"
                class="text-accent-text underline"
              >
                {{ t('wish.visit') }}
              </a>
              <div class="flex flex-wrap gap-2">
                <GovueBadge v-if="priorityLabel(wish.priority)" kind="info">
                  {{ priorityLabel(wish.priority) }}
                </GovueBadge>
                <GovueBadge v-if="wish.quantity > 1">{{
                  t('wish.quantity', { n: wish.quantity })
                }}</GovueBadge>
                <GovueBadge v-if="wish.group_gift">{{ t('wish.groupGift') }}</GovueBadge>
                <GovueBadge v-if="wish.archived" kind="warning">
                  {{ t('wish.archivedBadge') }}
                </GovueBadge>
              </div>
              <WishComments :wish-id="wish.id" :title="wish.title" />
            </div>
            <template #footer>
              <GovueButton
                :aria-label="forWish('wish.moveUp', wish)"
                :disabled="!canMove(index, 'up')"
                @click="move(wish, 'up')"
              >
                {{ t('wish.moveUp') }}
              </GovueButton>
              <GovueButton
                :aria-label="forWish('wish.moveDown', wish)"
                :disabled="!canMove(index, 'down')"
                @click="move(wish, 'down')"
              >
                {{ t('wish.moveDown') }}
              </GovueButton>
              <GovueButton
                :aria-label="forWish('common.edit', wish)"
                @click="router.push({ name: 'wish-edit', params: { id: wish.id } })"
              >
                {{ t('common.edit') }}
              </GovueButton>
              <GovueButton :aria-label="forWish('wish.moveToList', wish)" @click="openMove(wish)">
                {{ t('wish.moveToList') }}
              </GovueButton>
              <GovueButton
                :aria-label="forWish(wish.archived ? 'wish.unarchive' : 'wish.archive', wish)"
                @click="toggleWishArchive(wish)"
              >
                {{ wish.archived ? t('wish.unarchive') : t('wish.archive') }}
              </GovueButton>
              <GovueButton
                variant="danger"
                :aria-label="forWish('common.delete', wish)"
                @click="wishToDelete = wish"
              >
                {{ t('common.delete') }}
              </GovueButton>
            </template>
          </GovueCard>
        </li>
      </ul>
    </template>

    <GovueConfirmDialog
      v-model:open="confirmingList"
      :title="t('list.deleteTitle')"
      :message="t('list.deleteText')"
      :subject="list?.title ?? ''"
      :confirm-label="t('common.delete')"
      :cancel-label="t('common.cancel')"
      :loading="working"
      @confirm="deleteList"
    />

    <GovueConfirmDialog
      v-model:open="confirmingWish"
      :title="t('wish.deleteTitle')"
      :message="t('wish.deleteText')"
      :subject="wishToDelete?.title ?? ''"
      :confirm-label="t('common.delete')"
      :cancel-label="t('common.cancel')"
      :loading="working"
      @confirm="deleteWish"
    />

    <GovueDialog
      v-model:open="moveOpen"
      :title="t('wish.moveTitle')"
      :description="otherLists.length === 0 ? t('wish.moveNoLists') : t('wish.moveText')"
      size="sm"
    >
      <GovueField v-if="otherLists.length > 0" :label="t('wish.moveTarget')">
        <GovueSelect v-model="target" :options="targetOptions" />
      </GovueField>
      <template #actions>
        <GovueButton @click="moveOpen = false">{{ t('common.cancel') }}</GovueButton>
        <GovueButton
          variant="primary"
          :disabled="otherLists.length === 0"
          :loading="working"
          @click="confirmMove"
        >
          {{ t('wish.moveConfirm') }}
        </GovueButton>
      </template>
    </GovueDialog>
  </GovuePage>
</template>
