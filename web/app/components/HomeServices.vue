<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
import { serviceIcons } from '~/utils/services'

const { t, tm, rt } = useI18n()
const { data: operator } = useOperator()

const items = computed(() =>
  (tm('home.services.items') as Array<{ title: never; text: never }>).map((item, index) => ({
    title: rt(item.title),
    text: rt(item.text),
    icon: serviceIcons[index],
  })),
)
const areas = computed(() => (tm('home.services.areas') as never[]).map((area) => rt(area)))
</script>

<template>
  <section id="services" aria-labelledby="services-title" class="panel-section">
    <SectionHeader
      id="services-title"
      :eyebrow="t('home.services.eyebrow')"
      :title="t('home.services.title')"
      :lead="t('home.services.lead')"
    />

    <h3 class="mb-5 text-lg font-semibold">{{ t('home.services.panelTechnology') }}</h3>
    <ul class="grid grid-cols-1 gap-5 md:grid-cols-2 xl:grid-cols-3" role="list">
      <li v-for="item in items" :key="item.title" class="flex">
        <div class="service-card">
          <span class="service-icon"><ServiceIcon v-if="item.icon" :name="item.icon" /></span>
          <h4 class="mt-4 text-lg font-semibold">{{ item.title }}</h4>
          <p class="text-muted-foreground mt-2 max-w-[36ch] text-base text-pretty">
            {{ item.text }}
          </p>
        </div>
      </li>
    </ul>

    <div class="mt-12">
      <h3 class="mb-5 text-lg font-semibold">{{ t('home.services.panelAreas') }}</h3>
      <ul class="grid grid-cols-1 gap-x-8 gap-y-3.5 sm:grid-cols-2 xl:grid-cols-3" role="list">
        <li v-for="area in areas" :key="area" class="area text-base">{{ area }}</li>
      </ul>
      <p class="mt-6 text-base">
        <a :href="operator ? `mailto:${operator.email}` : '#contact'" class="areas-link">
          {{ t('home.services.more') }}
        </a>
      </p>
    </div>
  </section>
</template>
