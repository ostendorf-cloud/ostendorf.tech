<script setup lang="ts">
/**
 * The postal address of the operator of the deployment, as the legal pages
 * print it: name, street, postal code with city and, when the deployment
 * sets one, the country. The name can be replaced, for the section on who
 * is responsible for the content. Nothing renders until the operator is
 * loaded, so the prerendered markup holds no operator fact.
 */
import { useOperator } from '../lib/operator'

defineProps<{ name?: string }>()

const operator = useOperator()
</script>

<template>
  <p v-if="operator">
    {{ name || operator.name }}<br />
    {{ operator.street }}<br />
    {{ operator.postalCode }} {{ operator.city }}
    <template v-if="operator.country"
      ><br />
      {{ operator.country }}</template
    >
  </p>
</template>
