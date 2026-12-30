// SPDX-License-Identifier: Apache-2.0

const title = 'Simon Ostendorf Veranstaltungstechnik'
const preview = `
<meta property="og:type" content="website">
<meta property="og:url" content="https://ostendorf.tech/">
<meta property="og:title" content="${title}">
<meta property="og:description" content="Ton, Licht und Video für Veranstaltungen in Aachen und Umgebung.">
<meta property="og:image" content="https://ostendorf.tech/og-image.png">
<meta property="og:image:width" content="1200">
<meta property="og:image:height" content="630">
<meta property="og:image:alt" content="Logo von ${title}">
<meta name="twitter:card" content="summary_large_image">
`

export default defineEventHandler((event) =>
  languageStartPage(event, title, '/').replace('</head>', `${preview}</head>`),
)
