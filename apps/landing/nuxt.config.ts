// SPDX-License-Identifier: Apache-2.0

import { defaultLocale, readSettings } from './shared/settings'

// The addresses are build-time settings, read in one place: shared/settings.ts.
const settings = readSettings(process.env)
// The landing page of my-wishes. A static site: every page is rendered to HTML at build time.
export default defineNuxtConfig({
  compatibilityDate: '2026-12-01',
  devtools: { enabled: false },
  telemetry: false,

  // The shared UI library, the same version as the web app.
  extends: ['@ostendorf-cloud/ui'],

  modules: ['@nuxt/eslint', '@nuxtjs/i18n'],

  // The tokens of the product, loaded after the layer. They override the defaults of the library.
  css: ['~/assets/css/landing.css'],

  typescript: { strict: true, typeCheck: false },

  devServer: { host: '127.0.0.1', port: 3001 },

  runtimeConfig: { public: { ...settings } },

  nitro: {
    // static-server compresses nothing when a request arrives, so the build writes .gz and .br files.
    compressPublicAssets: true,
    prerender: {
      // The pages that lead to a language, the two files for search engines and the page for an
      // unknown address. The crawler finds the start pages of the languages through their links.
      // The footer holds placeholders, so it does not find the legal pages.
      routes: [
        '/index.html',
        '/imprint/index.html',
        '/privacy/index.html',
        '/en-US',
        '/de-DE',
        '/en-US/imprint',
        '/de-DE/imprint',
        '/en-US/privacy',
        '/de-DE/privacy',
        '/robots.txt',
        '/sitemap.xml',
        '/404.html',
      ],
      failOnError: true,
    },
  },

  app: {
    head: {
      meta: [{ name: 'viewport', content: 'width=device-width, initial-scale=1' }],
    },
  },

  i18n: {
    strategy: 'prefix',
    defaultLocale,
    baseUrl: settings.siteUrl,
    locales: [
      { code: 'en-US', language: 'en-US', name: 'English', file: 'en-US.json' },
      { code: 'de-DE', language: 'de-DE', name: 'Deutsch', file: 'de-DE.json' },
    ],
    detectBrowserLanguage: false,
  },
})
