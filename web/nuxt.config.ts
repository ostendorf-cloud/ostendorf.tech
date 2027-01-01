// SPDX-License-Identifier: Apache-2.0

// The site is prerendered with `nuxt generate`: every public page is HTML in the build output.
// The routes in server/ are prerendered, none runs at request time (skills nuxt and seo).
const SITE_URL = 'https://ostendorf.tech'

export default defineNuxtConfig({
  extends: ['@ostendorf-cloud/ui'],
  compatibilityDate: '2026-12-01',

  modules: [
    '@nuxt/eslint',
    '@nuxtjs/i18n',
    '@nuxtjs/color-mode',
    '@pinia/nuxt',
    '@pinia/colada-nuxt',
    'nuxt-site-config',
    '@nuxtjs/robots',
    '@nuxtjs/sitemap',
    'nuxt-seo-utils',
    'nuxt-schema-org',
    'nuxt-link-checker',
  ],

  css: ['~/assets/css/app.css'],

  devServer: { host: '127.0.0.1', port: 3000 },
  devtools: { enabled: false },
  telemetry: false,

  colorMode: { fallback: 'dark' },

  i18n: {
    baseUrl: SITE_URL,
    strategy: 'prefix',
    defaultLocale: 'de-DE',
    locales: [
      { code: 'de-DE', language: 'de-DE', name: 'Deutsch', file: 'de-DE.json' },
      { code: 'en-US', language: 'en-US', name: 'English', file: 'en-US.json' },
    ],
    // No cookie. The header stores a choice in the local storage, and the start pages read it.
    detectBrowserLanguage: false,
  },

  runtimeConfig: {
    public: {
      siteUrl: SITE_URL,
      // The origin of the API on its own host. Empty means /api on the host of the site.
      apiUrl: 'https://__ss_api_url__.invalid',
      // static-server fills in these legal addresses and removes links with empty settings.
      imprintUrl: 'https://__ss_imprint_url__.invalid',
      privacyUrl: 'https://__ss_privacy_url__.invalid',
    },
  },

  site: { url: SITE_URL, name: 'Simon Ostendorf Veranstaltungstechnik', trailingSlash: true },

  robots: { sitemap: [`${SITE_URL}/sitemap_index.xml`] },

  // The sitemap module cuts one sitemap per locale from the i18n setup and links them from an index.

  linkChecker: { failOnError: true, skipInspections: ['no-uppercase-chars'] },

  nitro: {
    compressPublicAssets: true,
    prerender: {
      crawlLinks: false,
      failOnError: true,
      routes: [
        '/index.html',
        '/404.html',
        '/imprint/index.html',
        '/privacy/index.html',
        '/de-DE/',
        '/en-US/',
        '/de-DE/terms/',
        '/en-US/terms/',
        '/de-DE/imprint/',
        '/en-US/imprint/',
        '/de-DE/privacy/',
        '/en-US/privacy/',
      ],
    },
  },

  typescript: { strict: true },
})
