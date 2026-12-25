// SPDX-License-Identifier: Apache-2.0

package main

import (
	"bytes"
	"errors"
	"io"
	"os"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/ostendorf-cloud/wishlist/internal/auth"
	"github.com/ostendorf-cloud/wishlist/internal/db"
	"github.com/ostendorf-cloud/wishlist/internal/db/dbtest"
	"github.com/ostendorf-cloud/wishlist/internal/db/sqlcgen"
)

func TestMain(m *testing.M) {
	os.Exit(dbtest.Run(m))
}

func TestRun(t *testing.T) {
	tests := []struct {
		name string
		args []string
		want int
	}{
		{"no argument", nil, 2},
		{"two arguments", []string{"serve", "now"}, 2},
		{"an unknown command", []string{"explode"}, 2},
		{"version", []string{"version"}, 0},
		{"the version flag", []string{"--version"}, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := run(tt.args, io.Discard, io.Discard); got != tt.want {
				t.Errorf("run(%v) = %d, want %d", tt.args, got, tt.want)
			}
		})
	}
}

func TestVersionLine(t *testing.T) {
	if got, want := versionLine(), "wishlist dev (unknown)"; got != want {
		t.Errorf("versionLine() = %q, want %q", got, want)
	}
}

func TestServeNeedsASetting(t *testing.T) {
	t.Setenv("WISHLIST_DATABASE_URL", "")
	if got := run([]string{"migrate"}, io.Discard, io.Discard); got != 1 {
		t.Errorf("migrate without a database url = %d, want 1", got)
	}
}

func TestResetPasswordUsage(t *testing.T) {
	// Without a database, so a call that got past its arguments would exit with 1.
	t.Setenv("WISHLIST_DATABASE_URL", "")
	for name, args := range map[string][]string{
		"no address":             {},
		"an empty address":       {""},
		"two addresses":          {"ada@example.com", "bob@example.com"},
		"an unknown flag":        {"--force", "ada@example.com"},
		"the flag after address": {"ada@example.com", "--remove-second-factor"},
	} {
		t.Run(name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			if got := run(append([]string{"reset-password"}, args...), &stdout, &stderr); got != 2 {
				t.Errorf("exit code = %d, want 2", got)
			}
			if stdout.Len() != 0 {
				t.Errorf("stdout = %q, want nothing", stdout.String())
			}
			if !strings.Contains(stderr.String(), usage) {
				t.Errorf("stderr = %q, want the usage", stderr.String())
			}
		})
	}
}

func TestResetPasswordNeedsASetting(t *testing.T) {
	t.Setenv("WISHLIST_DATABASE_URL", "")
	var stdout, stderr bytes.Buffer
	if got := run([]string{"reset-password", "ada@example.com"}, &stdout, &stderr); got != 1 {
		t.Errorf("exit code = %d, want 1", got)
	}
	if stdout.Len() != 0 || strings.Count(stderr.String(), "\n") != 1 {
		t.Errorf("stdout = %q, stderr = %q, want one line on stderr only", stdout.String(), stderr.String())
	}
}

// brokenWriter fails every write.
type brokenWriter struct{}

func (brokenWriter) Write([]byte) (int, error) { return 0, errors.New("broken") }

func TestResetPassword(t *testing.T) {
	const (
		still   = "The second factor is still on. Signing in needs a code."
		removed = "The second factor and its recovery codes were removed."
		never   = "The account has no second factor."
		noOld   = "The account had no password before. The sign-in through the provider still works."
	)
	for name, tt := range map[string]struct {
		hasPassword  bool
		secondFactor bool
		flags        []string
		last         []string
	}{
		"no second factor":              {hasPassword: true, last: []string{never}},
		"the second factor stays":       {hasPassword: true, secondFactor: true, last: []string{still}},
		"the second factor goes":        {hasPassword: true, secondFactor: true, flags: []string{"--remove-second-factor"}, last: []string{removed}},
		"the flag without a factor":     {hasPassword: true, flags: []string{"--remove-second-factor"}, last: []string{never}},
		"an account without a password": {last: []string{never, noOld}},
	} {
		t.Run(name, func(t *testing.T) {
			q := newOwner(t, tt.hasPassword, tt.secondFactor)
			var stdout, stderr bytes.Buffer
			args := append(append([]string{"reset-password"}, tt.flags...), "ADA@example.com")
			if got := run(args, &stdout, &stderr); got != 0 {
				t.Fatalf("exit code = %d, want 0: %s", got, stderr.String())
			}

			lines := strings.Split(strings.TrimSuffix(stdout.String(), "\n"), "\n")
			match := regexp.MustCompile(`^New password for ada@example\.com: (\S+)$`).FindStringSubmatch(lines[0])
			if match == nil {
				t.Fatalf("first line = %q", lines[0])
			}
			want := append([]string{
				"It is not shown again. Ask the owner to change it after signing in.",
				"Every session was ended and every API token was revoked.",
			}, tt.last...)
			if got := strings.Join(lines[1:], "\n"); got != strings.Join(want, "\n") {
				t.Errorf("output after the first line = %q, want %q", got, strings.Join(want, "\n"))
			}
			if strings.Contains(stderr.String(), match[1]) {
				t.Error("stderr holds the password")
			}
			owner, err := q.GetOwnerByEmailKey(t.Context(), "ada@example.com")
			if err != nil || owner.PasswordHash == nil {
				t.Fatalf("owner = %+v, %v", owner, err)
			}
			if ok, err := auth.VerifyPassword(*owner.PasswordHash, match[1]); err != nil || !ok {
				t.Errorf("the printed password does not match the stored hash: %v", err)
			}
		})
	}
}

func TestResetPasswordFailures(t *testing.T) {
	newOwner(t, true, false)
	for name, tt := range map[string]struct {
		email  string
		stdout io.Writer
	}{
		"an unknown address": {"bob@example.com", &bytes.Buffer{}},
		"a broken output":    {"ada@example.com", brokenWriter{}},
	} {
		t.Run(name, func(t *testing.T) {
			var stderr bytes.Buffer
			if got := run([]string{"reset-password", tt.email}, tt.stdout, &stderr); got != 1 {
				t.Errorf("exit code = %d, want 1", got)
			}
			if b, ok := tt.stdout.(*bytes.Buffer); ok && b.Len() != 0 {
				t.Errorf("stdout = %q, want nothing", b.String())
			}
			if stderr.Len() == 0 {
				t.Error("stderr is empty, want the error")
			}
		})
	}
}

// newOwner points the command at a fresh database that holds one owner, ada@example.com.
func newOwner(t *testing.T, hasPassword, secondFactor bool) *sqlcgen.Queries {
	t.Helper()
	url := dbtest.NewMigrated(t)
	t.Setenv("WISHLIST_DATABASE_URL", url)
	pool, err := db.Connect(t.Context(), url)
	if err != nil {
		t.Fatalf("Connect: %v", err)
	}
	t.Cleanup(pool.Close)
	q := sqlcgen.New(pool)

	id, now := uuid.New(), time.Now()
	params := sqlcgen.CreateOwnerParams{ID: id, Email: "ada@example.com", EmailKey: "ada@example.com", Now: now}
	if hasPassword {
		hash := "not a hash"
		params.PasswordHash = &hash
	}
	if _, err := q.CreateOwner(t.Context(), params); err != nil {
		t.Fatalf("CreateOwner: %v", err)
	}
	if secondFactor {
		if _, err := q.UpsertPendingTOTP(t.Context(), sqlcgen.UpsertPendingTOTPParams{
			ID: uuid.New(), OwnerID: id, SecretCiphertext: []byte("secret"), Now: now,
		}); err != nil {
			t.Fatalf("UpsertPendingTOTP: %v", err)
		}
		if _, err := q.ConfirmTOTP(t.Context(), sqlcgen.ConfirmTOTPParams{Now: now, Step: 1, OwnerID: id}); err != nil {
			t.Fatalf("ConfirmTOTP: %v", err)
		}
	}
	return q
}
