<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
import { bands } from '~/utils/bands'

const { t, tm, rt } = useI18n()

function paragraphs(slug: string): string[] {
  return (tm(`bands.${slug}.paragraphs`) as never[]).map((p) => rt(p))
}
</script>

<template>
  <section id="bands" aria-labelledby="bands-title" class="panel-section">
    <SectionHeader
      id="bands-title"
      :eyebrow="t('home.bands.eyebrow')"
      :title="t('home.bands.title')"
      :lead="t('home.bands.lead')"
    />

    <div class="band-carousel px-12">
      <CustomCarousel
        :role-description="t('home.bands.carousel')"
        :aria-label="t('home.bands.title')"
        :opts="{ align: 'start', slidesToScroll: 1 }"
      >
        <UiCarouselContent class="-ml-4 items-stretch">
          <CustomCarouselItem
            v-for="(band, index) in bands"
            :key="band.slug"
            :role-description="t('home.bands.slide')"
            class="basis-full pl-4 md:basis-1/2 lg:basis-1/3"
            :aria-label="t('common.carousel.slide', { n: index + 1, total: bands.length })"
          >
            <article class="band-card" :class="`band-accent-${band.accent}`">
              <div v-if="band.logo" class="band-logo-plate">
                <img
                  class="band-logo"
                  :src="band.logo.src"
                  :alt="t(`bands.${band.slug}.logoAlt`)"
                  :width="band.logo.width"
                  :height="band.logo.height"
                  loading="lazy"
                  decoding="async"
                />
              </div>
              <img
                v-if="band.photo"
                class="band-photo"
                :src="band.photo.src"
                :alt="t(`bands.${band.slug}.photoAlt`)"
                :width="band.photo.width"
                :height="band.photo.height"
                loading="lazy"
                decoding="async"
              />
              <h3 class="band-name mb-3 self-start text-lg font-semibold">
                {{ t(`bands.${band.slug}.name`) }}
              </h3>
              <div
                v-if="band.hasDescription"
                class="text-muted-foreground flex flex-col gap-2 text-sm"
              >
                <p v-for="paragraph in paragraphs(band.slug)" :key="paragraph">{{ paragraph }}</p>
              </div>
              <a
                :href="band.instagramUrl"
                target="_blank"
                rel="noopener noreferrer"
                class="band-link mt-auto inline-flex min-h-11 items-center gap-1 self-start pt-3 text-sm hover:underline"
              >
                {{ t('home.bands.instagramLabel') }}: {{ band.instagramHandle }}
              </a>
            </article>
          </CustomCarouselItem>
        </UiCarouselContent>
        <CustomCarouselPrevious :label="t('home.bands.previous')" />
        <CustomCarouselNext :label="t('home.bands.next')" />
      </CustomCarousel>
    </div>
  </section>
</template>
