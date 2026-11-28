// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

package store

// Against a real PostgreSQL, like db_test.go: an OIDC identity is the pair
// issuer and subject, it points at one owner row, and nothing else matches.

import (
	"errors"
	"fmt"
	"strings"
	"sync"
	"testing"
)

const testIssuer = "https://idp.example.invalid/realms/apps"

func TestAnIdentityIsMatchedByIssuerAndSubject(t *testing.T) {
	c := newCore(t)
	ctx := t.Context()
	acc := c.Accounts()

	if _, err := acc.IdentityOwner(ctx, testIssuer, "sub-1", false); !errors.Is(err, ErrNotFound) {
		t.Fatalf("unknown identity without create: error = %v, want ErrNotFound", err)
	}
	first, err := acc.IdentityOwner(ctx, testIssuer, "sub-1", true)
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	again, err := acc.IdentityOwner(ctx, testIssuer, "sub-1", false)
	if err != nil || again != first {
		t.Fatalf("second lookup = %d, %v, want owner %d", again, err, first)
	}
	// The same subject at another issuer is another person.
	other, err := acc.IdentityOwner(ctx, testIssuer+"-other", "sub-1", true)
	if err != nil || other == first {
		t.Fatalf("same subject at another issuer = %d, %v, want a new owner", other, err)
	}

	var n int
	if err := c.pool.QueryRow(ctx, `select count(*) from owners`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 2 {
		t.Errorf("owners = %d, want 2", n)
	}
}

func TestAnOIDCOwnerRowHoldsNoNameOfTheProvider(t *testing.T) {
	c := newCore(t)
	ctx := t.Context()
	id, err := c.Accounts().IdentityOwner(ctx, testIssuer, "sub-1", true)
	if err != nil {
		t.Fatal(err)
	}
	var subject, username, display, email string
	if err := c.pool.QueryRow(ctx,
		`select subject, username, display_name, email from owners where id = $1`, id,
	).Scan(&subject, &username, &display, &email); err != nil {
		t.Fatal(err)
	}
	if want := fmt.Sprintf("owner-%d", id); username != want {
		t.Errorf("username = %q, want %q", username, want)
	}
	if display != "" || email != "" || strings.HasPrefix(subject, "local:") {
		t.Errorf("owner row = %q %q %q, want no name and no address, and no local subject", subject, display, email)
	}
}

func TestTwoFirstLoginsOfOneIdentityMakeOneOwner(t *testing.T) {
	c := newCore(t)
	ctx := t.Context()

	const callers = 8
	ids := make([]int64, callers)
	errs := make([]error, callers)
	var wg sync.WaitGroup
	for i := range callers {
		wg.Go(func() {
			ids[i], errs[i] = c.Accounts().IdentityOwner(ctx, testIssuer, "sub-race", true)
		})
	}
	wg.Wait()
	for i := range callers {
		if errs[i] != nil || ids[i] != ids[0] {
			t.Fatalf("caller %d = %d, %v, want owner %d", i, ids[i], errs[i], ids[0])
		}
	}
	var n int
	if err := c.pool.QueryRow(ctx, `select count(*) from owners`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 1 {
		t.Errorf("owners = %d, want 1: a lost race left an owner behind", n)
	}
}

func TestAnIdentityLinksToOneOwnerOnly(t *testing.T) {
	c := newCore(t)
	ctx := t.Context()
	acc := c.Accounts()

	a, err := acc.CreateAccount(ctx, "a@example.invalid", "a@example.invalid", "hash", "SECRET")
	if err != nil {
		t.Fatal(err)
	}
	b, err := acc.CreateAccount(ctx, "b@example.invalid", "b@example.invalid", "hash", "SECRET")
	if err != nil {
		t.Fatal(err)
	}

	if ok, err := acc.LinkIdentity(ctx, a.ID, testIssuer, "sub-1"); err != nil || !ok {
		t.Fatalf("first link = %v, %v, want true", ok, err)
	}
	if ok, err := acc.LinkIdentity(ctx, a.ID, testIssuer, "sub-1"); err != nil || !ok {
		t.Errorf("link again to the same owner = %v, %v, want true", ok, err)
	}
	if ok, err := acc.LinkIdentity(ctx, b.ID, testIssuer, "sub-1"); err != nil || ok {
		t.Errorf("link to another owner = %v, %v, want false", ok, err)
	}
	if got, err := acc.IdentityOwner(ctx, testIssuer, "sub-1", false); err != nil || got != a.ID {
		t.Errorf("owner of the identity = %d, %v, want %d", got, err, a.ID)
	}
}

func TestADisabledAccountCannotSignInThroughAnIdentity(t *testing.T) {
	c := newCore(t)
	ctx := t.Context()
	acc := c.Accounts()

	a, err := acc.CreateAccount(ctx, "a@example.invalid", "a@example.invalid", "hash", "SECRET")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := acc.LinkIdentity(ctx, a.ID, testIssuer, "sub-1"); err != nil {
		t.Fatal(err)
	}
	if _, err := c.pool.Exec(ctx, `update owner_credentials set disabled = true where owner_id = $1`, a.ID); err != nil {
		t.Fatal(err)
	}
	for _, create := range []bool{false, true} {
		if _, err := acc.IdentityOwner(ctx, testIssuer, "sub-1", create); !errors.Is(err, ErrNotFound) {
			t.Errorf("create=%v: error = %v, want ErrNotFound", create, err)
		}
	}
}

func TestAnIdentityDiesWithItsOwner(t *testing.T) {
	c := newCore(t)
	ctx := t.Context()
	id, err := c.Accounts().IdentityOwner(ctx, testIssuer, "sub-1", true)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := c.pool.Exec(ctx, `delete from owners where id = $1`, id); err != nil {
		t.Fatal(err)
	}
	var n int
	if err := c.pool.QueryRow(ctx, `select count(*) from owner_identities`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Errorf("identities = %d after the owner went, want 0", n)
	}
}
