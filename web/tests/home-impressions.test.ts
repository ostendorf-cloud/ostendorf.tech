// SPDX-License-Identifier: Apache-2.0

import { beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises } from '@vue/test-utils'
import { mockNuxtImport, mountSuspended } from '@nuxt/test-utils/runtime'
import HomeImpressions from '~/components/HomeImpressions.vue'
import { createFakeApi } from './support/fake-api'
import { holder as fake } from './support/mock-api'

mockNuxtImport('useApi', () => () => fake.current)

function posts(count: number) {
  return Array.from({ length: count }, (_, i) => ({
    id: `p${i}`,
    alt: `Bild ${i}`,
    permalink: `https://www.instagram.com/p/${i}/`,
  }))
}

async function render(attachTo?: HTMLElement) {
  const wrapper = await mountSuspended(HomeImpressions, { attachTo })
  await flushPromises()
  await vi.waitFor(() => expect(fake.current.GET).toHaveBeenCalled())
  await flushPromises()
  return wrapper
}

describe('HomeImpressions', () => {
  beforeEach(async () => {
    await useNuxtApp().$i18n.setLocale('en-US')
    const queryCache = useQueryCache()
    for (const entry of queryCache.getEntries()) queryCache.remove(entry)
    fake.current = createFakeApi()
  })

  it('is hidden when the feed is empty', async () => {
    const wrapper = await render()
    expect(wrapper.find('section').exists()).toBe(false)
  })

  it('is hidden when the feed fails', async () => {
    fake.current.state.feedProblem = { code: 'unavailable', status: 503, title: 'Unavailable' }
    const wrapper = await render()
    expect(wrapper.find('section').exists()).toBe(false)
  })

  it('shows the posts of the feed', async () => {
    fake.current.state.posts = posts(3)
    const wrapper = await render()
    expect(wrapper.find('h2').text()).toBe('Impressions')
    const images = wrapper.findAll('img')
    expect(images).toHaveLength(3)
    expect(images[0]?.attributes('alt')).toBe('Bild 0')
    expect(images[0]?.attributes('src')).toBe('/api/v1/instagram/p0')
    expect(images[0]?.attributes('width')).toBe('540')
    expect(wrapper.text()).not.toContain('Load more')
    const follow = wrapper.findAll('a:not(.insta-tile)').map((a) => a.attributes('href'))
    expect(follow).toEqual(['https://instagram.com/simonostendorf.vtech'])
  })

  it('loads the pictures from the host of the API', async () => {
    const config = useRuntimeConfig().public
    const before = config.apiUrl
    config.apiUrl = 'https://api.example.org'
    try {
      fake.current.state.posts = posts(1)
      const wrapper = await render()
      expect(wrapper.find('img').attributes('src')).toBe('https://api.example.org/v1/instagram/p0')
    } finally {
      config.apiUrl = before
    }
  })

  it('drops a post whose link is not http or https', async () => {
    fake.current.state.posts = [
      ...posts(1),
      { id: 'bad', alt: 'Bad', permalink: 'javascript:alert(1)' },
    ]
    const wrapper = await render()
    expect(wrapper.findAll('a.insta-tile').map((a) => a.attributes('href'))).toEqual([
      'https://www.instagram.com/p/0/',
    ])
  })

  it('focuses the first new picture when the final batch is revealed', async () => {
    fake.current.state.posts = posts(15)
    const wrapper = await render(document.body)
    try {
      expect(wrapper.findAll('img')).toHaveLength(12)
      const button = wrapper.findAll('button').find((b) => b.text() === 'Load more')
      expect(button).toBeDefined()
      button!.element.focus()
      await button!.trigger('click')
      expect(wrapper.findAll('img')).toHaveLength(15)
      expect(wrapper.find('[role="status"]').text()).toBe('3 more pictures loaded')
      expect(wrapper.text()).not.toContain('Load more')
      expect(document.activeElement?.getAttribute('href')).toBe('https://www.instagram.com/p/12/')
    } finally {
      wrapper.unmount()
    }
  })
})
