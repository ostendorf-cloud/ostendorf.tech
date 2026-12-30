// SPDX-License-Identifier: Apache-2.0

import de from '../../i18n/locales/de-DE.json'

export default defineEventHandler((event) => {
  const { siteUrl } = useRuntimeConfig(event).public
  const title = de.common.siteName
  const preview = `
<meta property="og:type" content="website">
<meta property="og:url" content="${escapeHtml(new URL('/', siteUrl).href)}">
<meta property="og:title" content="${escapeHtml(title)}">
<meta property="og:description" content="${escapeHtml(de.home.meta.description)}">
<meta property="og:image" content="${escapeHtml(new URL('/og-image.png', siteUrl).href)}">
<meta property="og:image:width" content="1200">
<meta property="og:image:height" content="630">
<meta property="og:image:alt" content="${escapeHtml(de.common.socialImageAlt)}">
<meta name="twitter:card" content="summary_large_image">
`
  return languageStartPage(event, title, '/').replace('</head>', () => `${preview}</head>`)
})
