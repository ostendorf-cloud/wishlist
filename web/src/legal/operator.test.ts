// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

import { describe, expect, it } from 'vitest'

import { installOperator, operatorFixture, removeOperator } from '../testing'
import {
  fieldToken,
  lineTokens,
  phoneHref,
  readOperator,
  tokenOperator,
  type Operator,
} from './operator'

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

describe('the tokens of operator.Fill', () => {
  it.each([
    ['name', '__GOVUE_OPERATOR_NAME__'],
    ['postalCode', '__GOVUE_OPERATOR_POSTAL_CODE__'],
    ['vatId', '__GOVUE_OPERATOR_VAT_ID__'],
    ['contentResponsible', '__GOVUE_OPERATOR_CONTENT_RESPONSIBLE__'],
    ['dataProtection', '__GOVUE_OPERATOR_DATA_PROTECTION__'],
  ] as const)('names %s as %s', (field, token) => {
    expect(fieldToken(field)).toBe(token)
  })

  it('names the line of an optional field', () => {
    expect(lineTokens('vatId')).toEqual({
      begin: '__GOVUE_OPERATOR_BEGIN_VAT_ID__',
      end: '__GOVUE_OPERATOR_END_VAT_ID__',
    })
  })

  it('gives every field of the operator its token', () => {
    const operator = tokenOperator()

    expect(Object.keys(operator).sort()).toEqual(
      [
        'name',
        'street',
        'postalCode',
        'city',
        'email',
        'country',
        'phone',
        'representative',
        'register',
        'vatId',
        'contentResponsible',
        'dataProtection',
      ].sort(),
    )
    for (const [field, value] of Object.entries(operator)) {
      expect(value).toBe(fieldToken(field as keyof Operator))
    }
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
