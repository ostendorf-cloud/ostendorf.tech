<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'

import OperatorAddress from '../components/OperatorAddress.vue'
import OperatorContact from '../components/OperatorContact.vue'
import { useOperator } from '../lib/operator'

// The operator comes from the deployment, see lib/operator.ts.
const operator = useOperator()
const router = useRouter()
const { t } = useI18n()

const germanHref = computed(
  () => router.resolve({ name: 'imprint', params: { locale: 'de' } }).href,
)
</script>

<template>
  <div class="flex flex-col gap-4 text-text">
    <p class="text-text-muted">
      {{ t('legal.bindingNotice') }}
      <a class="text-accent-text hover:underline" :href="germanHref">{{ t('legal.viewGerman') }}</a>
    </p>

    <p v-if="!operator" role="status">
      The details of the operator of this website are added when the page loads and are not
      available right now. Please reload the page with JavaScript enabled.
    </p>

    <template v-else>
      <OperatorAddress />

      <h2 class="text-xl font-semibold">Contact</h2>
      <OperatorContact phone-label="Phone:" email-label="Email:" />

      <template v-if="operator.vatId">
        <h2 class="text-xl font-semibold">VAT ID</h2>
        <p>VAT identification number per Section 27a of the German VAT Act: {{ operator.vatId }}</p>
      </template>

      <h2 class="text-xl font-semibold">
        Editorially responsible under Section 18(2) of the German Interstate Media Treaty (MStV)
      </h2>
      <OperatorAddress :name="operator.contentResponsible" />
    </template>

    <h2 class="text-xl font-semibold">Dispute resolution</h2>
    <p>
      We are neither obliged nor willing to take part in dispute resolution proceedings before a
      consumer arbitration board.
    </p>
  </div>
</template>
