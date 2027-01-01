// SPDX-License-Identifier: Apache-2.0

import { describe, expect, it } from 'vitest'
import { apiBaseUrl } from '~/utils/api-base-url'

describe('apiBaseUrl', () => {
  it('is the prefix on the host of the site without a setting', () => {
    expect(apiBaseUrl('')).toBe('/api')
    expect(apiBaseUrl('https://__ss_api_url__.invalid')).toBe('/api')
  })

  it('is the origin of the API without a prefix', () => {
    expect(apiBaseUrl('https://api.example.org')).toBe('https://api.example.org')
    expect(apiBaseUrl('http://localhost:8082/')).toBe('http://localhost:8082')
  })
})
