<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
const { t } = useI18n()
const localePath = useLocalePath()
const route = useRoute()
const notify = useNotify()
useHead({ title: () => t('wishForm.newTitle') })

const listId = computed(() => String(route.params.id))
const failure = ref<Failure | null>(null)
const { create, setPicture } = useWishMutations()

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
    const wish = await create.mutateAsync({
      listId: listId.value,
      body: {
        ...rest,
        ...(price === null ? {} : { price_cents: price }),
        ...(image ? { image_id: image } : {}),
      },
    })
    notify.success(t('wishForm.created'))
    if (picture.file) {
      try {
        await setPicture.mutateAsync({ id: wish.id, file: picture.file })
      } catch (error) {
        // The wish exists now. Saving the form again would make a second one, so the owner goes to
        // the form of the new wish and tries the picture there.
        notify.error(t('wishForm.pictureFailed', { reason: t(describeFailure(error).messageKey) }))
        await navigateTo(localePath(`/wishes/${wish.id}/edit`))
        return
      }
    }
    await navigateTo(localePath(`/lists/${listId.value}`))
  } catch (error) {
    failure.value = describeFailure(error)
  }
}
</script>

<template>
  <section class="flex max-w-xl flex-col gap-5">
    <h1 tabindex="-1" class="text-2xl font-semibold outline-none">{{ t('wishForm.newTitle') }}</h1>
    <WishForm
      :list-id="listId"
      :busy="create.isLoading.value || setPicture.isLoading.value"
      :failure="failure"
      @submit="save"
    />
  </section>
</template>
