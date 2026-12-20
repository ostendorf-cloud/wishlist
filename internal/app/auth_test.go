// SPDX-License-Identifier: Apache-2.0

package app_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/ostendorf-cloud/wishlist/internal/api/gen"
	"github.com/ostendorf-cloud/wishlist/internal/config"
)

func TestSignupLoginLogoutSession(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	c := e.client()

	owner := c.signup("Ada@Example.com")
	if owner.Email != "Ada@Example.com" {
		t.Errorf("email = %q, want it as typed", owner.Email)
	}
	if _, ok := c.cookies["wishlist_session"]; !ok {
		t.Fatal("signup set no session cookie")
	}
	if ck := c.cookies["wishlist_session"]; !ck.HttpOnly || ck.SameSite != http.SameSiteLaxMode {
		t.Errorf("session cookie = %+v, want HttpOnly and SameSite=Lax", ck)
	}
	if ck := c.cookies["wishlist_csrf"]; ck.HttpOnly {
		t.Error("the CSRF cookie must be readable by the page")
	}
	if got := e.counter("wishlist_accounts_created_total"); got != 1 {
		t.Errorf("accounts counter = %v, want 1", got)
	}

	var me gen.Owner
	res := c.get("/me")
	if res.Status != http.StatusOK {
		t.Fatalf("me = %d %s", res.Status, res.Body)
	}
	res.decode(t, &me)
	if me.Id != owner.Id {
		t.Errorf("me = %v, want %v", me.Id, owner.Id)
	}

	if res := c.post("/auth/logout", nil); res.Status != http.StatusNoContent {
		t.Fatalf("logout = %d %s", res.Status, res.Body)
	}
	if res := c.get("/me"); res.Status != http.StatusUnauthorized || res.code(t) != gen.Unauthenticated {
		t.Errorf("me after logout = %d %s", res.Status, res.Body)
	}

	// The address is compared in lower case at login.
	login := e.client()
	if res := login.post("/auth/login", map[string]string{"email": "ada@example.COM", "password": password}); res.Status != http.StatusOK {
		t.Fatalf("login = %d %s", res.Status, res.Body)
	}
	if res := login.get("/me"); res.Status != http.StatusOK {
		t.Errorf("me after login = %d", res.Status)
	}
}

func TestSignupRefusals(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	e.client().signup("taken@example.com")

	tests := []struct {
		name     string
		body     map[string]string
		wantCode gen.ErrorCode
		status   int
	}{
		{"same address in other case", map[string]string{"email": "TAKEN@example.com", "password": password}, gen.EmailTaken, http.StatusConflict},
		{"no email", map[string]string{"email": "", "password": password}, gen.ValidationFailed, http.StatusBadRequest},
		{"bad email", map[string]string{"email": "not an address", "password": password}, gen.ValidationFailed, http.StatusBadRequest},
		{"email with a display name", map[string]string{"email": "Ada <ada@example.com>", "password": password}, gen.ValidationFailed, http.StatusBadRequest},
		{"short password", map[string]string{"email": "a@example.com", "password": "short"}, gen.ValidationFailed, http.StatusBadRequest},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			res := e.client().post("/auth/signup", tt.body)
			if res.Status != tt.status || res.code(t) != tt.wantCode {
				t.Errorf("signup = %d %s, want %d %s", res.Status, res.Body, tt.status, tt.wantCode)
			}
		})
	}
}

func TestLoginRefusals(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	e.client().signup("ada@example.com")
	for name, body := range map[string]map[string]string{
		"wrong password": {"email": "ada@example.com", "password": "wrong wrong wrong"},
		"unknown email":  {"email": "nobody@example.com", "password": password},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			res := e.client().post("/auth/login", body)
			if res.Status != http.StatusUnauthorized || res.code(t) != gen.Unauthenticated {
				t.Errorf("login = %d %s", res.Status, res.Body)
			}
			var p gen.Problem
			res.decode(t, &p)
			if p.Title != "The email address or the password is wrong" {
				t.Errorf("title = %q: the answer must not tell which of the two was wrong", p.Title)
			}
		})
	}
}

func TestSessionExpires(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	c := e.client()
	c.signup("ada@example.com")
	e.clock.Advance(59 * time.Minute)
	if res := c.get("/me"); res.Status != http.StatusOK {
		t.Fatalf("me before expiry = %d", res.Status)
	}
	e.clock.Advance(2 * time.Minute)
	if res := c.get("/me"); res.Status != http.StatusUnauthorized {
		t.Errorf("me after expiry = %d, want 401", res.Status)
	}
}

func TestOwnerRoutesNeedASession(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	c := e.client()
	id := "01900000-0000-7000-8000-000000000000"
	for _, tt := range []struct{ method, path string }{
		{http.MethodGet, "/me"},
		{http.MethodGet, "/lists"},
		{http.MethodPost, "/lists"},
		{http.MethodGet, "/lists/" + id},
		{http.MethodPatch, "/lists/" + id},
		{http.MethodDelete, "/lists/" + id},
		{http.MethodPost, "/lists/" + id + "/share"},
		{http.MethodDelete, "/lists/" + id + "/share"},
		{http.MethodPost, "/lists/" + id + "/wishes"},
		{http.MethodGet, "/wishes/" + id},
		{http.MethodPatch, "/wishes/" + id},
		{http.MethodDelete, "/wishes/" + id},
		{http.MethodPost, "/auth/logout"},
	} {
		t.Run(tt.method+" "+tt.path, func(t *testing.T) {
			t.Parallel()
			var body any
			if tt.method == http.MethodPost || tt.method == http.MethodPatch {
				body = map[string]any{"title": "x"}
			}
			if res := c.do(tt.method, tt.path, body); res.Status != http.StatusUnauthorized {
				t.Errorf("status = %d %s, want 401", res.Status, res.Body)
			}
		})
	}
}

func TestCSRFRefusal(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	c := e.client()
	c.signup("ada@example.com")

	c.noCSRF = true
	if res := c.post("/lists", map[string]any{"title": "x"}); res.Status != http.StatusForbidden || res.code(t) != gen.Forbidden {
		t.Errorf("without the token = %d %s, want 403 forbidden", res.Status, res.Body)
	}
	if res := c.get("/lists"); res.Status != http.StatusOK {
		t.Errorf("a read needs no token, got %d", res.Status)
	}
	c.noCSRF = false
	c.cookies["wishlist_csrf"].Value = "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA" //nolint:gosec // The test replaces the value of the cookie it got.
	if res := c.post("/lists", map[string]any{"title": "x"}); res.Status != http.StatusForbidden {
		t.Errorf("with a wrong token = %d, want 403", res.Status)
	}
}

func TestOriginRefusal(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	c := e.client()
	c.signup("ada@example.com")
	for _, o := range []string{"https://evil.example", "http://localhost:3001", "null"} {
		c.origin = o
		if res := c.post("/lists", map[string]any{"title": "x"}); res.Status != http.StatusForbidden || res.code(t) != gen.OriginNotAllowed {
			t.Errorf("origin %q = %d %s, want origin_not_allowed", o, res.Status, res.Body)
		}
	}
}

func TestAuthRateLimit(t *testing.T) {
	t.Parallel()
	e := newEnv(t, func(c *config.Config) { c.AuthAttempts = 3 })
	c := e.client()
	bad := map[string]string{"email": "nobody@example.com", "password": password}
	for i := range 3 {
		if res := c.post("/auth/login", bad); res.Status != http.StatusUnauthorized {
			t.Fatalf("attempt %d = %d, want 401", i+1, res.Status)
		}
	}
	res := c.post("/auth/login", bad)
	if res.Status != http.StatusTooManyRequests || res.code(t) != gen.RateLimited {
		t.Fatalf("4th attempt = %d %s, want 429", res.Status, res.Body)
	}
	if res.Header.Get("Retry-After") == "" {
		t.Error("no Retry-After header")
	}
	if res := c.post("/auth/signup", map[string]string{"email": "a@example.com", "password": password}); res.Status != http.StatusTooManyRequests {
		t.Errorf("signup of a limited client = %d, want 429", res.Status)
	}
	e.clock.Advance(time.Minute)
}

func TestUnknownRouteAndHost(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	c := e.client()
	if res := c.get("/nothing"); res.Status != http.StatusNotFound || res.Header.Get("Content-Type") != "application/problem+json" {
		t.Errorf("unknown route = %d %q", res.Status, res.Header.Get("Content-Type"))
	}
	if res := c.get("/me"); res.Header.Get("X-Request-ID") == "" || res.Header.Get("Cache-Control") != "no-store" ||
		res.Header.Get("X-Content-Type-Options") != "nosniff" {
		t.Errorf("headers = %v", res.Header)
	}
}
