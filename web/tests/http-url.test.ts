// SPDX-License-Identifier: Apache-2.0

import { describe, expect, it } from 'vitest'

describe('isHttpUrl', () => {
  it.each(['https://example.org/a', 'http://example.org'])('accepts %s', (value) => {
    expect(isHttpUrl(value)).toBe(true)
  })

  it.each(['', '/a', 'javascript:alert(1)', 'data:text/html,a'])('refuses %j', (value) => {
    expect(isHttpUrl(value)).toBe(false)
  })
})
