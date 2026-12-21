// SPDX-License-Identifier: Apache-2.0

package auth_test

import (
	"strings"
	"testing"

	"github.com/ostendorf-cloud/wishlist/internal/auth"
)

func TestParseBearer(t *testing.T) {
	t.Parallel()
	secret, err := auth.NewAPIToken()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(secret, "wl_") || len(secret) != 3+43 {
		t.Fatalf("NewAPIToken = %q", secret)
	}
	other, err := auth.NewAPIToken()
	if err != nil {
		t.Fatal(err)
	}
	if other == secret {
		t.Error("two tokens are equal")
	}

	tests := []struct {
		name   string
		header string
		want   string
		ok     bool
	}{
		{"missing", "", "", false},
		{"wrong scheme", "Basic " + secret, "", false},
		{"scheme only", "Bearer", "", false},
		{"empty token", "Bearer ", "", false},
		{"no prefix", "Bearer " + strings.TrimPrefix(secret, "wl_"), "", false},
		{"too short", "Bearer wl_abc", "", false},
		{"not base64url", "Bearer wl_" + strings.Repeat("!", 43), "", false},
		{"two spaces", "Bearer  " + secret, "", false},
		{"extra part", "Bearer " + secret + " more", "", false},
		{"valid", "Bearer " + secret, secret, true},
		{"scheme in lower case", "bearer " + secret, secret, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, ok := auth.ParseBearer(tt.header)
			if got != tt.want || ok != tt.ok {
				t.Errorf("ParseBearer(%q) = %q, %v, want %q, %v", tt.header, got, ok, tt.want, tt.ok)
			}
		})
	}
}
