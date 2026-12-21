// SPDX-License-Identifier: Apache-2.0

package auth

import (
	"context"
	"net/http"
	"time"

	"github.com/google/uuid"
)

// Session is the signed-in owner of a request.
type Session struct {
	OwnerID uuid.UUID
	Email   string
	// TOTPEnabled tells whether the owner has a confirmed second factor.
	TOTPEnabled bool
	// HasPassword is false for an owner who only signs in through a provider.
	HasPassword bool
	CSRFHash    []byte
}

type sessionKey struct{}

// WithSession returns a context that carries the session.
func WithSession(ctx context.Context, s Session) context.Context {
	return context.WithValue(ctx, sessionKey{}, s)
}

// SessionFrom returns the session of the request. ok is false on a route that needs none.
func SessionFrom(ctx context.Context) (Session, bool) {
	s, ok := ctx.Value(sessionKey{}).(Session)
	return s, ok
}

// Cookies names and sets the cookies of the owner and of the guest.
type Cookies struct {
	// Insecure drops Secure and the __Host- prefix, for plain http on localhost.
	Insecure bool
	// SessionTTL is how long the cookies of an owner live.
	SessionTTL time.Duration
}

func (c Cookies) name(base string) string {
	if c.Insecure {
		return base
	}
	return "__Host-" + base
}

// SessionName is the name of the session cookie.
func (c Cookies) SessionName() string { return c.name("wishlist_session") }

// CSRFName is the name of the cookie that holds the CSRF token, which the page reads.
func (c Cookies) CSRFName() string { return c.name("wishlist_csrf") }

// GuestName is the name of the cookie that holds the key of a guest.
func (c Cookies) GuestName() string { return c.name("wishlist_guest") }

// OIDCName is the name of the cookie that holds the state of a sign-in through a provider.
func (c Cookies) OIDCName() string { return c.name("wishlist_oidc") }

// oidcMaxAge is how long a sign-in at the provider may take.
const oidcMaxAge = 10 * time.Minute

// guestMaxAge is how long a guest keeps their key: a year, so a reservation can be released later.
const guestMaxAge = 365 * 24 * time.Hour

// SetOwner sets the session cookie and the CSRF cookie.
func (c Cookies) SetOwner(w http.ResponseWriter, session, csrf string) {
	http.SetCookie(w, c.cookie(c.SessionName(), session, c.SessionTTL, true))
	http.SetCookie(w, c.cookie(c.CSRFName(), csrf, c.SessionTTL, false))
}

// ClearOwner removes both cookies.
func (c Cookies) ClearOwner(w http.ResponseWriter) {
	http.SetCookie(w, c.cookie(c.SessionName(), "", -1, true))
	http.SetCookie(w, c.cookie(c.CSRFName(), "", -1, false))
}

// SetGuest sets the cookie with the key of a guest.
func (c Cookies) SetGuest(w http.ResponseWriter, key string) {
	http.SetCookie(w, c.cookie(c.GuestName(), key, guestMaxAge, true))
}

// SetOIDC sets the cookie with the state of a sign-in through a provider.
func (c Cookies) SetOIDC(w http.ResponseWriter, value string) {
	http.SetCookie(w, c.cookie(c.OIDCName(), value, oidcMaxAge, true))
}

// ClearOIDC removes the cookie of the sign-in through a provider.
func (c Cookies) ClearOIDC(w http.ResponseWriter) {
	http.SetCookie(w, c.cookie(c.OIDCName(), "", -1, true))
}

func (c Cookies) cookie(name, value string, ttl time.Duration, httpOnly bool) *http.Cookie {
	// Secure is off only for plain http on localhost, which the configuration allows for localhost origins alone.
	cookie := &http.Cookie{ //nolint:gosec // See above.
		Name:     name,
		Value:    value,
		Path:     "/",
		HttpOnly: httpOnly,
		Secure:   !c.Insecure,
		SameSite: http.SameSiteLaxMode,
	}
	if ttl < 0 {
		cookie.MaxAge = -1
	} else {
		cookie.MaxAge = int(ttl.Seconds())
	}
	return cookie
}
