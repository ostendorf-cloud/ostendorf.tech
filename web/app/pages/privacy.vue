<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
import {
  cloudflarePlaceholder,
  hetznerHostingPlaceholder,
  hetznerMailPlaceholder,
  operatorPlaceholders,
  selfHostingPlaceholder,
} from '#ui/operator'

const { t, locale } = useI18n()
const localePath = useLocalePath()

useSeoMeta({
  title: () => t('legal.privacy.title'),
  description: () => t('legal.privacy.metaDescription'),
  ogTitle: () => t('legal.privacy.title'),
  ogDescription: () => t('legal.privacy.metaDescription'),
})

const germanTo = computed(() => withSlash(localePath('/privacy', 'de-DE')))
</script>

<template>
  <CustomLegalPage
    :title="t('legal.privacy.title')"
    :locale="locale"
    :operator="operatorPlaceholders"
    :missing-label="t('legal.missing')"
    :german-to="germanTo"
  >
    <LegalHosting
      :locale="locale"
      :self-hosting="selfHostingPlaceholder"
      :hetzner-hosting="hetznerHostingPlaceholder"
    />
    <LegalCloudflare :locale="locale" :cloudflare="cloudflarePlaceholder" />
    <LegalController :locale="locale" :operator="operatorPlaceholders" />
    <LegalRights :locale="locale" />
    <LegalEncryption :locale="locale" :cloudflare="cloudflarePlaceholder" />
    <LegalLocalStorage :locale="locale" />
    <LegalServerLogs
      :locale="locale"
      :self-hosting="selfHostingPlaceholder"
      :hetzner-hosting="hetznerHostingPlaceholder"
    />
    <LegalContact :locale="locale" :hetzner-mail="hetznerMailPlaceholder" />
    <PrivacySite :locale="locale" />
  </CustomLegalPage>
</template>
