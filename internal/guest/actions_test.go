// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

package guest

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/ostendorf-cloud/wishlist/internal/sharetoken"
	"github.com/ostendorf-cloud/wishlist/internal/store"
)

// browser is one guest: a cookie jar over the world's mux.
type browser struct {
	w      *world
	cookie *http.Cookie
}

// visit loads the list, which is how a browser gets its key.
func (w *world) visit() *browser {
	w.t.Helper()
	rec := w.get(w.path(w.token))
	if rec.Code != http.StatusOK {
		w.t.Fatalf("visit = %d %s", rec.Code, rec.Body)
	}
	return &browser{w: w, cookie: guestCookie(w.t, rec)}
}

// send is a request with a JSON body, from the owner ownerID or nobody for 0.
func (w *world) send(method, path, body string, ownerID int64, cookie *http.Cookie) *httptest.ResponseRecorder {
	w.t.Helper()
	var r *http.Request
	if body == "" {
		r = httptest.NewRequestWithContext(w.t.Context(), method, path, nil)
	} else {
		r = httptest.NewRequestWithContext(w.t.Context(), method, path, strings.NewReader(body))
		r.Header.Set("Content-Type", "application/json")
	}
	if ownerID != 0 {
		r.Header.Set(ownerHeader, strconv.FormatInt(ownerID, 10))
	}
	if cookie != nil {
		r.AddCookie(&http.Cookie{Name: cookie.Name, Value: cookie.Value})
	}
	rec := httptest.NewRecorder()
	w.mux.ServeHTTP(rec, r)
	return rec
}

func (b *browser) do(method, path, body string) *httptest.ResponseRecorder {
	b.w.t.Helper()
	return b.w.send(method, path, body, 0, b.cookie)
}

func (w *world) wishPath(token string, wish int64, tail string) string {
	return w.path(token) + "/wishes/" + strconv.FormatInt(wish, 10) + "/" + tail
}

func (b *browser) reserve(wish int64, body string) *httptest.ResponseRecorder {
	b.w.t.Helper()
	return b.do(http.MethodPut, b.w.wishPath(b.w.token, wish, "reservation"), body)
}

func (b *browser) release(wish int64) *httptest.ResponseRecorder {
	b.w.t.Helper()
	return b.do(http.MethodDelete, b.w.wishPath(b.w.token, wish, "reservation"), "")
}

func (b *browser) comment(wish int64, body string) *httptest.ResponseRecorder {
	b.w.t.Helper()
	return b.do(http.MethodPost, b.w.wishPath(b.w.token, wish, "comments"), body)
}

func (b *browser) uncomment(id int64) *httptest.ResponseRecorder {
	b.w.t.Helper()
	return b.do(http.MethodDelete, b.w.path(b.w.token)+"/comments/"+strconv.FormatInt(id, 10), "")
}

// list is what this guest sees.
func (b *browser) list() List {
	b.w.t.Helper()
	rec := b.w.get(b.w.path(b.w.token), b.cookie)
	var got List
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil || rec.Code != http.StatusOK {
		b.w.t.Fatalf("list = %d %s (%v)", rec.Code, rec.Body, err)
	}
	return got
}

func (b *browser) wish(id int64) Wish {
	b.w.t.Helper()
	for _, w := range b.list().Wishes {
		if w.ID == id {
			return w
		}
	}
	b.w.t.Fatalf("no wish %d", id)
	return Wish{}
}

// errorOf decodes the error envelope of govue's api package.
func errorOf(t *testing.T, rec *httptest.ResponseRecorder) (code string, details map[string]any) {
	t.Helper()
	var env struct {
		Error struct {
			Code    string         `json:"code"`
			Details map[string]any `json:"details"`
		} `json:"error"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &env); err != nil {
		t.Fatalf("not an error body: %q", rec.Body)
	}
	return env.Error.Code, env.Error.Details
}

func noCookie(t *testing.T, rec *httptest.ResponseRecorder) {
	t.Helper()
	if got := rec.Header()["Set-Cookie"]; len(got) != 0 {
		t.Errorf("a refusal set %v", got)
	}
}

// book is the id of the wish of quantity one. The bike (1) wants two and has
// one taken in the fixture.
const book = 2

// wishOn is a wish of another list.
func wishOn(listID, id int64) store.GuestWish {
	return store.GuestWish{Wish: store.Wish{ID: id, ListID: listID, Title: "Elsewhere", Quantity: 1}}
}

// failingStore reserves nothing and fails like a database that went away.
type failingStore struct{ *fakeStore }

func (failingStore) Reserve(context.Context, int64, int64, string, string, string, int, *int64) error {
	return errors.New("connection refused to 10.0.0.5")
}

func (failingStore) Pledge(context.Context, int64, int64, string, string, int64) error {
	return errors.New("connection refused to 10.0.0.5")
}

func TestAGuestReservesAFreeWishAndASecondGuestSeesItTaken(t *testing.T) {
	w := newWorld(t, false)
	alice, bob := w.visit(), w.visit()

	rec := alice.reserve(book, `{}`)
	if rec.Code != http.StatusNoContent || rec.Body.Len() != 0 {
		t.Fatalf("reserve = %d %q, want 204", rec.Code, rec.Body)
	}
	if got := alice.wish(book); got.Open != 0 || !got.Mine {
		t.Errorf("the guest's own view = %+v, want taken and mine", got)
	}
	if got := bob.wish(book); got.Open != 0 || got.Mine {
		t.Errorf("a second guest's view = %+v, want taken and not mine", got)
	}
}

func TestTwoGuestsCannotHoldTheSameWish(t *testing.T) {
	w := newWorld(t, false)
	alice, bob := w.visit(), w.visit()
	if rec := alice.reserve(book, `{"quantity":1}`); rec.Code != http.StatusNoContent {
		t.Fatalf("first reserve = %d %s", rec.Code, rec.Body)
	}
	rec := bob.reserve(book, `{"quantity":1}`)
	if rec.Code != http.StatusConflict {
		t.Fatalf("second reserve = %d %s, want 409", rec.Code, rec.Body)
	}
	if code, details := errorOf(t, rec); code != "conflict" || details["reason"] != reasonTaken {
		t.Errorf("error = %q %v, want conflict with reason taken", code, details)
	}
	noCookie(t, rec)
	if bob.wish(book).Mine {
		t.Error("the loser holds the wish")
	}
}

func TestReservingTwiceTakesNothingTwice(t *testing.T) {
	w := newWorld(t, false)
	alice, bob := w.visit(), w.visit()
	for range 3 {
		if rec := alice.reserve(book, `{"quantity":1}`); rec.Code != http.StatusNoContent {
			t.Fatalf("reserve = %d %s", rec.Code, rec.Body)
		}
	}
	// The Bike wants two and one is held elsewhere: one more is the last one.
	if rec := alice.reserve(1, `{"quantity":1}`); rec.Code != http.StatusNoContent {
		t.Fatalf("bike = %d %s", rec.Code, rec.Body)
	}
	if rec := alice.reserve(1, `{"quantity":1}`); rec.Code != http.StatusNoContent {
		t.Fatalf("bike again = %d %s", rec.Code, rec.Body)
	}
	if got := bob.wish(1); got.Open != 0 {
		t.Errorf("the bike has %d open, want 0: a repeated click took more than one", got.Open)
	}
}

func TestAGuestReleasesTheirOwnReservationAndAnotherCanTakeIt(t *testing.T) {
	w := newWorld(t, false)
	alice, bob := w.visit(), w.visit()
	alice.reserve(book, `{}`)

	rec := alice.release(book)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("release = %d %s", rec.Code, rec.Body)
	}
	if got := bob.wish(book); got.Open != 1 {
		t.Errorf("after the release = %+v, want open again", got)
	}
	if rec := bob.reserve(book, `{}`); rec.Code != http.StatusNoContent {
		t.Errorf("a second guest could not take the released wish: %d %s", rec.Code, rec.Body)
	}
}

func TestNoGuestReleasesSomebodyElsesReservation(t *testing.T) {
	w := newWorld(t, false)
	alice, bob := w.visit(), w.visit()
	alice.reserve(book, `{}`)
	writes := w.store.writes

	rec := bob.release(book)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("release of a foreign reservation = %d %s, want 404", rec.Code, rec.Body)
	}
	noCookie(t, rec)
	if !alice.wish(book).Mine {
		t.Error("the reservation of the first guest is gone")
	}
	// The refusal of a foreign reservation is the refusal of nothing to release.
	nothing := bob.release(3)
	if nothing.Code != http.StatusNotFound || nothing.Body.String() != rec.Body.String() {
		t.Errorf("foreign %q and missing %q differ", rec.Body, nothing.Body)
	}
	if w.store.writes != writes+2 {
		t.Errorf("writes = %d, the two releases should have reached the store once each", w.store.writes-writes)
	}
}

func TestAReleaseWithoutACookieFindsNothingAndSetsNoCookie(t *testing.T) {
	w := newWorld(t, false)
	alice := w.visit()
	alice.reserve(book, `{}`)
	rec := w.send(http.MethodDelete, w.wishPath(w.token, book, "reservation"), "", 0, nil)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d", rec.Code)
	}
	noCookie(t, rec)
	if !alice.wish(book).Mine {
		t.Error("a request without a key released a reservation")
	}
}

func TestAClosedListTakesNoReservation(t *testing.T) {
	w := newWorld(t, false)
	l := w.store.lists[w.token]
	l.ReserveOpen = false
	w.store.lists[w.token] = l

	rec := w.visit().reserve(book, `{}`)
	if rec.Code != http.StatusConflict {
		t.Fatalf("status = %d %s, want 409", rec.Code, rec.Body)
	}
	if _, details := errorOf(t, rec); details["reason"] != reasonClosed {
		t.Errorf("details = %v, want reason closed", details)
	}
	noCookie(t, rec)
}

func TestAGroupGiftIsPledgedToAndNeverReserved(t *testing.T) {
	w := newWorld(t, false)
	w.store.wishes[1].GroupGift = true
	rec := w.visit().reserve(book, `{}`)
	if rec.Code != http.StatusConflict {
		t.Fatalf("status = %d %s, want 409", rec.Code, rec.Body)
	}
	if _, details := errorOf(t, rec); details["reason"] != reasonGroupGift {
		t.Errorf("details = %v, want reason group_gift", details)
	}
	noCookie(t, rec)
}

func TestAWishOfAnotherListIsNotFound(t *testing.T) {
	w := newWorld(t, false)
	alice := w.visit()
	w.store.wishes = append(w.store.wishes, wishOn(99, 500))

	for name, rec := range map[string]*httptest.ResponseRecorder{
		"reserve a wish of another list": alice.reserve(500, `{}`),
		"reserve an unknown wish":        alice.reserve(4242, `{}`),
		"release a wish of another list": alice.release(500),
		"comment on another list":        alice.comment(500, `{"body":"hi"}`),
	} {
		if rec.Code != http.StatusNotFound {
			t.Errorf("%s = %d %s, want 404", name, rec.Code, rec.Body)
		}
		noCookie(t, rec)
	}
	if len(w.store.held) != 0 || len(w.store.thread) != 0 {
		t.Error("a wish of another list was written")
	}
}

func TestABadReservationBodyIsRefusedWithAFieldCode(t *testing.T) {
	w := newWorld(t, false)
	alice := w.visit()
	cases := []struct {
		name string
		body string
		want int
		code string
	}{
		{"quantity zero", `{"quantity":0}`, 400, "invalid_argument"},
		{"quantity negative", `{"quantity":-1}`, 400, "invalid_argument"},
		{"quantity far too large", `{"quantity":100}`, 400, "invalid_argument"},
		{"more than the wish wants", `{"quantity":2}`, 400, "invalid_argument"},
		{"quantity is text", `{"quantity":"1"}`, 400, "invalid_argument"},
		{"unknown field", `{"quantity":1,"guest_name":"Eve"}`, 400, "invalid_argument"},
		{"two values", `{}{}`, 400, "invalid_argument"},
		{"not json", `nope`, 400, "invalid_argument"},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			rec := alice.reserve(book, tt.body)
			if rec.Code != tt.want {
				t.Fatalf("status = %d %s, want %d", rec.Code, rec.Body, tt.want)
			}
			if code, _ := errorOf(t, rec); code != tt.code {
				t.Errorf("code = %q, want %q", code, tt.code)
			}
			noCookie(t, rec)
			if strings.Contains(rec.Body.String(), "Eve") {
				t.Errorf("the refusal echoes the body: %s", rec.Body)
			}
		})
	}
	if len(w.store.held) != 0 {
		t.Errorf("a refused body reserved something: %v", w.store.held)
	}
}

func TestAFieldErrorNamesTheFieldAndACodeOnly(t *testing.T) {
	w := newWorld(t, false)
	rec := w.visit().reserve(book, `{"quantity":0}`)
	_, details := errorOf(t, rec)
	if len(details) != 1 || details["quantity"] != codeInvalid {
		t.Errorf("details = %v, want quantity: invalid", details)
	}
}

func TestAWriteNeedsJSON(t *testing.T) {
	w := newWorld(t, false)
	alice := w.visit()
	for _, contentType := range []string{"", "text/plain", "application/x-www-form-urlencoded"} {
		r := httptest.NewRequestWithContext(t.Context(), http.MethodPut, w.wishPath(w.token, book, "reservation"), strings.NewReader(`{}`))
		if contentType != "" {
			r.Header.Set("Content-Type", contentType)
		}
		r.AddCookie(&http.Cookie{Name: alice.cookie.Name, Value: alice.cookie.Value})
		rec := httptest.NewRecorder()
		w.mux.ServeHTTP(rec, r)
		if rec.Code != http.StatusUnsupportedMediaType {
			t.Errorf("content type %q = %d, want 415", contentType, rec.Code)
		}
	}
	if len(w.store.held) != 0 {
		t.Error("a request of the wrong type reserved something")
	}
}

func TestAGuestCommentsAndOthersReadIt(t *testing.T) {
	w := newWorld(t, false)
	alice, bob := w.visit(), w.visit()

	rec := alice.comment(book, `{"body":"  Is it the blue one?  ","author":" Aunt Emma "}`)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("comment = %d %s", rec.Code, rec.Body)
	}
	own, other := alice.wish(book).Comments, bob.wish(book).Comments
	if len(own) != 1 || len(other) != 1 {
		t.Fatalf("threads = %v and %v, want one comment each", own, other)
	}
	if own[0].Body != "Is it the blue one?" || own[0].Author != "Aunt Emma" || !own[0].Mine ||
		own[0].CreatedAt != "2030-01-02T03:04:05Z" {
		t.Errorf("own comment = %+v", own[0])
	}
	if other[0].Mine || other[0].ID != own[0].ID {
		t.Errorf("another guest's view = %+v, want the same comment, not mine", other[0])
	}
	if got := alice.wish(1).Comments; got == nil || len(got) != 0 {
		t.Errorf("a wish without comments = %#v, want an empty list", got)
	}
}

func TestACommentIsStoredAsReadableByTheOwner(t *testing.T) {
	w := newWorld(t, false)
	w.visit().comment(book, `{"body":"hello"}`)
	if len(w.store.thread) != 1 || w.store.thread[0].Visibility != "owner" || w.store.thread[0].AuthorKind != "guest" {
		t.Errorf("thread = %+v, want one guest comment with visibility owner, which the owner reads", w.store.thread)
	}
}

func TestAGuestDeletesTheirOwnCommentOnly(t *testing.T) {
	w := newWorld(t, false)
	alice, bob := w.visit(), w.visit()
	alice.comment(book, `{"body":"mine"}`)
	id := alice.wish(book).Comments[0].ID

	rec := bob.uncomment(id)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("delete of a foreign comment = %d %s, want 404", rec.Code, rec.Body)
	}
	noCookie(t, rec)
	if len(bob.wish(book).Comments) != 1 {
		t.Fatal("a guest deleted the comment of another")
	}
	missing := bob.uncomment(id + 100)
	if missing.Code != rec.Code || missing.Body.String() != rec.Body.String() {
		t.Errorf("foreign %q and missing %q differ", rec.Body, missing.Body)
	}

	if rec := alice.uncomment(id); rec.Code != http.StatusNoContent {
		t.Fatalf("delete of an own comment = %d %s", rec.Code, rec.Body)
	}
	if got := bob.wish(book).Comments; len(got) != 0 {
		t.Errorf("after the delete = %v", got)
	}
}

func TestABadCommentIsRefusedWithAFieldCode(t *testing.T) {
	w := newWorld(t, false)
	alice := w.visit()
	cases := []struct {
		name  string
		body  string
		field string
		code  string
	}{
		{"empty", `{"body":""}`, "body", codeRequired},
		{"blank", `{"body":"  \n "}`, "body", codeRequired},
		{"absent", `{}`, "body", codeRequired},
		{"too long", `{"body":"` + strings.Repeat("a", maxCommentLen+1) + `"}`, "body", codeTooLong},
		{"author too long", `{"body":"hi","author":"` + strings.Repeat("a", maxAuthorLen+1) + `"}`, "author", codeTooLong},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			rec := alice.comment(book, tt.body)
			if rec.Code != http.StatusBadRequest {
				t.Fatalf("status = %d %s, want 400", rec.Code, rec.Body)
			}
			if _, details := errorOf(t, rec); len(details) != 1 || details[tt.field] != tt.code {
				t.Errorf("details = %v, want %s: %s", details, tt.field, tt.code)
			}
			noCookie(t, rec)
		})
	}
	// The limit counts characters, not bytes.
	long := strings.Repeat("ä", maxCommentLen)
	if rec := alice.comment(book, `{"body":"`+long+`"}`); rec.Code != http.StatusNoContent {
		t.Errorf("a comment of exactly the limit = %d %s", rec.Code, rec.Body)
	}
	if rec := alice.comment(book, `{"body":"hi","bogus":1}`); rec.Code != http.StatusBadRequest {
		t.Errorf("an unknown field = %d, want 400", rec.Code)
	}
}

func TestAGuestMayWriteOnlyCommentLimitCommentsPerList(t *testing.T) {
	w := newWorld(t, false)
	alice, bob := w.visit(), w.visit()
	for i := range commentLimit {
		if rec := alice.comment(book, `{"body":"note `+strconv.Itoa(i)+`"}`); rec.Code != http.StatusNoContent {
			t.Fatalf("comment %d = %d %s, want 204", i, rec.Code, rec.Body)
		}
	}
	if w.store.window != commentWindow {
		t.Errorf("window = %v, want %v", w.store.window, commentWindow)
	}
	writes := w.store.writes

	rec := alice.comment(book, `{"body":"one too many"}`)
	if rec.Code != http.StatusConflict {
		t.Fatalf("comment over the limit = %d %s, want 409", rec.Code, rec.Body)
	}
	if code, details := errorOf(t, rec); code != "conflict" || details["reason"] != reasonCommentLimit {
		t.Errorf("error = %q %v, want a conflict with reason %q", code, details, reasonCommentLimit)
	}
	noCookie(t, rec)
	if w.store.writes != writes || len(w.store.thread) != commentLimit {
		t.Errorf("a refused comment was stored: writes %d to %d, thread %d", writes, w.store.writes, len(w.store.thread))
	}

	// The cap is the guest's own: another guest still writes, and the capped
	// one still reserves and deletes.
	if rec := bob.comment(book, `{"body":"hello"}`); rec.Code != http.StatusNoContent {
		t.Errorf("another guest = %d %s, want 204", rec.Code, rec.Body)
	}
	if rec := alice.reserve(book, "{}"); rec.Code != http.StatusNoContent {
		t.Errorf("a reservation by the capped guest = %d %s, want 204", rec.Code, rec.Body)
	}
	id := alice.wish(book).Comments[0].ID
	if rec := alice.uncomment(id); rec.Code != http.StatusNoContent {
		t.Fatalf("delete = %d %s", rec.Code, rec.Body)
	}
	if rec := alice.comment(book, `{"body":"room again"}`); rec.Code != http.StatusNoContent {
		t.Errorf("comment after a delete = %d %s, want 204", rec.Code, rec.Body)
	}
}

// Every route refuses an unknown, a malformed and an own link with the answer
// of the list read, and changes nothing, whatever the body says.
func TestEveryWriteRefusesABadTokenLikeTheListDoes(t *testing.T) {
	w := newWorld(t, false)
	alice := w.visit()
	alice.reserve(book, `{}`)
	alice.comment(book, `{"body":"mine"}`)
	cid := alice.wish(book).Comments[0].ID
	writes := w.store.writes

	unknown, err := sharetoken.New()
	if err != nil {
		t.Fatal(err)
	}
	want := w.get(w.path(unknown))
	if want.Code != http.StatusNotFound {
		t.Fatalf("unknown list = %d", want.Code)
	}

	type request struct{ method, tail, body string }
	requests := []request{
		{http.MethodPut, "/wishes/2/reservation", `{}`},
		{http.MethodPut, "/wishes/2/reservation", `not json`},
		{http.MethodDelete, "/wishes/2/reservation", ``},
		{http.MethodPost, "/wishes/2/comments", `{"body":"x"}`},
		{http.MethodPost, "/wishes/2/comments", `{"body":""}`},
		{http.MethodPut, "/wishes/2/pledge", `{"amount_cents":500}`},
		{http.MethodPut, "/wishes/2/pledge", `not json`},
		{http.MethodDelete, "/wishes/2/pledge", ``},
		{http.MethodDelete, "/comments/" + strconv.FormatInt(cid, 10), ``},
	}
	tokens := []struct {
		name  string
		token string
		owner int64
	}{
		{"unknown token", unknown, 0},
		{"malformed token", "abc", 0},
		{"the owner on their own link", w.token, ownerOfTheList},
	}
	for _, tk := range tokens {
		for _, req := range requests {
			t.Run(tk.name+" "+req.method+req.tail, func(t *testing.T) {
				rec := w.send(req.method, Prefix+"/lists/"+tk.token+req.tail, req.body, tk.owner, alice.cookie)
				if rec.Code != want.Code || rec.Body.String() != want.Body.String() {
					t.Errorf("answer = %d %q, want %d %q", rec.Code, rec.Body, want.Code, want.Body)
				}
				for _, h := range []string{"Content-Type", "Cache-Control", "Content-Length"} {
					if rec.Header().Get(h) != want.Header().Get(h) {
						t.Errorf("%s = %q, want %q", h, rec.Header().Get(h), want.Header().Get(h))
					}
				}
				noCookie(t, rec)
			})
		}
	}
	if w.store.writes != writes {
		t.Errorf("a refused request reached a write method of the store %d times", w.store.writes-writes)
	}
	if !alice.wish(book).Mine || len(alice.wish(book).Comments) != 1 {
		t.Error("a refused request changed what the guest holds")
	}
}

// The owner may be signed in with a cookie of a guest of the same browser: the
// refusal does not depend on it.
func TestTheOwnerCannotReserveOrCommentOnTheirOwnList(t *testing.T) {
	w := newWorld(t, false)
	cookie := w.visit().cookie
	for _, req := range []struct{ method, tail, body string }{
		{http.MethodPut, "/wishes/2/reservation", `{}`},
		{http.MethodPost, "/wishes/2/comments", `{"body":"x"}`},
	} {
		rec := w.send(req.method, w.path(w.token)+req.tail, req.body, ownerOfTheList, cookie)
		if rec.Code != http.StatusNotFound {
			t.Errorf("%s %s = %d, want 404", req.method, req.tail, rec.Code)
		}
		noCookie(t, rec)
	}
	if len(w.store.held) != 0 || len(w.store.thread) != 0 {
		t.Error("the owner wrote on their own list")
	}
}

func TestAMalformedIDIsTheRefusalAndNeverReachesTheStore(t *testing.T) {
	w := newWorld(t, false)
	alice := w.visit()
	writes := w.store.writes
	want := alice.reserve(4242, `{}`)
	for _, id := range []string{"0", "-1", "abc", "1.5", "99999999999999999999", "%20"} {
		rec := alice.do(http.MethodPut, w.path(w.token)+"/wishes/"+id+"/reservation", `{}`)
		if rec.Code != http.StatusNotFound || rec.Body.String() != want.Body.String() {
			t.Errorf("id %q = %d %q, want the refusal", id, rec.Code, rec.Body)
		}
		rec = alice.do(http.MethodDelete, w.path(w.token)+"/comments/"+id, "")
		if rec.Code != http.StatusNotFound || rec.Body.String() != want.Body.String() {
			t.Errorf("comment id %q = %d %q, want the refusal", id, rec.Code, rec.Body)
		}
	}
	// The unknown wish of the reference answer stops at the lookup of the wish,
	// so no write method ran.
	if w.store.writes != writes {
		t.Errorf("a malformed id reached the store: %d writes", w.store.writes-writes)
	}
}

func TestAWriteSucceedingKeepsTheKeyAndRenewsTheCookie(t *testing.T) {
	w := newWorld(t, false)
	alice := w.visit()
	rec := alice.reserve(book, `{}`)
	if c := guestCookie(t, rec); c.Value != alice.cookie.Value || !c.HttpOnly || !c.Secure {
		t.Errorf("cookie after a write = %+v, want the same key, hardened", c)
	}
}

func TestTheStoreSeesAHashOnEveryWrite(t *testing.T) {
	w := newWorld(t, false)
	alice := w.visit()
	alice.reserve(book, `{}`)
	alice.comment(book, `{"body":"x"}`)
	if _, ok := w.store.held[book][keyHash(alice.cookie.Value)]; !ok {
		t.Errorf("the reservation is not under the hash of the cookie: %v", w.store.held)
	}
	if got := w.store.writers; !slices.Equal(got, []string{keyHash(alice.cookie.Value)}) {
		t.Errorf("the comment writer = %v, want the hash of the cookie", got)
	}
}

func TestAWriteFailureIsNotARefusal(t *testing.T) {
	w := newWorld(t, false)
	alice := w.visit()
	a, err := New(Config{Store: failingStore{w.store}, Owner: signedInOwner})
	if err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	a.Register(mux, func(h http.Handler) http.Handler { return h })
	r := httptest.NewRequestWithContext(t.Context(), http.MethodPut, w.wishPath(w.token, book, "reservation"), strings.NewReader(`{}`))
	r.Header.Set("Content-Type", "application/json")
	r.AddCookie(&http.Cookie{Name: alice.cookie.Name, Value: alice.cookie.Value})
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, r)
	if rec.Code != http.StatusInternalServerError || strings.Contains(rec.Body.String(), "10.0.0.5") {
		t.Errorf("status %d body %q, want a 500 without the cause", rec.Code, rec.Body)
	}
	noCookie(t, rec)
}

func TestOtherMethodsOnTheWritePathsAreNotAllowed(t *testing.T) {
	w := newWorld(t, false)
	alice := w.visit()
	cases := []struct{ method, tail string }{
		{http.MethodGet, "/wishes/2/reservation"},
		{http.MethodPost, "/wishes/2/reservation"},
		{http.MethodPatch, "/wishes/2/reservation"},
		{http.MethodGet, "/wishes/2/pledge"},
		{http.MethodPost, "/wishes/2/pledge"},
		{http.MethodPatch, "/wishes/2/pledge"},
		{http.MethodGet, "/wishes/2/comments"},
		{http.MethodPut, "/wishes/2/comments"},
		{http.MethodGet, "/comments/1"},
		{http.MethodPut, "/comments/1"},
	}
	for _, tt := range cases {
		rec := alice.do(tt.method, w.path(w.token)+tt.tail, "")
		if rec.Code != http.StatusMethodNotAllowed {
			t.Errorf("%s %s = %d, want 405", tt.method, tt.tail, rec.Code)
		}
	}
}

func TestTheOwnersAnswerIsMarkedAsTheOwners(t *testing.T) {
	w := newWorld(t, false)
	alice := w.visit()
	alice.comment(book, `{"body":"question"}`)
	w.store.thread = append(w.store.thread, store.Comment{
		ID: 99, WishID: book, AuthorKind: store.AuthorOwner, Body: "answer", Visibility: store.VisibleToOwner,
	})
	w.store.writers = append(w.store.writers, "")

	got := alice.wish(book).Comments
	if len(got) != 2 || got[0].FromOwner || !got[1].FromOwner || got[1].Mine || got[1].Body != "answer" {
		t.Errorf("comments = %+v, want the question and the owner's answer, not mine", got)
	}
}

func TestACommentCarriesNoKeyAndNoVisibility(t *testing.T) {
	w := newWorld(t, false)
	alice := w.visit()
	alice.comment(book, `{"body":"x"}`)
	rec := w.get(w.path(w.token), alice.cookie)
	var top struct {
		Wishes []struct {
			ID       int64                        `json:"id"`
			Comments []map[string]json.RawMessage `json:"comments"`
		} `json:"wishes"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &top); err != nil {
		t.Fatal(err)
	}
	for _, wish := range top.Wishes {
		if wish.ID != book {
			continue
		}
		var got []string
		for k := range wish.Comments[0] {
			got = append(got, k)
		}
		slices.Sort(got)
		if want := []string{"author", "body", "created_at", "from_owner", "id", "mine"}; !slices.Equal(got, want) {
			t.Errorf("comment keys = %v, want %v", got, want)
		}
	}
	for _, leak := range []string{keyHash(alice.cookie.Value), alice.cookie.Value, "guest_key", "visibility"} {
		if strings.Contains(rec.Body.String(), leak) {
			t.Errorf("the answer contains %q", leak)
		}
	}
}
