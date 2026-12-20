<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
// What guests wrote on one wish, as the owner reads it: the text, the name the guest typed for the
// comment, the answers, and a form to answer. The API sends nothing else about a guest, and this
// component has no place to show it.
const props = defineProps<{
  comments: Schemas['Comment'][]
  wishTitle: string
  busy: boolean
  /** Sends an answer. Resolves to true when it was saved, so the form can clear itself. */
  sendAnswer: (commentId: string, body: string) => Promise<boolean>
}>()
const emit = defineEmits<{ remove: [commentId: string] }>()
const { t, locale } = useI18n()

const drafts = reactive<Record<string, string>>({})
const missing = reactive<Record<string, boolean>>({})
const removing = ref<string | null>(null)
const removeOpen = ref(false)

async function submit(id: string) {
  const text = (drafts[id] ?? '').trim()
  missing[id] = text === ''
  if (missing[id]) return
  if (await props.sendAnswer(id, text)) drafts[id] = ''
}
function askRemove(id: string) {
  removing.value = id
  removeOpen.value = true
}
const date = (value: string) =>
  new Intl.DateTimeFormat(locale.value, { dateStyle: 'medium', timeStyle: 'short' }).format(new Date(value))
const author = (name: string) => name || t('comments.noName')
</script>

<template>
  <section class="flex flex-col gap-3 border-t pt-3" :aria-label="t('comments.heading')">
    <h4 class="text-sm font-semibold">{{ t('comments.heading') }}</h4>
    <p v-if="comments.length === 0" class="text-sm text-muted-foreground">{{ t('comments.empty') }}</p>
    <ul v-else class="flex flex-col gap-3">
      <li v-for="comment in comments" :key="comment.id" class="flex flex-col gap-2 rounded-md border p-3">
        <div class="flex flex-wrap items-center justify-between gap-2 text-sm text-muted-foreground">
          <span>{{ author(comment.name) }} · {{ date(comment.created_at) }}</span>
          <UiButton
            variant="outline"
            size="sm"
            class="min-h-11 md:min-h-8"
            :disabled="busy"
            :aria-label="t('comments.deleteFor', { title: wishTitle })"
            @click="askRemove(comment.id)"
          >
            {{ t('common.delete') }}
          </UiButton>
        </div>
        <p class="whitespace-pre-line">{{ comment.body }}</p>
        <ul v-if="comment.answers.length > 0" class="flex flex-col gap-2 border-l-2 pl-3">
          <li v-for="reply in comment.answers" :key="reply.id" class="flex flex-col gap-1">
            <span class="text-sm text-muted-foreground">
              {{ t('comments.yourAnswer', { date: date(reply.created_at) }) }}
            </span>
            <p class="whitespace-pre-line">{{ reply.body }}</p>
          </li>
        </ul>
        <form class="flex flex-col gap-3" novalidate @submit.prevent="submit(comment.id)">
          <TextAreaField
            :model-value="drafts[comment.id] ?? ''"
            :label="t('comments.answerLabel', { author: author(comment.name) })"
            :hint="t('comments.answerHint')"
            :error="missing[comment.id] ? 'errors.field.required' : undefined"
            :maxlength="1000"
            :rows="2"
            required
            @update:model-value="(value) => (drafts[comment.id] = value)"
          />
          <div>
            <UiButton type="submit" size="sm" class="min-h-11 md:min-h-8" :disabled="busy">
              {{ t('comments.answer') }}
            </UiButton>
          </div>
        </form>
      </li>
    </ul>

    <ConfirmDialog
      v-model:open="removeOpen"
      :title="t('comments.deleteTitle')"
      :description="t('comments.deleteText')"
      :confirm-label="t('common.delete')"
      :cancel-label="t('common.cancel')"
      @confirm="removing && emit('remove', removing)"
    />
  </section>
</template>
