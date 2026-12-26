<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
const { t } = useI18n()
const localePath = useLocalePath()
const settings = useRuntimeSettings()
const { data: operator } = useOperator()

const REPOSITORY_URL = 'https://github.com/ostendorf-cloud/ostendorf.tech'

const year = new Date().getFullYear()
const channels = computed(() => channelsFor(operator.value ?? null))

function label(key: string, value: string): string {
  return t(`footer.social.${key}`, { value })
}
</script>

<template>
  <footer class="border-border border-t py-8">
    <div class="mx-auto flex max-w-6xl flex-col gap-6 px-4">
      <div>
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

      <div class="flex flex-wrap items-center justify-between gap-x-6 gap-y-2 text-sm">
        <!-- The year of the browser wins over the year of the build. -->
        <p class="text-muted-foreground" data-allow-mismatch="text">
          {{
            operator
              ? t('footer.copyrightNamed', { year, name: operator.name })
              : t('footer.copyright', { year })
          }}
        </p>
        <nav :aria-label="t('footer.legalLabel')">
          <ul class="flex flex-wrap gap-x-4" role="list">
            <li v-if="settings.imprint_url">
              <a
                :href="settings.imprint_url"
                class="inline-flex min-h-11 items-center hover:underline"
              >
                {{ t('footer.imprint') }}
              </a>
            </li>
            <li v-if="settings.privacy_url">
              <a
                :href="settings.privacy_url"
                class="inline-flex min-h-11 items-center hover:underline"
              >
                {{ t('footer.privacy') }}
              </a>
            </li>
            <li>
              <NuxtLink
                :to="withSlash(localePath('/terms'))"
                class="inline-flex min-h-11 items-center hover:underline"
              >
                {{ t('footer.terms') }}
              </NuxtLink>
            </li>
            <li>
              <a
                :href="REPOSITORY_URL"
                target="_blank"
                rel="noopener noreferrer"
                class="inline-flex min-h-11 items-center hover:underline"
              >
                {{ t('footer.repository') }}
              </a>
            </li>
          </ul>
        </nav>
      </div>
    </div>
  </footer>
</template>
