// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

package main

// The guest API through the real public handler: an owner shares a list over
// the owner API, a browser without a session reads it by token, and every token
// that opens nothing gets one answer.

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/ostendorf-cloud/wishlist/internal/accounts"
	"github.com/ostendorf-cloud/wishlist/internal/auth"
	"github.com/ostendorf-cloud/wishlist/internal/config"
	"github.com/ostendorf-cloud/wishlist/internal/guest"
	"github.com/ostendorf-cloud/wishlist/internal/store"
	"github.com/ostendorf-cloud/wishlist/internal/webapp/owner"
	"github.com/ostendorf-cloud/wishlist/internal/webapp/owner/ownertest"
)

// sharedLists is the guest side of the store over the owner fake: it finds a
// list by the token the owner API wrote, so one test covers both halves.
type sharedLists struct{ owners *ownertest.Fake }

func (s sharedLists) ListByToken(ctx context.Context, token string) (store.GuestList, error) {
	for ownerID := int64(1); ownerID <= 4; ownerID++ {
		lists, err := s.owners.Lists(ctx, ownerID, false)
		if err != nil {
			return store.GuestList{}, err
		}
		for _, l := range lists {
			if l.ShareToken != "" && l.ShareToken == token {
				return store.GuestList{List: l, OwnerName: "Alice"}, nil
			}
		}
	}
	return store.GuestList{}, store.ErrNotFound
}

func (s sharedLists) GuestWishes(ctx context.Context, listID int64, _ string) ([]store.GuestWish, error) {
	for ownerID := int64(1); ownerID <= 4; ownerID++ {
		wishes, err := s.owners.Wishes(ctx, ownerID, listID, false)
		if err != nil {
			continue
		}
		out := make([]store.GuestWish, 0, len(wishes))
		for _, w := range wishes {
			out = append(out, store.GuestWish{Wish: w})
		}
		return out, nil
	}
	return nil, store.ErrNotFound
}

func (s sharedLists) WishOnList(ctx context.Context, listID, wishID int64) (store.Wish, error) {
	for ownerID := int64(1); ownerID <= 4; ownerID++ {
		wishes, err := s.owners.Wishes(ctx, ownerID, listID, false)
		if err != nil {
			continue
		}
		for _, w := range wishes {
			if w.ID == wishID {
				return w, nil
			}
		}
	}
	return store.Wish{}, store.ErrNotFound
}

var (
	_ guest.Store = sharedLists{}

	requestID = regexp.MustCompile(`"request_id":"[^"]*"`)
)

func guestRig(t *testing.T) rig {
	t.Helper()
	c := &clock{t: time.Date(2026, 11, 19, 12, 0, 0, 0, time.UTC)}
	fake := ownertest.New()
	h, err := buildHandler(slog.New(slog.DiscardHandler), handlerDeps{
		owners:   fake,
		guests:   sharedLists{owners: fake},
		accounts: accounts.New(newFakeBackend()),
		cfg:      config.Config{RegistrationOpen: true, AllowPlainHTTP: true},
		tune: func(cfg *auth.Config) {
			cfg.Now = c.Now
			cfg.ClientBurst, cfg.LoginBurst, cfg.CeilingBurst = 1000, 1000, 1000
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	return rig{h: h, clock: c, owner: fake}
}

func TestAGuestReadsASharedListWithoutALoginAndIsRecognisedAgain(t *testing.T) {
	t.Parallel()
	r := guestRig(t)
	owner1 := newBrowser(t, r.h)
	r.register(t, owner1, testLogin)
	csrf := owner1.token()

	rec := owner1.do(http.MethodPost, owner.Prefix+"/lists", map[string]any{"title": "Birthday"}, csrf)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create list = %d %s", rec.Code, rec.Body)
	}
	rec = owner1.do(http.MethodPut, owner.Prefix+"/lists/1/share", nil, csrf)
	if rec.Code != http.StatusOK {
		t.Fatalf("share = %d %s", rec.Code, rec.Body)
	}
	var shared struct {
		ShareToken string `json:"share_token"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &shared); err != nil || shared.ShareToken == "" {
		t.Fatalf("share body = %s (%v)", rec.Body, err)
	}
	path := guest.Prefix + "/lists/" + shared.ShareToken

	// A browser with no session reads the list and gets a guest cookie.
	visitor := newBrowser(t, r.h)
	rec = visitor.do(http.MethodGet, path, nil, "")
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"Birthday"`) {
		t.Fatalf("guest read = %d %s", rec.Code, rec.Body)
	}
	if strings.Contains(rec.Body.String(), shared.ShareToken) {
		t.Errorf("the guest body repeats the share token: %s", rec.Body)
	}
	if !strings.Contains(rec.Body.String(), `"returning":false`) {
		t.Errorf("first visit is returning: %s", rec.Body)
	}
	if visitor.cookies["guest"] == "" {
		t.Fatalf("no guest cookie after the first visit: %v", visitor.cookies)
	}

	// The same browser is recognised on the next visit.
	rec = visitor.do(http.MethodGet, path, nil, "")
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"returning":true`) {
		t.Errorf("second visit = %d %s, want returning", rec.Code, rec.Body)
	}

	// The owner of the list is refused on its own link, with the answer of an
	// unknown token and no guest cookie (blindness).
	rec = owner1.do(http.MethodGet, path, nil, "")
	unknown := owner1.do(http.MethodGet, guest.Prefix+"/lists/"+strings.Repeat("a", 32), nil, "")
	if rec.Code != http.StatusNotFound || rec.Code != unknown.Code ||
		requestID.ReplaceAllString(rec.Body.String(), "-") != requestID.ReplaceAllString(unknown.Body.String(), "-") {
		t.Errorf("owner on the own link = %d %s, want the answer of an unknown token %d %s",
			rec.Code, rec.Body, unknown.Code, unknown.Body)
	}
	if owner1.cookies["guest"] != "" {
		t.Errorf("the refusal of the owner set a guest cookie: %v", owner1.cookies)
	}

	// Another signed in owner is a guest like any other.
	owner2 := newBrowser(t, r.h)
	r.register(t, owner2, "bob@example.invalid")
	rec = owner2.do(http.MethodGet, path, nil, "")
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"Birthday"`) {
		t.Errorf("another owner on the guest route = %d %s", rec.Code, rec.Body)
	}
	if strings.Contains(rec.Body.String(), `"archived"`) || strings.Contains(rec.Body.String(), `"shared"`) {
		t.Errorf("an owner field leaked to the guest route: %s", rec.Body)
	}
}

func TestUnknownRevokedAndMalformedTokensAreOneAnswerThroughTheWholeHandler(t *testing.T) {
	t.Parallel()
	r := guestRig(t)
	o := newBrowser(t, r.h)
	r.register(t, o, testLogin)
	csrf := o.token()
	if rec := o.do(http.MethodPost, owner.Prefix+"/lists", map[string]any{"title": "Birthday"}, csrf); rec.Code != http.StatusCreated {
		t.Fatalf("create list = %d %s", rec.Code, rec.Body)
	}
	rec := o.do(http.MethodPut, owner.Prefix+"/lists/1/share", nil, csrf)
	var shared struct {
		ShareToken string `json:"share_token"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &shared); err != nil {
		t.Fatal(err)
	}
	if rec := o.do(http.MethodDelete, owner.Prefix+"/lists/1/share", nil, csrf); rec.Code != http.StatusNoContent {
		t.Fatalf("revoke = %d %s", rec.Code, rec.Body)
	}

	cases := map[string]string{
		"revoked":   shared.ShareToken,
		"unknown":   strings.Repeat("a", 32),
		"too short": "abc",
		"too long":  strings.Repeat("a", 33),
		"bad bytes": strings.Repeat("!", 32),
	}
	var want *struct {
		code int
		body string
	}
	for name, token := range cases {
		for who, b := range map[string]*browser{"anonymous": newBrowser(t, r.h), "owner": o} {
			got := b.do(http.MethodGet, guest.Prefix+"/lists/"+token, nil, "")
			if got.Header().Get("Set-Cookie") != "" && who == "anonymous" {
				t.Errorf("%s %s: a refusal sets a cookie: %v", who, name, got.Header())
			}
			// The request id is the one field that differs per request.
			body := requestID.ReplaceAllString(got.Body.String(), `"request_id":"-"`)
			if want == nil {
				want = &struct {
					code int
					body string
				}{got.Code, body}
				if want.code != http.StatusNotFound {
					t.Fatalf("%s %s = %d %s, want 404", who, name, got.Code, got.Body)
				}
				continue
			}
			if got.Code != want.code || body != want.body {
				t.Errorf("%s %s = %d %s, want the one answer %d %s", who, name, got.Code, body, want.code, want.body)
			}
		}
	}
}

func TestWithoutAGuestStoreNoGuestRouteIsMounted(t *testing.T) {
	t.Parallel()
	h, err := buildHandler(slog.New(slog.DiscardHandler), handlerDeps{
		owners:   ownertest.New(),
		accounts: accounts.New(newFakeBackend()),
		cfg:      config.Config{AllowPlainHTTP: true},
	})
	if err != nil {
		t.Fatal(err)
	}
	rec := newBrowser(t, h).do(http.MethodGet, guest.Prefix+"/lists/"+strings.Repeat("a", 32), nil, "")
	if rec.Code != http.StatusNotFound {
		t.Errorf("= %d %s, want 404", rec.Code, rec.Body)
	}
}
