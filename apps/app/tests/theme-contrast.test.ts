// SPDX-License-Identifier: Apache-2.0

import { readFileSync } from 'node:fs'
import { describe, expect, it } from 'vitest'

// The tokens of the app are hex values in one file. This reads them and checks the contrast of every
// pair that the components use: 4.5:1 for text, 3:1 for the border of a control and the focus ring.
const css = readFileSync(new URL('../app/assets/css/app.css', import.meta.url), 'utf8')

function tokens(selector: string): Record<string, string> {
  const start = css.indexOf(`${selector} {`)
  const block = css.slice(start, css.indexOf('}', start))
  const result: Record<string, string> = {}
  for (const match of block.matchAll(/--([\w-]+):\s*(#[0-9a-fA-F]{6});/g)) {
    result[match[1]!] = match[2]!
  }
  return result
}

function luminance(hex: string): number {
  const channels = [1, 3, 5].map((i) => parseInt(hex.slice(i, i + 2), 16) / 255)
  const [r, g, b] = channels.map((c) => (c <= 0.03928 ? c / 12.92 : ((c + 0.055) / 1.055) ** 2.4))
  return 0.2126 * r! + 0.7152 * g! + 0.0722 * b!
}

export function contrast(a: string, b: string): number {
  const [light, dark] = [luminance(a), luminance(b)].sort((x, y) => y - x)
  return (light! + 0.05) / (dark! + 0.05)
}

const textPairs: [string, string][] = [
  ['foreground', 'background'],
  ['foreground', 'card'],
  ['card-foreground', 'card'],
  ['popover-foreground', 'popover'],
  ['primary-foreground', 'primary'],
  ['secondary-foreground', 'secondary'],
  ['muted-foreground', 'background'],
  ['muted-foreground', 'card'],
  ['muted-foreground', 'muted'],
  ['accent-foreground', 'accent'],
  ['foreground', 'accent'],
  ['destructive-foreground', 'destructive'],
  ['destructive', 'background'],
  ['destructive', 'card'],
  ['sidebar-foreground', 'sidebar'],
]
const controlPairs: [string, string][] = [
  ['input', 'background'],
  ['input', 'card'],
  ['ring', 'background'],
  ['ring', 'card'],
]

describe.each([
  ['light', ':root'],
  ['dark', '.dark'],
])('the %s theme', (_name, selector) => {
  const theme = tokens(selector)

  it('defines every token it checks', () => {
    for (const name of [...textPairs, ...controlPairs].flat()) expect(theme[name], name).toBeDefined()
  })
  it.each(textPairs)('%s on %s has 4.5:1 for text', (foreground, background) => {
    expect(contrast(theme[foreground]!, theme[background]!)).toBeGreaterThanOrEqual(4.5)
  })
  it.each(controlPairs)('%s on %s has 3:1 for a control', (control, background) => {
    expect(contrast(theme[control]!, theme[background]!)).toBeGreaterThanOrEqual(3)
  })
})

describe('the two themes', () => {
  it('define the same tokens', () => {
    expect(Object.keys(tokens('.dark')).sort()).toEqual(
      Object.keys(tokens(':root'))
        .filter((k) => k !== 'radius')
        .sort(),
    )
  })
})
