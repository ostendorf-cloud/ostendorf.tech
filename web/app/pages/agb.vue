<script setup lang="ts">
// The old address of the terms. static-server has no redirect rules, so the page itself sends the
// visitor on: a meta refresh for a visitor without script and for a crawler, a navigation for a
// browser. The page is noindex and in no sitemap. A true 301 needs support in static-server.
const localePath = useLocalePath()
const { t } = useI18n()
const target = withSlash(localePath('/terms'))

useHead({
  title: () => t('legal.agb.title'),
  meta: [
    { name: 'robots', content: 'noindex' },
    { 'http-equiv': 'refresh', content: `0; url=${target}` },
  ],
})

onMounted(() => {
  void navigateTo(target, { replace: true })
})
</script>

<template>
  <p class="py-14">
    <NuxtLink :to="target">{{ target }}</NuxtLink>
  </p>
</template>
