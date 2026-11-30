// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

/**
 * The operator of this site: the facts the imprint and the privacy page both name. One place,
 * so the two pages cannot disagree. The address, the phone number and the VAT ID are the
 * owner's published business data. The email address is the one this site has used so far.
 * Whether it stays is an open question for the owner.
 */
export const OPERATOR = {
  name: 'Simon Ostendorf',
  street: 'Frankenstr. 8',
  postalCode: '52070',
  city: 'Aachen',
  country: 'Germany',
  phone: '+49 1573 0971784',
  phoneHref: 'tel:+4915730971784',
  email: 'info@my-wishes.de',
  vatId: 'DE362164357',
} as const

/**
 * The keys and cookies of this site that the privacy text names. The language cookie and the
 * theme key are govue's. The three session and guest cookies are set by the server
 * (internal/auth and internal/guest).
 */
export const STORAGE = {
  languageCookie: 'govue-language',
  themeKey: 'govue-theme',
  sessionCookie: '__Host-session',
  loginCookie: '__Host-login',
  guestCookie: '__Host-guest',
} as const
