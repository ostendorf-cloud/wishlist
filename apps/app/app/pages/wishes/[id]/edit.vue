<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
const { t } = useI18n()
const localePath = useLocalePath()
const route = useRoute()
const notify = useNotify()
useHead({ title: () => t('wishForm.editTitle') })

const id = computed(() => String(route.params.id))
const { data, status, error, refetch } = useWishQuery(() => id.value)
const failure = ref<Failure | null>(null)
const { update, setPicture, removePicture } = useWishMutations()

async function save(
  values: {
    title: string
    description: string
    url: string
    shop: string
    price_cents: number | null
    currency: string
    priority: number
    quantity: number
    image_id: string | null
  },
  picture: PictureChange,
) {
  failure.value = null
  const { price_cents: price, image_id: image, ...rest } = values
  try {
    await update.mutateAsync({
      id: id.value,
      body: {
        ...rest,
        ...(price === null ? { clear_price: true } : { price_cents: price }),
        ...imageChange(data.value?.image_id ?? null, image),
      },
    })
    if (picture.file) await setPicture.mutateAsync({ id: id.value, file: picture.file })
    else if (picture.remove && data.value?.has_picture) await removePicture.mutateAsync(id.value)
    notify.success(t('wishForm.saved'))
    await navigateTo(localePath(`/lists/${data.value?.list_id ?? ''}`))
  } catch (e) {
    failure.value = describeFailure(e)
  }
}
</script>

<template>
  <section class="flex max-w-xl flex-col gap-5">
    <h1 tabindex="-1" class="text-2xl font-semibold outline-none">{{ t('wishForm.editTitle') }}</h1>
    <PageState :status="status" :error="error" @retry="refetch()">
      <WishForm
        v-if="data"
        :wish="data"
        :list-id="data.list_id"
        :busy="update.isLoading.value || setPicture.isLoading.value || removePicture.isLoading.value"
        :failure="failure"
        @submit="save"
      />
    </PageState>
  </section>
</template>
