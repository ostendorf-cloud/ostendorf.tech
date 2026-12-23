<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
const { t, locale } = useI18n()
const localePath = useLocalePath()
const { data: operator } = useOperator()

useSeoMeta({
  title: () => t('legal.agb.title'),
  description: () => t('legal.agb.metaDescription'),
  ogTitle: () => t('legal.agb.title'),
  ogDescription: () => t('legal.agb.metaDescription'),
})

// The party and the seat name the operator once it is loaded. Until then, and in the
// prerendered page, they read neutrally.
const party = computed(
  () =>
    operator.value?.name ??
    (locale.value === 'de-DE' ? 'dem Betreiber dieser Website' : 'the operator of this website'),
)
const seat = computed(
  () =>
    operator.value?.city ??
    (locale.value === 'de-DE'
      ? 'der Sitz des Auftragnehmers'
      : "the Contractor's registered place of business"),
)
const germanTo = computed(() => withSlash(localePath('/terms', 'de-DE')))
</script>

<template>
  <div class="mx-auto max-w-3xl py-8 sm:py-14">
    <header class="mb-6 flex flex-col gap-2">
      <p class="eyebrow">{{ t('legal.eyebrow') }}</p>
      <h1 class="text-3xl font-semibold">{{ t('legal.agb.title') }}</h1>
    </header>
    <TermsDe v-if="locale === 'de-DE'" :party="party" :seat="seat" />
    <TermsEn v-else :party="party" :seat="seat" :german-to="germanTo" />
  </div>
</template>
