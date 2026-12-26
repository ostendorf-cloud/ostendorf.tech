<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
const { t, locale, locales } = useI18n()
const localePath = useLocalePath()
const switchLocalePath = useSwitchLocalePath()
const { data: posts } = useInstagramFeed()

const header = ref<HTMLElement | null>(null)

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

const languages = computed(() =>
  locales.value.map((entry) => ({ code: entry.code, name: entry.name ?? entry.code })),
)

const languageLabel = computed(() =>
  t('common.language', {
    name: languages.value.find((entry) => entry.code === locale.value)?.name ?? locale.value,
  }),
)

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
  if (!header.value || typeof ResizeObserver === 'undefined') return
  const apply = () => {
    const height = header.value?.getBoundingClientRect().height ?? 0
    if (height > 0) document.documentElement.style.setProperty('--header-height', `${height}px`)
  }
  observer = new ResizeObserver(apply)
  observer.observe(header.value)
  apply()
})
onBeforeUnmount(() => observer?.disconnect())
</script>

<template>
  <header
    ref="header"
    class="site-header border-border sticky top-0 z-40 border-b backdrop-blur-md"
  >
    <div class="mx-auto flex max-w-6xl flex-wrap items-center gap-x-4 gap-y-1 px-4 py-2">
      <NuxtLink
        :to="home"
        class="flex min-h-11 items-center gap-3"
        :aria-label="t('common.siteName')"
      >
        <LogoMark :size="32" />
        <WordMark />
      </NuxtLink>

      <nav
        :aria-label="t('nav.main')"
        class="order-last w-full md:order-none md:ml-4 md:w-auto md:flex-1"
      >
        <ul class="flex flex-wrap items-center gap-x-1" role="list">
          <li v-for="section in sections" :key="section.id">
            <a
              :href="`${home}#${section.id}`"
              class="hover:text-brand-text inline-flex min-h-11 items-center px-2 text-sm font-medium"
            >
              {{ section.label }}
            </a>
          </li>
        </ul>
      </nav>

      <CustomHeaderControls
        v-model="currentLocale"
        class="ml-auto"
        :locales="languages"
        :language-label="languageLabel"
        :theme-label="t('common.theme.label')"
        :light-label="t('common.theme.light')"
        :dark-label="t('common.theme.dark')"
        :system-label="t('common.theme.system')"
      />
    </div>
  </header>
</template>
