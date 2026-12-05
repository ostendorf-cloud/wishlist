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
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/ostendorf-cloud/wishlist/internal/accounts"
	"github.com/ostendorf-cloud/wishlist/internal/auth"
	"github.com/ostendorf-cloud/wishlist/internal/config"
	"github.com/ostendorf-cloud/wishlist/internal/guest"
	"github.com/ostendorf-cloud/wishlist/internal/store"
	"github.com/ostendorf-cloud/wishlist/internal/webapp/owner"
	"github.com/ostendorf-cloud/wishlist/internal/webapp/owner/dto"
	"github.com/ostendorf-cloud/wishlist/internal/webapp/owner/ownertest"
)

// sharedLists is the guest side of the store over the owner fake: it finds a
// list by the token the owner API wrote, so one test covers both halves.
//
// It keeps what the guests take and write in its own maps, which the owner fake
// knows nothing about: the owner API cannot reach them, as in the real store.
type sharedLists struct {
	owners *ownertest.Fake

	mu      sync.Mutex
	held    map[int64]map[string]int
	pledges []sharedPledge
	thread  []store.Comment
	writers []string
}

// sharedPledge is what a guest pools towards a wish.
type sharedPledge struct {
	wishID int64
	key    string
	name   string
	cents  int64
}

func (s *sharedLists) ListByToken(ctx context.Context, token string) (store.GuestList, error) {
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

// listOf finds the list and its wishes by id, whoever the owner is.
func (s *sharedLists) listOf(ctx context.Context, listID int64) (store.List, []store.Wish, error) {
	for ownerID := int64(1); ownerID <= 4; ownerID++ {
		list, err := s.owners.List(ctx, ownerID, listID)
		if err != nil {
			continue
		}
		wishes, err := s.owners.Wishes(ctx, ownerID, listID, false)
		if err != nil {
			return store.List{}, nil, err
		}
		return list, wishes, nil
	}
	return store.List{}, nil, store.ErrNotFound
}

func (s *sharedLists) WishOnList(ctx context.Context, listID, wishID int64) (store.Wish, error) {
	_, wishes, err := s.listOf(ctx, listID)
	if err != nil {
		return store.Wish{}, err
	}
	for _, w := range wishes {
		if w.ID == wishID {
			return w, nil
		}
	}
	return store.Wish{}, store.ErrNotFound
}

func (s *sharedLists) GuestWishes(ctx context.Context, listID int64, guestKey string) ([]store.GuestWish, error) {
	_, wishes, err := s.listOf(ctx, listID)
	if err != nil {
		return nil, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]store.GuestWish, 0, len(wishes))
	for _, w := range wishes {
		gw := store.GuestWish{Wish: w}
		for key, n := range s.held[w.ID] {
			gw.TakenQuantity += n
			if key == guestKey {
				gw.Mine = &store.Reservation{WishID: w.ID, Quantity: n}
			}
		}
		for _, p := range s.pledges {
			if p.wishID != w.ID {
				continue
			}
			cents := p.cents
			gw.Reservations = append(gw.Reservations, store.Reservation{
				WishID: w.ID, GuestName: p.name, Quantity: 1, AmountCents: &cents, Mine: p.key == guestKey,
			})
			gw.PledgedCents += cents
			if p.key == guestKey {
				gw.Mine = &gw.Reservations[len(gw.Reservations)-1]
			}
		}
		out = append(out, gw)
	}
	return out, nil
}

func (s *sharedLists) Reserve(ctx context.Context, listID, wishID int64, guestKey, _, _ string, quantity int) error {
	list, _, err := s.listOf(ctx, listID)
	if err != nil {
		return err
	}
	wish, err := s.WishOnList(ctx, listID, wishID)
	if err != nil {
		return err
	}
	if !list.ReserveOpen {
		return store.ErrClosed
	}
	if quantity > wish.Quantity {
		return store.ErrInvalidQuantity
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if slices.ContainsFunc(s.pledges, func(p sharedPledge) bool { return p.wishID == wishID }) {
		return store.ErrHasPledge
	}
	taken := 0
	for key, n := range s.held[wishID] {
		if key != guestKey {
			taken += n
		}
	}
	if taken+quantity > wish.Quantity {
		return store.ErrTaken
	}
	if s.held == nil {
		s.held = map[int64]map[string]int{}
	}
	if s.held[wishID] == nil {
		s.held[wishID] = map[string]int{}
	}
	s.held[wishID][guestKey] = quantity
	return nil
}

func (s *sharedLists) Pledge(ctx context.Context, listID, wishID int64, guestKey, guestName string, amountCents int64) error {
	list, _, err := s.listOf(ctx, listID)
	if err != nil {
		return err
	}
	if _, err := s.WishOnList(ctx, listID, wishID); err != nil {
		return err
	}
	if !list.ReserveOpen {
		return store.ErrClosed
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.held[wishID]) > 0 {
		return store.ErrHasReservation
	}
	for i, p := range s.pledges {
		if p.wishID == wishID && p.key == guestKey {
			s.pledges[i].name, s.pledges[i].cents = guestName, amountCents
			return nil
		}
	}
	s.pledges = append(s.pledges, sharedPledge{wishID: wishID, key: guestKey, name: guestName, cents: amountCents})
	return nil
}

func (s *sharedLists) Withdraw(_ context.Context, _, wishID int64, guestKey string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i, p := range s.pledges {
		if p.wishID == wishID && p.key == guestKey {
			s.pledges = slices.Delete(s.pledges, i, i+1)
			return nil
		}
	}
	return store.ErrNotFound
}

func (s *sharedLists) Release(_ context.Context, _, wishID int64, guestKey string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.held[wishID][guestKey]; !ok {
		return store.ErrNotFound
	}
	delete(s.held[wishID], guestKey)
	return nil
}

func (s *sharedLists) GuestComments(_ context.Context, _ int64, guestKey string) (map[int64][]store.Comment, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := map[int64][]store.Comment{}
	for i, c := range s.thread {
		mine := s.writers[i] == guestKey
		c.Mine = mine
		out[c.WishID] = append(out[c.WishID], c)
		// The owner's answer goes to the guest who asked, nobody else.
		if mine {
			out[c.WishID] = append(out[c.WishID], s.owners.RepliesTo(c.ID)...)
		}
	}
	return out, nil
}

func (s *sharedLists) AddGuestComment(ctx context.Context, listID, wishID int64, guestKey, author, body, visibility string) error {
	if _, err := s.WishOnList(ctx, listID, wishID); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	// The comment lives in the one store both sides read: the owner fake
	// numbers it and shows it to the owner when it is written for them.
	id := s.owners.SeedComment(wishID, author, body, visibility)
	s.thread = append(s.thread, store.Comment{
		ID: id, WishID: wishID, AuthorKind: store.AuthorGuest, Author: author, Body: body,
		Visibility: visibility, CreatedAt: time.Date(2026, 11, 19, 12, 0, 0, 0, time.UTC),
	})
	s.writers = append(s.writers, guestKey)
	return nil
}

// CountGuestComments counts what the key wrote. The fake has no clock, so the
// window does not narrow anything.
func (s *sharedLists) CountGuestComments(_ context.Context, _ int64, guestKey string, _ time.Duration) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	n := 0
	for _, writer := range s.writers {
		if writer == guestKey {
			n++
		}
	}
	return n, nil
}

func (s *sharedLists) DeleteComment(_ context.Context, _, commentID int64, guestKey string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i, c := range s.thread {
		if c.ID == commentID && s.writers[i] == guestKey {
			s.owners.DropComment(commentID)
			s.thread = slices.Delete(s.thread, i, i+1)
			s.writers = slices.Delete(s.writers, i, i+1)
			return nil
		}
	}
	return store.ErrNotFound
}

var (
	_ guest.Store = (*sharedLists)(nil)

	requestID = regexp.MustCompile(`"request_id":"[^"]*"`)
)

func guestRig(t *testing.T) rig {
	t.Helper()
	c := &clock{t: time.Date(2026, 11, 19, 12, 0, 0, 0, time.UTC)}
	fake := ownertest.New()
	h, err := buildHandler(slog.New(slog.DiscardHandler), handlerDeps{
		owners:   fake,
		guests:   &sharedLists{owners: fake},
		accounts: accounts.New(newFakeBackend()),
		cfg:      config.Config{RegistrationOpen: true, AllowPlainHTTP: true, Operator: testOperator},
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
		cfg:      config.Config{AllowPlainHTTP: true, Operator: testOperator},
	})
	if err != nil {
		t.Fatal(err)
	}
	rec := newBrowser(t, h).do(http.MethodGet, guest.Prefix+"/lists/"+strings.Repeat("a", 32), nil, "")
	if rec.Code != http.StatusNotFound {
		t.Errorf("= %d %s, want 404", rec.Code, rec.Body)
	}
}

// sameOrigin is what a browser sends from the page itself. httptest requests
// are addressed to example.com.
var sameOrigin = []string{"Origin", "http://example.com"}

func readGuest(t *testing.T, b *browser, path string) guest.List {
	t.Helper()
	rec := b.do(http.MethodGet, path, nil, "")
	var got guest.List
	if rec.Code != http.StatusOK || json.Unmarshal(rec.Body.Bytes(), &got) != nil {
		t.Fatalf("guest read = %d %s", rec.Code, rec.Body)
	}
	return got
}

// TestASignedInOwnerWritesOnSomebodyElsesListWithTheirCSRFToken proves that
// another signed in owner is a guest for the writes too. The protector wants
// the token of the session as soon as a session cookie exists, so the guest
// page sends it, and a write without it stays refused.
func TestASignedInOwnerWritesOnSomebodyElsesListWithTheirCSRFToken(t *testing.T) {
	t.Parallel()
	r := guestRig(t)
	owner1 := newBrowser(t, r.h)
	r.register(t, owner1, testLogin)
	csrf := owner1.token()
	if rec := owner1.do(http.MethodPost, owner.Prefix+"/lists", map[string]any{"title": "Birthday"}, csrf); rec.Code != http.StatusCreated {
		t.Fatalf("create list = %d %s", rec.Code, rec.Body)
	}
	rec := owner1.do(http.MethodPost, owner.Prefix+"/lists/1/wishes", map[string]any{"title": "Bike", "quantity": 1}, csrf)
	var wish struct {
		ID int64 `json:"id"`
	}
	if rec.Code != http.StatusCreated || json.Unmarshal(rec.Body.Bytes(), &wish) != nil || wish.ID == 0 {
		t.Fatalf("create wish = %d %s", rec.Code, rec.Body)
	}
	rec = owner1.do(http.MethodPut, owner.Prefix+"/lists/1/share", nil, csrf)
	var shared struct {
		ShareToken string `json:"share_token"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &shared); err != nil || shared.ShareToken == "" {
		t.Fatalf("share = %d %s", rec.Code, rec.Body)
	}
	path := guest.Prefix + "/lists/" + shared.ShareToken
	wishPath := path + "/wishes/" + strconv.FormatInt(wish.ID, 10)

	owner2 := newBrowser(t, r.h)
	r.register(t, owner2, "bob@example.invalid")
	token := owner2.token()
	if token == "" {
		t.Fatal("the second owner has no CSRF token")
	}
	readGuest(t, owner2, path)

	// Without the token the protector refuses, and nothing is taken or written.
	if rec := owner2.do(http.MethodPut, wishPath+"/reservation", map[string]any{}, "", sameOrigin...); rec.Code != http.StatusForbidden {
		t.Errorf("reserve without a token = %d %s, want 403", rec.Code, rec.Body)
	}
	if rec := owner2.do(http.MethodPost, wishPath+"/comments", map[string]any{"body": "hi"}, "", sameOrigin...); rec.Code != http.StatusForbidden {
		t.Errorf("comment without a token = %d %s, want 403", rec.Code, rec.Body)
	}
	if got := readGuest(t, owner2, path).Wishes[0]; got.Open != 1 || len(got.Comments) != 0 {
		t.Fatalf("a refused write changed the list: %+v", got)
	}

	// A token of another session is refused too.
	if rec := owner2.do(http.MethodPut, wishPath+"/reservation", map[string]any{}, csrf, sameOrigin...); rec.Code != http.StatusForbidden {
		t.Errorf("reserve with the token of another session = %d %s, want 403", rec.Code, rec.Body)
	}

	// With the token of their own session, every write works.
	if rec := owner2.do(http.MethodPut, wishPath+"/reservation", map[string]any{}, token, sameOrigin...); rec.Code != http.StatusNoContent {
		t.Fatalf("reserve with a token = %d %s", rec.Code, rec.Body)
	}
	if rec := owner2.do(http.MethodPost, wishPath+"/comments", map[string]any{"body": "hi"}, token, sameOrigin...); rec.Code != http.StatusNoContent {
		t.Fatalf("comment with a token = %d %s", rec.Code, rec.Body)
	}
	got := readGuest(t, owner2, path).Wishes[0]
	if got.Open != 0 || !got.Mine || len(got.Comments) != 1 {
		t.Fatalf("the writes did not land: %+v", got)
	}
	commentPath := path + "/comments/" + strconv.FormatInt(got.Comments[0].ID, 10)
	if rec := owner2.do(http.MethodDelete, commentPath, nil, token, sameOrigin...); rec.Code != http.StatusNoContent {
		t.Errorf("delete comment with a token = %d %s", rec.Code, rec.Body)
	}
	if rec := owner2.do(http.MethodDelete, wishPath+"/reservation", nil, token, sameOrigin...); rec.Code != http.StatusNoContent {
		t.Errorf("release with a token = %d %s", rec.Code, rec.Body)
	}
}

// TestGuestsReserveAndCommentAndTheOwnerSeesNoReservation runs the issue's
// story through the whole public handler: two guests, the guard chain, the
// owner API and the owner's own answers before and after. The owner reads the
// comments and answers them, and learns nothing of what was taken.
func TestGuestsReserveAndCommentAndTheOwnerSeesNoReservation(t *testing.T) {
	t.Parallel()
	r := guestRig(t)
	o := newBrowser(t, r.h)
	r.register(t, o, testLogin)
	csrf := o.token()

	if rec := o.do(http.MethodPost, owner.Prefix+"/lists", map[string]any{"title": "Birthday"}, csrf); rec.Code != http.StatusCreated {
		t.Fatalf("create list = %d %s", rec.Code, rec.Body)
	}
	rec := o.do(http.MethodPost, owner.Prefix+"/lists/1/wishes", map[string]any{"title": "Bike", "quantity": 1}, csrf)
	var wish struct {
		ID int64 `json:"id"`
	}
	if rec.Code != http.StatusCreated || json.Unmarshal(rec.Body.Bytes(), &wish) != nil || wish.ID == 0 {
		t.Fatalf("create wish = %d %s", rec.Code, rec.Body)
	}
	rec = o.do(http.MethodPut, owner.Prefix+"/lists/1/share", nil, csrf)
	var shared struct {
		ShareToken string `json:"share_token"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &shared); err != nil || shared.ShareToken == "" {
		t.Fatalf("share = %d %s", rec.Code, rec.Body)
	}
	path := guest.Prefix + "/lists/" + shared.ShareToken
	wishPath := path + "/wishes/" + strconv.FormatInt(wish.ID, 10)

	// everything the owner can read about the list and the wish.
	ownerView := func() string {
		var all strings.Builder
		for _, p := range []string{"/lists", "/lists/1", "/wishes/" + strconv.FormatInt(wish.ID, 10)} {
			rec := o.do(http.MethodGet, owner.Prefix+p, nil, "")
			if rec.Code != http.StatusOK {
				t.Fatalf("owner GET %s = %d %s", p, rec.Code, rec.Body)
			}
			all.WriteString(rec.Body.String())
		}
		return all.String()
	}
	before := ownerView()

	alice, bob := newBrowser(t, r.h), newBrowser(t, r.h)
	readGuest(t, alice, path)
	readGuest(t, bob, path)

	// A write from another origin is refused by the guard chain and takes nothing.
	rec = alice.do(http.MethodPut, wishPath+"/reservation", map[string]any{}, "", "Origin", "https://evil.invalid")
	if rec.Code != http.StatusForbidden {
		t.Fatalf("reserve from another origin = %d %s, want 403", rec.Code, rec.Body)
	}
	if got := readGuest(t, bob, path).Wishes[0]; got.Open != 1 {
		t.Fatalf("a refused request took the wish: %+v", got)
	}

	rec = alice.do(http.MethodPut, wishPath+"/reservation", map[string]any{}, "", sameOrigin...)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("reserve = %d %s", rec.Code, rec.Body)
	}
	if got := readGuest(t, bob, path).Wishes[0]; got.Open != 0 || got.Mine {
		t.Errorf("a second guest sees %+v, want taken and not theirs", got)
	}
	if got := readGuest(t, alice, path).Wishes[0]; !got.Mine {
		t.Errorf("the guest sees %+v, want their own reservation", got)
	}
	rec = bob.do(http.MethodPut, wishPath+"/reservation", map[string]any{}, "", sameOrigin...)
	if rec.Code != http.StatusConflict {
		t.Errorf("a second reservation = %d %s, want 409", rec.Code, rec.Body)
	}

	rec = alice.do(http.MethodPost, wishPath+"/comments", map[string]any{"body": "Aunt Emma was here", "author": "Emma"}, "", sameOrigin...)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("comment = %d %s", rec.Code, rec.Body)
	}
	comments := readGuest(t, bob, path).Wishes[0].Comments
	if len(comments) != 1 || comments[0].Mine || comments[0].Body != "Aunt Emma was here" {
		t.Fatalf("another guest sees %+v", comments)
	}
	commentPath := path + "/comments/" + strconv.FormatInt(comments[0].ID, 10)
	if rec := bob.do(http.MethodDelete, commentPath, nil, "", sameOrigin...); rec.Code != http.StatusNotFound {
		t.Errorf("a foreign comment delete = %d %s, want 404", rec.Code, rec.Body)
	}

	// The owner on their own link is refused like an unknown token and writes nothing.
	for _, req := range []struct {
		method, path string
		body         any
	}{
		{http.MethodPut, wishPath + "/reservation", map[string]any{}},
		{http.MethodPost, wishPath + "/comments", map[string]any{"body": "owner"}},
	} {
		rec := o.do(req.method, req.path, req.body, csrf, sameOrigin...)
		if rec.Code != http.StatusNotFound {
			t.Errorf("owner %s %s = %d %s, want 404", req.method, req.path, rec.Code, rec.Body)
		}
		if o.cookies["guest"] != "" {
			t.Errorf("the refusal gave the owner a guest cookie")
		}
	}
	if len(readGuest(t, bob, path).Wishes[0].Comments) != 1 {
		t.Error("the owner wrote a comment on their own list")
	}

	// Blindness: nothing the guests did changes a byte of what the owner reads
	// about the lists and the wishes, and nothing a guest typed appears there.
	// The comments are a route of their own, below.
	after := ownerView()
	if after != before {
		t.Errorf("the owner's answers changed after guests acted:\nbefore %s\nafter  %s", before, after)
	}
	for _, typed := range []string{"Aunt Emma", "Emma", "comment", "taken"} {
		if strings.Contains(strings.ToLower(after), strings.ToLower(typed)) {
			t.Errorf("the owner's answers contain %q: %s", typed, after)
		}
	}

	// The owner reads the comment, which carries what the guest typed and
	// nothing about the reservation, and answers it.
	commentsOf := "/wishes/" + strconv.FormatInt(wish.ID, 10) + "/comments"
	rec = o.do(http.MethodGet, owner.Prefix+commentsOf, nil, "")
	var read dto.CommentList
	if rec.Code != http.StatusOK || json.Unmarshal(rec.Body.Bytes(), &read) != nil || len(read.Comments) != 1 {
		t.Fatalf("owner reads comments = %d %s", rec.Code, rec.Body)
	}
	if c := read.Comments[0]; c.Body != "Aunt Emma was here" || c.Author != "Emma" || c.FromOwner {
		t.Errorf("owner sees %+v, want the guest's comment", c)
	}
	for _, leak := range []string{"reserv", "taken", "quantity", "guest_key", "mine"} {
		if strings.Contains(strings.ToLower(rec.Body.String()), leak) {
			t.Errorf("the owner's comments contain %q: %s", leak, rec.Body)
		}
	}
	rec = o.do(http.MethodPost, owner.Prefix+"/comments/"+strconv.FormatInt(comments[0].ID, 10)+"/reply",
		map[string]any{"body": "Thank you, Emma"}, csrf)
	if rec.Code != http.StatusCreated {
		t.Fatalf("owner reply = %d %s", rec.Code, rec.Body)
	}
	commentsBefore := o.do(http.MethodGet, owner.Prefix+commentsOf, nil, "").Body.String()

	// Only the guest who wrote the comment sees the answer.
	if got := readGuest(t, alice, path).Wishes[0].Comments; len(got) != 2 || got[1].Body != "Thank you, Emma" || !got[1].FromOwner {
		t.Errorf("the guest who asked sees %+v, want the comment and the answer", got)
	}
	if got := readGuest(t, bob, path).Wishes[0].Comments; len(got) != 1 {
		t.Errorf("another guest sees %+v, want the comment and no answer", got)
	}

	// Release and take over.
	if rec := alice.do(http.MethodDelete, wishPath+"/reservation", nil, "", sameOrigin...); rec.Code != http.StatusNoContent {
		t.Fatalf("release = %d %s", rec.Code, rec.Body)
	}
	if rec := bob.do(http.MethodPut, wishPath+"/reservation", map[string]any{}, "", sameOrigin...); rec.Code != http.StatusNoContent {
		t.Errorf("take over = %d %s", rec.Code, rec.Body)
	}
	if got := o.do(http.MethodGet, owner.Prefix+commentsOf, nil, "").Body.String(); got != commentsBefore {
		t.Errorf("the owner's comments changed with a release and a new reservation:\nbefore %s\nafter  %s", commentsBefore, got)
	}
	if rec := alice.do(http.MethodDelete, commentPath, nil, "", sameOrigin...); rec.Code != http.StatusNoContent {
		t.Errorf("delete own comment = %d %s", rec.Code, rec.Body)
	}
	if after := ownerView(); after != before {
		t.Errorf("the owner's answers changed after the release:\nbefore %s\nafter  %s", before, after)
	}
}

// TestGuestsPledgeToAWishAndTheOwnerSeesNoPledge pledges, changes and
// withdraws through the whole public handler and requires every answer of the
// owner API about the list, the wish and its comments to stay the same, byte
// for byte, while another guest reads the names and amounts. The owner marks
// nothing: any wish takes a pledge.
func TestGuestsPledgeToAWishAndTheOwnerSeesNoPledge(t *testing.T) {
	t.Parallel()
	r := guestRig(t)
	o := newBrowser(t, r.h)
	r.register(t, o, testLogin)
	csrf := o.token()

	if rec := o.do(http.MethodPost, owner.Prefix+"/lists", map[string]any{"title": "Birthday"}, csrf); rec.Code != http.StatusCreated {
		t.Fatalf("create list = %d %s", rec.Code, rec.Body)
	}
	rec := o.do(http.MethodPost, owner.Prefix+"/lists/1/wishes",
		map[string]any{"title": "Bike", "quantity": 1, "price_cents": 10000, "currency": "EUR"}, csrf)
	var wish struct {
		ID int64 `json:"id"`
	}
	if rec.Code != http.StatusCreated || json.Unmarshal(rec.Body.Bytes(), &wish) != nil || wish.ID == 0 {
		t.Fatalf("create wish = %d %s", rec.Code, rec.Body)
	}
	rec = o.do(http.MethodPut, owner.Prefix+"/lists/1/share", nil, csrf)
	var shared struct {
		ShareToken string `json:"share_token"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &shared); err != nil || shared.ShareToken == "" {
		t.Fatalf("share = %d %s", rec.Code, rec.Body)
	}
	path := guest.Prefix + "/lists/" + shared.ShareToken
	wishPath := path + "/wishes/" + strconv.FormatInt(wish.ID, 10)
	pledgePath := wishPath + "/pledge"

	// Everything the owner can read about the list, the wish and its comments.
	ownerView := func() string {
		var all strings.Builder
		wishOf := "/wishes/" + strconv.FormatInt(wish.ID, 10)
		for _, p := range []string{"/lists", "/lists/1", wishOf, wishOf + "/comments"} {
			rec := o.do(http.MethodGet, owner.Prefix+p, nil, "")
			if rec.Code != http.StatusOK {
				t.Fatalf("owner GET %s = %d %s", p, rec.Code, rec.Body)
			}
			all.WriteString(rec.Body.String())
		}
		return all.String()
	}
	before := ownerView()

	alice, bob, carol := newBrowser(t, r.h), newBrowser(t, r.h), newBrowser(t, r.h)
	readGuest(t, alice, path)
	readGuest(t, bob, path)
	readGuest(t, carol, path)

	// A write from another origin is refused by the guard chain and stores nothing.
	rec = alice.do(http.MethodPut, pledgePath, map[string]any{"amount_cents": 123457}, "", "Origin", "https://evil.invalid")
	if rec.Code != http.StatusForbidden {
		t.Fatalf("pledge from another origin = %d %s, want 403", rec.Code, rec.Body)
	}
	if got := readGuest(t, bob, path).Wishes[0]; got.PledgedCents != 0 || len(got.Pledges) != 0 {
		t.Fatalf("a refused request stored a pledge: %+v", got)
	}

	rec = alice.do(http.MethodPut, pledgePath, map[string]any{"amount_cents": 2345, "name": "Aunt Emma"}, "", sameOrigin...)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("pledge = %d %s", rec.Code, rec.Body)
	}
	rec = bob.do(http.MethodPut, pledgePath, map[string]any{"amount_cents": 9876}, "", sameOrigin...)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("second pledge = %d %s", rec.Code, rec.Body)
	}
	got := readGuest(t, bob, path).Wishes[0]
	if got.PledgedCents != 12221 || len(got.Pledges) != 2 || got.Pledges[0].Name != "Aunt Emma" ||
		got.Pledges[0].AmountCents != 2345 || got.Pledges[0].Mine || !got.Pledges[1].Mine {
		t.Fatalf("another guest sees %+v, want both pledges with names and amounts", got)
	}

	// A guest without a pledge cannot withdraw one of another.
	if rec := carol.do(http.MethodDelete, pledgePath, nil, "", sameOrigin...); rec.Code != http.StatusNotFound {
		t.Errorf("a foreign withdrawal = %d %s, want 404", rec.Code, rec.Body)
	}
	if got := readGuest(t, bob, path).Wishes[0]; got.PledgedCents != 12221 {
		t.Errorf("a foreign withdrawal changed the sum: %+v", got)
	}
	if rec := alice.do(http.MethodPut, pledgePath, map[string]any{"amount_cents": 3000, "name": "Aunt Emma"}, "", sameOrigin...); rec.Code != http.StatusNoContent {
		t.Fatalf("change = %d %s", rec.Code, rec.Body)
	}
	if got := readGuest(t, bob, path).Wishes[0]; got.PledgedCents != 12876 || len(got.Pledges) != 2 {
		t.Errorf("after a change another guest sees %+v, want one row per guest", got)
	}

	// A pledge and a full reservation exclude each other on one wish.
	rec = carol.do(http.MethodPut, wishPath+"/reservation", map[string]any{}, "", sameOrigin...)
	if rec.Code != http.StatusConflict || !strings.Contains(rec.Body.String(), `"has_pledge"`) {
		t.Errorf("reserving a pledged wish = %d %s, want 409 with has_pledge", rec.Code, rec.Body)
	}

	// The owner on their own link is refused like an unknown token and stores nothing.
	for _, method := range []string{http.MethodPut, http.MethodDelete} {
		var body any
		if method == http.MethodPut {
			body = map[string]any{"amount_cents": 777}
		}
		rec := o.do(method, pledgePath, body, csrf, sameOrigin...)
		if rec.Code != http.StatusNotFound {
			t.Errorf("owner %s pledge = %d %s, want 404", method, rec.Code, rec.Body)
		}
	}
	if got := readGuest(t, bob, path).Wishes[0]; got.PledgedCents != 12876 {
		t.Errorf("the owner changed the sum: %+v", got)
	}

	// Blindness: nothing the guests did changes a byte of what the owner reads,
	// and nothing a guest typed appears there.
	after := ownerView()
	if after != before {
		t.Errorf("the owner's answers changed after pledges:\nbefore %s\nafter  %s", before, after)
	}
	for _, leak := range []string{"Aunt Emma", "pledge", "amount_cents"} {
		if strings.Contains(after, leak) {
			t.Errorf("the owner's answers contain %q: %s", leak, after)
		}
	}

	if rec := alice.do(http.MethodDelete, pledgePath, nil, "", sameOrigin...); rec.Code != http.StatusNoContent {
		t.Fatalf("withdraw = %d %s", rec.Code, rec.Body)
	}
	if got := readGuest(t, bob, path).Wishes[0]; got.PledgedCents != 9876 || len(got.Pledges) != 1 {
		t.Errorf("after the withdrawal another guest sees %+v", got)
	}
	if after := ownerView(); after != before {
		t.Errorf("the owner's answers changed after the withdrawal:\nbefore %s\nafter  %s", before, after)
	}
}
