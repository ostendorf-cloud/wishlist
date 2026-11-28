<script setup lang="ts">
// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

import {
  isApiError,
  GovueBadge,
  GovueButton,
  GovueField,
  GovueTextarea,
  useToasts,
} from '@ostendorf-cloud/govue'
import { computed, reactive, ref } from 'vue'

import { useOwnerApi } from '../api/owner'
import type { OwnerComment } from '../api/types'
import { describeError, fieldErrorKey, formatDate } from '../format'
import { useText, type MessageKey } from '../i18n'

// What the owner reads of the guests on one wish: their comments, and a form to
// answer each. The comments load when the owner opens the section, so a list of
// wishes asks for none until asked. Nothing here knows who took a wish: the
// owner API sends no reservation, and a comment names no guest.
const props = defineProps<{ wishId: number; title: string }>()

const api = useOwnerApi()
const { notify } = useToasts()
const { t, locale } = useText()

const open = ref(false)
const loading = ref(false)
const failed = ref<MessageKey | null>(null)
const comments = ref<OwnerComment[]>([])
const drafts = reactive<Record<number, string>>({})
const errors = reactive<Record<number, MessageKey | undefined>>({})
const sending = ref<number | null>(null)

/** The guests' comments, each followed by the answers to it. */
const threads = computed(() =>
  comments.value
    .filter((comment) => !comment.from_owner)
    .map((comment) => ({
      comment,
      answers: comments.value.filter((c) => c.from_owner && c.reply_to === comment.id),
    })),
)

async function load(): Promise<void> {
  loading.value = true
  failed.value = null
  try {
    comments.value = (await api.comments(props.wishId)).comments
  } catch (error) {
    failed.value = describeError(error).messageKey
  } finally {
    loading.value = false
  }
}

async function toggle(): Promise<void> {
  open.value = !open.value
  if (open.value) {
    await load()
  }
}

async function reply(comment: OwnerComment): Promise<void> {
  sending.value = comment.id
  errors[comment.id] = undefined
  try {
    const answer = await api.reply(comment.id, drafts[comment.id] ?? '')
    comments.value = [...comments.value, answer]
    drafts[comment.id] = ''
    notify({ kind: 'success', title: t('wish.replySent') })
  } catch (error) {
    const detail = isApiError(error) ? error.details.body : undefined
    errors[comment.id] = fieldErrorKey(detail) ?? describeError(error).messageKey
  } finally {
    sending.value = null
  }
}

function writer(name: string): string {
  return name === '' ? t('wish.commentAnonymous') : name
}

function day(createdAt: string): string {
  return formatDate(createdAt.slice(0, 10), locale.value)
}
</script>

<template>
  <section class="flex flex-col gap-3">
    <div>
      <GovueButton
        :aria-expanded="open"
        :aria-label="
          t('wish.forWish', { action: open ? t('wish.commentsHide') : t('wish.comments'), title })
        "
        @click="toggle"
      >
        {{ open ? t('wish.commentsHide') : t('wish.comments') }}
      </GovueButton>
    </div>

    <div v-if="open" class="flex flex-col gap-3">
      <h4 class="font-semibold">{{ t('wish.commentsHeading') }}</h4>
      <p class="text-text-muted">{{ t('wish.commentsNote') }}</p>

      <p v-if="loading" class="text-text-muted">{{ t('common.loading') }}</p>
      <div v-else-if="failed" class="flex flex-col gap-2">
        <p role="alert" class="text-danger-text">{{ t('wish.commentsFailed') }}: {{ t(failed) }}</p>
        <div>
          <GovueButton @click="load">{{ t('common.retry') }}</GovueButton>
        </div>
      </div>
      <p v-else-if="threads.length === 0" class="text-text-muted">{{ t('wish.commentsEmpty') }}</p>
      <ul v-else class="flex flex-col gap-4">
        <li v-for="{ comment, answers } in threads" :key="comment.id" class="flex flex-col gap-2">
          <div class="flex flex-col gap-1">
            <div class="flex flex-wrap items-center gap-2 text-text-muted">
              <span class="font-medium text-text">{{
                t('wish.commentFrom', { name: writer(comment.author) })
              }}</span>
              <span>{{ day(comment.created_at) }}</span>
            </div>
            <p class="whitespace-pre-line">{{ comment.body }}</p>
          </div>

          <div
            v-for="answer in answers"
            :key="answer.id"
            class="ms-4 flex flex-col gap-1 border-s-2 ps-3"
          >
            <div class="flex flex-wrap items-center gap-2 text-text-muted">
              <GovueBadge kind="success">{{ t('wish.yourAnswer') }}</GovueBadge>
              <span>{{ day(answer.created_at) }}</span>
            </div>
            <p class="whitespace-pre-line">{{ answer.body }}</p>
          </div>

          <form class="ms-4 flex flex-col gap-2" @submit.prevent="reply(comment)">
            <GovueField
              :label="`${t('wish.replyLabel')}: ${writer(comment.author)}`"
              :hint="t('wish.replyHint')"
              :error="errors[comment.id] ? t(errors[comment.id] as MessageKey) : undefined"
            >
              <GovueTextarea
                :model-value="drafts[comment.id] ?? ''"
                :rows="2"
                :maxlength="2000"
                @update:model-value="drafts[comment.id] = $event"
              />
            </GovueField>
            <div>
              <GovueButton
                type="submit"
                :loading="sending === comment.id"
                :aria-label="
                  t('wish.forWish', { action: t('wish.replySend'), title: writer(comment.author) })
                "
              >
                {{ t('wish.replySend') }}
              </GovueButton>
            </div>
          </form>
        </li>
      </ul>
    </div>
  </section>
</template>
