// SPDX-License-Identifier: Apache-2.0

export default defineEventHandler((event) => {
  setHeader(event, 'Content-Type', 'text/html; charset=utf-8')
  return `<!doctype html>
<html lang="de-DE">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<meta name="robots" content="noindex">
<link rel="icon" href="/favicon.svg">
<title>Seite nicht gefunden</title>
<style>
  :root { color-scheme: light dark; }
  body { margin: 0; font-family: system-ui, sans-serif; background: Canvas; color: CanvasText; }
  main { max-width: 32rem; margin: 0 auto; padding: 3rem 1rem; }
  a { color: LinkText; }
</style>
</head>
<body>
<main>
<h1>Seite nicht gefunden <span lang="en-US">/ Page not found</span></h1>
<ul>
  <li><a href="/de-DE/">Zur Startseite</a></li>
  <li><a href="/en-US/" lang="en-US">Back to the home page</a></li>
</ul>
</main>
</body>
</html>`
})
