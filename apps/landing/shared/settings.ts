// SPDX-License-Identifier: Apache-2.0

// The build-time settings of the landing page, in one place. The page, the sitemap and the
// canonical links read the addresses from here, and nothing else holds an address.
//
// The image is built once. Its build sets every variable to a placeholder of the file server, and
// the file server writes the real value into the files when the container starts. A build for
// development or for the tests takes the defaults below.

export const locales = ['en-US', 'de-DE'] as const
export type LocaleCode = (typeof locales)[number]
export const defaultLocale: LocaleCode = 'en-US'

export interface Settings {
  /** The public address of this site, with its path. Canonical links, alternate links and the sitemap carry it. */
  siteUrl: string
  /** The web app. The buttons that open the app link to it. It is only a link. */
  appUrl: string
  /** The source repository. */
  repositoryUrl: string
  /** The imprint and the privacy policy, hosted by the operator. Empty means no link. */
  imprintUrl: string
  privacyUrl: string
  /** The base path in the files the build writes by hand: the root page. Empty at the root of a host. */
  basePath: string
}

const defaults: Settings = {
  siteUrl: 'https://my-wishes.de',
  appUrl: 'https://app.my-wishes.de',
  repositoryUrl: 'https://github.com/ostendorf-cloud/wishlist',
  imprintUrl: 'https://simon-ostendorf.de/imprint',
  privacyUrl: 'https://simon-ostendorf.de/privacy',
  basePath: '',
}

// The environment variable of each setting.
export const variables: Record<keyof Settings, string> = {
  siteUrl: 'WISHLIST_LANDING_URL',
  appUrl: 'WISHLIST_APP_URL',
  repositoryUrl: 'WISHLIST_REPOSITORY_URL',
  imprintUrl: 'WISHLIST_IMPRINT_URL',
  privacyUrl: 'WISHLIST_PRIVACY_URL',
  basePath: 'WISHLIST_LANDING_BASE',
}

// A setting that may be empty, and a setting that is a plain value and no address.
const optional: (keyof Settings)[] = ['basePath', 'imprintUrl', 'privacyUrl']
const plain: (keyof Settings)[] = ['basePath']
// The legal pages have a default. A variable that is set and empty removes the link, one that is not set keeps the default.
const legal: (keyof Settings)[] = ['imprintUrl', 'privacyUrl']

/** Checks that a value is an http or https address and returns it without a trailing slash. */
export function normalizeUrl(name: string, value: string): string {
  let url: URL
  try {
    url = new URL(value)
  } catch {
    throw new Error(`${name} is not an address: ${value}`)
  }
  if (url.protocol !== 'http:' && url.protocol !== 'https:') {
    throw new Error(`${name} must start with http:// or https://: ${value}`)
  }
  if (url.search !== '' || url.hash !== '') {
    throw new Error(`${name} must have no query and no fragment: ${value}`)
  }
  return value.replace(/\/+$/, '')
}

/**
 * Reads the settings from the environment of the build. An empty variable counts as unset, except
 * for a legal page: a variable that is set and empty removes that link.
 */
export function readSettings(env: Record<string, string | undefined>): Settings {
  const result = { ...defaults }
  for (const key of Object.keys(variables) as (keyof Settings)[]) {
    const name = variables[key]
    const value = env[name]?.trim()
    if (legal.includes(key) && env[name] !== undefined && value === '') {
      // A legal page that is set to an empty value is switched off: no link.
      result[key] = ''
    } else if (!value && optional.includes(key)) {
      result[key] = defaults[key]
    } else if (plain.includes(key)) {
      result[key] = value ?? ''
    } else {
      result[key] = normalizeUrl(name, value || defaults[key])
    }
  }
  return result
}

/**
 * The address of this site in one locale. The prerender writes each page as `<locale>/index.html`, so
 * the file server answers the path without a trailing slash with a redirect. The address that is named
 * (canonical, alternates, sitemap, Open Graph) is the one that answers 200: it ends with a slash.
 */
export function pageUrl(settings: Settings, locale: string): string {
  return `${settings.siteUrl}/${locale}/`
}
