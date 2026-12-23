// SPDX-License-Identifier: Apache-2.0

import { beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises } from '@vue/test-utils'
import { mockNuxtImport, mountSuspended } from '@nuxt/test-utils/runtime'
import AppHeader from '~/components/AppHeader.vue'
import { createFakeApi } from './support/fake-api'
import { holder as fake } from './support/mock-api'

mockNuxtImport('useApi', () => () => fake.current)

describe('language switch', () => {
  beforeEach(() => {
    fake.current = createFakeApi()
  })

  it('stays on the same page when the language changes', async () => {
    const router = useRouter()
    await router.push({ path: '/de-DE/terms/' })
    const wrapper = await mountSuspended(AppHeader, { route: '/de-DE/terms/' })
    const { locale } = useNuxtApp().$i18n
    expect(locale.value).toBe('de-DE')

    const select = wrapper.findComponent({ name: 'CustomLanguageSwitch' })
    expect(select.exists()).toBe(true)
    expect(select.props('label')).toBe('Sprache')
    expect(select.props('locales')).toEqual([
      { code: 'de-DE', name: 'Deutsch' },
      { code: 'en-US', name: 'English' },
    ])
    expect(select.props('modelValue')).toBe('de-DE')

    select.vm.$emit('update:modelValue', 'en-US')
    await vi.waitFor(() => expect(router.currentRoute.value.path).toBe('/en-US/terms/'))
    await flushPromises()

    expect(locale.value).toBe('en-US')
    expect(wrapper.findComponent({ name: 'CustomLanguageSwitch' }).props('modelValue')).toBe(
      'en-US',
    )
    expect(wrapper.findComponent({ name: 'CustomLanguageSwitch' }).props('label')).toBe('Language')
  })
})

describe('theme switch', () => {
  beforeEach(async () => {
    await useNuxtApp().$i18n.setLocale('en-US')
    useColorMode().preference = 'system'
  })

  it('starts on system and follows each choice', async () => {
    const wrapper = await mountSuspended(AppHeader)
    const colorMode = useColorMode()
    expect(colorMode.preference).toBe('system')

    const item = (name: string) => wrapper.find(`button[aria-label="${name}"]`)
    expect(item('System').attributes('data-state')).toBe('on')

    for (const [name, value] of [
      ['Light', 'light'],
      ['Dark', 'dark'],
      ['System', 'system'],
    ] as const) {
      await item(name).trigger('click')
      await flushPromises()
      expect(colorMode.preference).toBe(value)
      expect(item(name).attributes('data-state')).toBe('on')
      for (const other of ['Light', 'Dark', 'System'].filter((n) => n !== name)) {
        expect(item(other).attributes('data-state')).toBe('off')
      }
    }
  })
})

describe('header navigation', () => {
  beforeEach(async () => {
    await useNuxtApp().$i18n.setLocale('en-US')
    fake.current = createFakeApi()
  })

  it('has no Impressions entry without posts', async () => {
    const wrapper = await mountSuspended(AppHeader, { route: '/en-US/' })
    await flushPromises()
    const links = wrapper.findAll('nav a').map((a) => a.text())
    expect(links).toContain('Services')
    expect(links).not.toContain('Impressions')
  })
})
