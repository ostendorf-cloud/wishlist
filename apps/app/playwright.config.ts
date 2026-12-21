// SPDX-License-Identifier: Apache-2.0

import { defineConfig, devices } from '@playwright/test'

// The suite runs the static build against a small mock API. `task check:web-e2e` builds first.
// The ports come from `scripts/web_e2e.py`, which picks free ones. A bare `playwright test` uses the defaults.
const apiPort = Number(process.env.E2E_API_PORT ?? 8787)
const appPort = Number(process.env.E2E_APP_PORT ?? 4173)

export default defineConfig({
  testDir: 'e2e',
  testMatch: '**/*.spec.ts',
  fullyParallel: false,
  workers: 1,
  retries: 0,
  reporter: [['list']],
  use: {
    baseURL: `http://127.0.0.1:${appPort}`,
    trace: 'off',
  },
  projects: [{ name: 'chromium', use: { ...devices['Desktop Chrome'] } }],
  webServer: [
    {
      command: 'node e2e/mock-api.ts',
      url: `http://127.0.0.1:${apiPort}/health`,
      reuseExistingServer: false,
    },
    {
      command: 'node e2e/static-server.ts',
      url: `http://127.0.0.1:${appPort}/config.json`,
      reuseExistingServer: false,
    },
  ],
})
