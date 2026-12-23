<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
import { channelsFor } from '~/utils/channels'
import type { Channel } from '~/utils/channels'

/** The ways to reach the operator. The operator channels appear when the operator is loaded. */
const { t } = useI18n()
const { data: operator } = useOperator()

const channels = computed(() => channelsFor(operator.value ?? null))

function value(channel: Channel): string {
  return channel.value || t(`home.contact.channels.${channel.key}.value`)
}

function name(channel: Channel): string {
  return t(`home.contact.channels.${channel.key}.label`)
}
</script>

<template>
  <ul :aria-label="t('home.contact.channelsLabel')" class="flex flex-col gap-3" role="list">
    <li v-for="channel in channels" :key="channel.key">
      <a
        :href="channel.href"
        class="channel-link"
        :target="channel.external ? '_blank' : undefined"
        :rel="channel.external ? 'noopener noreferrer' : undefined"
      >
        <ChannelIcon :name="channel.key" />
        <span class="flex flex-col">
          <span class="text-muted-foreground text-sm">{{ name(channel) }}</span>
          <span class="font-medium">{{ value(channel) }}</span>
        </span>
      </a>
    </li>
  </ul>
</template>
