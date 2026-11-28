// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

// Package sharetoken makes and checks the token in a guest link. The owner API
// makes one, the guest API checks its shape before it asks the store, so a
// malformed token never costs a query and is refused like an unknown one.
package sharetoken

import (
	"crypto/rand"
	"encoding/base64"
	"fmt"
)

// bytes of randomness in a token: 192 bits, which nobody guesses.
const bytes = 24

// Length is the length of every token: bytes in unpadded base64url.
const Length = 32

// New returns a fresh random token.
func New() (string, error) {
	b := make([]byte, bytes)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("share token: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

// Valid says whether s has the shape of a token this package makes. It says
// nothing about whether the token exists.
func Valid(s string) bool {
	if len(s) != Length {
		return false
	}
	for i := range len(s) {
		c := s[i]
		switch {
		case c >= 'a' && c <= 'z', c >= 'A' && c <= 'Z', c >= '0' && c <= '9', c == '-', c == '_':
		default:
			return false
		}
	}
	return true
}
