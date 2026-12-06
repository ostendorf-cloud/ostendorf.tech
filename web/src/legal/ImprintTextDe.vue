<script setup lang="ts">
import { useI18n } from 'vue-i18n'

import OperatorAddress from '../components/OperatorAddress.vue'
import OperatorContact from '../components/OperatorContact.vue'
import { useOperator } from '../lib/operator'

// The operator comes from the deployment, see lib/operator.ts.
const operator = useOperator()
const { t } = useI18n()
</script>

<template>
  <div class="flex flex-col gap-4 text-text">
    <p class="text-text-muted">{{ t('legal.bindingNoticeDe') }}</p>

    <p v-if="!operator" role="status">
      Die Angaben zum Betreiber dieser Website werden beim Laden der Seite eingefügt und sind gerade
      nicht verfügbar. Bitte laden Sie die Seite mit aktiviertem JavaScript neu.
    </p>

    <template v-else>
      <OperatorAddress />

      <h2 class="text-xl font-semibold">Kontakt</h2>
      <OperatorContact phone-label="Telefon:" email-label="E-Mail:" />

      <template v-if="operator.vatId">
        <h2 class="text-xl font-semibold">Umsatzsteuer-ID</h2>
        <p>
          Umsatzsteuer-Identifikationsnummer gemäß §27a Umsatzsteuergesetz: {{ operator.vatId }}
        </p>
      </template>

      <h2 class="text-xl font-semibold">Redaktionell verantwortlich nach § 18 Abs. 2 MStV</h2>
      <OperatorAddress :name="operator.contentResponsible" />
    </template>

    <h2 class="text-xl font-semibold">Streitbeilegung</h2>
    <p>
      Wir sind zur Teilnahme an einem Streitbeilegungsverfahren vor einer
      Verbraucherschlichtungsstelle weder verpflichtet noch bereit.
    </p>
  </div>
</template>
