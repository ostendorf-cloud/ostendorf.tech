// SPDX-License-Identifier: Apache-2.0

import { describe, expect, it } from 'vitest'
import { channelsFor, telHref, whatsappHref } from '~/utils/channels'
import { experienceYearsFloor, fullYearsElapsed } from '~/utils/experience-years'

describe('channels', () => {
  it('lists the social profiles only without an operator', () => {
    expect(channelsFor(null).map((c) => c.key)).toEqual(['instagram', 'facebook'])
  })

  it('adds e-mail, phone and WhatsApp from the operator', () => {
    const channels = channelsFor({
      name: 'Muster',
      city: 'Musterstadt',
      email: 'kontakt@example.org',
      phone: '+49 123 456789',
    })
    expect(channels.map((c) => [c.key, c.href])).toEqual([
      ['phone', 'tel:+49123456789'],
      ['whatsapp', 'https://wa.me/49123456789'],
      ['instagram', 'https://instagram.com/simonostendorf.vtech'],
      ['email', 'mailto:kontakt@example.org'],
      ['facebook', 'https://facebook.com/simonostendorf.vtech/'],
    ])
  })

  it('leaves out the phone channels without a number', () => {
    const keys = channelsFor({ name: 'M', city: 'C', email: 'a@example.org' }).map((c) => c.key)
    expect(keys).toEqual(['instagram', 'email', 'facebook'])
  })

  it('builds links only from numbers with digits', () => {
    expect(telHref('abc')).toBe('')
    expect(whatsappHref('abc')).toBe('')
  })
})

describe('years of experience', () => {
  it('counts a year only after its anniversary', () => {
    const start = new Date(2014, 0, 1)
    expect(fullYearsElapsed(start, new Date(2026, 11, 31))).toBe(12)
    expect(fullYearsElapsed(start, new Date(2025, 11, 31))).toBe(11)
  })

  it('floors to a multiple of five', () => {
    expect(experienceYearsFloor(new Date(2026, 5, 1))).toBe(10)
    expect(experienceYearsFloor(new Date(2029, 0, 1))).toBe(15)
  })
})
