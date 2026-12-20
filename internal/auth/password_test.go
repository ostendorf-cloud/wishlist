// SPDX-License-Identifier: Apache-2.0

package auth_test

import (
	"strings"
	"testing"

	"github.com/ostendorf-cloud/wishlist/internal/auth"
)

func TestPasswordRoundTrip(t *testing.T) {
	t.Parallel()
	hash, err := auth.HashPassword("correct horse battery")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(hash, "$argon2id$v=19$m=19456,t=2,p=1$") {
		t.Errorf("hash = %q, want an argon2id hash with its parameters", hash)
	}
	other, err := auth.HashPassword("correct horse battery")
	if err != nil {
		t.Fatal(err)
	}
	if hash == other {
		t.Error("two hashes of one password are equal: the salt is missing")
	}
	tests := []struct {
		name     string
		hash     string
		password string
		want     bool
		wantErr  bool
	}{
		{"right password", hash, "correct horse battery", true, false},
		{"wrong password", hash, "correct horse batterY", false, false},
		{"empty password", hash, "", false, false},
		{"not a hash", "plain", "x", false, true},
		{"another algorithm", "$argon2i$v=19$m=1,t=1,p=1$c2FsdA$a2V5", "x", false, true},
		{"a memory bomb", "$argon2id$v=19$m=4294967295,t=2,p=1$c2FsdA$a2V5", "x", false, true},
		{"a broken salt", "$argon2id$v=19$m=1024,t=1,p=1$!!$a2V5", "x", false, true},
		{"no key", "$argon2id$v=19$m=1024,t=1,p=1$c2FsdA$", "x", false, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, err := auth.VerifyPassword(tt.hash, tt.password)
			if (err != nil) != tt.wantErr || got != tt.want {
				t.Errorf("VerifyPassword = %v, %v; want %v, error %v", got, err, tt.want, tt.wantErr)
			}
		})
	}
}
