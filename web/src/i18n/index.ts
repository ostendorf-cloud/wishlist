// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

import {
  createGovueI18n,
  useLanguage,
  type GovueI18n,
  type GovueI18nOptions,
  type NamedValues,
} from '@ostendorf-cloud/govue'
import type { ComputedRef } from 'vue'

import type { MessageKey } from './catalogue'
import { de } from './de'
import { en } from './en'

export type { Catalogue, MessageKey } from './catalogue'

/** Looks up one text of the active language. */
export type Translate = (key: MessageKey, named?: NamedValues) => string

// The app's texts live under their own namespace, next to govue's own under
// govue, so neither can overwrite the other.
const NAMESPACE = 'app'

/** The catalogues in the shape createGovueI18n merges: language, then namespace. */
export const appMessages = {
  en: { [NAMESPACE]: en },
  de: { [NAMESPACE]: de },
}

/**
 * The language layer of the app: govue's with the app's texts added. The
 * choice order is the one the issue names: what the visitor picked with the
 * switch (kept in the govue-language cookie, which the server reads for the
 * legal pages too), then the languages the browser sends in Accept-Language,
 * then German. The API takes no part: it answers with codes, never sentences.
 */
export function createAppI18n(options: GovueI18nOptions = {}): GovueI18n {
  return createGovueI18n({ storage: { kind: 'cookie' }, ...options, messages: appMessages })
}

/** The texts of the app in the active language, and the language itself. */
export function useText(): { t: Translate; locale: ComputedRef<string> } {
  const { t, locale } = useLanguage()
  return { t: (key, named) => t(`${NAMESPACE}.${key}`, named), locale }
}
