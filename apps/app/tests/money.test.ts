// SPDX-License-Identifier: Apache-2.0

import { describe, expect, it } from 'vitest'
import { centsToInput, formatDate, formatDateTime, formatPrice, inputToCents } from '../app/utils/money'
import { mcpEndpoint } from '../app/utils/mcp'

describe('centsToInput', () => {
  it.each([
    [null, ''],
    [0, '0.00'],
    [5, '0.05'],
    [1990, '19.90'],
    [123456, '1234.56'],
  ])('%s gives %s', (cents, want) => {
    expect(centsToInput(cents)).toBe(want)
  })
})

describe('inputToCents', () => {
  it.each([
    ['19.90', 1990],
    ['19,90', 1990],
    [' 7 ', 700],
    ['7.5', 750],
    ['0', 0],
    ['', null],
    ['  ', null],
    ['abc', undefined],
    ['1.234', undefined],
    ['-1', undefined],
    ['1,2,3', undefined],
    ['1234567890', undefined],
  ])('%j gives %s', (raw, want) => {
    expect(inputToCents(raw)).toBe(want)
  })
})

describe('format', () => {
  it('formats a price in the locale', () => {
    expect(formatPrice(14990, 'EUR', 'de-DE')).toBe('149,90 €')
    expect(formatPrice(14990, 'EUR', 'en-US')).toBe('€149.90')
  })
  it('falls back for a currency code that does not exist', () => {
    expect(formatPrice(14990, '??', 'en-US')).toBe('149.90 ??')
  })
  it('formats a date without moving the day', () => {
    expect(formatDate('2030-05-01', 'en-US')).toBe('May 1, 2030')
    expect(formatDate('2030-05-01', 'de-DE')).toBe('1. Mai 2030')
    expect(formatDate('nonsense', 'en-US')).toBe('nonsense')
  })
})

describe('formatDateTime', () => {
  it('formats a moment in the given locale', () => {
    expect(formatDateTime('2027-03-14T12:30:00Z', 'en')).toMatch(/Mar 14, 2027/)
    expect(formatDateTime('2027-03-14T12:30:00Z', 'de')).toMatch(/14\.03\.2027/)
  })
  it('returns text that is no moment as it is', () => {
    expect(formatDateTime('soon', 'en')).toBe('soon')
  })
})

describe('mcpEndpoint', () => {
  it.each([
    ['', 'https://wishes.example', 'https://wishes.example/api/mcp'],
    ['http://localhost:8080', 'http://localhost:3000', 'http://localhost:8080/api/mcp'],
  ])('the API at %j on the page %s gives %s', (apiUrl, origin, want) => {
    expect(mcpEndpoint(apiUrl, origin)).toBe(want)
  })
})
