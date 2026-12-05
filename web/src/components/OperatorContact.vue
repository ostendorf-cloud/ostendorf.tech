<script setup lang="ts">
/**
 * The phone number and the email address of the operator of the deployment,
 * as the legal pages print them. The phone line is left out when the
 * deployment sets no phone number. Nothing renders until the operator is
 * loaded, so the prerendered markup holds no operator fact. The labels come
 * from the page, which knows its language.
 */
import { computed } from 'vue'

import { telHref } from '../data/channels'
import { useOperator } from '../lib/operator'

defineProps<{ phoneLabel: string; emailLabel: string }>()

const operator = useOperator()
const tel = computed(() => (operator.value ? telHref(operator.value.phone) : ''))
</script>

<template>
  <p v-if="operator">
    <template v-if="tel"
      >{{ phoneLabel }}
      <a class="text-accent-text hover:underline" :href="tel">{{ operator.phone }}</a><br
    /></template>
    {{ emailLabel }}
    <a class="text-accent-text hover:underline" :href="`mailto:${operator.email}`">{{
      operator.email
    }}</a>
  </p>
</template>
