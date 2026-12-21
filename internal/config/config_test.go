// SPDX-License-Identifier: Apache-2.0

package config_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/ostendorf-cloud/wishlist/internal/config"
)

func lookup(env map[string]string) config.Lookup {
	return func(name string) (string, bool) {
		v, ok := env[name]
		return v, ok
	}
}

//nolint:gosec // A made-up local address, not a credential.
const dsn = "postgres://u:p@localhost:5432/db?sslmode=disable"

// totpKey is the base64 of 32 bytes. A made-up key for tests.
//
//nolint:gosec // Not a credential.
const totpKey = "AAECAwQFBgcICQoLDA0ODxAREhMUFRYXGBkaGxwdHh8="

func TestLoad(t *testing.T) {
	t.Parallel()
	keyFile := filepath.Join(t.TempDir(), "key")
	if err := os.WriteFile(keyFile, []byte(totpKey+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	secretFile := filepath.Join(t.TempDir(), "dsn")
	if err := os.WriteFile(secretFile, []byte(dsn+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name    string
		env     map[string]string
		wantErr string
		check   func(*testing.T, config.Config)
	}{
		{
			name: "defaults",
			env:  map[string]string{"WISHLIST_DATABASE_URL": dsn},
			check: func(t *testing.T, c config.Config) {
				t.Helper()
				if c.ListenAddr != ":8080" || c.MetricsAddr != ":9090" {
					t.Errorf("addresses = %q %q", c.ListenAddr, c.MetricsAddr)
				}
				if c.SessionTTL != 720*time.Hour || c.AuthAttempts != 10 || c.InsecureCookies {
					t.Errorf("auth defaults = %v %d %v", c.SessionTTL, c.AuthAttempts, c.InsecureCookies)
				}
				if c.GuestWrites != 30 || c.GuestWindow != 10*time.Minute {
					t.Errorf("guest defaults = %d %v", c.GuestWrites, c.GuestWindow)
				}
			},
		},
		{
			name:    "guest writes out of range",
			env:     map[string]string{"WISHLIST_DATABASE_URL": dsn, "WISHLIST_GUEST_WRITES": "0"},
			wantErr: "GUEST_WRITES",
		},
		{
			name:    "guest window out of range",
			env:     map[string]string{"WISHLIST_DATABASE_URL": dsn, "WISHLIST_GUEST_WINDOW": "48h"},
			wantErr: "GUEST_WINDOW",
		},
		{
			name: "database url from a file",
			env:  map[string]string{"WISHLIST_DATABASE_URL_FILE": secretFile},
			check: func(t *testing.T, c config.Config) {
				t.Helper()
				if c.DatabaseURL.Reveal() != dsn {
					t.Errorf("url = %q", c.DatabaseURL.Reveal())
				}
			},
		},
		{
			name:    "both url and file",
			env:     map[string]string{"WISHLIST_DATABASE_URL": dsn, "WISHLIST_DATABASE_URL_FILE": secretFile},
			wantErr: "not both",
		},
		{name: "missing url", env: map[string]string{}, wantErr: "WISHLIST_DATABASE_URL: is required"},
		{
			name:    "same address twice",
			env:     map[string]string{"WISHLIST_DATABASE_URL": dsn, "WISHLIST_LISTEN_ADDR": ":9", "WISHLIST_METRICS_ADDR": ":9"},
			wantErr: "must differ",
		},
		{
			name:    "insecure cookies on a public origin",
			env:     map[string]string{"WISHLIST_DATABASE_URL": dsn, "WISHLIST_INSECURE_COOKIES": "true", "WISHLIST_ALLOWED_ORIGINS": "https://my-wishes.de"},
			wantErr: "only allowed for localhost",
		},
		{
			name: "insecure cookies on localhost",
			env:  map[string]string{"WISHLIST_DATABASE_URL": dsn, "WISHLIST_INSECURE_COOKIES": "true", "WISHLIST_ALLOWED_ORIGINS": "http://localhost:3000"},
			check: func(t *testing.T, c config.Config) {
				t.Helper()
				if !c.InsecureCookies {
					t.Error("insecure cookies not set")
				}
			},
		},
		{
			name:    "origin with a path",
			env:     map[string]string{"WISHLIST_DATABASE_URL": dsn, "WISHLIST_ALLOWED_ORIGINS": "https://my-wishes.de/app"},
			wantErr: "is not an origin",
		},
		{
			name:    "origin with the default port",
			env:     map[string]string{"WISHLIST_DATABASE_URL": dsn, "WISHLIST_ALLOWED_ORIGINS": "https://my-wishes.de:443"},
			wantErr: "default port",
		},
		{
			name:    "bad host",
			env:     map[string]string{"WISHLIST_DATABASE_URL": dsn, "WISHLIST_ALLOWED_HOSTS": "bad host"},
			wantErr: "is not a host name",
		},
		{
			name:    "bad duration",
			env:     map[string]string{"WISHLIST_DATABASE_URL": dsn, "WISHLIST_SESSION_TTL": "soon"},
			wantErr: "SESSION_TTL",
		},
		{
			name: "totp key",
			env:  map[string]string{"WISHLIST_DATABASE_URL": dsn, "WISHLIST_TOTP_KEY": totpKey},
			check: func(t *testing.T, c config.Config) {
				t.Helper()
				if got := c.TOTPKeyValue(); len(got) != 32 || got[31] != 31 {
					t.Errorf("key = %v", got)
				}
			},
		},
		{
			name: "totp key from a file",
			env:  map[string]string{"WISHLIST_DATABASE_URL": dsn, "WISHLIST_TOTP_KEY_FILE": keyFile},
			check: func(t *testing.T, c config.Config) {
				t.Helper()
				if len(c.TOTPKeyValue()) != 32 {
					t.Errorf("key = %v", c.TOTPKeyValue())
				}
			},
		},
		{
			name:    "totp key of the wrong length",
			env:     map[string]string{"WISHLIST_DATABASE_URL": dsn, "WISHLIST_TOTP_KEY": "c2hvcnQ="},
			wantErr: "TOTP_KEY: must be the standard base64 encoding of exactly 32 bytes",
		},
		{
			name:    "totp key that is not base64",
			env:     map[string]string{"WISHLIST_DATABASE_URL": dsn, "WISHLIST_TOTP_KEY": "not base64 at all!"},
			wantErr: "TOTP_KEY: must be",
		},
		{
			name:    "totp key and file",
			env:     map[string]string{"WISHLIST_DATABASE_URL": dsn, "WISHLIST_TOTP_KEY": totpKey, "WISHLIST_TOTP_KEY_FILE": keyFile},
			wantErr: "set either WISHLIST_TOTP_KEY or WISHLIST_TOTP_KEY_FILE",
		},
		{
			name:    "bad log level",
			env:     map[string]string{"WISHLIST_DATABASE_URL": dsn, "WISHLIST_LOG_LEVEL": "loud"},
			wantErr: "LOG_LEVEL",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, err := config.Load(lookup(tt.env))
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("error = %v, want it to contain %q", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("Load: %v", err)
			}
			tt.check(t, got)
		})
	}
}

func TestSecretHidesItself(t *testing.T) {
	t.Parallel()
	s := config.Secret("hunter2")
	for _, got := range []string{s.String(), s.GoString()} {
		if strings.Contains(got, "hunter2") {
			t.Errorf("secret leaked: %q", got)
		}
	}
	if diff := cmp.Diff("hunter2", s.Reveal()); diff != "" {
		t.Errorf("Reveal mismatch (-want +got):\n%s", diff)
	}
}

func TestValidateServe(t *testing.T) {
	t.Parallel()
	cfg, err := config.Load(lookup(map[string]string{"WISHLIST_DATABASE_URL": dsn}))
	if err != nil {
		t.Fatal(err)
	}
	if err := cfg.ValidateServe(); err == nil {
		t.Error("ValidateServe accepted a config without origins and hosts")
	}
}

func TestValidateServeNeedsTheTOTPKey(t *testing.T) {
	t.Parallel()
	env := map[string]string{
		"WISHLIST_DATABASE_URL": dsn, "WISHLIST_ALLOWED_ORIGINS": "https://my-wishes.de", "WISHLIST_ALLOWED_HOSTS": "my-wishes.de",
	}
	cfg, err := config.Load(lookup(env))
	if err != nil {
		t.Fatal(err)
	}
	if err := cfg.ValidateServe(); err == nil || !strings.Contains(err.Error(), "WISHLIST_TOTP_KEY: is required") {
		t.Errorf("ValidateServe without a key = %v", err)
	}
	env["WISHLIST_TOTP_KEY"] = totpKey
	cfg, err = config.Load(lookup(env))
	if err != nil {
		t.Fatal(err)
	}
	if err := cfg.ValidateServe(); err != nil {
		t.Errorf("ValidateServe with a key = %v", err)
	}
}

func TestLoadDoesNotQuoteTheKey(t *testing.T) {
	t.Parallel()
	_, err := config.Load(lookup(map[string]string{"WISHLIST_DATABASE_URL": dsn, "WISHLIST_TOTP_KEY": "c2hvcnQ="}))
	if err == nil || strings.Contains(err.Error(), "c2hvcnQ=") {
		t.Errorf("error = %v", err)
	}
}

func TestLoadMetricsAddr(t *testing.T) {
	t.Parallel()
	got, err := config.LoadMetricsAddr(lookup(map[string]string{"WISHLIST_METRICS_ADDR": ":9191"}))
	if err != nil || got != ":9191" {
		t.Fatalf("LoadMetricsAddr = %q, %v", got, err)
	}
	if _, err := config.LoadMetricsAddr(lookup(map[string]string{"WISHLIST_METRICS_ADDR": "nope"})); err == nil {
		t.Error("accepted an address without a port")
	}
}
