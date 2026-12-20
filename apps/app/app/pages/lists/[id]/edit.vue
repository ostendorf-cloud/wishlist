<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
const { t } = useI18n()
const localePath = useLocalePath()
const route = useRoute()
const notify = useNotify()
useHead({ title: () => t('listForm.editTitle') })

const id = computed(() => String(route.params.id))
const { data, status, error, refetch } = useList(() => id.value)
const failure = ref<Failure | null>(null)
const { update } = useListMutations()

async function save(values: {
  title: string
  occasion: string
  event_date: string
  greeting: string
  reserve_open: boolean
}) {
  failure.value = null
  try {
    await update.mutateAsync({ id: id.value, body: values })
    notify.success(t('listForm.saved'))
    await navigateTo(localePath(`/lists/${id.value}`))
  } catch (e) {
    failure.value = describeFailure(e)
  }
}
</script>

<template>
  <section class="flex max-w-xl flex-col gap-5">
    <h1 tabindex="-1" class="text-2xl font-semibold outline-none">{{ t('listForm.editTitle') }}</h1>
    <PageState :status="status" :error="error" @retry="refetch()">
      <ListForm
        v-if="data"
        :list="data.list"
        :busy="update.isLoading.value"
        :failure="failure"
        @submit="save"
      />
    </PageState>
  </section>
</template>
