<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
import { operatorPlaceholders } from '#ui/operator'

const { t, locale } = useI18n()
const localePath = useLocalePath()

useSeoMeta({
  title: () => t('legal.imprint.title'),
  description: () => t('legal.imprint.metaDescription'),
  ogTitle: () => t('legal.imprint.title'),
  ogDescription: () => t('legal.imprint.metaDescription'),
})

const germanTo = computed(() => withSlash(localePath('/imprint', 'de-DE')))
</script>

<template>
  <CustomLegalPage
    :title="t('legal.imprint.title')"
    :locale="locale"
    :operator="operatorPlaceholders"
    :missing-label="t('legal.missing')"
    :german-to="germanTo"
  >
    <CustomLegalOperator kind="imprint" :locale="locale" :operator="operatorPlaceholders" />
  </CustomLegalPage>
</template>
