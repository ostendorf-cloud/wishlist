// SPDX-License-Identifier: Apache-2.0

package auth

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha1" //nolint:gosec // RFC 6238 and every authenticator app use HMAC-SHA1 for TOTP.
	"crypto/subtle"
	"encoding/base32"
	"encoding/binary"
	"fmt"
	"net/url"
	"strings"
	"time"
)

const (
	totpSecretBytes = 20
	totpDigits      = 6
	// TOTPPeriod is the length of one step of a code.
	TOTPPeriod = 30 * time.Second
)

var base32NoPadding = base32.StdEncoding.WithPadding(base32.NoPadding)

// GenerateSecret returns a new random secret of 20 bytes, the size of the SHA-1 block output.
func GenerateSecret() ([]byte, error) {
	secret := make([]byte, totpSecretBytes)
	if _, err := rand.Read(secret); err != nil {
		return nil, fmt.Errorf("read random bytes: %w", err)
	}
	return secret, nil
}

// EncodeSecret returns the secret in base32 without padding, the form an authenticator app takes.
func EncodeSecret(secret []byte) string { return base32NoPadding.EncodeToString(secret) }

// ProvisioningURI returns the otpauth:// URI of a secret, which a QR code carries to the app.
func ProvisioningURI(issuer, account string, secret []byte) string {
	query := "secret=" + EncodeSecret(secret) +
		"&issuer=" + url.QueryEscape(issuer) +
		"&algorithm=SHA1&digits=" + fmt.Sprint(totpDigits) +
		"&period=" + fmt.Sprint(int(TOTPPeriod.Seconds()))
	return "otpauth://totp/" + url.PathEscape(issuer) + ":" + url.PathEscape(account) + "?" + query
}

// Step returns the number of the step of 30 seconds that holds t.
func Step(t time.Time) int64 { return t.Unix() / int64(TOTPPeriod.Seconds()) }

// CodeAt returns the code of a step: HOTP of RFC 4226 with the step as counter, six digits.
func CodeAt(secret []byte, step int64) string {
	mac := hmac.New(sha1.New, secret)
	var counter [8]byte
	binary.BigEndian.PutUint64(counter[:], uint64(step)) //nolint:gosec // A step is never negative.
	mac.Write(counter[:])
	sum := mac.Sum(nil)
	offset := sum[len(sum)-1] & 0x0f
	value := binary.BigEndian.Uint32(sum[offset:offset+4]) & 0x7fffffff
	return fmt.Sprintf("%0*d", totpDigits, value%1_000_000)
}

// NormalizeCode trims a code and removes the spaces inside it. ok is false unless six digits remain.
func NormalizeCode(code string) (string, bool) {
	code = strings.ReplaceAll(strings.TrimSpace(code), " ", "")
	if len(code) != totpDigits {
		return "", false
	}
	for _, r := range code {
		if r < '0' || r > '9' {
			return "", false
		}
	}
	return code, true
}

// MatchStep finds the step of the code among the steps before, at and after now, to allow for a clock
// that is a little off. It compares every step in constant time. When two steps give the same code it
// returns the larger one.
func MatchStep(secret []byte, code string, now time.Time) (step int64, ok bool) {
	code, valid := NormalizeCode(code)
	if !valid {
		return 0, false
	}
	current := Step(now)
	for s := current - 1; s <= current+1; s++ {
		if subtle.ConstantTimeCompare([]byte(CodeAt(secret, s)), []byte(code)) == 1 {
			step, ok = s, true
		}
	}
	return step, ok
}
