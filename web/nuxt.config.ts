// The site is prerendered with `nuxt generate`: every public page is HTML in the build output.
// No server/ directory and no Nitro route runs at request time (skills nuxt and seo).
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

  colorMode: { preference: 'system', fallback: 'dark', storageKey: 'ui-color-mode' },

  i18n: {
    baseUrl: SITE_URL,
    strategy: 'prefix',
    defaultLocale: 'de',
    locales: [
      { code: 'de', language: 'de-DE', name: 'Deutsch', file: 'de.json' },
      { code: 'en', language: 'en-US', name: 'English', file: 'en.json' },
    ],
    detectBrowserLanguage: {
      useCookie: true,
      cookieKey: 'site-locale',
      cookieSecure: true,
      redirectOn: 'root',
      fallbackLocale: 'de',
    },
  },

  site: { url: SITE_URL, name: 'Simon Ostendorf Veranstaltungstechnik', trailingSlash: true },

  robots: { sitemap: [`${SITE_URL}/sitemap_index.xml`] },

  sitemap: {
    // The module cuts one sitemap per locale from the i18n setup and links them from an index.
    // The moved pages are not indexable.
    exclude: ['/de/agb/**', '/en/agb/**', '/de/agb', '/en/agb'],
  },

  linkChecker: { failOnError: true, skipInspections: ['no-uppercase-chars'] },

  nitro: {
    compressPublicAssets: true,
    prerender: {
      crawlLinks: false,
      failOnError: true,
      routes: ['/de/', '/en/', '/de/terms/', '/en/terms/', '/de/agb/', '/en/agb/'],
    },
  },

  typescript: { strict: true },
})
