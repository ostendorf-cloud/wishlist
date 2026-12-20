<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
const { t } = useI18n()
const localePath = useLocalePath()
const notify = useNotify()
useHead({ title: () => t('listForm.newTitle') })

const failure = ref<Failure | null>(null)
const { create } = useListMutations()

async function save(values: { title: string; occasion: string; event_date: string; greeting: string }) {
  failure.value = null
  try {
    const list = await create.mutateAsync({
      title: values.title,
      occasion: values.occasion,
      greeting: values.greeting,
      ...(values.event_date ? { event_date: values.event_date } : {}),
    })
    notify.success(t('listForm.created'))
    await navigateTo(localePath(`/lists/${list.id}`))
  } catch (error) {
    failure.value = describeFailure(error)
  }
}
</script>

<template>
  <section class="flex max-w-xl flex-col gap-5">
    <h1 tabindex="-1" class="text-2xl font-semibold outline-none">{{ t('listForm.newTitle') }}</h1>
    <ListForm :busy="create.isLoading.value" :failure="failure" @submit="save" />
  </section>
</template>
