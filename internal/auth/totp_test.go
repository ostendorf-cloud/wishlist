// SPDX-License-Identifier: Apache-2.0

package auth_test

import (
	"strings"
	"testing"
	"time"

	"github.com/ostendorf-cloud/wishlist/internal/auth"
)

// rfcSecret is the seed of the test vectors of RFC 6238, which is the ASCII string below.
var rfcSecret = []byte("12345678901234567890")

func TestCodeAtRFC6238(t *testing.T) {
	t.Parallel()
	tests := []struct {
		unix int64
		want string
	}{
		{59, "287082"},
		{1111111109, "081804"},
		{1111111111, "050471"},
		{1234567890, "005924"},
		{2000000000, "279037"},
	}
	for _, tt := range tests {
		t.Run(time.Unix(tt.unix, 0).UTC().Format(time.RFC3339), func(t *testing.T) {
			t.Parallel()
			if got := auth.CodeAt(rfcSecret, auth.Step(time.Unix(tt.unix, 0))); got != tt.want {
				t.Errorf("CodeAt = %s, want %s", got, tt.want)
			}
		})
	}
}

func TestMatchStep(t *testing.T) {
	t.Parallel()
	now := time.Unix(1111111111, 0)
	step := auth.Step(now)
	code := func(s int64) string { return auth.CodeAt(rfcSecret, s) }
	tests := []struct {
		name     string
		code     string
		wantStep int64
		wantOK   bool
	}{
		{"this step", code(step), step, true},
		{"the step before", code(step - 1), step - 1, true},
		{"the step after", code(step + 1), step + 1, true},
		{"two steps before", code(step - 2), 0, false},
		{"two steps after", code(step + 2), 0, false},
		{"spaces inside and around", " " + code(step)[:3] + " " + code(step)[3:] + " ", step, true},
		{"five digits", code(step)[:5], 0, false},
		{"seven digits", code(step) + "1", 0, false},
		{"letters", "abcdef", 0, false},
		{"a sign", "+12345", 0, false},
		{"empty", "", 0, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, ok := auth.MatchStep(rfcSecret, tt.code, now)
			if ok != tt.wantOK || got != tt.wantStep {
				t.Errorf("MatchStep = %d, %v; want %d, %v", got, ok, tt.wantStep, tt.wantOK)
			}
		})
	}
}

func TestMatchStepWrongSecret(t *testing.T) {
	t.Parallel()
	now := time.Unix(1111111111, 0)
	other := []byte("abcdefghijklmnopqrst")
	if _, ok := auth.MatchStep(other, auth.CodeAt(rfcSecret, auth.Step(now)), now); ok {
		t.Error("a code of another secret matched")
	}
}

func TestProvisioningURI(t *testing.T) {
	t.Parallel()
	got := auth.ProvisioningURI("wishlist", "ada+x@example.com", rfcSecret)
	want := "otpauth://totp/wishlist:ada+x@example.com?secret=GEZDGNBVGY3TQOJQGEZDGNBVGY3TQOJQ" +
		"&issuer=wishlist&algorithm=SHA1&digits=6&period=30"
	if got != want {
		t.Errorf("URI = %s\nwant %s", got, want)
	}
	if got := auth.ProvisioningURI("wishlist", "a b@example.com", rfcSecret); !strings.HasPrefix(got, "otpauth://totp/wishlist:a%20b@example.com?") {
		t.Errorf("a space is not escaped: %s", got)
	}
}

func TestEncodeSecret(t *testing.T) {
	t.Parallel()
	if got := auth.EncodeSecret([]byte("12345678901234567890")); got != "GEZDGNBVGY3TQOJQGEZDGNBVGY3TQOJQ" {
		t.Errorf("EncodeSecret = %s", got)
	}
	secret, err := auth.GenerateSecret()
	if err != nil || len(secret) != 20 {
		t.Fatalf("GenerateSecret = %d bytes, %v", len(secret), err)
	}
	other, _ := auth.GenerateSecret()
	if string(secret) == string(other) {
		t.Error("two secrets are equal")
	}
}

func TestRecoveryCodes(t *testing.T) {
	t.Parallel()
	codes, err := auth.GenerateRecoveryCodes(auth.RecoveryCodeCount)
	if err != nil || len(codes) != 10 {
		t.Fatalf("GenerateRecoveryCodes = %d, %v", len(codes), err)
	}
	seen := map[string]bool{}
	for _, c := range codes {
		if len(c) != 11 || c[5] != '-' || strings.Trim(strings.ReplaceAll(c, "-", ""), "0123456789abcdefghjkmnpqrstvwxyz") != "" {
			t.Errorf("code %q has the wrong shape", c)
		}
		if seen[c] {
			t.Errorf("code %q twice", c)
		}
		seen[c] = true
		if string(auth.HashRecoveryCode(c)) != string(auth.HashRecoveryCode(" "+strings.ToUpper(c)+" ")) {
			t.Errorf("code %q hashes differently in capitals", c)
		}
		if string(auth.HashRecoveryCode(c)) != string(auth.HashRecoveryCode(strings.ReplaceAll(c, "-", ""))) {
			t.Errorf("code %q hashes differently without the dash", c)
		}
	}
	if string(auth.HashRecoveryCode("oil00-00000")) != string(auth.HashRecoveryCode("01100-00000")) {
		t.Error("o, i and l are not read as 0 and 1")
	}
}
