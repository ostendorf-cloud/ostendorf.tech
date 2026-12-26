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
    window.localStorage.clear()
  })

  it('stays on the same page when the language changes', async () => {
    const router = useRouter()
    await router.push({ path: '/de-DE/terms/' })
    const wrapper = await mountSuspended(AppHeader, { route: '/de-DE/terms/' })
    const { locale } = useNuxtApp().$i18n
    expect(locale.value).toBe('de-DE')

    const select = wrapper.findComponent({ name: 'CustomLanguageSwitch' })
    expect(select.exists()).toBe(true)
    expect(select.props('label')).toBe('Sprache: Deutsch')
    expect(select.props('locales')).toEqual([
      { code: 'de-DE', name: 'Deutsch' },
      { code: 'en-US', name: 'English' },
    ])
    expect(select.props('modelValue')).toBe('de-DE')
    // Only a choice is stored, not the language of the page.
    expect(window.localStorage.getItem('ui-locale')).toBeNull()

    select.vm.$emit('update:modelValue', 'en-US')
    await vi.waitFor(() => expect(router.currentRoute.value.path).toBe('/en-US/terms/'))
    await flushPromises()

    expect(window.localStorage.getItem('ui-locale')).toBe('en-US')
    expect(locale.value).toBe('en-US')
    expect(wrapper.findComponent({ name: 'CustomLanguageSwitch' }).props('modelValue')).toBe(
      'en-US',
    )
    expect(wrapper.findComponent({ name: 'CustomLanguageSwitch' }).props('label')).toBe(
      'Language: English',
    )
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

    const button = wrapper.find('button[aria-label="Appearance"]')
    expect(button.exists()).toBe(true)

    // The menu is rendered into the body, outside of the wrapper.
    const items = () => [...document.querySelectorAll<HTMLElement>('[role="menuitemradio"]')]
    const checked = () =>
      items()
        .filter((item) => item.getAttribute('aria-checked') === 'true')
        .map((item) => item.textContent?.trim())
    const open = async () => {
      await button.trigger('keydown', { key: 'Enter' })
      await vi.waitFor(() => expect(items()).toHaveLength(3))
    }

    await open()
    expect(items().map((item) => item.textContent?.trim())).toEqual(['Light', 'Dark', 'System'])
    expect(checked()).toEqual(['System'])

    for (const [name, value] of [
      ['Light', 'light'],
      ['Dark', 'dark'],
      ['System', 'system'],
    ] as const) {
      items()
        .find((item) => item.textContent?.trim() === name)!
        .click()
      await vi.waitFor(() => expect(items()).toHaveLength(0))
      expect(colorMode.preference).toBe(value)
      await open()
      expect(checked()).toEqual([name])
    }
    wrapper.unmount()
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
