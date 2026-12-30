// SPDX-License-Identifier: Apache-2.0

import de from '../../i18n/locales/de-DE.json'
import en from '../../i18n/locales/en-US.json'

export default defineEventHandler((event) => {
  setHeader(event, 'Content-Type', 'text/html; charset=utf-8')
  const title = escapeHtml(de.notFound.title)
  return `<!doctype html>
<html lang="de-DE">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<meta name="robots" content="noindex">
<link rel="icon" href="/favicon.svg">
<title>${title}</title>
<style>
  :root { color-scheme: light dark; }
  body { margin: 0; font-family: system-ui, sans-serif; }
  main { max-width: 32rem; margin: 0 auto; padding: 3rem 1rem; }
</style>
</head>
<body>
<main>
<h1>${title} <span lang="en-US">/ ${escapeHtml(en.notFound.title)}</span></h1>
<ul>
  <li><a href="/de-DE/">${escapeHtml(de.notFound.backHome)}</a></li>
  <li><a href="/en-US/" lang="en-US">${escapeHtml(en.notFound.backHome)}</a></li>
</ul>
</main>
</body>
</html>`
})
