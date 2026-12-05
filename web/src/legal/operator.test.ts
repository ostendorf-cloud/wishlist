// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

import { describe, expect, it } from 'vitest'

import { installOperator, operatorFixture, removeOperator } from '../testing'
import { addressLines, phoneHref, readOperator } from './operator'

describe('readOperator', () => {
  it('reads the operator the server wrote into the meta tag', () => {
    installOperator({ ...operatorFixture, representative: 'Max Beispiel' })

    expect(readOperator()).toEqual({ ...operatorFixture, representative: 'Max Beispiel' })
  })

  it('trims a value and drops an optional field that is blank or not a string', () => {
    installOperator(
      JSON.stringify({
        ...operatorFixture,
        name: '  Erika Mustermann ',
        phone: '   ',
        vatId: 42,
        register: '',
      }),
    )
    const operator = readOperator()

    expect(operator?.name).toBe('Erika Mustermann')
    expect(operator).not.toHaveProperty('phone')
    expect(operator).not.toHaveProperty('vatId')
    expect(operator).not.toHaveProperty('register')
  })

  it.each([
    ['an array', '[]'],
    ['null', 'null'],
    ['a string', '"text"'],
    ['broken JSON', '{"name":'],
    ['the placeholder', '__WISHLIST_OPERATOR__'],
    ['an empty object', '{}'],
  ])('returns undefined for %s', (_name, content) => {
    installOperator(content)

    expect(readOperator()).toBeUndefined()
  })

  it.each(['name', 'street', 'postalCode', 'city', 'email'] as const)(
    'returns undefined when %s is blank or missing',
    (field) => {
      installOperator({ ...operatorFixture, [field]: ' ' })
      expect(readOperator()).toBeUndefined()

      const rest: Record<string, unknown> = { ...operatorFixture }
      delete rest[field]
      installOperator(JSON.stringify(rest))
      expect(readOperator()).toBeUndefined()
    },
  )

  it('returns undefined without a tag', () => {
    removeOperator()

    expect(readOperator()).toBeUndefined()
  })

  it('reads the document it is given', () => {
    removeOperator()
    const other = document.implementation.createHTMLDocument('x')
    const meta = other.createElement('meta')
    meta.setAttribute('name', 'wishlist-operator')
    meta.setAttribute('content', JSON.stringify(operatorFixture))
    other.head.appendChild(meta)

    expect(readOperator(other)).toEqual(operatorFixture)
    expect(readOperator()).toBeUndefined()
  })
})

describe('addressLines', () => {
  it('lists street, postal code with city, and the country when set', () => {
    expect(addressLines(operatorFixture)).toEqual(['Musterstr. 12', '12345 Musterstadt', 'Germany'])
  })

  it('leaves the country out when it is not set', () => {
    expect(addressLines({ ...operatorFixture, country: undefined })).toEqual([
      'Musterstr. 12',
      '12345 Musterstadt',
    ])
  })
})

describe('phoneHref', () => {
  it.each([
    ['+49 30 1234567', 'tel:+49301234567'],
    ['030 / 1234-567', 'tel:0301234567'],
    ['(+49) 30 1234567', 'tel:49301234567'],
    ['+49 30 +1234', 'tel:+49301234'],
  ])('turns %s into %s', (phone, want) => {
    expect(phoneHref(phone)).toBe(want)
  })

  it.each(['', 'n/a', '+'])('returns undefined for %j, which holds no digit', (phone) => {
    expect(phoneHref(phone)).toBeUndefined()
  })
})
