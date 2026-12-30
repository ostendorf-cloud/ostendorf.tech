<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
const { t } = useI18n()

// The page ground follows the section in view. The prerendered page stays on the base ground.
let stop = (): void => {}
onMounted(() => {
  stop = trackSectionBackground()
})
onBeforeUnmount(() => stop())
</script>

<template>
  <div>
    <a href="#main" class="skip-link">{{ t('common.skipToContent') }}</a>
    <AppHeader />
    <main id="main" tabindex="-1" class="site-content mx-auto max-w-6xl px-4 pb-8">
      <slot />
    </main>
    <AppFooter />
  </div>
</template>
