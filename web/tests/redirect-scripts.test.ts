import { readFileSync } from 'node:fs'
import { resolve } from 'node:path'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

// The redirect scripts are plain files in public/ that run in the browser. The tests run their
// source with a stubbed location, cookie, languages and fetch.
function source(name: string): string {
  return readFileSync(resolve(__dirname, '../public', name), 'utf-8')
}

interface Page {
  search?: string
  hash?: string
  cookie?: string
  languages?: string[]
  head?: string
  setting?: string
  fetch?: (url: string, init: RequestInit) => Promise<Response>
}

/** Runs a script with its environment and returns the address it replaced the page with. */
async function run(name: string, page: Page): Promise<{ replaced: string[]; fetched: unknown[] }> {
  const replaced: string[] = []
  const fetched: unknown[] = []
  const location = {
    search: page.search ?? '',
    hash: page.hash ?? '',
    href: 'https://ostendorf.tech/old/',
    replace: (url: string) => replaced.push(url),
  }
  const documentStub = {
    cookie: page.cookie ?? '',
    documentElement: {
      getAttribute: (key: string) => (key === 'data-setting' ? (page.setting ?? null) : null),
    },
    querySelector: (selector: string) =>
      selector === 'meta[http-equiv="refresh"]' && page.head !== undefined
        ? { getAttribute: () => page.head }
        : null,
  }
  const navigatorStub = { languages: page.languages ?? [], language: page.languages?.[0] ?? '' }
  const fetchStub = (url: string, init: RequestInit) => {
    fetched.push([url, init])
    return page.fetch ? page.fetch(url, init) : Promise.reject(new Error('no fetch'))
  }
  new Function('location', 'document', 'navigator', 'fetch', 'URL', source(name))(
    location,
    documentStub,
    navigatorStub,
    fetchStub,
    URL,
  )
  await vi.waitFor(() => undefined)
  await new Promise((done) => setTimeout(done, 0))
  return { replaced, fetched }
}

describe('root-redirect.js', () => {
  it.each([
    ['a stored new code', { cookie: 'site-locale=de-DE', languages: ['en-US'] }, '/de-DE/'],
    ['a stored old code', { cookie: 'a=b; site-locale=en', languages: ['de'] }, '/en-US/'],
    ['a stored old German code', { cookie: 'site-locale=de', languages: ['en'] }, '/de-DE/'],
    ['en-GB without a cookie', { languages: ['en-GB'] }, '/en-US/'],
    ['de-AT without a cookie', { languages: ['fr', 'de-AT'] }, '/de-DE/'],
    ['an unknown language', { languages: ['fr'] }, '/de-DE/'],
    ['an unknown cookie', { cookie: 'site-locale=xx', languages: ['en'] }, '/en-US/'],
    ['no language at all', {}, '/de-DE/'],
  ] as [string, Page, string][])('%s goes to %s', async (_name, page, expected) => {
    const { replaced } = await run('root-redirect.js', page)
    expect(replaced).toEqual([expected])
  })

  it('keeps the search and the hash', async () => {
    const { replaced } = await run('root-redirect.js', {
      languages: ['en'],
      search: '?a=1',
      hash: '#contact',
    })
    expect(replaced).toEqual(['/en-US/?a=1#contact'])
  })
})

describe('moved.js', () => {
  it('goes to the target of the refresh with the search and the hash', async () => {
    const { replaced } = await run('moved.js', {
      head: '0; url=/de-DE/terms/',
      search: '?a=1',
      hash: '#x',
    })
    expect(replaced).toEqual(['/de-DE/terms/?a=1#x'])
  })

  it.each([
    ['no refresh', undefined],
    ['no address', '0'],
    ['another host', '0; url=//evil.example/'],
  ])('goes nowhere with %s', async (_name, head) => {
    const { replaced } = await run('moved.js', { head })
    expect(replaced).toEqual([])
  })
})

describe('legal-redirect.js', () => {
  const answer =
    (body: unknown, ok = true) =>
    () =>
      Promise.resolve({ ok, json: () => Promise.resolve(body) } as Response)
  let errors: unknown[]
  beforeEach(() => {
    errors = []
    vi.spyOn(console, 'error').mockImplementation((e) => errors.push(e))
  })
  afterEach(() => vi.restoreAllMocks())

  it('goes to the address of the setting and reads the config without cookies and cache', async () => {
    const { replaced, fetched } = await run('legal-redirect.js', {
      setting: 'imprint_url',
      fetch: answer({ imprint_url: 'https://example.org/imprint', privacy_url: 'https://x.org/p' }),
    })
    expect(replaced).toEqual(['https://example.org/imprint'])
    expect(fetched).toEqual([['/config.json', { credentials: 'omit', cache: 'no-cache' }]])
  })

  it.each([
    ['a missing key', answer({ privacy_url: 'https://example.org/p' })],
    ['a javascript: address', answer({ imprint_url: 'javascript:alert(1)' })],
    ['a data: address', answer({ imprint_url: 'data:text/html,x' })],
    ['a value that is no string', answer({ imprint_url: 42 })],
    ['an error status', answer({ imprint_url: 'https://example.org/i' }, false)],
    ['a failed fetch', () => Promise.reject(new Error('offline'))],
  ])('goes nowhere with %s', async (_name, fetch) => {
    const { replaced } = await run('legal-redirect.js', { setting: 'imprint_url', fetch })
    expect(replaced).toEqual([])
  })

  it('goes nowhere on a page without a setting', async () => {
    const { replaced, fetched } = await run('legal-redirect.js', {})
    expect(replaced).toEqual([])
    expect(fetched).toEqual([])
  })
})
