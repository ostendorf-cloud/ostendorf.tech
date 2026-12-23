<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
import { FACEBOOK_PROFILE_URL, INSTAGRAM_PROFILE_URL } from '~/utils/profiles'

const { t } = useI18n()

useSeoMeta({
  title: () => t('home.meta.title'),
  description: () => t('home.meta.description'),
  ogTitle: () => t('home.meta.title'),
  ogDescription: () => t('home.meta.description'),
})

// The facts are true: a business of this name serves this area. Contact data comes from the
// operator and is not part of the prerendered page.
useSchemaOrg([
  defineOrganization({
    name: () => t('common.siteName'),
    url: 'https://ostendorf.tech/',
    logo: 'https://ostendorf.tech/favicon-32x32.png',
    sameAs: [INSTAGRAM_PROFILE_URL, FACEBOOK_PROFILE_URL],
  }),
])
</script>

<template>
  <div>
    <HomeHero />
    <HomeServices />
    <HomeImpressions />
    <HomeBands />
    <HomeAbout />
    <HomeContact />
  </div>
</template>
