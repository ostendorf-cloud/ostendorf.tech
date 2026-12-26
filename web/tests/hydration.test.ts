// SPDX-License-Identifier: Apache-2.0

import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { createSSRApp } from 'vue'
import type { Component } from 'vue'
import { renderToString } from 'vue/server-renderer'
import { mockNuxtImport } from '@nuxt/test-utils/runtime'
import AppFooter from '~/components/AppFooter.vue'
import HomeAbout from '~/components/HomeAbout.vue'
import HomeContact from '~/components/HomeContact.vue'
import { createFakeApi } from './support/fake-api'
import { holder as fake } from './support/mock-api'

mockNuxtImport('useApi', () => () => fake.current)

/** An app that shares the plugins and the global components of the Nuxt app of the test. */
function ssrApp(component: Component) {
  const app = createSSRApp(component)
  const nuxt = useNuxtApp().vueApp
  const { config, provides, components, directives } = nuxt._context
  Object.assign(app._context, { provides, components, directives })
  Object.assign(app.config.globalProperties, config.globalProperties)
  // vue-i18n finds its instance through this symbol on the app.
  Object.assign(app, { __VUE_I18N_SYMBOL__: nuxt.__VUE_I18N_SYMBOL__ })
  return app
}

/** Renders at one date and hydrates at another, like a browser that opens an older build. */
async function hydrate(component: Component, built: string, opened: string) {
  vi.setSystemTime(new Date(built))
  const root = document.createElement('div')
  root.innerHTML = await renderToString(ssrApp(component))
  // A browser with scripting on reads the content of noscript as text. happy-dom does not.
  for (const element of root.querySelectorAll('noscript')) element.textContent = element.innerHTML
  vi.setSystemTime(new Date(opened))
  const app = ssrApp(component)
  app.mount(root)
  await nextTick()
  const text = root.textContent ?? ''
  app.unmount()
  return text
}

describe('hydration of the prerendered pages', () => {
  const messages: string[] = []

  beforeEach(async () => {
    await useNuxtApp().$i18n.setLocale('en-US')
    fake.current = createFakeApi()
    fake.current.state.operator = {
      name: 'Erika Mustermann',
      city: 'Musterstadt',
      email: 'erika@example.com',
    }
    vi.useFakeTimers({ toFake: ['Date'] })
    messages.length = 0
    const record = (...args: unknown[]) => void messages.push(args.map(String).join(' '))
    vi.spyOn(console, 'error').mockImplementation(record)
    vi.spyOn(console, 'warn').mockImplementation(record)
  })

  afterEach(() => {
    vi.useRealTimers()
    vi.restoreAllMocks()
  })

  const mismatches = () => messages.filter((message) => /hydrat/i.test(message))

  it('accepts the hint for visitors without JavaScript', async () => {
    await hydrate(HomeContact, '2026-12-26', '2026-12-26')
    expect(mismatches()).toEqual([])
  })

  it('shows the current year in the footer of an older build', async () => {
    const text = await hydrate(AppFooter, '2026-12-26', '2027-02-01')
    expect(text).toContain('© 2027')
    expect(mismatches()).toEqual([])
  })

  it('shows the current years of experience of an older build', async () => {
    const text = await hydrate(HomeAbout, '2026-12-26', '2029-02-01')
    expect(text).toContain('15+')
    expect(mismatches()).toEqual([])
  })
})
