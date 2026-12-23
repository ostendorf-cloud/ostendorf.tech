// SPDX-License-Identifier: Apache-2.0

import { beforeEach, describe, expect, it } from 'vitest'
import { flushPromises } from '@vue/test-utils'
import { mockNuxtImport, mountSuspended } from '@nuxt/test-utils/runtime'
import ContactChannels from '~/components/ContactChannels.vue'
import { createFakeApi } from './support/fake-api'
import { holder as fake } from './support/mock-api'

mockNuxtImport('useApi', () => () => fake.current)

async function mountChannels() {
  const wrapper = await mountSuspended(ContactChannels)
  await flushPromises()
  return wrapper
}

describe('contact channels', () => {
  beforeEach(async () => {
    const queryCache = useQueryCache()
    for (const entry of queryCache.getEntries()) queryCache.remove(entry)
    fake.current = createFakeApi()
  })

  it('shows phone, WhatsApp and e-mail links in German', async () => {
    await useNuxtApp().$i18n.setLocale('de-DE')
    fake.current.state.operator = {
      name: 'Muster',
      city: 'Musterstadt',
      email: 'kontakt@example.org',
      phone: '+49 123 456789',
    }
    const wrapper = await mountChannels()
    expect(wrapper.find('a[href="tel:+49123456789"]').text()).toContain('Telefon')
    const wa = wrapper.find('a[href="https://wa.me/49123456789"]')
    expect(wa.text()).toContain('WhatsApp')
    expect(wa.attributes('target')).toBe('_blank')
    expect(wa.attributes('rel')).toBe('noopener noreferrer')
    expect(wrapper.find('a[href="mailto:kontakt@example.org"]').text()).toContain('E-Mail')
    expect(wrapper.findAll('li')).toHaveLength(5)
  })

  it('shows the same links in English', async () => {
    await useNuxtApp().$i18n.setLocale('en-US')
    fake.current.state.operator = {
      name: 'Muster',
      city: 'Musterstadt',
      email: 'kontakt@example.org',
      phone: '+49 123 456789',
    }
    const wrapper = await mountChannels()
    expect(wrapper.find('a[href="tel:+49123456789"]').text()).toContain('Phone')
    expect(wrapper.find('a[href="https://wa.me/49123456789"]').text()).toContain('WhatsApp')
    expect(wrapper.find('a[href="mailto:kontakt@example.org"]').text()).toContain('Email')
  })

  it('shows only Instagram and Facebook when the operator call fails', async () => {
    await useNuxtApp().$i18n.setLocale('en-US')
    const wrapper = await mountChannels()
    const hrefs = wrapper.findAll('a').map((a) => a.attributes('href'))
    expect(hrefs).toEqual([
      'https://instagram.com/simonostendorf.vtech',
      'https://facebook.com/simonostendorf.vtech/',
    ])
  })
})
