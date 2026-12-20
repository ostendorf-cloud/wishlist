// SPDX-License-Identifier: Apache-2.0

import { describe, expect, it } from 'vitest'
import { ApiError, errorCodes, fieldErrorCodes } from '@wishlist/api-client'
import { errorMessageKey } from '../app/utils/error-code'
import { describeFailure, fieldMessageKey } from '../app/utils/form-errors'
import en from '../i18n/locales/en-US.json'

describe('error messages', () => {
  it.each(errorCodes)('the code %s has a text', (code) => {
    const key = errorMessageKey(code)
    expect(key).toBe(`errors.code.${code}`)
    expect((en.errors.code as Record<string, string>)[code]).toBeTruthy()
  })
  it.each(fieldErrorCodes)('the field code %s has a text', (code) => {
    expect((en.errors.field as Record<string, string>)[code]).toBeTruthy()
    expect(fieldMessageKey(code)).toBe(`errors.field.${code}`)
  })
  it('gives an unknown code the generic text', () => {
    expect(errorMessageKey('brand_new')).toBe('errors.code.unknown')
    expect(errorMessageKey(null)).toBe('errors.code.unknown')
    expect(fieldMessageKey('brand_new')).toBe('errors.field.unknown')
  })
  it('describes a failure by its code and its fields', () => {
    const error = new ApiError('validation_failed', 400, 'x', {
      type: 't',
      title: 'x',
      status: 400,
      code: 'validation_failed',
      errors: [
        { field: 'title', code: 'required' },
        { field: 'title', code: 'too_long' },
      ],
    })
    expect(describeFailure(error)).toEqual({
      code: 'validation_failed',
      messageKey: 'errors.code.validation_failed',
      fields: { title: 'errors.field.required' },
    })
  })
  it('describes anything else as a network failure', () => {
    expect(describeFailure(new TypeError('Failed to fetch'))).toMatchObject({
      code: 'network',
      messageKey: 'errors.network',
    })
  })
})
