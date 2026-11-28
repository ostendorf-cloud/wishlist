// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

import { createApp } from 'vue'
import { useTheme } from '@ostendorf-cloud/govue'

import App from './App.vue'
import { createAppI18n } from './i18n'
import { localeOfPath } from './legal/site'
import { createAppRouter } from './router'
import './styles.css'

// The theme never varies: this app ships exactly one brand, once chosen;
// see src/theme/wishlist.css. Mode starts at "system" and the header's
// switch lets the visitor override it.
useTheme({ theme: 'wishlist' })

// The language layer serves every text of the app and govue's own. A legal page
// is a URL per language, so the path decides there. Any other page follows the
// choice kept in the govue-language cookie, then the browser's languages
// (Accept-Language), then German. The same for a guest and for the owner.
createApp(App)
  .use(createAppRouter())
  .use(createAppI18n({ locale: localeOfPath(window.location.pathname) }))
  .mount('#app')
