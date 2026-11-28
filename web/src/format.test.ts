// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

import { describe, expect, it } from 'vitest'

import type { LinkPreview } from './api/types'
import { centsToInput, fillFromPreview, formatDate, formatPrice, inputToCents } from './format'
import { fieldError, importReason, messages } from './messages'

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

  it('formats a price and a date for display', () => {
    expect(formatPrice(1990, 'EUR')).toBe('€19.90')
    expect(formatPrice(1990, 'nope')).toBe('19.90 nope')
    expect(formatDate('2030-05-01')).toBe('May 1, 2030')
    expect(formatDate('garbage')).toBe('garbage')
  })
})

describe('messages', () => {
  it('words every field error code the server can send', () => {
    for (const code of ['required', 'too_long', 'invalid']) {
      expect(fieldError(code)).toBe(messages.fieldErrors[code as 'required'])
    }
    expect(fieldError(undefined)).toBeUndefined()
    expect(fieldError('something new')).toBe(messages.errors.generic)
  })

  it('words every reason an import can find nothing', () => {
    const reasons = ['unreachable', 'timeout', 'status', 'not_a_page', 'nothing_found', 'failed']
    for (const reason of reasons) {
      expect(importReason(reason)).toBe(messages.wishForm.importReasons[reason as 'failed'])
    }
    // Each reason has a text of its own.
    expect(new Set(reasons.map(importReason)).size).toBe(reasons.length)
  })

  it('words a reason from a newer server like a failed import', () => {
    expect(importReason('something_new')).toBe(messages.wishForm.importReasons.failed)
  })
})
