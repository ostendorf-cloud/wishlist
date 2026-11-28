// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

package guest

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"net/http"
	"time"
)

// The identity of a guest is a random key that only their browser holds, in
// a cookie. It is not signed: it is a bearer secret of 256 bits that the
// server compares by hash, so a forged cookie names a stranger and never
// anybody else. Nothing needs a signing key to deploy or rotate, and a
// restart or a second replica recognises a guest the same. See AGENTS.md in
// this directory.
const (
	keyBytes = 32
	// keyLength is the length of a key in unpadded base64url.
	keyLength = 43

	// lifetime is how long a visit keeps the guest recognised. Every visit
	// renews it.
	lifetime = 365 * 24 * time.Hour

	cookieName      = "__Host-guest"
	cookieNamePlain = "guest"
)

func (a *API) cookieName() string {
	if a.plain {
		return cookieNamePlain
	}
	return cookieName
}

// recognise returns the key of the cookie when it has the shape of one, and a
// fresh key otherwise. returning says which of the two it was.
func (a *API) recognise(r *http.Request) (key string, returning bool) {
	if c, err := r.Cookie(a.cookieName()); err == nil && validKey(c.Value) {
		return c.Value, true
	}
	return newKey(), false
}

// remember sends the key to the browser, or renews it.
func (a *API) remember(w http.ResponseWriter, key string) {
	http.SetCookie(w, &http.Cookie{
		Name:     a.cookieName(),
		Value:    key,
		Path:     "/",
		MaxAge:   int(lifetime / time.Second),
		HttpOnly: true,
		Secure:   !a.plain,
		SameSite: http.SameSiteLaxMode,
	})
}

func newKey() string {
	b := make([]byte, keyBytes)
	if _, err := rand.Read(b); err != nil {
		// crypto/rand does not fail on a supported platform. A guest identity
		// from anything weaker would be worse than a crash the handler's
		// recovery turns into a 500.
		panic("guest: no randomness: " + err.Error())
	}
	return base64.RawURLEncoding.EncodeToString(b)
}

func validKey(s string) bool {
	if len(s) != keyLength {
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

// keyHash is what the store sees of a guest: the cookie value never reaches
// the database, a log or a query.
func keyHash(key string) string {
	sum := sha256.Sum256([]byte(key))
	return hex.EncodeToString(sum[:])
}
