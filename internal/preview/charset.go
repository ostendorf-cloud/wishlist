// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

package preview

import (
	"strings"
	"unicode/utf8"
)

// cp1252High holds the characters windows-1252 puts where iso-8859-1 has
// control codes. Without them a shop's euro sign or apostrophe turns into a
// replacement character. U+FFFD marks the five bytes cp1252 leaves undefined.
var cp1252High = [32]rune{
	'€', '�', '‚', 'ƒ', '„', '…', '†', '‡',
	'ˆ', '‰', 'Š', '‹', 'Œ', '�', 'Ž', '�',
	'�', '‘', '’', '“', '”', '•', '–', '—',
	'˜', '™', 'š', '›', 'œ', '�', 'ž', 'Ÿ',
}

// decode turns the body into UTF-8. Only the two single byte encodings
// European shops still serve are converted. Everything else is taken as
// UTF-8, which is what the parser and the database expect.
func decode(body []byte, charset string) []byte {
	switch normalizeCharset(charset) {
	case "iso-8859-1":
		return remap(body, false)
	case "windows-1252":
		return remap(body, true)
	default:
		return body
	}
}

func normalizeCharset(charset string) string {
	c := strings.ToLower(strings.Trim(strings.TrimSpace(charset), `"'`))
	switch c {
	case "iso-8859-1", "iso8859-1", "iso_8859-1", "latin1", "latin-1", "l1":
		return "iso-8859-1"
	case "windows-1252", "cp1252", "cp-1252", "win-1252", "windows1252":
		return "windows-1252"
	default:
		return c
	}
}

// remap reads every byte as a code point, which is exactly what latin-1 is,
// and lifts the cp1252 range through the table.
func remap(body []byte, cp1252 bool) []byte {
	out := make([]byte, 0, len(body)+len(body)/8)
	var buf [utf8.UTFMax]byte
	for _, b := range body {
		r := rune(b)
		if cp1252 && b >= 0x80 && b <= 0x9F {
			r = cp1252High[b-0x80]
		}
		if r < utf8.RuneSelf {
			out = append(out, byte(r))
			continue
		}
		out = append(out, buf[:utf8.EncodeRune(buf[:], r)]...)
	}
	return out
}
