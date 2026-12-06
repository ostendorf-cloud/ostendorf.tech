<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { useRoute } from 'vue-router'
import { GovueLegalPage } from '@ostendorf-cloud/govue'

import ImprintTextDe from '../legal/ImprintTextDe.vue'
import ImprintTextEn from '../legal/ImprintTextEn.vue'

const route = useRoute()
const { t } = useI18n()
</script>

<template>
  <!-- The site's own skip link and language switch are in App.vue and the header. -->
  <GovueLegalPage
    page="imprint"
    :title="t('legal.imprint.title')"
    :skip-link="false"
    :language-switch="false"
  >
    <ImprintTextDe v-if="route.params.locale === 'de'" />
    <ImprintTextEn v-else />
  </GovueLegalPage>
</template>
