// SPDX-License-Identifier: Apache-2.0

import type { H3Event } from 'h3'
import { startPage } from '#ui/start-page'

/**
 * The page at an address without a language. It sends the visitor to the stored language, else to
 * the one of the browser, else to German. `path` is the part after the language.
 */
export function languageStartPage(event: H3Event, title: string, path: string): string {
  setHeader(event, 'Content-Type', 'text/html; charset=utf-8')
  return startPage({
    locales: [
      { code: 'de-DE', name: 'Deutsch' },
      { code: 'en-US', name: 'English' },
    ],
    defaultLocale: 'de-DE',
    title,
    path,
    siteUrl: useRuntimeConfig(event).public.siteUrl,
    icon: '/favicon.svg',
  })
}
