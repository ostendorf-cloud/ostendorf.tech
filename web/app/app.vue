<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
const { t, locale, locales } = useI18n()
const route = useRoute()
const switchLocalePath = useSwitchLocalePath()

// The site address is read once, from the setting of i18n.baseUrl.
const ORIGIN = useSiteConfig().url

/** An address of this site, absolute and with the trailing slash that static-server serves. */
function absolute(path: string): string {
  const clean = path.split(/[?#]/)[0] ?? path
  return ORIGIN + (clean.endsWith('/') ? clean : `${clean}/`)
}

// Canonical and alternate links. Every locale has an absolute link, the own page included,
// and x-default points to the default locale.
const canonical = computed(() => absolute(route.path))
const alternates = computed(() => {
  const own = locales.value.map((entry) => ({
    hreflang: entry.code,
    href: absolute(switchLocalePath(entry.code as 'de-DE' | 'en-US')),
  }))
  const fallback = own.find((entry) => entry.hreflang === 'de-DE')
  return fallback ? [...own, { hreflang: 'x-default', href: fallback.href }] : own
})

useHead({
  htmlAttrs: { lang: () => locale.value },
  link: () => [{ rel: 'canonical' as const, href: canonical.value }],
})
useHead({
  link: () =>
    alternates.value.map((entry) => ({
      rel: 'alternate' as const,
      hreflang: entry.hreflang,
      href: entry.href,
    })),
})

useSeoMeta({
  ogSiteName: () => t('common.siteName'),
  ogLocale: () => (locale.value === 'de-DE' ? 'de_DE' : 'en_US'),
  ogUrl: () => absolute(route.path),
  ogImage: () => `${ORIGIN}/og-image.png`,
  ogImageWidth: 1200,
  ogImageHeight: 630,
  ogImageAlt: () => t('common.socialImageAlt'),
  twitterCard: 'summary_large_image',
  twitterImage: () => `${ORIGIN}/og-image.png`,
  twitterImageAlt: () => t('common.socialImageAlt'),
})
</script>

<template>
  <NuxtLayout>
    <NuxtPage />
  </NuxtLayout>
</template>
