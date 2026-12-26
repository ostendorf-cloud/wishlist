// SPDX-License-Identifier: Apache-2.0

/** Settings that differ per deployment. They load at start from `/config.json`. */
export interface RuntimeSettings {
  /**
   * Origin of the API, for example `http://localhost:8080`. Empty when the API lives on the same host
   * as the app, below `/api`. No trailing slash.
   */
  api_url: string
  /** The imprint: the page of the landing page or any other address. Optional. Null means no link. */
  imprint_url: string | null
  /** The privacy policy: the page of the landing page or any other address. Optional. Null means no link. */
  privacy_url: string | null
}

export class SettingsError extends Error {
  constructor(message: string) {
    super(message)
    this.name = 'SettingsError'
  }
}

function parseUrl(source: Record<string, unknown>, field: string): URL | null {
  const raw = source[field]
  if (raw === undefined || raw === null || raw === '') return null
  let parsed: URL
  try {
    parsed = new URL(String(raw))
  } catch {
    throw new SettingsError(`${field} in config.json is not a valid URL`)
  }
  if (parsed.protocol !== 'http:' && parsed.protocol !== 'https:') {
    throw new SettingsError(`${field} in config.json must start with http or https`)
  }
  return parsed
}

/** Checks the parsed content of `config.json` and returns the settings. */
export function parseSettings(value: unknown): RuntimeSettings {
  if (typeof value !== 'object' || value === null) {
    throw new SettingsError('config.json must be a JSON object')
  }
  const source = value as Record<string, unknown>
  const api = parseUrl(source, 'api_url')
  return {
    api_url: api ? api.origin + api.pathname.replace(/\/+$/, '') : '',
    imprint_url: parseUrl(source, 'imprint_url')?.href ?? null,
    privacy_url: parseUrl(source, 'privacy_url')?.href ?? null,
  }
}

/**
 * Loads and checks `config.json`, which lives at the root of the app. `base` is the base path of the
 * app with a trailing slash. The browser must not serve the file from a cache.
 */
export async function loadSettings(fetchImpl: typeof fetch = fetch, base = '/'): Promise<RuntimeSettings> {
  const response = await fetchImpl(`${base}config.json`, { cache: 'no-store' })
  if (!response.ok) {
    throw new SettingsError(`config.json answered with status ${response.status}`)
  }
  return parseSettings(await response.json())
}
