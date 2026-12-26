// SPDX-License-Identifier: Apache-2.0

import { beforeEach, describe, expect, it } from 'vitest'
import { mockNuxtImport, mountSuspended } from '@nuxt/test-utils/runtime'
import ImprintPage from '~/pages/imprint.vue'
import PrivacyPage from '~/pages/privacy.vue'
import { createFakeApi } from './support/fake-api'
import { holder as fake } from './support/mock-api'

mockNuxtImport('useApi', () => () => fake.current)

const CASES = [
  {
    locale: 'de-DE',
    imprint: 'Impressum',
    privacy: 'Datenschutz',
    sections: [
      'Kontaktformular',
      'Instagram-Beiträge auf dieser Website',
      'Links zu Instagram, Facebook und WhatsApp',
    ],
    contact: 'Anfrage per E-Mail oder Telefon',
    quoted: (name: string) => `„${name}“`,
  },
  {
    locale: 'en-US',
    imprint: 'Imprint',
    privacy: 'Privacy Policy',
    sections: [
      'Contact form',
      'Instagram posts on this website',
      'Links to Instagram, Facebook and WhatsApp',
    ],
    contact: 'Inquiry by email or phone',
    quoted: (name: string) => `"${name}"`,
  },
] as const

describe.each(CASES)('legal pages in $locale', (language) => {
  beforeEach(async () => {
    await useNuxtApp().$i18n.setLocale(language.locale)
    fake.current = createFakeApi()
  })

  async function render(page: typeof ImprintPage, path: string) {
    return mountSuspended(page, { route: `/${language.locale}/${path}/` })
  }

  it('has one h1 on the imprint', async () => {
    const wrapper = await render(ImprintPage, 'imprint')
    expect(wrapper.findAll('h1').map((h) => h.text())).toEqual([language.imprint])
  })

  it('has one h1 on the privacy page', async () => {
    const wrapper = await render(PrivacyPage, 'privacy')
    expect(wrapper.findAll('h1').map((h) => h.text())).toEqual([language.privacy])
  })

  it('has the sections of the site and every section they name', async () => {
    const wrapper = await render(PrivacyPage, 'privacy')
    const headings = wrapper.findAll('h2').map((h) => h.text())
    for (const section of language.sections) expect(headings).toContain(section)
    // The contact form and the WhatsApp paragraph both send the reader to the shared contact block.
    expect(headings).toContain(language.contact)
    const text = wrapper.text().replace(/\s+/g, ' ')
    expect(text.split(language.quoted(language.contact))).toHaveLength(3)
  })
})
