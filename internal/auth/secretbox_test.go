// SPDX-License-Identifier: Apache-2.0

package auth_test

import (
	"bytes"
	"testing"

	"github.com/google/uuid"

	"github.com/ostendorf-cloud/wishlist/internal/auth"
)

func newBox(t *testing.T, fill byte) *auth.SecretBox {
	t.Helper()
	box, err := auth.NewSecretBox(bytes.Repeat([]byte{fill}, 32))
	if err != nil {
		t.Fatal(err)
	}
	return box
}

func TestSecretBox(t *testing.T) {
	t.Parallel()
	owner := uuid.New()
	plain := []byte("12345678901234567890")
	box := newBox(t, 1)
	sealed, err := box.Seal(owner, plain)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(sealed, plain) {
		t.Error("the ciphertext holds the plain text")
	}
	again, err := box.Seal(owner, plain)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Equal(sealed, again) {
		t.Error("two seals of one text are equal: the nonce is not random")
	}

	t.Run("round trip", func(t *testing.T) {
		t.Parallel()
		got, err := box.Open(owner, sealed)
		if err != nil || !bytes.Equal(got, plain) {
			t.Errorf("Open = %q, %v", got, err)
		}
	})
	t.Run("another owner", func(t *testing.T) {
		t.Parallel()
		if _, err := box.Open(uuid.New(), sealed); err == nil {
			t.Error("a ciphertext opened for another owner")
		}
	})
	t.Run("a changed byte", func(t *testing.T) {
		t.Parallel()
		for _, i := range []int{0, 13, len(sealed) - 1} {
			changed := bytes.Clone(sealed)
			changed[i] ^= 1
			if _, err := box.Open(owner, changed); err == nil {
				t.Errorf("a ciphertext with byte %d changed opened", i)
			}
		}
	})
	t.Run("another key", func(t *testing.T) {
		t.Parallel()
		if _, err := newBox(t, 2).Open(owner, sealed); err == nil {
			t.Error("a ciphertext opened with another key")
		}
	})
	t.Run("too short", func(t *testing.T) {
		t.Parallel()
		if _, err := box.Open(owner, sealed[:10]); err == nil {
			t.Error("a short ciphertext opened")
		}
	})
	t.Run("a key of the wrong length", func(t *testing.T) {
		t.Parallel()
		if _, err := auth.NewSecretBox(make([]byte, 16)); err == nil {
			t.Error("a 16 byte key was accepted")
		}
	})
}
