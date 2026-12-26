<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
import type { Fact } from '~/utils/facts'

/**
 * Facts that count up from zero to their value once, when the list first scrolls into view. The
 * first display is already the final value: that is what the prerendered HTML holds.
 */
const props = defineProps<{ facts: Fact[] }>()

const DURATION_MS = 600

const displayValues = ref<number[]>(props.facts.map((fact) => fact.target))
const rootEl = ref<HTMLElement | null>(null)
let observer: IntersectionObserver | null = null
let hasCounted = false

function animateCount(): void {
  const targets = props.facts.map((fact) => fact.target)
  displayValues.value = targets.map(() => 0)
  const start = performance.now()
  function tick(now: number): void {
    const progress = Math.min((now - start) / DURATION_MS, 1)
    displayValues.value = targets.map((target) => Math.round(target * progress))
    if (progress < 1) requestAnimationFrame(tick)
  }
  requestAnimationFrame(tick)
}

function onIntersect(entries: IntersectionObserverEntry[]): void {
  if (hasCounted || !entries[0]?.isIntersecting) return
  hasCounted = true
  observer?.disconnect()
  if (!window.matchMedia('(prefers-reduced-motion: reduce)').matches) animateCount()
}

onMounted(() => {
  if (typeof IntersectionObserver === 'undefined' || !rootEl.value) return
  observer = new IntersectionObserver(onIntersect)
  observer.observe(rootEl.value)
})

onUnmounted(() => observer?.disconnect())
</script>

<template>
  <ul ref="rootEl" role="list">
    <li v-for="(fact, index) in facts" :key="fact.label" class="flex flex-col">
      <!-- A figure can depend on the date. The browser then shows its own, not that of the build. -->
      <span class="text-brand-text text-2xl font-semibold" data-allow-mismatch="text"
        >{{ displayValues[index] }}{{ fact.suffix ?? '' }}</span
      >
      <span class="text-muted-foreground text-sm">{{ fact.label }}</span>
    </li>
  </ul>
</template>
