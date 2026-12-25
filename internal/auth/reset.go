// SPDX-License-Identifier: Apache-2.0

package auth

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ostendorf-cloud/wishlist/internal/db"
	"github.com/ostendorf-cloud/wishlist/internal/db/sqlcgen"
)

// resetPasswordGroups makes a generated password of 100 bits.
const resetPasswordGroups = 4

// ErrUnknownOwner is returned when no account has the email address.
var ErrUnknownOwner = errors.New("no account has this email address")

// PasswordReset is what ResetPassword did. Password is the only copy of the new password.
type PasswordReset struct {
	Email               string // as stored
	Password            string
	HadPassword         bool
	SecondFactorOn      bool // after the reset
	SecondFactorRemoved bool
}

// ResetPassword gives the account of the email address a new random password, ends its sessions and
// revokes its API tokens. The second factor stays unless removeSecondFactor is set. It is not a
// method of Service: it needs no cookies and no TOTP key, so it also works when that key is lost.
func ResetPassword(ctx context.Context, pool *pgxpool.Pool, email string, removeSecondFactor bool, now time.Time) (PasswordReset, error) {
	password, err := randomCode(resetPasswordGroups)
	if err != nil {
		return PasswordReset{}, fmt.Errorf("generate a password: %w", err)
	}
	// Before the transaction, so it stays short.
	hash, err := HashPassword(password)
	if err != nil {
		return PasswordReset{}, fmt.Errorf("hash the password: %w", err)
	}

	var reset PasswordReset
	err = db.InTx(ctx, pool, func(q *sqlcgen.Queries) error {
		owner, err := q.GetOwnerByEmailKey(ctx, emailKey(email))
		if db.IsNoRows(err) {
			return ErrUnknownOwner
		}
		if err != nil {
			return fmt.Errorf("get owner: %w", err)
		}
		n, err := q.SetOwnerPassword(ctx, sqlcgen.SetOwnerPasswordParams{ID: owner.ID, PasswordHash: &hash, Now: now})
		if err != nil {
			return fmt.Errorf("set the password: %w", err)
		}
		if n == 0 {
			return ErrUnknownOwner // The account was deleted while this ran.
		}
		if err := q.DeleteSessionsOfOwner(ctx, owner.ID); err != nil {
			return fmt.Errorf("delete the sessions: %w", err)
		}
		if removeSecondFactor {
			// This also deletes a setup that was never confirmed.
			if _, err := q.DeleteTOTP(ctx, owner.ID); err != nil {
				return fmt.Errorf("delete the second factor: %w", err)
			}
			if err := q.DeleteRecoveryCodes(ctx, owner.ID); err != nil {
				return fmt.Errorf("delete the recovery codes: %w", err)
			}
		}
		if err := q.RevokeApiTokensOfOwner(ctx, sqlcgen.RevokeApiTokensOfOwnerParams{OwnerID: owner.ID, Now: &now}); err != nil {
			return fmt.Errorf("revoke the API tokens: %w", err)
		}
		reset = PasswordReset{
			Email:               owner.Email,
			Password:            password,
			HadPassword:         owner.PasswordHash != nil,
			SecondFactorOn:      owner.TotpEnabled && !removeSecondFactor,
			SecondFactorRemoved: owner.TotpEnabled && removeSecondFactor,
		}
		return nil
	})
	if err != nil {
		return PasswordReset{}, err
	}
	return reset, nil
}
