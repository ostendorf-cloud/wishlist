// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

import { ErrorCode } from '@ostendorf-cloud/govue'
import { describe, expect, it } from 'vitest'

import codes from '../api/codes.json'
import { de } from './de'
import { en } from './en'

/** Every leaf of a catalogue as a dotted path and its text. */
function leaves(tree: object, prefix = ''): Map<string, string> {
  const found = new Map<string, string>()
  for (const [name, value] of Object.entries(tree)) {
    const path = prefix === '' ? name : `${prefix}.${name}`
    if (typeof value === 'string') {
      found.set(path, value)
    } else {
      for (const [inner, text] of leaves(value as object, path)) {
        found.set(inner, text)
      }
    }
  }
  return found
}

const placeholders = (text: string): string[] =>
  [...text.matchAll(/\{(\w+)\}/g)].map((match) => match[1] ?? '').sort()

const catalogues = { en, de }

// The codes web/src/api/codes.json lists are the ones the Go side can send:
// internal/webapp/owner/codes_test.go keeps the file equal to the Go constants.
// The two codes below never come from the server: the client raises them when
// the network fails or a call takes too long.
const clientCodes = [ErrorCode.network, ErrorCode.timeout]

describe.each(Object.entries(catalogues))('the %s catalogue', (_name, catalogue) => {
  it.each([...codes.errors, ...clientCodes])('words the API error code %s', (code) => {
    expect(catalogue.apiErrors).toHaveProperty(code)
    expect((catalogue.apiErrors as Record<string, string>)[code]?.trim()).not.toBe('')
  })

  it.each(codes.fields)('words the field error code %s', (code) => {
    expect(catalogue.fieldErrors).toHaveProperty(code)
    expect((catalogue.fieldErrors as Record<string, string>)[code]?.trim()).not.toBe('')
  })

  it.each(codes.previews)('words the import reason %s', (reason) => {
    expect(catalogue.wishForm.importReasons).toHaveProperty(reason)
    expect((catalogue.wishForm.importReasons as Record<string, string>)[reason]?.trim()).not.toBe(
      '',
    )
  })

  it.each(codes.conflicts)('words the guest conflict reason %s', (reason) => {
    expect(catalogue.guest.reasons).toHaveProperty(reason)
    expect((catalogue.guest.reasons as Record<string, string>)[reason]?.trim()).not.toBe('')
  })

  it.each(codes.tokens)('words the token refusal reason %s', (reason) => {
    expect(catalogue.settings.reasons).toHaveProperty(reason)
    expect((catalogue.settings.reasons as Record<string, string>)[reason]?.trim()).not.toBe('')
  })

  it('words no code that the server cannot send', () => {
    const known = new Set<string>([...codes.errors, ...clientCodes])
    expect(Object.keys(catalogue.apiErrors).filter((code) => !known.has(code))).toEqual([])
    expect(Object.keys(catalogue.fieldErrors).sort()).toEqual([...codes.fields].sort())
    expect(Object.keys(catalogue.wishForm.importReasons).sort()).toEqual([...codes.previews].sort())
    expect(Object.keys(catalogue.guest.reasons).sort()).toEqual([...codes.conflicts].sort())
    expect(Object.keys(catalogue.settings.reasons).sort()).toEqual([...codes.tokens].sort())
  })

  it('has no empty text', () => {
    const empty = [...leaves(catalogue)]
      .filter(([, text]) => text.trim() === '')
      .map(([key]) => key)
    expect(empty).toEqual([])
  })
})

describe('the two catalogues together', () => {
  it('have the same keys', () => {
    expect([...leaves(de).keys()].sort()).toEqual([...leaves(en).keys()].sort())
  })

  it('fill the same placeholders in every text', () => {
    const german = leaves(de)
    for (const [key, text] of leaves(en)) {
      expect(placeholders(german.get(key) ?? ''), key).toEqual(placeholders(text))
    }
  })

  it('differ in the texts, so no key was copied over untranslated', () => {
    const german = leaves(de)
    // These texts read the same in German: a loan word, a template that is only
    // placeholders, a format example. Any other key that matches is a copy.
    const sameInBoth = [
      'common.optional',
      'fields.eventDateHint',
      'fields.shop',
      'fields.url',
      'wish.forWish',
      'wishForm.priorityNormal',
    ]
    const same = [...leaves(en)].filter(([key, text]) => german.get(key) === text).map(([k]) => k)
    expect(same.sort()).toEqual(sameInBoth)
  })
})
