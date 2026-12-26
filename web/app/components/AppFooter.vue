<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
const { t } = useI18n()
const localePath = useLocalePath()
const config = useRuntimeConfig().public
const { data: operator } = useOperator()

const REPOSITORY_URL = 'https://github.com/ostendorf-cloud/ostendorf.tech'

const year = new Date().getFullYear()
const channels = computed(() => channelsFor(operator.value ?? null))
const copyright = computed(() =>
  operator.value
    ? t('footer.copyrightNamed', { year, name: operator.value.name })
    : t('footer.copyright', { year }),
)

function label(key: string, value: string): string {
  return t(`footer.social.${key}`, { value })
}
</script>

<template>
  <CustomSiteFooter
    :copyright="copyright"
    :repository-url="REPOSITORY_URL"
    :imprint-url="config.imprintUrl"
    :privacy-url="config.privacyUrl"
    :repository-label="t('footer.repository')"
    docs-label=""
    :imprint-label="t('footer.imprint')"
    :privacy-label="t('footer.privacy')"
    :links-label="t('footer.linksLabel')"
    :legal-label="t('footer.legalLabel')"
    :links="[{ to: withSlash(localePath('/terms')), label: t('footer.terms') }]"
  >
    <div class="text-foreground">
      <p class="eyebrow mb-2">{{ t('footer.social.eyebrow') }}</p>
      <ul class="flex flex-wrap gap-x-4 gap-y-1" role="list">
        <li v-for="channel in channels" :key="channel.key">
          <a
            :href="channel.href"
            class="hover:text-brand-text inline-flex min-h-11 items-center gap-2 text-sm"
            :target="channel.external ? '_blank' : undefined"
            :rel="channel.external ? 'noopener noreferrer' : undefined"
            :aria-label="label(channel.key, channel.value)"
          >
            <ChannelIcon :name="channel.key" />
            <span>{{ t(`home.contact.channels.${channel.key}.label`) }}</span>
          </a>
        </li>
      </ul>
    </div>
  </CustomSiteFooter>
</template>
