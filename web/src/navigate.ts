// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

/**
 * Leaves the app for an address the router does not own: the sign in at the
 * identity provider and its end session page. A test replaces this module,
 * because jsdom does not navigate.
 */
export function leaveTo(address: string): void {
  window.location.assign(address)
}

/**
 * True for an absolute http or https address. The end session address comes
 * from the server, and the page follows nothing else: no `javascript:` and no
 * `data:` address, whatever the answer holds.
 */
export function isWebAddress(address: string): boolean {
  try {
    const { protocol } = new URL(address)
    return protocol === 'https:' || protocol === 'http:'
  } catch {
    return false
  }
}
