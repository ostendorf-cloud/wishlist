// SPDX-License-Identifier: Apache-2.0

package auth

import (
	"crypto/rand"
	"fmt"
	"strings"

	"github.com/ostendorf-cloud/wishlist/internal/token"
)

const (
	// RecoveryCodeCount is how many recovery codes an owner gets.
	RecoveryCodeCount = 10
	recoveryCodeChars = 10
	// crockford is the alphabet of Crockford's base32 in lower case: no i, l, o and u.
	crockford = "0123456789abcdefghjkmnpqrstvwxyz"
)

// GenerateRecoveryCodes returns n new codes, each shown as xxxxx-xxxxx. A code has 50 bits of randomness.
func GenerateRecoveryCodes(n int) ([]string, error) {
	codes := make([]string, n)
	for i := range codes {
		raw := make([]byte, recoveryCodeChars)
		if _, err := rand.Read(raw); err != nil {
			return nil, fmt.Errorf("read random bytes: %w", err)
		}
		var b strings.Builder
		for j, c := range raw {
			if j == recoveryCodeChars/2 {
				b.WriteByte('-')
			}
			b.WriteByte(crockford[c&31]) // 32 symbols, so every symbol is equally likely.
		}
		codes[i] = b.String()
	}
	return codes, nil
}

// NormalizeRecoveryCode lowers the case and removes dashes and spaces, so how a person types a code
// does not matter. It reads o as 0 and i and l as 1, like Crockford's base32 does.
func NormalizeRecoveryCode(code string) string {
	code = strings.ToLower(code)
	var b strings.Builder
	for _, r := range code {
		switch r {
		case '-', ' ':
		case 'o':
			b.WriteByte('0')
		case 'i', 'l':
			b.WriteByte('1')
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}

// HashRecoveryCode is what the database stores of a code: the SHA-256 of its normal form. The code
// has enough randomness for a fast hash, like a session token.
func HashRecoveryCode(code string) []byte { return token.Hash(NormalizeRecoveryCode(code)) }
