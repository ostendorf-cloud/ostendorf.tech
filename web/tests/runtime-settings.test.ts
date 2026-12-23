// SPDX-License-Identifier: Apache-2.0

import { describe, expect, it } from 'vitest'
import {
  RuntimeSettingsError,
  loadRuntimeSettings,
  parseRuntimeSettings,
} from '~/utils/runtime-settings'

const json = (body: unknown, status = 200) =>
  (async () => new Response(JSON.stringify(body), { status })) as unknown as typeof fetch

describe('runtime settings', () => {
  it('reads the two addresses', () => {
    expect(
      parseRuntimeSettings({
        imprint_url: 'https://simon-ostendorf.de/imprint',
        privacy_url: 'https://simon-ostendorf.de/privacy',
        other: 'ignored',
      }),
    ).toEqual({
      imprint_url: 'https://simon-ostendorf.de/imprint',
      privacy_url: 'https://simon-ostendorf.de/privacy',
    })
  })

  it('leaves out an empty value', () => {
    expect(parseRuntimeSettings({ imprint_url: '' })).toEqual({})
  })

  it.each([[null], [[]], ['text'], [{ imprint_url: 'javascript:alert(1)' }], [{ privacy_url: 5 }]])(
    'throws a typed error on %j',
    (input) => {
      expect(() => parseRuntimeSettings(input)).toThrow(RuntimeSettingsError)
    },
  )

  it('hides the links when the file is missing, not ok or broken', async () => {
    expect(await loadRuntimeSettings(json({}, 404))).toEqual({})
    expect(await loadRuntimeSettings(json({ imprint_url: 'nope' }))).toEqual({})
    expect(
      await loadRuntimeSettings((async () => Promise.reject(new Error('offline'))) as typeof fetch),
    ).toEqual({})
  })

  it('returns the settings of a good file', async () => {
    expect(await loadRuntimeSettings(json({ privacy_url: 'https://example.org/p' }))).toEqual({
      privacy_url: 'https://example.org/p',
    })
  })
})
