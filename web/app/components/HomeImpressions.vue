<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
import { instagramImagePath } from '@ostendorf-tech/api-client'
import { INSTAGRAM_PROFILE_URL } from '~/utils/profiles'

// The grid has 2, 3 and 4 columns, so 12 fills every row at every width.
const BATCH_SIZE = 12

const { t } = useI18n()
const apiUrl = apiBaseUrl(useRuntimeConfig().public.apiUrl)
const { data: posts, isLoading } = useInstagramFeed()

// The skeleton shows in the browser while the feed loads. The prerendered page has none, because
// the section may be gone when the feed fails or is empty.
const mounted = ref(false)
onMounted(() => {
  mounted.value = true
})
const loading = computed(() => mounted.value && isLoading.value)

const shown = ref(BATCH_SIZE)
const all = computed(() => posts.value ?? [])
const visible = computed(() => all.value.slice(0, shown.value))
const hasMore = computed(() => shown.value < all.value.length)

const gallery = useTemplateRef<HTMLUListElement>('gallery')
const announcement = ref('')

async function showMore(): Promise<void> {
  const firstNew = visible.value.length
  shown.value += BATCH_SIZE
  const added = visible.value.length - firstNew
  announcement.value = t('home.impressions.loaded', { n: added }, added)
  await nextTick()
  gallery.value?.children[firstNew]?.querySelector('a')?.focus()
}
</script>

<template>
  <section
    v-if="loading"
    aria-busy="true"
    :aria-label="t('home.impressions.loading')"
    data-section-tone="alt"
    class="py-8 sm:py-14"
  >
    <ul class="grid grid-cols-2 gap-3 sm:grid-cols-3 lg:grid-cols-4" role="list">
      <li v-for="n in 8" :key="n"><UiSkeleton class="aspect-square w-full rounded-[14px]" /></li>
    </ul>
  </section>
  <section
    v-else-if="all.length > 0"
    id="impressions"
    aria-labelledby="impressions-title"
    data-section-tone="alt"
    class="py-8 sm:py-14"
  >
    <SectionHeader
      id="impressions-title"
      :eyebrow="t('home.impressions.eyebrow')"
      :title="t('home.impressions.title')"
      :lead="t('home.impressions.lead')"
    />

    <ul ref="gallery" class="grid grid-cols-2 gap-3 sm:grid-cols-3 lg:grid-cols-4" role="list">
      <li v-for="post in visible" :key="post.id">
        <a :href="post.permalink" target="_blank" rel="noopener noreferrer" class="insta-tile">
          <img
            :src="instagramImagePath(post.id, apiUrl)"
            :alt="post.alt"
            width="540"
            height="540"
            loading="lazy"
            decoding="async"
            class="aspect-square w-full object-cover"
          />
          <span class="insta-overlay" aria-hidden="true"><ChannelIcon name="instagram" /></span>
        </a>
      </li>
    </ul>

    <p class="sr-only" role="status" aria-live="polite">{{ announcement }}</p>

    <div class="mt-6 flex flex-wrap items-center gap-3">
      <UiButton v-if="hasMore" variant="outline" size="lg" type="button" @click="showMore">
        {{ t('home.impressions.loadMore') }}
      </UiButton>
      <UiButton as-child variant="outline" size="lg">
        <a :href="INSTAGRAM_PROFILE_URL" target="_blank" rel="noopener noreferrer">
          {{ t('home.impressions.follow') }}
        </a>
      </UiButton>
    </div>
  </section>
</template>
