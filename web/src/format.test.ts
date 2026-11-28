// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

import { ApiError, ErrorCode } from '@ostendorf-cloud/govue'
import { describe, expect, it } from 'vitest'

import type { LinkPreview } from './api/types'
import {
  centsToInput,
  describeError,
  errorKey,
  fieldErrorKey,
  fillFromPreview,
  formatDate,
  formatPrice,
  importReasonKey,
  inputToCents,
  localizeError,
} from './format'
import type { Translate } from './i18n'

const aPreview = (overrides: Partial<LinkPreview> = {}): LinkPreview => ({
  fetched: true,
  reason: '',
  title: 'Desk lamp',
  description: 'Warm light',
  image_url: 'https://shop.example/lamp.jpg',
  shop: 'Shop',
  price_cents: 4999,
  currency: 'CHF',
  ...overrides,
})

const empty = () => ({
  title: '',
  description: '',
  shop: '',
  price: '',
  currency: 'EUR',
  image_url: '',
})

describe('filling a form from a link preview', () => {
  it('fills every empty field and takes the currency with the price', () => {
    const target = empty()
    expect(fillFromPreview(target, aPreview())).toBe(true)
    expect(target).toEqual({
      title: 'Desk lamp',
      description: 'Warm light',
      shop: 'Shop',
      price: '49.99',
      currency: 'CHF',
      image_url: 'https://shop.example/lamp.jpg',
    })
  })

  it('never overwrites what was typed or a picture address already held', () => {
    const target = {
      title: 'My lamp',
      description: 'mine',
      shop: 'Corner',
      price: '5',
      currency: 'USD',
      image_url: 'https://shop.example/mine.jpg',
    }
    expect(fillFromPreview(target, aPreview())).toBe(false)
    expect(target).toEqual({
      title: 'My lamp',
      description: 'mine',
      shop: 'Corner',
      price: '5',
      currency: 'USD',
      image_url: 'https://shop.example/mine.jpg',
    })
  })

  it('carries the picture address without counting it as a visible change', () => {
    const target = empty()
    const onlyPicture = aPreview({
      title: '',
      description: '',
      shop: '',
      price_cents: null,
      currency: '',
    })
    expect(fillFromPreview(target, onlyPicture)).toBe(false)
    expect(target.image_url).toBe('https://shop.example/lamp.jpg')
  })

  it('treats a field of spaces as empty', () => {
    const target = { ...empty(), title: '   ' }
    fillFromPreview(target, aPreview())
    expect(target.title).toBe('Desk lamp')
  })

  it('keeps the currency when the page gave a price without one', () => {
    const target = empty()
    fillFromPreview(target, aPreview({ currency: '' }))
    expect(target.price).toBe('49.99')
    expect(target.currency).toBe('EUR')
  })

  it('leaves the price alone when the page had none', () => {
    const target = empty()
    fillFromPreview(target, aPreview({ price_cents: null, currency: '' }))
    expect(target.price).toBe('')
    expect(target.currency).toBe('EUR')
  })

  it('reports nothing filled for an empty preview', () => {
    const target = empty()
    const nothing = aPreview({
      title: '',
      description: '',
      shop: '',
      image_url: '',
      price_cents: null,
      currency: '',
    })
    expect(fillFromPreview(target, nothing)).toBe(false)
    expect(target).toEqual(empty())
  })

  it('puts markup in as text, unchanged', () => {
    const target = empty()
    fillFromPreview(target, aPreview({ title: '<img src=x onerror=alert(1)>' }))
    expect(target.title).toBe('<img src=x onerror=alert(1)>')
  })
})

describe('amounts', () => {
  it.each([
    ['19.90', 1990],
    ['19,90', 1990],
    ['19', 1900],
    ['0.5', 50],
    [' 7.05 ', 705],
    ['', null],
  ])('reads %j as %j', (typed, cents) => {
    expect(inputToCents(typed)).toBe(cents)
  })

  it.each(['free', '1.999', '-3', '1e3', '1,000.00', '9999999999'])('refuses %j', (typed) => {
    expect(inputToCents(typed)).toBeUndefined()
  })

  it('writes cents back the way they were typed', () => {
    expect(centsToInput(1990)).toBe('19.90')
    expect(centsToInput(5)).toBe('0.05')
    expect(centsToInput(null)).toBe('')
  })

  it('formats a price and a date in the language of the page', () => {
    expect(formatPrice(1990, 'EUR', 'en')).toBe('€19.90')
    expect(formatPrice(1990, 'EUR', 'de').replace(/\s/g, ' ')).toBe('19,90 €')
    expect(formatPrice(1990, 'nope', 'en')).toBe('19.90 nope')
    expect(formatDate('2030-05-01', 'en')).toBe('May 1, 2030')
    expect(formatDate('2030-05-01', 'de')).toBe('1. Mai 2030')
    expect(formatDate('garbage', 'de')).toBe('garbage')
  })
})

describe('keys for codes', () => {
  it('maps every error code to its own key and an unknown one to the generic text', () => {
    expect(errorKey('not_found')).toBe('apiErrors.not_found')
    expect(errorKey('network')).toBe('apiErrors.network')
    expect(errorKey('something_new')).toBe('errors.generic')
    // A name on the prototype is not a code.
    expect(errorKey('constructor')).toBe('errors.generic')
  })

  it('maps every field error code to its key', () => {
    expect(fieldErrorKey('too_long')).toBe('fieldErrors.too_long')
    expect(fieldErrorKey(undefined)).toBeUndefined()
    expect(fieldErrorKey('')).toBeUndefined()
    expect(fieldErrorKey('something new')).toBe('errors.generic')
  })

  it('maps a reason from a newer server like a failed import', () => {
    expect(importReasonKey('nothing_found')).toBe('wishForm.importReasons.nothing_found')
    expect(importReasonKey('something_new')).toBe('wishForm.importReasons.failed')
    expect(importReasonKey('toString')).toBe('wishForm.importReasons.failed')
  })
})

describe('describing a failure', () => {
  const apiError = (code: string) =>
    new ApiError({ code, message: 'a sentence for developers', status: 400 })

  it('holds keys so the words follow the language', () => {
    expect(describeError(apiError('unauthenticated'))).toMatchObject({
      titleKey: 'errors.signedOutTitle',
      messageKey: 'apiErrors.unauthenticated',
      signedOut: true,
    })
    expect(describeError(apiError('not_found'))).toMatchObject({
      titleKey: 'errors.notFoundTitle',
      notFound: true,
    })
    expect(describeError(new Error('boom'))).toMatchObject({
      titleKey: 'errors.loadTitle',
      messageKey: 'errors.generic',
    })
  })

  it('rebuilds a form error with the words of the active language', () => {
    const t: Translate = (key) => `[${key}]`
    const original = new ApiError({
      code: ErrorCode.invalidArgument,
      message: 'title is required',
      status: 400,
      details: { title: 'required' },
      requestId: 'req-1',
    })
    const rebuilt = localizeError(original, t)
    expect(rebuilt.message).toBe('[apiErrors.invalid_argument]')
    expect(rebuilt.details).toEqual({ title: 'required' })
    expect(rebuilt.requestId).toBe('req-1')
    expect(rebuilt.status).toBe(400)
  })

  it('turns anything else into the generic error', () => {
    const t: Translate = (key) => `[${key}]`
    const rebuilt = localizeError(new TypeError('x is undefined'), t)
    expect(rebuilt.code).toBe(ErrorCode.internal)
    expect(rebuilt.message).toBe('[errors.generic]')
  })
})
