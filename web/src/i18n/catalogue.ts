// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

import type { en } from './en'

/** A tree shaped like T with a string at every leaf. */
type Widen<T> = { [K in keyof T]: T[K] extends string ? string : Widen<T[K]> }

/** The shape every catalogue has: that of the English one. */
export type Catalogue = Widen<typeof en>

type Paths<T, Prefix extends string = ''> = {
  [K in keyof T & string]: T[K] extends string ? `${Prefix}${K}` : Paths<T[K], `${Prefix}${K}.`>
}[keyof T & string]

/** The dotted path of one text, for example "dashboard.title". */
export type MessageKey = Paths<Catalogue>
