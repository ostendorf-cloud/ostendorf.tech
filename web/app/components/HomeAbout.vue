<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
import type { Fact } from '~/utils/facts'
import { experienceYearsFloor } from '~/utils/experience-years'
import {
  PORTRAIT_BOX,
  PORTRAIT_SIZES,
  portraitAvif,
  portraitFallback,
  portraitFallbackSet,
  portraitWebp,
} from '~/utils/hero-images'

const { t, tm, rt } = useI18n()
const { data: operator } = useOperator()

const portraitAlt = computed(() => {
  const name = operator.value?.name
  return name ? t('home.about.portraitAltNamed', { name }) : t('home.about.portraitAlt')
})
const paragraphs = computed(() => (tm('home.about.paragraphs') as never[]).map((p) => rt(p)))

// The years figure is computed, never edited by hand. The other two are fixed counts.
const facts = computed<Fact[]>(() => [
  {
    label: t('home.about.facts.years.label'),
    target: experienceYearsFloor(new Date()),
    suffix: '+',
  },
  { label: t('home.about.facts.disciplines.label'), target: 4 },
  { label: t('home.about.facts.contact.label'), target: 1 },
])
</script>

<template>
  <section id="about" aria-labelledby="about-title" data-section-tone="alt" class="py-8 sm:py-14">
    <div class="grid items-center gap-8 lg:grid-cols-[minmax(0,0.85fr)_minmax(0,1.15fr)]">
      <figure class="portrait">
        <picture>
          <source type="image/avif" :srcset="portraitAvif" :sizes="PORTRAIT_SIZES" />
          <source type="image/webp" :srcset="portraitWebp" :sizes="PORTRAIT_SIZES" />
          <img
            :src="portraitFallback"
            :srcset="portraitFallbackSet"
            :sizes="PORTRAIT_SIZES"
            :width="PORTRAIT_BOX.width"
            :height="PORTRAIT_BOX.height"
            :alt="portraitAlt"
            loading="lazy"
            decoding="async"
          />
        </picture>
      </figure>

      <div>
        <header class="mb-6 flex flex-col gap-2">
          <p class="eyebrow">{{ t('home.about.eyebrow') }}</p>
          <h2 id="about-title" class="text-2xl font-semibold">{{ t('home.about.title') }}</h2>
        </header>
        <div class="text-muted-foreground flex flex-col gap-4">
          <p v-for="paragraph in paragraphs" :key="paragraph">{{ paragraph }}</p>
        </div>
        <CountingFacts :facts="facts" class="mt-6 grid grid-cols-1 gap-4 sm:grid-cols-3" />
        <p class="mt-6">
          <a href="#contact" class="btn-gradient">{{ t('home.about.cta') }}</a>
        </p>
      </div>
    </div>
  </section>
</template>
