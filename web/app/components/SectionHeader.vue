<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
defineProps<{ id: string; eyebrow: string; title: string; lead?: string }>()
</script>

<template>
  <header class="panel-section-header flex flex-col gap-2">
    <p class="eyebrow">{{ eyebrow }}</p>
    <h2 :id="id" class="text-2xl font-semibold">{{ title }}</h2>
    <p v-if="lead" class="text-muted-foreground text-lg">{{ lead }}</p>
  </header>
</template>
