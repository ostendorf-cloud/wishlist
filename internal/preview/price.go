// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

package preview

import (
	"math"
	"strconv"
	"strings"
)

// maxPriceCents refuses a price no wish has, and with it a page that puts an
// article number where the amount belongs. The owner API accepts the same.
const maxPriceCents = 1_000_000_000

// maxIntegerDigits keeps the cents arithmetic inside int64.
const maxIntegerDigits = 12

// parsePrice turns a price as a page prints it into cents, rounding half up.
// Both separator conventions appear, so the last separator decides. A single
// separator with exactly three digits behind it groups thousands ("1.234").
// The currency comes from a symbol or a bare ISO code and is returned even
// when the amount itself is unusable. A zero or negative amount is no price.
func parsePrice(s string) (cents int64, currency string, ok bool) {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0, "", false
	}
	currency = priceCurrency(s)

	number, negative := numberPart(s)
	if number == "" || negative {
		return 0, currency, false
	}
	integer, fraction, ok := splitAmount(number)
	if !ok {
		return 0, currency, false
	}
	integer = strings.TrimLeft(integer, "0")
	if len(integer) > maxIntegerDigits {
		return 0, currency, false
	}
	units := int64(0)
	if integer != "" {
		u, err := strconv.ParseInt(integer, 10, 64)
		if err != nil {
			return 0, currency, false
		}
		units = u
	}
	padded := fraction + "00"
	sub, err := strconv.ParseInt(padded[:2], 10, 64)
	if err != nil {
		return 0, currency, false
	}
	cents = units*100 + sub
	if len(fraction) > 2 && fraction[2] >= '5' {
		cents++
	}
	if cents <= 0 || cents > maxPriceCents {
		return 0, currency, false
	}
	return cents, currency, true
}

// parseJSONNumber reads a number the way JSON writes it: the dot is always
// the decimal separator, so no grouping guess is needed.
func parseJSONNumber(s string) (int64, bool) {
	f, err := strconv.ParseFloat(strings.TrimSpace(s), 64)
	if err != nil || math.IsNaN(f) || math.IsInf(f, 0) || f <= 0 {
		return 0, false
	}
	cents := math.Round(f * 100)
	if cents <= 0 || cents > maxPriceCents {
		return 0, false
	}
	return int64(cents), true
}

// numberPart cuts the digits and separators out of the text and reports a
// minus in front of them.
func numberPart(s string) (string, bool) {
	start := strings.IndexFunc(s, func(r rune) bool { return r >= '0' && r <= '9' })
	if start < 0 {
		return "", false
	}
	negative := false
	for i := start - 1; i >= 0; i-- {
		if s[i] == ' ' || s[i] == '\t' {
			continue
		}
		negative = s[i] == '-'
		break
	}
	end := start
	for end < len(s) && (isDigitByte(s[end]) || s[end] == '.' || s[end] == ',') {
		end++
	}
	return strings.TrimRight(s[start:end], ".,"), negative
}

// splitAmount separates the integer digits from the fraction digits.
func splitAmount(number string) (integer, fraction string, ok bool) {
	dots := strings.Count(number, ".")
	commas := strings.Count(number, ",")
	switch {
	case dots == 0 && commas == 0:
		return number, "", true
	case dots > 0 && commas > 0:
		// Mixed: the last separator is the decimal one, "1.234,56".
		sep := max(strings.LastIndexByte(number, '.'), strings.LastIndexByte(number, ','))
		return digitsOnly(number[:sep]), number[sep+1:], allDigits(number[sep+1:])
	case dots+commas > 1:
		// The same separator repeated is a thousands grouping, "1.234.567".
		return digitsOnly(number), "", true
	default:
		sep := max(strings.LastIndexByte(number, '.'), strings.LastIndexByte(number, ','))
		tail := number[sep+1:]
		if !allDigits(tail) {
			return "", "", false
		}
		if len(tail) == 3 {
			return digitsOnly(number), "", true
		}
		return number[:sep], tail, true
	}
}

// priceCurrency reads the currency off a symbol, or off a bare upper case ISO
// code as in "EUR 12,99".
func priceCurrency(s string) string {
	switch {
	case strings.Contains(s, "€"):
		return "EUR"
	case strings.Contains(s, "£"):
		return "GBP"
	case strings.Contains(s, "$"):
		return "USD"
	}
	for i := 0; i < len(s); {
		if !isLetterByte(s[i]) {
			i++
			continue
		}
		j := i
		for j < len(s) && isLetterByte(s[j]) {
			j++
		}
		if word := s[i:j]; knownCodes[word] {
			return word
		}
		i = j
	}
	return ""
}

// knownCodes are the currencies read off a bare code in a price text. A page
// text such as "NEU 12,99" must not turn a word into a currency, so only
// codes a shop is likely to print are accepted here. A currency a page names
// in a field of its own is checked by shape only, see normalizeCurrency.
var knownCodes = map[string]bool{
	"EUR": true, "USD": true, "GBP": true, "CHF": true, "SEK": true, "NOK": true,
	"DKK": true, "PLN": true, "CZK": true, "HUF": true, "RON": true, "BGN": true,
	"CAD": true, "AUD": true, "NZD": true, "JPY": true, "CNY": true, "TRY": true,
}

// normalizeCurrency accepts an ISO 4217 shaped code and nothing else.
func normalizeCurrency(raw string) string {
	code := strings.ToUpper(strings.TrimSpace(raw))
	if len(code) != 3 {
		return ""
	}
	for i := range 3 {
		if code[i] < 'A' || code[i] > 'Z' {
			return ""
		}
	}
	return code
}

func digitsOnly(s string) string {
	var out strings.Builder
	for i := range len(s) {
		if isDigitByte(s[i]) {
			out.WriteByte(s[i])
		}
	}
	return out.String()
}

func allDigits(s string) bool {
	if s == "" {
		return false
	}
	for i := range len(s) {
		if !isDigitByte(s[i]) {
			return false
		}
	}
	return true
}

func isDigitByte(c byte) bool { return c >= '0' && c <= '9' }

func isLetterByte(c byte) bool { return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' }
