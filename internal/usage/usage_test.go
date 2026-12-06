// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

package usage_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/ostendorf-cloud/govue/metrics"

	"github.com/ostendorf-cloud/wishlist/internal/accounts"
	"github.com/ostendorf-cloud/wishlist/internal/guest"
	"github.com/ostendorf-cloud/wishlist/internal/mcp"
	"github.com/ostendorf-cloud/wishlist/internal/store"
	"github.com/ostendorf-cloud/wishlist/internal/usage"
	"github.com/ostendorf-cloud/wishlist/internal/webapp/owner"
)

var errWrite = errors.New("the write failed")

// The fakes embed the interface they stand in for, so only the method under
// test needs a body. A call to any other method panics on the nil interface,
// which would show a wrapper that reaches past what it counts.

type fakeOwner struct {
	owner.Store
	err error
}

func (f fakeOwner) CreateList(context.Context, int64, store.ListInput) (store.List, error) {
	return store.List{}, f.err
}

func (f fakeOwner) CreateWish(context.Context, int64, int64, store.WishInput) (store.Wish, error) {
	return store.Wish{}, f.err
}

func (f fakeOwner) DeleteWish(context.Context, int64, int64) (string, error) {
	return "", f.err
}

func (f fakeOwner) SetShareToken(context.Context, int64, int64, string) error {
	return f.err
}

type fakeMCPOwner struct {
	mcp.Owner
	err error
}

func (f fakeMCPOwner) CreateWishAudited(context.Context, int64, int64, store.WishInput, store.AuditFunc) (store.Wish, error) {
	return store.Wish{}, f.err
}

func (f fakeMCPOwner) DeleteWishAudited(context.Context, int64, int64, store.AuditFunc) (string, error) {
	return "", f.err
}

type fakeGuests struct {
	guest.Store
	err error
}

func (f fakeGuests) Reserve(context.Context, int64, int64, string, string, string, int) error {
	return f.err
}

type fakeAccounts struct {
	accounts.Backend
	err error
}

func (f fakeAccounts) CreateAccount(context.Context, string, string, string, string) (store.Account, error) {
	return store.Account{}, f.err
}

type fakeTokens struct {
	mcp.Tokens
	err error
}

func (f fakeTokens) CreateToken(context.Context, int64, string, string, time.Time, []byte, int) (store.MCPToken, error) {
	return store.MCPToken{}, f.err
}

// fresh returns a set on a registry of its own, and a function that reads the
// value of a series from a scrape of that registry.
func fresh(t *testing.T) (*usage.Set, func(name string) float64) {
	t.Helper()

	registry := metrics.NewRegistry()
	set := usage.New(func(name, help string) func() {
		return metrics.NewCounter(registry, name, help)
	})
	read := func(name string) float64 {
		t.Helper()
		rec := httptest.NewRecorder()
		metrics.Handler(registry).ServeHTTP(rec,
			httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/metrics", nil))
		for line := range strings.SplitSeq(rec.Body.String(), "\n") {
			series, value, ok := strings.Cut(line, " ")
			if !ok || series != name {
				continue
			}
			v, err := strconv.ParseFloat(value, 64)
			if err != nil {
				t.Fatalf("series %s has the value %q", name, value)
			}
			return v
		}
		t.Fatalf("series %s is not exported", name)
		return 0
	}
	return set, read
}

// allNames is every counter the set registers.
var allNames = []string{
	"wishlist_lists_created_total",
	"wishlist_wishes_created_total",
	"wishlist_wishes_deleted_total",
	"wishlist_share_tokens_set_total",
	"wishlist_wishes_reserved_total",
	"wishlist_accounts_created_total",
	"wishlist_mcp_tokens_created_total",
}

func TestNewRegistersEveryCounterAtZero(t *testing.T) {
	t.Parallel()

	_, read := fresh(t)
	for _, name := range allNames {
		if got := read(name); got != 0 {
			t.Errorf("%s = %v at start, want 0", name, got)
		}
	}
}

func TestACounterMovesOnlyAfterTheWriteSucceeded(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	cases := []struct {
		name   string
		series string
		// call runs the wrapped method against a fake that fails with err.
		call func(set *usage.Set, err error) error
	}{
		{"create list", "wishlist_lists_created_total", func(s *usage.Set, err error) error {
			_, e := s.Owner(fakeOwner{err: err}).CreateList(ctx, 1, store.ListInput{})
			return e
		}},
		{"create wish", "wishlist_wishes_created_total", func(s *usage.Set, err error) error {
			_, e := s.Owner(fakeOwner{err: err}).CreateWish(ctx, 1, 2, store.WishInput{})
			return e
		}},
		{"create wish through the MCP endpoint", "wishlist_wishes_created_total", func(s *usage.Set, err error) error {
			_, e := s.MCPOwner(fakeMCPOwner{err: err}).CreateWishAudited(ctx, 1, 2, store.WishInput{}, nil)
			return e
		}},
		{"delete wish", "wishlist_wishes_deleted_total", func(s *usage.Set, err error) error {
			_, e := s.Owner(fakeOwner{err: err}).DeleteWish(ctx, 1, 2)
			return e
		}},
		{"delete wish through the MCP endpoint", "wishlist_wishes_deleted_total", func(s *usage.Set, err error) error {
			_, e := s.MCPOwner(fakeMCPOwner{err: err}).DeleteWishAudited(ctx, 1, 2, nil)
			return e
		}},
		{"set share token", "wishlist_share_tokens_set_total", func(s *usage.Set, err error) error {
			return s.Owner(fakeOwner{err: err}).SetShareToken(ctx, 1, 2, "a-token")
		}},
		{"reserve", "wishlist_wishes_reserved_total", func(s *usage.Set, err error) error {
			return s.Guests(fakeGuests{err: err}).Reserve(ctx, 1, 2, "key", "name", store.StateReserved, 1)
		}},
		{"create account", "wishlist_accounts_created_total", func(s *usage.Set, err error) error {
			_, e := s.Accounts(fakeAccounts{err: err}).CreateAccount(ctx, "login", "login", "hash", "secret")
			return e
		}},
		{"create MCP token", "wishlist_mcp_tokens_created_total", func(s *usage.Set, err error) error {
			_, e := s.MCPTokens(fakeTokens{err: err}).CreateToken(ctx, 1, "name", "read", time.Time{}, nil, 5)
			return e
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			set, read := fresh(t)

			if err := tc.call(set, errWrite); !errors.Is(err, errWrite) {
				t.Fatalf("a failed write returned %v, want the store's error", err)
			}
			if got := read(tc.series); got != 0 {
				t.Errorf("%s = %v after a failed write, want 0", tc.series, got)
			}

			if err := tc.call(set, nil); err != nil {
				t.Fatalf("a write that succeeded returned %v", err)
			}
			if got := read(tc.series); got != 1 {
				t.Errorf("%s = %v after one write, want 1", tc.series, got)
			}
			for _, other := range allNames {
				if other != tc.series && read(other) != 0 {
					t.Errorf("%s moved on a write of %s", other, tc.series)
				}
			}
		})
	}
}

func TestTheWishCountersSumTheOwnerAPIAndTheMCPEndpoint(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	set, read := fresh(t)

	if _, err := set.Owner(fakeOwner{}).CreateWish(ctx, 1, 2, store.WishInput{}); err != nil {
		t.Fatal(err)
	}
	if _, err := set.MCPOwner(fakeMCPOwner{}).CreateWishAudited(ctx, 1, 2, store.WishInput{}, nil); err != nil {
		t.Fatal(err)
	}
	if got := read("wishlist_wishes_created_total"); got != 2 {
		t.Errorf("wishes created = %v, want 2", got)
	}
}

func TestTurningTheShareLinkOffIsNotCountedAsSettingIt(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	set, read := fresh(t)
	owners := set.Owner(fakeOwner{})

	if err := owners.SetShareToken(ctx, 1, 2, ""); err != nil {
		t.Fatal(err)
	}
	if got := read("wishlist_share_tokens_set_total"); got != 0 {
		t.Errorf("share tokens set = %v after turning the link off, want 0", got)
	}
	if err := owners.SetShareToken(ctx, 1, 2, "rotated"); err != nil {
		t.Fatal(err)
	}
	if got := read("wishlist_share_tokens_set_total"); got != 1 {
		t.Errorf("share tokens set = %v after a rotation, want 1", got)
	}
}

func TestAWrapperKeepsTheResultOfTheWrappedCall(t *testing.T) {
	t.Parallel()

	set, _ := fresh(t)
	inner := resultOwner{list: store.List{ID: 7, Title: "Birthday"}, key: "picture-key"}
	owners := set.Owner(inner)

	list, err := owners.CreateList(context.Background(), 1, store.ListInput{})
	if err != nil || list.ID != 7 || list.Title != "Birthday" {
		t.Errorf("CreateList = %+v, %v, want the wrapped list", list, err)
	}
	key, err := owners.DeleteWish(context.Background(), 1, 2)
	if err != nil || key != "picture-key" {
		t.Errorf("DeleteWish = %q, %v, want the wrapped key", key, err)
	}
}

type resultOwner struct {
	owner.Store
	list store.List
	key  string
}

func (r resultOwner) CreateList(context.Context, int64, store.ListInput) (store.List, error) {
	return r.list, nil
}

func (r resultOwner) DeleteWish(context.Context, int64, int64) (string, error) {
	return r.key, nil
}
