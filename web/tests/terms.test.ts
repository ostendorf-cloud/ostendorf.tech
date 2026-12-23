// SPDX-License-Identifier: Apache-2.0

import { beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises } from '@vue/test-utils'
import { mockNuxtImport, mountSuspended } from '@nuxt/test-utils/runtime'
import TermsPage from '~/pages/terms.vue'
import { createFakeApi } from './support/fake-api'
import { holder as fake } from './support/mock-api'

mockNuxtImport('useApi', () => () => fake.current)

async function render(locale: 'de-DE' | 'en-US') {
  await useNuxtApp().$i18n.setLocale(locale)
  const queryCache = useQueryCache()
  for (const entry of queryCache.getEntries()) queryCache.remove(entry)
  const wrapper = await mountSuspended(TermsPage, { route: `/${locale}/terms/` })
  await vi.waitFor(() => expect(fake.current.GET).toHaveBeenCalled())
  await flushPromises()
  return wrapper
}

describe('terms page', () => {
  beforeEach(() => {
    fake.current = createFakeApi()
  })

  it('names the party and the seat neutrally without an operator, in German', async () => {
    const wrapper = await render('de-DE')
    expect(wrapper.find('h1').text()).toBe('Allgemeine Geschäftsbedingungen')
    expect(wrapper.text()).toContain('zwischen dem Betreiber dieser Website')
    expect(wrapper.text()).toContain(
      'Gerichtsstand für alle Streitigkeiten ist der Sitz des Auftragnehmers',
    )
  })

  it('names the party and the seat neutrally without an operator, in English', async () => {
    const wrapper = await render('en-US')
    expect(wrapper.text()).toContain('between the operator of this website')
    expect(wrapper.text()).toContain("is the Contractor's registered place of business")
    expect(wrapper.find('a[href="/de-DE/terms/"]').exists()).toBe(true)
  })

  it('names the operator and the city once it is loaded', async () => {
    fake.current.state.operator = {
      name: 'Muster Veranstaltungstechnik',
      city: 'Musterstadt',
      email: 'kontakt@example.org',
    }
    const wrapper = await render('de-DE')
    expect(wrapper.text()).toContain('zwischen Muster Veranstaltungstechnik')
    expect(wrapper.text()).toContain('Gerichtsstand für alle Streitigkeiten ist Musterstadt')
    expect(wrapper.text()).not.toContain('dem Betreiber dieser Website')
  })
})
