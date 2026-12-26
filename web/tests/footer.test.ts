// SPDX-License-Identifier: Apache-2.0

import { afterAll, beforeAll, beforeEach, describe, expect, it } from 'vitest'
import { mockNuxtImport, mountSuspended } from '@nuxt/test-utils/runtime'
import AppFooter from '~/components/AppFooter.vue'
import { createFakeApi } from './support/fake-api'
import { holder as fake } from './support/mock-api'

mockNuxtImport('useApi', () => () => fake.current)

const IMPRINT = 'https://example.org/imprint/'
const PRIVACY = 'https://example.org/privacy/'
const REPOSITORY = 'https://github.com/ostendorf-cloud/ostendorf.tech'

/** The footer of a deployment with these two addresses. */
async function mount(imprintUrl: string, privacyUrl: string) {
  Object.assign(useRuntimeConfig().public, { imprintUrl, privacyUrl })
  return mountSuspended(AppFooter)
}

describe('footer links', () => {
  let built = {}

  beforeAll(() => {
    built = { ...useRuntimeConfig().public }
  })

  beforeEach(async () => {
    await useNuxtApp().$i18n.setLocale('en-US')
    fake.current = createFakeApi()
  })

  afterAll(() => {
    Object.assign(useRuntimeConfig().public, built)
  })

  it('shows the legal links with the addresses of the deployment', async () => {
    const wrapper = await mount(IMPRINT, PRIVACY)
    expect(wrapper.find(`a[href="${IMPRINT}"]`).text()).toBe('Imprint')
    expect(wrapper.find(`a[href="${PRIVACY}"]`).text()).toBe('Privacy')
    expect(wrapper.find('nav[aria-label="Legal"]').exists()).toBe(true)
  })

  it('shows neither legal link without an address', async () => {
    const wrapper = await mount('', '')
    const texts = wrapper.findAll('a').map((link) => link.text())
    expect(texts).not.toContain('Imprint')
    expect(texts).not.toContain('Privacy')
    expect(wrapper.find('nav[aria-label="Legal"]').exists()).toBe(false)
  })

  it.each([
    ['with the legal links', IMPRINT, PRIVACY],
    ['without the legal links', '', ''],
  ])('shows the terms and the repository %s', async (_case, imprint, privacy) => {
    const wrapper = await mount(imprint, privacy)
    const links = wrapper.find('nav[aria-label="Project links"]')
    expect(links.find('a[href="/en-US/terms/"]').text()).toBe('Terms')
    expect(links.find(`a[href="${REPOSITORY}"]`).text()).toBe('Source code on GitHub')
  })
})
