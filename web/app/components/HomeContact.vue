<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
const { t } = useI18n()
</script>

<template>
  <section id="contact" aria-labelledby="contact-title" class="py-8 sm:py-14">
    <SectionHeader
      id="contact-title"
      :eyebrow="t('home.contact.eyebrow')"
      :title="t('home.contact.title')"
      :lead="t('home.contact.lead')"
    />
    <div class="grid gap-6 lg:grid-cols-[minmax(0,1fr)_minmax(0,1.3fr)]">
      <ContactChannels />
      <div class="border-border bg-card flex flex-col gap-3 rounded-lg border p-4 sm:p-6">
        <ContactForm class="contact-form" />
        <!-- A browser with scripting on reads this content as text, Vue expects an element. -->
        <noscript data-allow-mismatch="children">
          <p class="text-muted-foreground text-sm">{{ t('home.contact.noscript') }}</p>
        </noscript>
      </div>
    </div>
  </section>
</template>
