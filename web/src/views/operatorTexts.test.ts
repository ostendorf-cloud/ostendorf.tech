/**
 * The terms, the footer's copyright and the portrait's alt text name the
 * operator once it is loaded and read neutrally before. No operator fact is
 * written into the sources of these strings.
 */
import { readFileSync } from 'node:fs'
import { createGovueI18n } from '@ostendorf-cloud/govue'
import { render, screen } from '@testing-library/vue'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { createMemoryHistory } from 'vue-router'

import App from '../App.vue'
import { createAppI18n, type Locale } from '../i18n'
import de from '../i18n/locales/de.json'
import en from '../i18n/locales/en.json'
import { setOperatorForTest } from '../lib/operator'
import { requiredOperator } from '../lib/operatorFixture'
import { attachLocaleSync, createAppRouter } from '../router'

const LOCALES: Locale[] = ['de', 'en']
const year = new Date().getFullYear()

async function renderPage(locale: Locale, page: string) {
  const i18n = createAppI18n(locale)
  const router = createAppRouter(createMemoryHistory())
  attachLocaleSync(router, i18n.global.locale)
  await router.push({ name: page, params: { locale } })
  await router.isReady()
  return render(App, {
    global: { plugins: [router, i18n, createGovueI18n({ i18n, locale, formality: 'formal' })] },
  })
}

const flat = (container: Element) => (container.textContent ?? '').replace(/\s+/g, ' ')

beforeEach(() => {
  // The home page asks the feed route on mount. An empty feed is enough.
  vi.stubGlobal(
    'fetch',
    vi.fn(() =>
      Promise.resolve(
        new Response(JSON.stringify({ posts: [] }), {
          headers: { 'Content-Type': 'application/json' },
        }),
      ),
    ),
  )
})

afterEach(() => {
  setOperatorForTest(null)
  vi.unstubAllGlobals()
})

describe.each(LOCALES)('operator texts in %s', (locale) => {
  const party =
    locale === 'de'
      ? [
          'zwischen Example Operator (nachfolgend',
          'zwischen dem Betreiber dieser Website (nachfolgend',
        ]
      : [
          'between Example Operator (hereinafter',
          'between the operator of this website (hereinafter',
        ]
  const place =
    locale === 'de'
      ? [
          'Gerichtsstand für alle Streitigkeiten ist Exampletown,',
          'ist der Sitz des Auftragnehmers,',
        ]
      : ['for all disputes is Exampletown,', "is the Contractor's registered place of business,"]

  it('names the operator as the party and the city as the jurisdiction in the terms', async () => {
    setOperatorForTest(requiredOperator)
    const { container } = await renderPage(locale, 'terms')
    const text = flat(container)

    expect(text).toContain(party[0])
    expect(text).toContain(place[0])
  })

  it('keeps the terms neutral before the operator is loaded', async () => {
    setOperatorForTest(null)
    const { container } = await renderPage(locale, 'terms')
    const text = flat(container)

    expect(text).toContain(party[1])
    expect(text).toContain(place[1])
    expect(text).not.toContain('Example')
    expect(text).not.toMatch(/Ostendorf|Aachen/)
  })

  it('names the operator in the copyright', async () => {
    setOperatorForTest(requiredOperator)
    await renderPage(locale, 'terms')

    expect(screen.getByRole('contentinfo').textContent).toContain(
      `Copyright © ${year} Example Operator`,
    )
  })

  it('prints the copyright without a name before the operator is loaded', async () => {
    setOperatorForTest(null)
    await renderPage(locale, 'terms')
    const text = screen.getByRole('contentinfo').textContent ?? ''

    expect(text).toContain(`Copyright © ${year}`)
    expect(text).not.toContain('Example')
    expect(text).not.toMatch(/Ostendorf|Aachen/)
  })

  it('names the operator in the portrait alt text', async () => {
    setOperatorForTest(requiredOperator)
    const { container } = await renderPage(locale, 'home')
    const alt = container.querySelector('.portrait img')?.getAttribute('alt')

    expect(alt).toBe(
      locale === 'de' ? 'Porträt von Example Operator' : 'Portrait of Example Operator',
    )
  })

  it('words the portrait alt text neutrally before the operator is loaded', async () => {
    setOperatorForTest(null)
    const { container } = await renderPage(locale, 'home')
    const alt = container.querySelector('.portrait img')?.getAttribute('alt')

    expect(alt).toBe(locale === 'de' ? 'Porträt des Betreibers' : 'Portrait of the operator')
  })
})

describe('the sources of these strings', () => {
  const REAL = /Ostendorf|Aachen/

  it('hold no operator name or city in the terms view', () => {
    const source = readFileSync(new URL('./TermsView.vue', import.meta.url), 'utf8')
    expect(source).not.toMatch(REAL)
  })

  it.each([
    ['de', de],
    ['en', en],
  ] as const)('hold none in the %s copyright and portrait alt keys', (_name, messages) => {
    const strings = [
      messages.footer.copyright,
      messages.footer.copyrightNamed,
      messages.home.about.portraitAlt,
      messages.home.about.portraitAltNamed,
    ]
    for (const value of strings) expect(value).not.toMatch(REAL)
  })
})
