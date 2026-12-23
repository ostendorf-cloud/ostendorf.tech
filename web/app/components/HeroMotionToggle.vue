<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
/**
 * The pause control for the motion of the hero (WCAG 2.2.2). The label flips between pause and
 * start, so the button carries no aria-pressed. It remembers nothing: a reload starts the motion
 * again. Under prefers-reduced-motion nothing moves and app.css hides the button.
 */
const { t } = useI18n()

defineProps<{ paused: boolean }>()
defineEmits<{ toggle: [] }>()
</script>

<template>
  <button type="button" class="hero-motion-toggle" @click="$emit('toggle')">
    <svg viewBox="0 0 24 24" width="18" height="18" aria-hidden="true" focusable="false">
      <path v-if="paused" d="M7 4.5v15l12-7.5z" fill="currentColor" />
      <path v-else d="M6.5 4.5h4v15h-4zM13.5 4.5h4v15h-4z" fill="currentColor" />
    </svg>
    <span>{{ paused ? t('home.hero.startMotion') : t('home.hero.pauseMotion') }}</span>
  </button>
</template>
