import { beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises } from '@vue/test-utils'
import { mountSuspended } from '@nuxt/test-utils/runtime'
import AgbPage from '~/pages/agb.vue'

describe('the old address of the terms', () => {
  beforeEach(async () => {
    await useNuxtApp().$i18n.setLocale('en')
  })

  it.each([
    ['de', '/de/agb/', '/de/terms/'],
    ['en', '/en/agb/', '/en/terms/'],
  ])('sends %s to the terms page of its language', async (locale, from, to) => {
    await useNuxtApp().$i18n.setLocale(locale as 'de' | 'en')
    const router = useRouter()
    await router.push(from)
    const wrapper = await mountSuspended(AgbPage, { route: from })
    await flushPromises()

    expect(wrapper.find('a').attributes('href')).toBe(to)
    await vi.waitFor(() => expect(router.currentRoute.value.path).toBe(to))
    expect(document.head.querySelector('meta[http-equiv="refresh"]')?.getAttribute('content')).toBe(
      `0; url=${to}`,
    )
    expect(document.head.querySelector('meta[name="robots"]')?.getAttribute('content')).toBe(
      'noindex',
    )
  })
})
