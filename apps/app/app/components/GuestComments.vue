<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
// The private thread of a guest on one wish: their own comments with the answers of the owner, and a
// button that opens the form for a new comment. Nobody else reads it. The parent sends the requests.
const props = defineProps<{
  comments: Schemas['SharedComment'][]
  wishTitle: string
  busy: boolean
  failure: Failure | null
  /** Sends the comment. Resolves to true when it was saved, so the form can clear itself. */
  send: (body: string, name: string) => Promise<boolean>
}>()
const emit = defineEmits<{ remove: [commentId: string] }>()
const { t, locale } = useI18n()

const body = ref('')
const name = ref('')
const missing = ref(false)
const removing = ref<string | null>(null)
const removeOpen = ref(false)
const writing = ref(false)
// The field errors belong to the form that sent them, not to one opened later.
const failed = ref(false)
const form = useTemplateRef('form')
const opener = useTemplateRef('opener')

const errors = computed(() => (failed.value ? props.failure?.fields : undefined))
const bodyError = computed(() => (missing.value ? 'errors.field.required' : errors.value?.body))

// The button and the form replace each other, so the focus moves with them.
async function open() {
  body.value = ''
  name.value = ''
  missing.value = false
  failed.value = false
  writing.value = true
  await nextTick()
  form.value?.querySelector('textarea')?.focus()
}
async function close() {
  writing.value = false
  await nextTick()
  opener.value?.querySelector('button')?.focus()
}

async function submit() {
  const text = body.value.trim()
  missing.value = text === ''
  if (missing.value) return
  failed.value = false
  if (await props.send(text, name.value.trim())) await close()
  else failed.value = true
}
function askRemove(id: string) {
  removing.value = id
  removeOpen.value = true
}
const date = (value: string) =>
  new Intl.DateTimeFormat(locale.value, { dateStyle: 'medium', timeStyle: 'short' }).format(new Date(value))
</script>

<template>
  <section
    class="flex flex-col gap-3"
    :class="{ 'border-t pt-3': writing || comments.length > 0 }"
    :aria-label="t('guest.comments.heading')"
  >
    <h4 v-if="writing || comments.length > 0" class="text-sm font-semibold">
      {{ t('guest.comments.heading') }}
    </h4>
    <ul v-if="comments.length > 0" class="flex flex-col gap-3">
      <li v-for="comment in comments" :key="comment.id" class="flex flex-col gap-2 rounded-md border p-3">
        <div class="flex flex-wrap items-center justify-between gap-2 text-sm text-muted-foreground">
          <span>{{ [comment.name, date(comment.created_at)].filter(Boolean).join(' · ') }}</span>
          <UiButton
            variant="outline"
            size="sm"
            class="min-h-11 md:min-h-8"
            :disabled="busy"
            :aria-label="t('guest.comments.deleteFor', { title: wishTitle })"
            @click="askRemove(comment.id)"
          >
            {{ t('common.delete') }}
          </UiButton>
        </div>
        <p class="whitespace-pre-line">{{ comment.body }}</p>
        <ul v-if="comment.answers.length > 0" class="flex flex-col gap-2 border-l-2 pl-3">
          <li v-for="answer in comment.answers" :key="answer.id" class="flex flex-col gap-1">
            <span class="text-sm text-muted-foreground">
              {{ t('guest.comments.answerFrom', { date: date(answer.created_at) }) }}
            </span>
            <p class="whitespace-pre-line">{{ answer.body }}</p>
          </li>
        </ul>
      </li>
    </ul>

    <form v-if="writing" ref="form" class="flex flex-col gap-4" novalidate @submit.prevent="submit">
      <TextAreaField
        v-model="body"
        :label="t('guest.comments.body')"
        :hint="t('guest.comments.hint')"
        :error="bodyError"
        :maxlength="1000"
        :rows="3"
        required
      />
      <TextField
        v-model="name"
        :label="t('guest.comments.name')"
        :hint="t('guest.comments.nameHint')"
        :error="errors?.name"
        :maxlength="60"
        autocomplete="nickname"
      />
      <div class="flex flex-wrap gap-2">
        <UiButton type="submit" size="sm" class="min-h-11 md:min-h-8" :disabled="busy">
          {{ t('guest.comments.send') }}
        </UiButton>
        <UiButton
          type="button"
          variant="outline"
          size="sm"
          class="min-h-11 md:min-h-8"
          :disabled="busy"
          @click="close"
        >
          {{ t('common.cancel') }}
        </UiButton>
      </div>
    </form>
    <div v-else ref="opener">
      <UiButton
        variant="outline"
        size="sm"
        class="min-h-11 md:min-h-8"
        :aria-label="t('wish.forWish', { action: t('guest.comments.write'), title: wishTitle })"
        @click="open"
      >
        {{ t('guest.comments.write') }}
      </UiButton>
    </div>

    <ConfirmDialog
      v-model:open="removeOpen"
      :title="t('guest.comments.deleteTitle')"
      :description="t('guest.comments.deleteText')"
      :confirm-label="t('common.delete')"
      :cancel-label="t('common.cancel')"
      @confirm="removing && emit('remove', removing)"
    />
  </section>
</template>
