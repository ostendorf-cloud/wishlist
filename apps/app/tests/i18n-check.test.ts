// SPDX-License-Identifier: Apache-2.0

import { describe, expect, it } from 'vitest'
import {
  checkFamilies,
  compareLocales,
  findCalledKeys,
  findFixedText,
  findUnused,
  findUsage,
  flatten,
} from '../scripts/i18n-check-lib'

const en = {
  name: 'en-US',
  messages: flatten({ a: { b: 'Hello {name}', c: '{n} wish | {n} wishes' }, d: 'Text' }),
}

describe('the i18n check', () => {
  it('flattens a nested file', () => {
    expect(en.messages).toEqual({ 'a.b': 'Hello {name}', 'a.c': '{n} wish | {n} wishes', d: 'Text' })
  })

  it('finds a missing key, a changed placeholder, a changed plural and an extra key', () => {
    const de = { name: 'de-DE', messages: flatten({ a: { b: 'Hallo {who}', c: '{n} Wunsch' }, extra: 'x' }) }
    const findings = compareLocales(en, [de]).map((f) => `${f.kind}:${f.detail.split(':')[0]}`)
    expect(findings).toEqual(
      expect.arrayContaining(['placeholders:a.b', 'plural:a.c', 'missing:d', 'unknown:extra']),
    )
  })

  it('finds an empty text', () => {
    const empty = { name: 'de-DE', messages: { ...en.messages, d: ' ' } }
    expect(compareLocales(en, [empty]).map((f) => f.kind)).toContain('empty')
  })

  it('finds a key that no code uses and honors a template prefix', () => {
    const usage = findUsage(["t('a.b')", 't(`a.${x}`)'], Object.keys(en.messages))
    expect(findUnused(Object.keys(en.messages), usage).map((f) => f.detail)).toEqual(['d'])
  })

  it('reads the keys of t(), te() and messageKey()', () => {
    expect(findCalledKeys("t('a.b') + te(\"c.d\") + messageKey('e.f') + x.t('no')")).toEqual([
      'a.b',
      'c.d',
      'e.f',
    ])
  })

  it('checks a family against the values of the contract', () => {
    const keys = ['errors.code.one', 'errors.code.extra']
    const findings = checkFamilies(keys, [{ prefix: 'errors.code', values: ['one', 'two'] }])
    expect(findings.map((f) => f.detail)).toEqual(['no text for two', 'extra is not in the contract'])
  })

  it('finds fixed text in a template but not a message key', () => {
    const source = `<template><p>Hello</p><button :aria-label="t('a.b')">{{ t('a.c') }}</button><img alt="A cat"></template>`
    const details = findFixedText('x.vue', source).map((f) => f.detail)
    expect(details).toEqual(['Hello', 'alt="A cat"'])
  })
})
