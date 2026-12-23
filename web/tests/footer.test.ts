// SPDX-License-Identifier: Apache-2.0

import { beforeEach, describe, expect, it } from 'vitest'
import { flushPromises } from '@vue/test-utils'
import { mockNuxtImport, mountSuspended } from '@nuxt/test-utils/runtime'
import AppFooter from '~/components/AppFooter.vue'
import { createFakeApi } from './support/fake-api'
import { holder as fake } from './support/mock-api'

mockNuxtImport('useApi', () => () => fake.current)

const IMPRINT = 'https://simon-ostendorf.de/imprint'
const PRIVACY = 'https://simon-ostendorf.de/privacy'

describe('footer legal links', () => {
  beforeEach(async () => {
    await useNuxtApp().$i18n.setLocale('en-US')
    fake.current = createFakeApi()
    useRuntimeSettings().value = {}
  })

  it('has no imprint and privacy link before the settings are loaded', async () => {
    const wrapper = await mountSuspended(AppFooter)
    expect(wrapper.find(`a[href="${IMPRINT}"]`).exists()).toBe(false)
    expect(wrapper.find(`a[href="${PRIVACY}"]`).exists()).toBe(false)
  })

  it('shows both links after a good /config.json', async () => {
    const wrapper = await mountSuspended(AppFooter)
    useRuntimeSettings().value = await loadRuntimeSettings(
      (async () =>
        new Response(
          JSON.stringify({ imprint_url: IMPRINT, privacy_url: PRIVACY }),
        )) as typeof fetch,
    )
    await flushPromises()
    expect(wrapper.find(`a[href="${IMPRINT}"]`).text()).toBe('Imprint')
    expect(wrapper.find(`a[href="${PRIVACY}"]`).text()).toBe('Privacy')
  })

  it('shows none after a failed /config.json', async () => {
    const wrapper = await mountSuspended(AppFooter)
    useRuntimeSettings().value = await loadRuntimeSettings(
      (async () => new Response('nope', { status: 500 })) as typeof fetch,
    )
    await flushPromises()
    expect(wrapper.find(`a[href="${IMPRINT}"]`).exists()).toBe(false)
    expect(wrapper.find(`a[href="${PRIVACY}"]`).exists()).toBe(false)
  })
})
