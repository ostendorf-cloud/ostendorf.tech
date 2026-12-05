<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute, useRouter } from 'vue-router'
import { GovueLegalPage } from '@ostendorf-cloud/govue'

import OperatorAddress from '../components/OperatorAddress.vue'
import OperatorContact from '../components/OperatorContact.vue'
import { useOperator } from '../lib/operator'

const operator = useOperator()
const route = useRoute()
const router = useRouter()
const { t } = useI18n()

const germanHref = computed(
  () => router.resolve({ name: 'imprint', params: { locale: 'de' } }).href,
)
</script>

<template>
  <!-- The site's own skip link and language switch are in App.vue and the header. -->
  <GovueLegalPage
    page="imprint"
    :title="t('legal.imprint.title')"
    :skip-link="false"
    :language-switch="false"
  >
    <div v-if="route.params.locale === 'de'" class="flex flex-col gap-4 text-text">
      <p class="text-text-muted">{{ t('legal.bindingNoticeDe') }}</p>

      <OperatorAddress />

      <h2 class="text-xl font-semibold">Kontakt</h2>
      <OperatorContact phone-label="Telefon:" email-label="E-Mail:" />

      <template v-if="operator?.vatId">
        <h2 class="text-xl font-semibold">Umsatzsteuer-ID</h2>
        <p>
          Umsatzsteuer-Identifikationsnummer gemäß §27a Umsatzsteuergesetz: {{ operator.vatId }}
        </p>
      </template>

      <h2 class="text-xl font-semibold">Redaktionell verantwortlich nach § 18 Abs. 2 MStV</h2>
      <OperatorAddress :name="operator?.contentResponsible" />

      <h2 class="text-xl font-semibold">Streitbeilegung</h2>
      <p>
        Wir sind zur Teilnahme an einem Streitbeilegungsverfahren vor einer
        Verbraucherschlichtungsstelle weder verpflichtet noch bereit.
      </p>
    </div>

    <div v-else class="flex flex-col gap-4 text-text">
      <p class="text-text-muted">
        {{ t('legal.bindingNotice') }}
        <a class="text-accent-text hover:underline" :href="germanHref">{{
          t('legal.viewGerman')
        }}</a>
      </p>

      <OperatorAddress />

      <h2 class="text-xl font-semibold">Contact</h2>
      <OperatorContact phone-label="Phone:" email-label="Email:" />

      <template v-if="operator?.vatId">
        <h2 class="text-xl font-semibold">VAT ID</h2>
        <p>VAT identification number per Section 27a of the German VAT Act: {{ operator.vatId }}</p>
      </template>

      <h2 class="text-xl font-semibold">
        Editorially responsible under Section 18(2) of the German Interstate Media Treaty (MStV)
      </h2>
      <OperatorAddress :name="operator?.contentResponsible" />

      <h2 class="text-xl font-semibold">Dispute resolution</h2>
      <p>
        We are neither obliged nor willing to take part in dispute resolution proceedings before a
        consumer arbitration board.
      </p>
    </div>
  </GovueLegalPage>
</template>
