// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

package guest

import (
	"context"
	"encoding/json"
	"errors"
	"maps"
	"net/http"
	"net/http/httptest"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/ostendorf-cloud/wishlist/internal/picture/picturetest"
	"github.com/ostendorf-cloud/wishlist/internal/sharetoken"
	"github.com/ostendorf-cloud/wishlist/internal/store"
)

// fakeStore answers like the guest side of the store: a token that is not
// shared (unknown, revoked or archived) is store.ErrNotFound.
type fakeStore struct {
	lists  map[string]store.GuestList
	wishes []store.GuestWish
	// mine is the key hash whose entries are marked as the viewer's own.
	mine string
	// seen records the key hash of every GuestWishes call.
	seen []string
	// listCalls counts lookups by token.
	listCalls int
	err       error

	// held is what guests took through Reserve: wish id, then key hash, to the
	// quantity. It adds to the TakenQuantity the fixture wishes carry.
	held map[int64]map[string]int
	// pledges is what guests pooled for a wish through Pledge, in the order they
	// came.
	pledges []fakePledge
	// thread is every comment, with the key hash of its writer.
	thread  []store.Comment
	writers []string
	nextID  int64
	// writes counts the calls of Reserve, Release, AddGuestComment and
	// DeleteComment, so a test can say that a refusal changed nothing.
	writes int
	// window is the window of the last CountGuestComments call.
	window time.Duration
}

// fakePledge is one row of the pledges the fake holds.
type fakePledge struct {
	wishID int64
	key    string
	name   string
	cents  int64
}

// Pledge keeps the rules of the real one: an open list, a wish on it that no
// guest holds a full reservation of, an amount of at least one cent, and one
// row per guest and wish.
func (f *fakeStore) Pledge(_ context.Context, listID, wishID int64, guestKey, guestName string, amountCents int64) error {
	f.writes++
	list, ok := f.listByID(listID)
	if !ok {
		return store.ErrNotFound
	}
	var wish *store.GuestWish
	for i := range f.wishes {
		if f.wishes[i].ID == wishID && f.wishes[i].ListID == listID {
			wish = &f.wishes[i]
		}
	}
	if wish == nil {
		return store.ErrNotFound
	}
	if !list.ReserveOpen {
		return store.ErrClosed
	}
	if wish.TakenQuantity > 0 || len(f.held[wishID]) > 0 {
		return store.ErrHasReservation
	}
	if amountCents < 1 {
		return store.ErrInvalidAmount
	}
	for i, p := range f.pledges {
		if p.wishID == wishID && p.key == guestKey {
			f.pledges[i].name, f.pledges[i].cents = guestName, amountCents
			return nil
		}
	}
	f.pledges = append(f.pledges, fakePledge{wishID: wishID, key: guestKey, name: guestName, cents: amountCents})
	return nil
}

func (f *fakeStore) Withdraw(_ context.Context, listID, wishID int64, guestKey string) error {
	f.writes++
	for i, p := range f.pledges {
		if p.wishID == wishID && p.key == guestKey && f.onList(listID, wishID) {
			f.pledges = slices.Delete(f.pledges, i, i+1)
			return nil
		}
	}
	return store.ErrNotFound
}

func (f *fakeStore) onList(listID, wishID int64) bool {
	return slices.ContainsFunc(f.wishes, func(w store.GuestWish) bool { return w.ID == wishID && w.ListID == listID })
}

func (f *fakeStore) listByID(id int64) (store.GuestList, bool) {
	for _, l := range f.lists {
		if l.ID == id {
			return l, true
		}
	}
	return store.GuestList{}, false
}

// Reserve keeps the rules of the real one: an open list, a wish on it, one
// row per guest and wish, no pledge on the wish, and never more than the
// wanted quantity.
func (f *fakeStore) Reserve(_ context.Context, listID, wishID int64, guestKey, _, _ string, quantity int) error {
	f.writes++
	list, ok := f.listByID(listID)
	if !ok {
		return store.ErrNotFound
	}
	var wish *store.GuestWish
	for i := range f.wishes {
		if f.wishes[i].ID == wishID && f.wishes[i].ListID == listID {
			wish = &f.wishes[i]
		}
	}
	if wish == nil {
		return store.ErrNotFound
	}
	if !list.ReserveOpen {
		return store.ErrClosed
	}
	if slices.ContainsFunc(f.pledges, func(p fakePledge) bool { return p.wishID == wishID }) {
		return store.ErrHasPledge
	}
	if quantity > wish.Quantity {
		return store.ErrInvalidQuantity
	}
	taken := wish.TakenQuantity
	for key, n := range f.held[wishID] {
		if key != guestKey {
			taken += n
		}
	}
	if taken+quantity > wish.Quantity {
		return store.ErrTaken
	}
	if f.held == nil {
		f.held = map[int64]map[string]int{}
	}
	if f.held[wishID] == nil {
		f.held[wishID] = map[string]int{}
	}
	f.held[wishID][guestKey] = quantity
	return nil
}

func (f *fakeStore) Release(_ context.Context, _, wishID int64, guestKey string) error {
	f.writes++
	if _, ok := f.held[wishID][guestKey]; !ok {
		return store.ErrNotFound
	}
	delete(f.held[wishID], guestKey)
	return nil
}

func (f *fakeStore) GuestComments(_ context.Context, _ int64, guestKey string) (map[int64][]store.Comment, error) {
	out := map[int64][]store.Comment{}
	for i, c := range f.thread {
		c.Mine = f.writers[i] == guestKey
		out[c.WishID] = append(out[c.WishID], c)
	}
	return out, nil
}

func (f *fakeStore) AddGuestComment(_ context.Context, listID, wishID int64, guestKey, author, body, visibility string) error {
	f.writes++
	if _, err := f.WishOnList(context.Background(), listID, wishID); err != nil {
		return err
	}
	f.nextID++
	f.thread = append(f.thread, store.Comment{
		ID: f.nextID, WishID: wishID, AuthorKind: store.AuthorGuest, Author: author, Body: body,
		Visibility: visibility, CreatedAt: time.Date(2030, 1, 2, 3, 4, 5, 0, time.UTC),
	})
	f.writers = append(f.writers, guestKey)
	return nil
}

// CountGuestComments counts what the key wrote. The fake has no clock, so every
// comment is inside the window, and it records the window the handler asked for.
func (f *fakeStore) CountGuestComments(_ context.Context, _ int64, guestKey string, window time.Duration) (int, error) {
	f.window = window
	n := 0
	for _, writer := range f.writers {
		if writer == guestKey {
			n++
		}
	}
	return n, nil
}

func (f *fakeStore) DeleteComment(_ context.Context, _, commentID int64, guestKey string) error {
	f.writes++
	for i, c := range f.thread {
		if c.ID == commentID && f.writers[i] == guestKey {
			f.thread = slices.Delete(f.thread, i, i+1)
			f.writers = slices.Delete(f.writers, i, i+1)
			return nil
		}
	}
	return store.ErrNotFound
}

func (f *fakeStore) ListByToken(_ context.Context, token string) (store.GuestList, error) {
	f.listCalls++
	if f.err != nil {
		return store.GuestList{}, f.err
	}
	l, ok := f.lists[token]
	if !ok {
		return store.GuestList{}, store.ErrNotFound
	}
	return l, nil
}

func (f *fakeStore) GuestWishes(_ context.Context, listID int64, guestKey string) ([]store.GuestWish, error) {
	f.seen = append(f.seen, guestKey)
	out := slices.DeleteFunc(slices.Clone(f.wishes), func(w store.GuestWish) bool { return w.ListID != listID })
	for i := range out {
		if out[i].ID == 1 && guestKey == f.mine {
			out[i].Mine = &store.Reservation{ID: 9, WishID: 1, Quantity: 1}
		}
		for key, n := range f.held[out[i].ID] {
			out[i].TakenQuantity += n
			if key == guestKey {
				out[i].Mine = &store.Reservation{WishID: out[i].ID, Quantity: n}
			}
		}
		for _, p := range f.pledges {
			if p.wishID != out[i].ID {
				continue
			}
			cents := p.cents
			mine := p.key == guestKey
			out[i].Reservations = append(slices.Clone(out[i].Reservations),
				store.Reservation{WishID: p.wishID, GuestName: p.name, Quantity: 1, AmountCents: &cents, Mine: mine})
			out[i].PledgedCents += cents
			if mine {
				out[i].Mine = &store.Reservation{WishID: p.wishID, Quantity: 1, AmountCents: &cents, Mine: true}
			}
		}
	}
	return out, nil
}

// WishOnList finds a wish of the list, like the store: another list's wish is
// store.ErrNotFound.
func (f *fakeStore) WishOnList(_ context.Context, listID, wishID int64) (store.Wish, error) {
	if f.err != nil {
		return store.Wish{}, f.err
	}
	for _, w := range f.wishes {
		if w.ID == wishID && w.ListID == listID {
			return w.Wish, nil
		}
	}
	return store.Wish{}, store.ErrNotFound
}

type world struct {
	t        *testing.T
	store    *fakeStore
	pictures *picturetest.Memory
	token    string
	mux      *http.ServeMux
}

func newWorld(t *testing.T, plain bool) *world {
	t.Helper()
	token, err := sharetoken.New()
	if err != nil {
		t.Fatal(err)
	}
	day := time.Date(2030, 5, 1, 0, 0, 0, 0, time.UTC)
	price := int64(5000)
	fs := &fakeStore{
		lists: map[string]store.GuestList{token: {
			List: store.List{
				ID: 3, OwnerID: 77, Title: "Birthday", Occasion: "40th", Greeting: "Hello",
				EventDate: &day, ReserveOpen: true, ShareToken: token,
			},
			OwnerName: "Alice",
		}},
		wishes: []store.GuestWish{
			{
				Wish: store.Wish{
					ID: 1, ListID: 3, Title: "Bike", URL: "https://shop.example.invalid/bike",
					PriceCents: &price, Currency: "EUR", Priority: 2, Quantity: 2,
					ImageKey: bikeKey,
				},
				TakenQuantity: 1,
				Reservations:  []store.Reservation{{ID: 9, WishID: 1, GuestName: "Secret Santa", Quantity: 1}},
			},
			{Wish: store.Wish{ID: 2, ListID: 3, Title: "Book", Quantity: 1}},
			// A wish of another list, which no token of this list may reach.
			{Wish: store.Wish{ID: 5, ListID: 4, Title: "Other", Quantity: 1, ImageKey: otherKey}},
		},
	}
	pictures := &picturetest.Memory{}
	for key, body := range map[string][]byte{bikeKey: picturetest.PNG(4, 4), otherKey: picturetest.JPEG(4, 4)} {
		if err := pictures.Put(t.Context(), key, "image/png", body); err != nil {
			t.Fatal(err)
		}
	}
	a, err := New(Config{Store: fs, AllowPlainHTTP: plain, Owner: signedInOwner, Pictures: pictures})
	if err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	a.Register(mux, func(h http.Handler) http.Handler { return h })
	return &world{t: t, store: fs, pictures: pictures, token: token, mux: mux}
}

// The object keys of the wishes of newWorld.
const (
	bikeKey  = "pictures/bike"
	otherKey = "pictures/other"
)

// ownerHeader stands in for the session: the request says which owner is signed
// in. The real resolver reads the session middleware's context value.
const ownerHeader = "X-Test-Owner"

func signedInOwner(r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.Header.Get(ownerHeader), 10, 64)
	return id, err == nil
}

func (w *world) get(path string, cookies ...*http.Cookie) *httptest.ResponseRecorder {
	w.t.Helper()
	return w.getAs(0, path, cookies...)
}

// getAs is get with the owner ownerID signed in, or nobody for 0.
func (w *world) getAs(ownerID int64, path string, cookies ...*http.Cookie) *httptest.ResponseRecorder {
	w.t.Helper()
	r := httptest.NewRequestWithContext(w.t.Context(), http.MethodGet, path, nil)
	if ownerID != 0 {
		r.Header.Set(ownerHeader, strconv.FormatInt(ownerID, 10))
	}
	for _, c := range cookies {
		r.AddCookie(c)
	}
	rec := httptest.NewRecorder()
	w.mux.ServeHTTP(rec, r)
	return rec
}

func (w *world) path(token string) string { return Prefix + "/lists/" + token }

func guestCookie(t *testing.T, rec *httptest.ResponseRecorder) *http.Cookie {
	t.Helper()
	for _, c := range rec.Result().Cookies() {
		if c.Name == cookieName || c.Name == cookieNamePlain {
			return c
		}
	}
	t.Fatalf("no guest cookie in %v", rec.Header()["Set-Cookie"])
	return nil
}

func TestAGuestReadsASharedListWithoutLogin(t *testing.T) {
	w := newWorld(t, false)
	rec := w.get(w.path(w.token))
	if rec.Code != 200 {
		t.Fatalf("status = %d, body %s", rec.Code, rec.Body)
	}
	if rec.Header().Get("Cache-Control") != "no-store" {
		t.Errorf("Cache-Control = %q, a guest page must not be cached", rec.Header().Get("Cache-Control"))
	}
	var got List
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got.Title != "Birthday" || got.OwnerName != "Alice" || got.EventDate == nil || *got.EventDate != "2030-05-01" ||
		!got.ReserveOpen || got.Returning || len(got.Wishes) != 2 {
		t.Fatalf("list = %+v", got)
	}
	bike := got.Wishes[0]
	if bike.Title != "Bike" || bike.Quantity != 2 || bike.Open != 1 || bike.Mine {
		t.Errorf("bike = %+v, want one of two still open and not mine", bike)
	}
}

func TestAGuestIsRecognisedOnALaterVisit(t *testing.T) {
	w := newWorld(t, false)
	first := w.get(w.path(w.token))
	cookie := guestCookie(t, first)

	// The key of the first visit is the one that owns a reservation.
	w.store.mine = keyHash(cookie.Value)
	second := w.get(w.path(w.token), &http.Cookie{Name: cookie.Name, Value: cookie.Value})

	var got List
	if err := json.Unmarshal(second.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if !got.Returning || !got.Wishes[0].Mine || got.Wishes[1].Mine {
		t.Errorf("second visit = %+v, want a returning guest holding the bike", got)
	}
	if reissued := guestCookie(t, second); reissued.Value != cookie.Value {
		t.Error("a returning guest got another key")
	}

	// Another browser is another guest.
	other := w.get(w.path(w.token))
	var stranger List
	if err := json.Unmarshal(other.Body.Bytes(), &stranger); err != nil {
		t.Fatal(err)
	}
	if stranger.Returning || stranger.Wishes[0].Mine {
		t.Errorf("a new browser = %+v, want a stranger", stranger)
	}
	if guestCookie(t, other).Value == cookie.Value {
		t.Error("two guests got the same key")
	}
}

func TestTheStoreSeesAHashAndNeverTheCookie(t *testing.T) {
	w := newWorld(t, false)
	cookie := guestCookie(t, w.get(w.path(w.token)))
	if len(w.store.seen) != 1 {
		t.Fatalf("store calls = %v", w.store.seen)
	}
	got := w.store.seen[0]
	if got == cookie.Value || strings.Contains(got, cookie.Value) || got != keyHash(cookie.Value) || len(got) != 64 {
		t.Errorf("the store got %q for the cookie %q, want its SHA-256 hex", got, cookie.Value)
	}
}

func TestAMalformedCookieIsReplacedAndNeverTrusted(t *testing.T) {
	w := newWorld(t, false)
	for _, value := range []string{"", "short", strings.Repeat("a", keyLength+1), strings.Repeat("a", keyLength-1) + "=", strings.Repeat("é", keyLength)} {
		rec := w.get(w.path(w.token), &http.Cookie{Name: cookieName, Value: value})
		var got List
		if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
			t.Fatal(err)
		}
		if rec.Code != 200 || got.Returning {
			t.Errorf("cookie %q: status %d returning %v, want a new guest", value, rec.Code, got.Returning)
		}
		if c := guestCookie(t, rec); !validKey(c.Value) || c.Value == value {
			t.Errorf("cookie %q was kept or replaced by %q", value, c.Value)
		}
	}
}

func TestTheCookieIsHardened(t *testing.T) {
	w := newWorld(t, false)
	c := guestCookie(t, w.get(w.path(w.token)))
	if c.Name != "__Host-guest" || !c.Secure || !c.HttpOnly || c.SameSite != http.SameSiteLaxMode || c.Path != "/" ||
		c.Domain != "" || c.MaxAge != 365*24*60*60 {
		t.Errorf("cookie = %+v", c)
	}
	plain := newWorld(t, true)
	c = guestCookie(t, plain.get(plain.path(plain.token)))
	if c.Name != "guest" || c.Secure || !c.HttpOnly {
		t.Errorf("plain http cookie = %+v, want no prefix and no Secure, still HttpOnly", c)
	}
}

// TestUnknownRevokedAndMalformedTokensAnswerIdentically is the proof of the
// issue: a guest cannot tell the four cases apart.
func TestUnknownRevokedAndMalformedTokensAnswerIdentically(t *testing.T) {
	w := newWorld(t, false)
	revoked, err := sharetoken.New()
	if err != nil {
		t.Fatal(err)
	}
	// The link works, then the owner revokes it: the store holds no row for the
	// token any more, which is also what an archived list looks like.
	w.store.lists[revoked] = w.store.lists[w.token]
	if rec := w.get(w.path(revoked)); rec.Code != 200 {
		t.Fatalf("the link before the revocation = %d, want 200", rec.Code)
	}
	delete(w.store.lists, revoked)
	w.store.seen = nil
	unknown, err := sharetoken.New()
	if err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		name  string
		token string
		query bool // whether the store is asked at all
	}{
		{"unknown", unknown, true},
		{"revoked", revoked, true},
		{"malformed short", "abc", false},
		{"malformed characters", strings.Repeat("!", sharetoken.Length), false},
		{"malformed padded", w.token[1:] + "=", false},
		{"malformed escape", "%2e%2e", false},
	}
	var want *httptest.ResponseRecorder
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			before := w.store.listCalls
			rec := w.get(w.path(tt.token), &http.Cookie{Name: cookieName, Value: newKey()})
			if rec.Code != 404 {
				t.Fatalf("status = %d, want 404", rec.Code)
			}
			if got := rec.Header()["Set-Cookie"]; len(got) != 0 {
				t.Errorf("a refusal set %v", got)
			}
			if asked := w.store.listCalls != before; asked != tt.query {
				t.Errorf("store asked = %v, want %v", asked, tt.query)
			}
			if want == nil {
				want = rec
				return
			}
			if rec.Body.String() != want.Body.String() {
				t.Errorf("body = %q, want %q", rec.Body, want.Body)
			}
			for _, h := range []string{"Content-Type", "Cache-Control", "Content-Length"} {
				if rec.Header().Get(h) != want.Header().Get(h) {
					t.Errorf("%s = %q, want %q", h, rec.Header().Get(h), want.Header().Get(h))
				}
			}
		})
	}
	if want == nil || want.Body.Len() == 0 {
		t.Fatal("no refusal to compare")
	}
	if len(w.store.seen) != 0 {
		t.Errorf("the wishes were read for a refused token: %v", w.store.seen)
	}
}

// ownerOfTheList is the owner id of the list newWorld shares.
const ownerOfTheList = 77

// TestTheOwnerOfAListIsRefusedOnItsOwnLink is the blindness rule: the owner
// testing their own link must never see what was taken.
func TestTheOwnerOfAListIsRefusedOnItsOwnLink(t *testing.T) {
	w := newWorld(t, false)
	rec := w.getAs(ownerOfTheList, w.path(w.token), &http.Cookie{Name: cookieName, Value: newKey()})
	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, body %s, want 404", rec.Code, rec.Body)
	}
	if got := rec.Header()["Set-Cookie"]; len(got) != 0 {
		t.Errorf("a refusal set %v", got)
	}
	if len(w.store.seen) != 0 {
		t.Errorf("the wishes were read for the owner: %v", w.store.seen)
	}
	for _, leak := range []string{"Bike", "Birthday", "open"} {
		if strings.Contains(rec.Body.String(), leak) {
			t.Errorf("the refusal contains %q: %s", leak, rec.Body)
		}
	}
}

func TestAnotherOwnerAndASignedOutVisitorStillSeeTheList(t *testing.T) {
	cases := []struct {
		name  string
		owner int64
	}{
		{"another signed in owner", ownerOfTheList + 1},
		{"signed out", 0},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			w := newWorld(t, false)
			rec := w.getAs(tt.owner, w.path(w.token))
			if rec.Code != http.StatusOK {
				t.Fatalf("status = %d, body %s, want 200", rec.Code, rec.Body)
			}
			var got List
			if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
				t.Fatal(err)
			}
			if got.Title != "Birthday" || len(got.Wishes) != 2 {
				t.Errorf("list = %+v", got)
			}
			guestCookie(t, rec)
		})
	}
}

// TestTheOwnRefusalIsTheAnswerOfAnUnknownToken proves the refusal tells the
// owner nothing a guest with a wrong token would not learn: same status, body
// and headers, and no cookie, for the very same session.
func TestTheOwnRefusalIsTheAnswerOfAnUnknownToken(t *testing.T) {
	w := newWorld(t, false)
	unknown, err := sharetoken.New()
	if err != nil {
		t.Fatal(err)
	}
	own := w.getAs(ownerOfTheList, w.path(w.token))
	want := w.getAs(ownerOfTheList, w.path(unknown))
	if want.Code != http.StatusNotFound {
		t.Fatalf("unknown token = %d, want 404", want.Code)
	}
	if own.Code != want.Code {
		t.Errorf("status = %d, want %d", own.Code, want.Code)
	}
	if own.Body.String() != want.Body.String() {
		t.Errorf("body = %q, want %q", own.Body, want.Body)
	}
	if !maps.EqualFunc(own.Header(), want.Header(), slices.Equal) {
		t.Errorf("headers = %v, want %v", own.Header(), want.Header())
	}
	if got := own.Header()["Set-Cookie"]; len(got) != 0 {
		t.Errorf("the refusal set %v", got)
	}
}

func TestARevokedLinkStopsWorkingForAKnownGuest(t *testing.T) {
	w := newWorld(t, false)
	cookie := guestCookie(t, w.get(w.path(w.token)))
	delete(w.store.lists, w.token)
	rec := w.get(w.path(w.token), cookie)
	if rec.Code != 404 || len(rec.Header()["Set-Cookie"]) != 0 {
		t.Errorf("revoked link = %d, cookies %v, want a plain 404", rec.Code, rec.Header()["Set-Cookie"])
	}
}

func TestAStoreFailureIsNotARefusal(t *testing.T) {
	w := newWorld(t, false)
	w.store.err = errors.New("connection refused to 10.0.0.5")
	rec := w.get(w.path(w.token))
	if rec.Code != 500 || strings.Contains(rec.Body.String(), "10.0.0.5") || len(rec.Header()["Set-Cookie"]) != 0 {
		t.Errorf("status %d body %q cookies %v, want a 500 without the cause and no cookie",
			rec.Code, rec.Body, rec.Header()["Set-Cookie"])
	}
}

// The list path itself only reads. Writing has paths of its own, see
// actions_test.go.
func TestTheListPathOnlyReads(t *testing.T) {
	w := newWorld(t, false)
	for _, method := range []string{http.MethodPost, http.MethodPut, http.MethodDelete, http.MethodPatch} {
		r := httptest.NewRequestWithContext(t.Context(), method, w.path(w.token), strings.NewReader("{}"))
		rec := httptest.NewRecorder()
		w.mux.ServeHTTP(rec, r)
		if rec.Code != http.StatusMethodNotAllowed {
			t.Errorf("%s = %d, want 405", method, rec.Code)
		}
	}
}

func TestNewNeedsAStore(t *testing.T) {
	if _, err := New(Config{}); err == nil {
		t.Error("a guest API without a store was built")
	}
}

func TestTheAnswerHasExactlyTheseFields(t *testing.T) {
	w := newWorld(t, false)
	rec := w.get(w.path(w.token))
	var top map[string]json.RawMessage
	if err := json.Unmarshal(rec.Body.Bytes(), &top); err != nil {
		t.Fatal(err)
	}
	wantTop := []string{"event_date", "greeting", "occasion", "owner_name", "reserve_open", "returning", "title", "wishes"}
	if got := sortedKeys(top); !slices.Equal(got, wantTop) {
		t.Errorf("list keys = %v, want %v", got, wantTop)
	}
	var wishes []map[string]json.RawMessage
	if err := json.Unmarshal(top["wishes"], &wishes); err != nil {
		t.Fatal(err)
	}
	wantWish := []string{"comments", "currency", "description", "has_picture", "id", "mine", "open", "pledged_cents", "pledges", "price_cents", "priority", "quantity", "shop", "title", "url"}
	if got := sortedKeys(wishes[0]); !slices.Equal(got, wantWish) {
		t.Errorf("wish keys = %v, want %v", got, wantWish)
	}
	for _, leak := range []string{"Secret Santa", w.token, "77"} {
		if strings.Contains(rec.Body.String(), leak) {
			t.Errorf("the answer contains %q", leak)
		}
	}
}

func sortedKeys(m map[string]json.RawMessage) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	return keys
}
