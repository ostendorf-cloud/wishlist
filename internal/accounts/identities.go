// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

package accounts

import (
	"context"
	"errors"
	"fmt"

	"github.com/ostendorf-cloud/wishlist/internal/store"
)

// IdentityBackend is the OIDC identity side of the store. *store.AccountStore
// satisfies it.
type IdentityBackend interface {
	IdentityOwner(ctx context.Context, issuer, subject string, create bool) (int64, error)
	LinkIdentity(ctx context.Context, ownerID int64, issuer, subject string) (bool, error)
}

var _ IdentityBackend = (*store.AccountStore)(nil)

// Identities maps a provider identity to an owner. An identity is the issuer
// and the subject, never an email address or a user name.
type Identities struct {
	backend IdentityBackend
}

// NewIdentities returns the adapter over a backend.
func NewIdentities(b IdentityBackend) *Identities { return &Identities{backend: b} }

// Owner returns the owner of an identity. With create, an unknown identity gets
// a new owner. Without it, or for an owner that cannot sign in, found is false.
func (i *Identities) Owner(ctx context.Context, issuer, subject string, create bool) (ownerID int64, found bool, err error) {
	id, err := i.backend.IdentityOwner(ctx, issuer, subject, create)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return 0, false, nil
		}
		return 0, false, fmt.Errorf("accounts: identity owner: %w", err)
	}
	return id, true, nil
}

// Link adds an identity to an owner. It reports false when the identity already
// belongs to another owner: two owners are never merged.
func (i *Identities) Link(ctx context.Context, ownerID int64, issuer, subject string) (bool, error) {
	ok, err := i.backend.LinkIdentity(ctx, ownerID, issuer, subject)
	if err != nil {
		return false, fmt.Errorf("accounts: link identity: %w", err)
	}
	return ok, nil
}
