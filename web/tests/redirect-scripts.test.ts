// SPDX-License-Identifier: Apache-2.0

import { readFileSync } from 'node:fs'
import { resolve } from 'node:path'
import { describe, expect, it } from 'vitest'

// root-redirect.js is a plain file in public/ that runs in the browser. The tests run its source
// with a stubbed location, cookie and languages.
interface Page {
  search?: string
  hash?: string
  cookie?: string
  languages?: string[]
}

function run(page: Page): string[] {
  const replaced: string[] = []
  const location = {
    search: page.search ?? '',
    hash: page.hash ?? '',
    replace: (url: string) => replaced.push(url),
  }
  const documentStub = { cookie: page.cookie ?? '' }
  const navigatorStub = { languages: page.languages ?? [], language: page.languages?.[0] ?? '' }
  const source = readFileSync(resolve(__dirname, '../public/root-redirect.js'), 'utf-8')
  new Function('location', 'document', 'navigator', source)(location, documentStub, navigatorStub)
  return replaced
}

describe('root-redirect.js', () => {
  it.each([
    ['a stored code', { cookie: 'a=b; site-locale=en-US', languages: ['de'] }, '/en-US/'],
    ['a stored German code', { cookie: 'site-locale=de-DE', languages: ['en-US'] }, '/de-DE/'],
    ['en-GB without a cookie', { languages: ['en-GB'] }, '/en-US/'],
    ['de-AT without a cookie', { languages: ['fr', 'de-AT'] }, '/de-DE/'],
    ['an unknown language', { languages: ['fr'] }, '/de-DE/'],
    ['an unknown cookie', { cookie: 'site-locale=xx', languages: ['en'] }, '/en-US/'],
    ['a cookie with a short code', { cookie: 'site-locale=en', languages: ['de'] }, '/de-DE/'],
    ['no language at all', {}, '/de-DE/'],
  ] as [string, Page, string][])('%s goes to %s', (_name, page, expected) => {
    expect(run(page)).toEqual([expected])
  })

  it('keeps the search and the hash', () => {
    expect(run({ languages: ['en'], search: '?a=1', hash: '#contact' })).toEqual([
      '/en-US/?a=1#contact',
    ])
  })
})
