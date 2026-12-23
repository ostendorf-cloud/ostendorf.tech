<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
const { t, tm, rt } = useI18n()

// Not stored: a reload starts the motion again.
const motionPaused = ref(false)
// The pause button exists only once the script ran. Before that nothing moves.
const mounted = ref(false)
onMounted(() => {
  mounted.value = true
})

const tagline = computed<string[]>(() =>
  (tm('home.hero.tagline') as unknown[]).map((m) => rt(m as never)),
)
</script>

<template>
  <section aria-labelledby="hero-title" class="hero">
    <HeroStage :paused="motionPaused" />

    <div class="hero-inner">
      <LogoMark class="hero-logo" :size="104" animated :paused="motionPaused" />
      <p class="hero-eyebrow">{{ t('home.hero.eyebrow') }}</p>
      <h1 id="hero-title" class="hero-title xl:whitespace-nowrap">{{ t('home.hero.title') }}</h1>
      <p class="hero-tagline">
        <template v-for="(item, index) in tagline" :key="item">
          <span v-if="index > 0" aria-hidden="true" class="hero-separator">|</span>
          <span>{{ item }}</span>
        </template>
      </p>
      <div class="hero-actions">
        <a href="#contact" class="btn-gradient">{{ t('home.hero.ctaContact') }}</a>
        <a href="#services" class="btn-ghost">{{ t('home.hero.ctaServices') }}</a>
      </div>
    </div>

    <a href="#services" class="hero-cue">
      <span class="sr-only">{{ t('home.hero.scrollCue') }}</span>
    </a>

    <HeroMotionToggle
      v-if="mounted"
      class="hero-motion"
      :paused="motionPaused"
      @toggle="motionPaused = !motionPaused"
    />
  </section>
</template>
