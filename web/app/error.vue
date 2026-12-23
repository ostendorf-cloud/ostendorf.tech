<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
import type { NuxtError } from '#app'

defineProps<{ error: NuxtError }>()

// The 404 page is a file that static-server serves for every missing path, so the language comes
// from the path of the request, not from a route.
const { t, setLocale } = useI18n()
const route = useRoute()
const locale = computed(() => (route.path.startsWith('/en') ? 'en-US' : 'de-DE'))
watchEffect(() => {
  void setLocale(locale.value)
})

useHead({ meta: [{ name: 'robots', content: 'noindex' }] })
useSeoMeta({ title: () => t('notFound.title') })

const homePath = computed(() => `/${locale.value}/`)
</script>

<template>
  <div>
    <main
      id="main"
      class="mx-auto flex min-h-svh max-w-xl flex-col justify-center gap-4 px-4 py-16"
    >
      <h1 class="text-3xl font-semibold">{{ t('notFound.title') }}</h1>
      <p class="text-muted-foreground text-lg">{{ t('notFound.lead') }}</p>
      <p>
        <a :href="homePath" class="btn-gradient">{{ t('notFound.backHome') }}</a>
      </p>
    </main>
  </div>
</template>
