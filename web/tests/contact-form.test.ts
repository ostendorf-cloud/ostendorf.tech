// SPDX-License-Identifier: Apache-2.0

import { beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises } from '@vue/test-utils'
import type { VueWrapper } from '@vue/test-utils'
import { mockNuxtImport, mountSuspended } from '@nuxt/test-utils/runtime'
import ContactForm from '~/components/ContactForm.vue'
import { createFakeApi } from './support/fake-api'
import { holder as fake } from './support/mock-api'

mockNuxtImport('useApi', () => () => fake.current)

vi.mock('~/utils/proof-of-work', () => ({
  solveChallenge: vi.fn(async () => ({
    algorithm: 'SHA-256',
    challenge: 'c',
    number: 1,
    salt: 's',
    signature: 'x',
  })),
}))

function field(wrapper: VueWrapper, label: string) {
  const labelElement = wrapper.findAll('label').find((l) => l.text() === label)
  expect(labelElement, `label ${label}`).toBeDefined()
  return wrapper.find(`#${labelElement!.attributes('for')}`)
}

async function fill(wrapper: VueWrapper) {
  await field(wrapper, 'Name').setValue('Erika Mustermann')
  await field(wrapper, 'Email').setValue('erika@example.com')
  await field(wrapper, 'Message').setValue('Wir planen ein Fest.')
  await wrapper.find('[role="checkbox"]').trigger('click')
}

async function submit(wrapper: VueWrapper) {
  await wrapper.find('form').trigger('submit')
  await flushPromises()
}

describe('ContactForm', () => {
  beforeEach(async () => {
    await useNuxtApp().$i18n.setLocale('en-US')
    fake.current = createFakeApi()
  })

  it('shows an error per field on an empty submit and sends nothing', async () => {
    const wrapper = await mountSuspended(ContactForm)
    await submit(wrapper)
    expect(wrapper.findAll('[role="alert"]').length).toBeGreaterThan(0)
    expect(wrapper.text()).toContain('This field is required.')
    expect(wrapper.text()).toContain('Please agree to the storage of your data.')
    expect(field(wrapper, 'Name').attributes('aria-invalid')).toBe('true')
    expect(fake.current.POST).not.toHaveBeenCalled()
  })

  it('checks the shape of the email address', async () => {
    const wrapper = await mountSuspended(ContactForm)
    await fill(wrapper)
    await field(wrapper, 'Email').setValue('not-an-address')
    await submit(wrapper)
    expect(wrapper.text()).toContain('Please enter a valid email address.')
    expect(fake.current.POST).not.toHaveBeenCalled()
  })

  it('disables the button while it sends and shows the sent state afterwards', async () => {
    let release: () => void = () => {}
    fake.current.POST.mockImplementationOnce(
      () =>
        new Promise((resolve) => {
          release = () =>
            resolve({ data: undefined, response: new Response(null, { status: 204 }) })
        }),
    )
    const wrapper = await mountSuspended(ContactForm)
    await fill(wrapper)
    await wrapper.find('form').trigger('submit')
    await vi.waitFor(() => {
      const button = wrapper.find('button[type="submit"]')
      expect(button.attributes('disabled')).toBeDefined()
      expect(button.text()).toBe('Sending …')
    })
    release()
    await flushPromises()
    expect(wrapper.find('[role="status"]').text()).toContain('Message sent')
    const [path, options] = fake.current.POST.mock.calls[0] as [
      string,
      { body: Record<string, unknown> },
    ]
    expect(path).toBe('/v1/contact')
    expect(options.body).toMatchObject({ name: 'Erika Mustermann', email: 'erika@example.com' })
    expect(options.body.pow).toBeDefined()
  })

  it('maps the field errors of a 400', async () => {
    fake.current.state.contactProblem = {
      code: 'invalid_fields',
      status: 400,
      title: 'Invalid request',
      fields: { email: 'non_ascii_email', message: 'too_long' },
    }
    const wrapper = await mountSuspended(ContactForm)
    await fill(wrapper)
    await submit(wrapper)
    expect(wrapper.text()).toContain('Please enter the email address without special characters.')
    expect(wrapper.text()).toContain('The text is too long.')
    expect((field(wrapper, 'Name').element as HTMLInputElement).value).toBe('Erika Mustermann')
  })

  it('shows the general failure when a 400 names no field of the form', async () => {
    fake.current.state.contactProblem = {
      code: 'invalid_fields',
      status: 400,
      title: 'Invalid request',
      fields: { website: 'invalid' },
    }
    const wrapper = await mountSuspended(ContactForm)
    await fill(wrapper)
    await submit(wrapper)
    expect(wrapper.text()).toContain('The message could not be sent.')
    expect(wrapper.find('button[type="submit"]').text()).toBe('Try again')
  })

  it('shows the rate limit text on a 429', async () => {
    fake.current.state.contactProblem = {
      code: 'rate_limited',
      status: 429,
      title: 'Too many requests',
    }
    const wrapper = await mountSuspended(ContactForm)
    await fill(wrapper)
    await submit(wrapper)
    expect(wrapper.text()).toContain('Too many requests. Please try again in a few minutes.')
  })

  it('offers a retry after a failure and keeps the input', async () => {
    fake.current.state.contactProblem = { code: 'send_failed', status: 503, title: 'Unavailable' }
    const wrapper = await mountSuspended(ContactForm)
    await fill(wrapper)
    await submit(wrapper)
    expect(wrapper.text()).toContain('The message could not be sent.')
    expect(wrapper.find('button[type="submit"]').text()).toBe('Try again')
    expect((field(wrapper, 'Message').element as HTMLTextAreaElement).value).toBe(
      'Wir planen ein Fest.',
    )

    fake.current.state.contactProblem = undefined
    await submit(wrapper)
    expect(wrapper.find('[role="status"]').text()).toContain('Message sent')
  })
})
