<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
/** The lit stage behind the hero: photograph, haze, four beams and one scrim over all of them.
 * Decorative, so the photograph has an empty alt and the element is hidden from assistive
 * technology. The look is in app.css. */
import { HERO_INTRINSIC, HERO_SIZES, heroAvif, heroFallback, heroWebp } from '~/utils/hero-images'

defineProps<{
  /** Freezes the beams where they are; the visitor's own pause button. */
  paused?: boolean
}>()

// The beams sway only once the script has run, because only then does the
// pause button exist. The server render and the first client render both
// leave this off, so there is no hydration mismatch.
const live = ref(false)
onMounted(() => {
  live.value = true
})
</script>

<template>
  <div class="hero-stage" :class="{ 'is-live': live, 'is-paused': paused }" aria-hidden="true">
    <picture>
      <source type="image/avif" :srcset="heroAvif" :sizes="HERO_SIZES" />
      <source type="image/webp" :srcset="heroWebp" :sizes="HERO_SIZES" />
      <!-- The Largest Contentful Paint element: fetched at high priority,
           preloaded from the prerendered <head>, and given its own pixel
           size so the box never moves once it lands. -->
      <img
        class="hero-photo"
        :src="heroFallback"
        :width="HERO_INTRINSIC.width"
        :height="HERO_INTRINSIC.height"
        alt=""
        fetchpriority="high"
        decoding="async"
      />
    </picture>

    <div class="hero-haze"></div>

    <div class="hero-beams">
      <span class="hero-beam"></span>
      <span class="hero-beam"></span>
      <span class="hero-beam"></span>
      <span class="hero-beam"></span>
    </div>

    <div class="hero-scrim"></div>
  </div>
</template>
