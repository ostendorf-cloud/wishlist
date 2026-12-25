// SPDX-License-Identifier: Apache-2.0

package app_test

import (
	"net/http"
	"testing"

	"github.com/ostendorf-cloud/wishlist/internal/api/gen"
	"github.com/ostendorf-cloud/wishlist/internal/auth"
	"github.com/ostendorf-cloud/wishlist/internal/config"
)

func closedSignup(c *config.Config) { c.SignupEnabled = false }

func TestSignupSettings(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		opts []option
		want bool
	}{
		{"open", nil, true},
		{"closed", []option{closedSignup}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			res := newEnv(t, tt.opts...).client().get("/auth/signup")
			if res.Status != http.StatusOK {
				t.Fatalf("settings = %d %s", res.Status, res.Body)
			}
			var settings gen.SignupSettings
			res.decode(t, &settings)
			if settings.Enabled != tt.want {
				t.Errorf("enabled = %v, want %v", settings.Enabled, tt.want)
			}
		})
	}
}

func TestSignupClosed(t *testing.T) {
	t.Parallel()
	e := newEnv(t, closedSignup)
	// An owner from a time when sign-up was open.
	if _, err := e.pool.Exec(t.Context(), `INSERT INTO owners (id, email, email_key, password_hash, created_at, updated_at)
		VALUES (gen_random_uuid(), 'ada@example.com', 'ada@example.com', $1, now(), now())`, hashOf(t, password)); err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name string
		body any
	}{
		{"new address", map[string]string{"email": "bea@example.com", "password": password}},
		{"taken address", map[string]string{"email": "ada@example.com", "password": password}},
		{"invalid body", map[string]string{"email": "no address", "password": "short"}},
		{"empty body", map[string]string{}},
	}
	for _, tt := range tests {
		c := e.client()
		res := c.post("/auth/signup", tt.body)
		if res.Status != http.StatusForbidden || res.code(t) != gen.SignupClosed {
			t.Errorf("%s: signup = %d %s, want 403 signup_closed", tt.name, res.Status, res.Body)
		}
		if len(c.cookies) != 0 {
			t.Errorf("%s: cookies = %v, want none", tt.name, c.cookies)
		}
	}
	if n := e.count("SELECT count(*) FROM owners"); n != 1 {
		t.Errorf("owners = %d, want 1", n)
	}

	res := e.client().post("/auth/login", map[string]string{"email": "ada@example.com", "password": password})
	if res.Status != http.StatusOK {
		t.Errorf("login of an existing owner = %d %s", res.Status, res.Body)
	}
}

func TestSignupClosedDoesNotCloseTheProvider(t *testing.T) {
	t.Parallel()
	p := newFakeProvider(t)
	e := newEnv(t, closedSignup, withOIDC(p))
	c := e.client()
	requireLanding(t, signIn{sub: "sub-1", email: "ada@example.com", verified: true}.run(t, p, c), origin+"/en-US/")
	requireSignedIn(t, c)
	if n := e.count("SELECT count(*) FROM owners"); n != 1 {
		t.Errorf("owners = %d, want 1", n)
	}
}

func hashOf(t *testing.T, password string) string {
	t.Helper()
	hash, err := auth.HashPassword(password)
	if err != nil {
		t.Fatal(err)
	}
	return hash
}
