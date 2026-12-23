<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
import { ApiError } from '@ostendorf-tech/api-client'

type FieldName = 'name' | 'email' | 'message' | 'consent'
type Status = 'idle' | 'sending' | 'sent' | 'rate-limited' | 'failed'

const KNOWN_CODES = ['required', 'too_long', 'invalid_chars', 'non_ascii_email', 'invalid']

const { t } = useI18n()
const send = useSendContact()

const values = reactive({ name: '', email: '', message: '', website: '' })
const consent = ref(false)
const errors = ref<Partial<Record<FieldName, string>>>({})
const status = ref<Status>('idle')
const summary = ref<HTMLElement | null>(null)

const sending = computed(() => status.value === 'sending')

/** The text of a validation code. An unknown code reads as a generic hint. */
function messageFor(code: string): string {
  return t(`home.contact.form.errors.${KNOWN_CODES.includes(code) ? code : 'invalid'}`)
}

function validate(): Partial<Record<FieldName, string>> {
  const found: Partial<Record<FieldName, string>> = {}
  if (values.name.trim() === '') found.name = t('home.contact.form.errors.required')
  if (values.email.trim() === '') found.email = t('home.contact.form.errors.required')
  else if (!/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(values.email.trim()))
    found.email = t('home.contact.form.errors.email')
  if (values.message.trim() === '') found.message = t('home.contact.form.errors.required')
  if (!consent.value) found.consent = t('home.contact.form.errors.consent')
  return found
}

async function submit(): Promise<void> {
  if (sending.value) return
  errors.value = validate()
  if (Object.keys(errors.value).length > 0) {
    await nextTick()
    summary.value?.focus()
    return
  }
  status.value = 'sending'
  try {
    await send.mutateAsync({
      name: values.name.trim(),
      email: values.email.trim(),
      message: values.message.trim(),
      website: values.website,
    })
    status.value = 'sent'
  } catch (error) {
    // The input stays. A failed send never clears the form.
    if (error instanceof ApiError && error.status === 400 && Object.keys(error.fields).length > 0) {
      const mapped: Partial<Record<FieldName, string>> = {}
      for (const [field, code] of Object.entries(error.fields)) {
        if (field === 'name' || field === 'email' || field === 'message') {
          mapped[field] = messageFor(code)
        }
      }
      if (Object.keys(mapped).length === 0) {
        // No field of the form is named, so the visitor gets the general failure with a retry.
        status.value = 'failed'
        return
      }
      errors.value = mapped
      status.value = 'idle'
      await nextTick()
      summary.value?.focus()
    } else if (error instanceof ApiError && error.status === 429) {
      status.value = 'rate-limited'
    } else {
      status.value = 'failed'
    }
  }
}

function writeAnother(): void {
  values.name = ''
  values.email = ''
  values.message = ''
  values.website = ''
  consent.value = false
  errors.value = {}
  status.value = 'idle'
}

const errorList = computed(() => Object.entries(errors.value))
</script>

<template>
  <div>
    <h3 class="mb-3 text-lg font-semibold">{{ t('home.contact.formTitle') }}</h3>

    <div v-if="status === 'sent'" role="status" class="flex flex-col items-start gap-3">
      <p class="text-success-text font-semibold">{{ t('home.contact.form.sent.title') }}</p>
      <p class="text-muted-foreground">{{ t('home.contact.form.sent.text') }}</p>
      <UiButton variant="outline" size="lg" type="button" @click="writeAnother">
        {{ t('home.contact.form.sent.again') }}
      </UiButton>
    </div>

    <form v-else class="flex flex-col gap-4" novalidate @submit.prevent="submit">
      <div
        v-if="errorList.length > 0"
        ref="summary"
        tabindex="-1"
        role="alert"
        class="text-danger-text text-sm font-medium"
      >
        {{ t('home.contact.form.summary') }}
      </div>

      <UiField>
        <UiFieldLabel for="contact-name">{{ t('home.contact.form.name') }}</UiFieldLabel>
        <UiInput
          id="contact-name"
          v-model="values.name"
          autocomplete="name"
          maxlength="200"
          required
          :disabled="sending"
          :aria-invalid="errors.name ? true : undefined"
          :aria-describedby="errors.name ? 'contact-name-error' : undefined"
        />
        <UiFieldError v-if="errors.name" id="contact-name-error" :errors="[errors.name]" />
      </UiField>

      <UiField>
        <UiFieldLabel for="contact-email">{{ t('home.contact.form.email') }}</UiFieldLabel>
        <UiInput
          id="contact-email"
          v-model="values.email"
          type="email"
          autocomplete="email"
          maxlength="254"
          required
          :disabled="sending"
          :aria-invalid="errors.email ? true : undefined"
          :aria-describedby="errors.email ? 'contact-email-error' : undefined"
        />
        <UiFieldError v-if="errors.email" id="contact-email-error" :errors="[errors.email]" />
      </UiField>

      <UiField>
        <UiFieldLabel for="contact-message">{{ t('home.contact.form.message') }}</UiFieldLabel>
        <UiTextarea
          id="contact-message"
          v-model="values.message"
          rows="6"
          maxlength="5000"
          required
          :disabled="sending"
          :aria-invalid="errors.message ? true : undefined"
          :aria-describedby="errors.message ? 'contact-message-error' : undefined"
        />
        <UiFieldError v-if="errors.message" id="contact-message-error" :errors="[errors.message]" />
      </UiField>

      <!-- The honeypot. A person never sees it and a bot fills it. -->
      <div class="absolute -left-[9999px]" aria-hidden="true">
        <input
          v-model="values.website"
          type="text"
          name="website"
          tabindex="-1"
          autocomplete="off"
        />
      </div>

      <UiField orientation="horizontal">
        <UiCheckbox id="contact-consent" v-model="consent" :disabled="sending" />
        <UiFieldLabel for="contact-consent" class="font-normal">
          {{ t('home.contact.consent') }}
        </UiFieldLabel>
      </UiField>
      <UiFieldError v-if="errors.consent" :errors="[errors.consent]" />

      <p v-if="status === 'rate-limited'" role="alert" class="text-danger-text text-sm">
        {{ t('home.contact.form.rateLimited') }}
      </p>
      <p v-if="status === 'failed'" role="alert" class="text-danger-text text-sm">
        {{ t('home.contact.form.failed') }}
      </p>

      <div>
        <UiButton type="submit" size="lg" :disabled="sending">
          {{
            sending
              ? t('home.contact.form.sending')
              : status === 'failed'
                ? t('home.contact.form.retry')
                : t('home.contact.form.submit')
          }}
        </UiButton>
      </div>
    </form>
  </div>
</template>
