<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
import wordmarkDark from '~/assets/logo-wordmark-dark.svg'
import wordmarkLight from '~/assets/logo-wordmark-light.svg'

// Both pictures are in the HTML and the class of the color mode shows one of them, so the first
// paint has the right one without script and without a hydration mismatch. The link around the
// mark carries the name, so the pictures are decoration.
const SIZE = 'h-auto w-24 min-[360px]:w-32 min-[400px]:w-36 min-[480px]:w-40'
</script>

<template>
  <span class="inline-flex">
    <img :class="[SIZE, 'dark:hidden']" :src="wordmarkLight" alt="" width="160" height="36" />
    <img :class="[SIZE, 'hidden dark:block']" :src="wordmarkDark" alt="" width="160" height="36" />
  </span>
</template>
