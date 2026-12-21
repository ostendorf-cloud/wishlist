// SPDX-License-Identifier: Apache-2.0

package auth

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"errors"
	"fmt"

	"github.com/google/uuid"
)

// SecretBox encrypts the secrets of an owner with AES-256-GCM. The id of the owner is the additional
// data of the cipher, so a ciphertext that is copied to the row of another owner does not open.
type SecretBox struct {
	aead cipher.AEAD
}

// NewSecretBox returns a SecretBox for a key of 32 bytes.
func NewSecretBox(key []byte) (*SecretBox, error) {
	if len(key) != 32 {
		return nil, errors.New("the key must have 32 bytes")
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, fmt.Errorf("make the cipher: %w", err)
	}
	aead, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("make the GCM mode: %w", err)
	}
	return &SecretBox{aead: aead}, nil
}

// Seal encrypts plain for the owner. The random nonce comes first in the result.
func (b *SecretBox) Seal(owner uuid.UUID, plain []byte) ([]byte, error) {
	nonce := make([]byte, b.aead.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return nil, fmt.Errorf("read random bytes: %w", err)
	}
	return b.aead.Seal(nonce, nonce, plain, owner[:]), nil
}

// Open decrypts what Seal made for the same owner and the same key.
func (b *SecretBox) Open(owner uuid.UUID, sealed []byte) ([]byte, error) {
	n := b.aead.NonceSize()
	if len(sealed) < n+b.aead.Overhead() {
		return nil, errors.New("the ciphertext is too short")
	}
	plain, err := b.aead.Open(nil, sealed[:n], sealed[n:], owner[:])
	if err != nil {
		return nil, errors.New("the ciphertext does not open")
	}
	return plain, nil
}
