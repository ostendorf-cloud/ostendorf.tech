<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
const { t, locale, locales } = useI18n()
const localePath = useLocalePath()
const switchLocalePath = useSwitchLocalePath()
const { data: posts } = useInstagramFeed()

const header = useTemplateRef<{ $el: HTMLElement }>('header')

// The Impressionen entry is there only while the section is shown.
const hasImpressions = computed(() => (posts.value?.length ?? 0) > 0)

const home = computed(() => withSlash(localePath('/')))
const sections = computed(() => [
  { id: 'services', label: t('nav.services') },
  ...(hasImpressions.value ? [{ id: 'impressions', label: t('nav.impressions') }] : []),
  { id: 'bands', label: t('nav.bands') },
  { id: 'about', label: t('nav.about') },
  { id: 'contact', label: t('nav.contact') },
])
const links = computed(() =>
  sections.value.map((section) => ({ to: `${home.value}#${section.id}`, label: section.label })),
)

const languages = computed(() =>
  locales.value.map((entry) => ({ code: entry.code, name: entry.name ?? entry.code })),
)

const languageLabel = computed(() =>
  t('common.language', {
    name: languages.value.find((entry) => entry.code === locale.value)?.name ?? locale.value,
  }),
)
const otherLanguage = computed(() => languages.value.find((entry) => entry.code !== locale.value))

const currentLocale = computed({
  get: () => locale.value,
  set: async (code: string) => {
    if (code === locale.value) return
    // The switch keeps the visitor on the same page.
    await navigateTo(withSlash(switchLocalePath(code as 'de-DE' | 'en-US')))
  },
})

// The header is as tall as its rows make it. The real height goes to --header-height, which the
// hero and the anchored headings read.
let observer: ResizeObserver | undefined
onMounted(() => {
  const element = header.value?.$el
  if (!element || typeof ResizeObserver === 'undefined') return
  const apply = () => {
    const height = element.getBoundingClientRect().height
    if (height > 0) document.documentElement.style.setProperty('--header-height', `${height}px`)
  }
  observer = new ResizeObserver(apply)
  observer.observe(element)
  apply()
})
onBeforeUnmount(() => observer?.disconnect())
</script>

<template>
  <CustomSiteHeader
    ref="header"
    v-model="currentLocale"
    class="site-header border-border backdrop-blur-md"
    :home-to="home"
    :home-label="t('common.siteName')"
    :nav-label="t('nav.main')"
    :links="links"
    :locales="languages"
    :language-label="languageLabel"
    :theme-label="t('common.theme.label')"
    :light-label="t('common.theme.light')"
    :dark-label="t('common.theme.dark')"
    :system-label="t('common.theme.system')"
  >
    <template #controls>
      <noscript data-allow-mismatch="children">
        <a
          v-if="otherLanguage"
          :href="withSlash(switchLocalePath(otherLanguage.code as 'de-DE' | 'en-US'))"
          :lang="otherLanguage.code"
          class="areas-link text-sm"
        >
          {{ otherLanguage.name }}
        </a>
      </noscript>
    </template>
    <template #logo>
      <span class="flex min-h-11 items-center gap-3">
        <LogoMark :size="32" />
        <WordMark />
      </span>
    </template>
  </CustomSiteHeader>
</template>
