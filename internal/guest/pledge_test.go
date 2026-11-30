// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

package guest

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// gift is the book of the fixture with a price of 100.00. Any wish takes a
// pledge: the price only gives the target the guests see.
func (w *world) gift() int64 {
	w.t.Helper()
	price := int64(10000)
	w.store.wishes[1].PriceCents = &price
	return book
}

func (b *browser) pledge(wish int64, body string) *httptest.ResponseRecorder {
	b.w.t.Helper()
	return b.do(http.MethodPut, b.w.wishPath(b.w.token, wish, "pledge"), body)
}

func (b *browser) withdraw(wish int64) *httptest.ResponseRecorder {
	b.w.t.Helper()
	return b.do(http.MethodDelete, b.w.wishPath(b.w.token, wish, "pledge"), "")
}

func TestGuestsPledgeAndSeeEachOthersNamesAndAmounts(t *testing.T) {
	w := newWorld(t, false)
	gift := w.gift()
	alice, bob := w.visit(), w.visit()

	if rec := alice.pledge(gift, `{"amount_cents":2500,"name":" Alice "}`); rec.Code != http.StatusNoContent || rec.Body.Len() != 0 {
		t.Fatalf("pledge = %d %q, want 204", rec.Code, rec.Body)
	}
	if rec := bob.pledge(gift, `{"amount_cents":1990}`); rec.Code != http.StatusNoContent {
		t.Fatalf("second pledge = %d %s, want 204", rec.Code, rec.Body)
	}

	got := bob.wish(gift)
	if got.PledgedCents != 4490 || !got.Mine || got.Open != 1 {
		t.Errorf("wish = %+v, want 4490 pledged, mine, and not used up", got)
	}
	want := []Pledge{
		{Name: "Alice", AmountCents: 2500, Mine: false},
		{Name: "", AmountCents: 1990, Mine: true},
	}
	if len(got.Pledges) != len(want) || got.Pledges[0] != want[0] || got.Pledges[1] != want[1] {
		t.Errorf("pledges = %+v, want %+v", got.Pledges, want)
	}
	if mine := alice.wish(gift).Pledges; !mine[0].Mine || mine[1].Mine {
		t.Errorf("the first guest sees %+v, want only the first pledge as theirs", mine)
	}
}

func TestAPledgeIsSetAgainAndWithdrawn(t *testing.T) {
	w := newWorld(t, false)
	gift := w.gift()
	alice, bob := w.visit(), w.visit()
	alice.pledge(gift, `{"amount_cents":2500}`)
	bob.pledge(gift, `{"amount_cents":1000}`)

	for range 2 {
		if rec := alice.pledge(gift, `{"amount_cents":3000,"name":"Alice"}`); rec.Code != http.StatusNoContent {
			t.Fatalf("change = %d %s", rec.Code, rec.Body)
		}
	}
	got := bob.wish(gift)
	if got.PledgedCents != 4000 || len(got.Pledges) != 2 || got.Pledges[0].AmountCents != 3000 || got.Pledges[0].Name != "Alice" {
		t.Errorf("after a change = %+v, want one row per guest and 4000 in all", got)
	}

	if rec := alice.withdraw(gift); rec.Code != http.StatusNoContent {
		t.Fatalf("withdraw = %d %s", rec.Code, rec.Body)
	}
	got = bob.wish(gift)
	if got.PledgedCents != 1000 || len(got.Pledges) != 1 || !got.Pledges[0].Mine {
		t.Errorf("after the withdrawal = %+v, want only the second guest's pledge", got)
	}
	if rec := alice.withdraw(gift); rec.Code != http.StatusNotFound {
		t.Errorf("a second withdrawal = %d %s, want 404", rec.Code, rec.Body)
	}
}

func TestNoGuestWithdrawsSomebodyElsesPledge(t *testing.T) {
	w := newWorld(t, false)
	gift := w.gift()
	alice, bob := w.visit(), w.visit()
	alice.pledge(gift, `{"amount_cents":2500}`)

	rec := bob.withdraw(gift)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("withdraw of a foreign pledge = %d %s, want 404", rec.Code, rec.Body)
	}
	noCookie(t, rec)
	// The refusal of a foreign pledge is the refusal of a missing wish.
	if missing := bob.withdraw(4242); missing.Code != rec.Code || missing.Body.String() != rec.Body.String() {
		t.Errorf("foreign %q and missing %q differ", rec.Body, missing.Body)
	}
	if got := alice.wish(gift); got.PledgedCents != 2500 {
		t.Errorf("the pledge of the first guest = %+v, want it kept", got)
	}
	// A request without a key finds nothing and sets no cookie.
	nokey := w.send(http.MethodDelete, w.wishPath(w.token, gift, "pledge"), "", 0, nil)
	if nokey.Code != http.StatusNotFound {
		t.Errorf("withdraw without a cookie = %d, want 404", nokey.Code)
	}
	noCookie(t, nokey)
}

func TestAPledgeAboveTheOpenRestIsAllowedAndTheSumShowsIt(t *testing.T) {
	w := newWorld(t, false)
	gift := w.gift()
	alice, bob := w.visit(), w.visit()
	alice.pledge(gift, `{"amount_cents":8000}`)

	if rec := bob.pledge(gift, `{"amount_cents":5000}`); rec.Code != http.StatusNoContent {
		t.Fatalf("pledge above the rest = %d %s, want 204", rec.Code, rec.Body)
	}
	got := bob.wish(gift)
	if got.PledgedCents != 13000 || got.PriceCents == nil || got.PledgedCents <= *got.PriceCents {
		t.Errorf("wish = %+v, want 13000 pledged against a price of 10000", got)
	}
}

func TestAPledgeAmountIsWholeCentsInRange(t *testing.T) {
	w := newWorld(t, false)
	gift := w.gift()
	alice := w.visit()
	cases := []struct {
		name      string
		body      string
		wantCode  int
		wantField string
		wantKind  string
	}{
		{"one cent", `{"amount_cents":1}`, http.StatusNoContent, "", ""},
		{"the top of the range", `{"amount_cents":1000000000}`, http.StatusNoContent, "", ""},
		{"zero", `{"amount_cents":0}`, http.StatusBadRequest, "amount_cents", codeInvalid},
		{"negative", `{"amount_cents":-500}`, http.StatusBadRequest, "amount_cents", codeInvalid},
		{"above the range", `{"amount_cents":1000000001}`, http.StatusBadRequest, "amount_cents", codeInvalid},
		{"absent", `{}`, http.StatusBadRequest, "amount_cents", codeRequired},
		{"null", `{"amount_cents":null}`, http.StatusBadRequest, "amount_cents", codeRequired},
		{"a fraction", `{"amount_cents":19.9}`, http.StatusBadRequest, "", ""},
		{"text", `{"amount_cents":"500"}`, http.StatusBadRequest, "", ""},
		{"beyond 64 bits", `{"amount_cents":99999999999999999999}`, http.StatusBadRequest, "", ""},
		{"unknown field", `{"amount_cents":500,"guest":"x"}`, http.StatusBadRequest, "", ""},
		{"name too long", `{"amount_cents":500,"name":"` + strings.Repeat("a", maxAuthorLen+1) + `"}`, http.StatusBadRequest, "name", codeTooLong},
		{"name of exactly the limit in characters", `{"amount_cents":500,"name":"` + strings.Repeat("ä", maxAuthorLen) + `"}`, http.StatusNoContent, "", ""},
		{"not json", `nope`, http.StatusBadRequest, "", ""},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			rec := alice.pledge(gift, tt.body)
			if rec.Code != tt.wantCode {
				t.Fatalf("status = %d %s, want %d", rec.Code, rec.Body, tt.wantCode)
			}
			if tt.wantCode == http.StatusNoContent {
				return
			}
			if code, details := errorOf(t, rec); code != "invalid_argument" ||
				(tt.wantField != "" && (len(details) != 1 || details[tt.wantField] != tt.wantKind)) {
				t.Errorf("error = %q %v, want invalid_argument with %s: %s", code, details, tt.wantField, tt.wantKind)
			}
			noCookie(t, rec)
		})
	}
}

func TestARefusedPledgeBodyStoresNothing(t *testing.T) {
	w := newWorld(t, false)
	gift := w.gift()
	alice := w.visit()
	for _, body := range []string{`{"amount_cents":0}`, `{"amount_cents":-1}`, `{}`, `nope`} {
		alice.pledge(gift, body)
	}
	if len(w.store.pledges) != 0 {
		t.Errorf("a refused body stored %+v", w.store.pledges)
	}
}

func TestAPledgeNeedsJSON(t *testing.T) {
	w := newWorld(t, false)
	gift := w.gift()
	alice := w.visit()
	for _, contentType := range []string{"", "text/plain", "application/x-www-form-urlencoded"} {
		r := httptest.NewRequestWithContext(t.Context(), http.MethodPut, w.wishPath(w.token, gift, "pledge"), strings.NewReader(`{"amount_cents":500}`))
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
	if len(w.store.pledges) != 0 {
		t.Error("a request of the wrong type stored a pledge")
	}
}

func TestAPledgeNeedsAnOpenListAndNoReservation(t *testing.T) {
	t.Run("a wish another guest reserved", func(t *testing.T) {
		w := newWorld(t, false)
		alice, bob := w.visit(), w.visit()
		if rec := alice.reserve(book, `{}`); rec.Code != http.StatusNoContent {
			t.Fatalf("reserve = %d %s", rec.Code, rec.Body)
		}
		rec := bob.pledge(book, `{"amount_cents":500}`)
		if rec.Code != http.StatusConflict {
			t.Fatalf("status = %d %s, want 409", rec.Code, rec.Body)
		}
		if _, details := errorOf(t, rec); details["reason"] != reasonHasReservation {
			t.Errorf("details = %v, want reason %s", details, reasonHasReservation)
		}
		if len(w.store.pledges) != 0 {
			t.Errorf("a refused pledge stored %+v", w.store.pledges)
		}
	})
	t.Run("a wish the same guest reserved", func(t *testing.T) {
		w := newWorld(t, false)
		alice := w.visit()
		alice.reserve(book, `{}`)
		rec := alice.pledge(book, `{"amount_cents":500}`)
		if rec.Code != http.StatusConflict {
			t.Fatalf("status = %d %s, want 409", rec.Code, rec.Body)
		}
		if _, details := errorOf(t, rec); details["reason"] != reasonHasReservation {
			t.Errorf("details = %v, want reason %s", details, reasonHasReservation)
		}
	})
	t.Run("a wish the fixture holds a reservation of", func(t *testing.T) {
		w := newWorld(t, false)
		rec := w.visit().pledge(1, `{"amount_cents":500}`)
		if rec.Code != http.StatusConflict {
			t.Fatalf("status = %d %s, want 409", rec.Code, rec.Body)
		}
		if _, details := errorOf(t, rec); details["reason"] != reasonHasReservation {
			t.Errorf("details = %v, want reason %s", details, reasonHasReservation)
		}
		noCookie(t, rec)
	})
	t.Run("a closed list", func(t *testing.T) {
		w := newWorld(t, false)
		gift := w.gift()
		l := w.store.lists[w.token]
		l.ReserveOpen = false
		w.store.lists[w.token] = l
		rec := w.visit().pledge(gift, `{"amount_cents":500}`)
		if rec.Code != http.StatusConflict {
			t.Fatalf("status = %d %s, want 409", rec.Code, rec.Body)
		}
		if _, details := errorOf(t, rec); details["reason"] != reasonClosed {
			t.Errorf("details = %v, want reason closed", details)
		}
		noCookie(t, rec)
	})
	t.Run("a wish of another list", func(t *testing.T) {
		w := newWorld(t, false)
		w.store.wishes = append(w.store.wishes, wishOn(99, 500))
		alice := w.visit()
		for name, rec := range map[string]*httptest.ResponseRecorder{
			"pledge":   alice.pledge(500, `{"amount_cents":500}`),
			"withdraw": alice.withdraw(500),
			"unknown":  alice.pledge(4242, `{"amount_cents":500}`),
		} {
			if rec.Code != http.StatusNotFound {
				t.Errorf("%s = %d %s, want 404", name, rec.Code, rec.Body)
			}
			noCookie(t, rec)
		}
		if len(w.store.pledges) != 0 {
			t.Error("a wish of another list got a pledge")
		}
	})
}

func TestAClosedListStillLetsAGuestWithdraw(t *testing.T) {
	w := newWorld(t, false)
	gift := w.gift()
	alice := w.visit()
	alice.pledge(gift, `{"amount_cents":500}`)
	l := w.store.lists[w.token]
	l.ReserveOpen = false
	w.store.lists[w.token] = l
	if rec := alice.withdraw(gift); rec.Code != http.StatusNoContent {
		t.Errorf("withdraw on a closed list = %d %s, want 204", rec.Code, rec.Body)
	}
}

func TestThePledgeWritesUnderTheHashOfTheCookieAndRenewsIt(t *testing.T) {
	w := newWorld(t, false)
	gift := w.gift()
	alice := w.visit()
	rec := alice.pledge(gift, `{"amount_cents":500}`)
	if c := guestCookie(t, rec); c.Value != alice.cookie.Value || !c.HttpOnly {
		t.Errorf("cookie after a pledge = %+v, want the same key, hardened", c)
	}
	if len(w.store.pledges) != 1 || w.store.pledges[0].key != keyHash(alice.cookie.Value) {
		t.Errorf("pledges = %+v, want one under the hash of the cookie", w.store.pledges)
	}
}

func TestTheOwnerCannotPledgeOnTheirOwnList(t *testing.T) {
	w := newWorld(t, false)
	gift := w.gift()
	cookie := w.visit().cookie
	for _, req := range []struct{ method, body string }{
		{http.MethodPut, `{"amount_cents":500}`},
		{http.MethodDelete, ``},
	} {
		rec := w.send(req.method, w.wishPath(w.token, gift, "pledge"), req.body, ownerOfTheList, cookie)
		if rec.Code != http.StatusNotFound {
			t.Errorf("%s = %d, want 404", req.method, rec.Code)
		}
		noCookie(t, rec)
	}
	if len(w.store.pledges) != 0 {
		t.Error("the owner pledged on their own list")
	}
}

func TestAPledgeFailureIsNotARefusal(t *testing.T) {
	w := newWorld(t, false)
	gift := w.gift()
	alice := w.visit()
	a, err := New(Config{Store: failingStore{w.store}, Owner: signedInOwner})
	if err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	a.Register(mux, func(h http.Handler) http.Handler { return h })
	r := httptest.NewRequestWithContext(t.Context(), http.MethodPut, w.wishPath(w.token, gift, "pledge"), strings.NewReader(`{"amount_cents":500}`))
	r.Header.Set("Content-Type", "application/json")
	r.AddCookie(&http.Cookie{Name: alice.cookie.Name, Value: alice.cookie.Value})
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, r)
	if rec.Code != http.StatusInternalServerError || strings.Contains(rec.Body.String(), "10.0.0.5") {
		t.Errorf("status %d body %q, want a 500 without the cause", rec.Code, rec.Body)
	}
	noCookie(t, rec)
}

// A pledge and a full reservation exclude each other on one wish (owner
// decision 2026-11-30). Each refusal is a conflict with a reason of its own.
func TestAReservationRefusesAPledgeAndAPledgeRefusesAReservation(t *testing.T) {
	t.Run("a pledge refuses a reservation", func(t *testing.T) {
		w := newWorld(t, false)
		gift := w.gift()
		alice, bob := w.visit(), w.visit()
		alice.pledge(gift, `{"amount_cents":500}`)
		for name, b := range map[string]*browser{"another guest": bob, "the pledger": alice} {
			rec := b.reserve(gift, `{}`)
			if rec.Code != http.StatusConflict {
				t.Fatalf("%s: status = %d %s, want 409", name, rec.Code, rec.Body)
			}
			if code, details := errorOf(t, rec); code != "conflict" || details["reason"] != reasonHasPledge {
				t.Errorf("%s: error = %q %v, want conflict with reason %s", name, code, details, reasonHasPledge)
			}
		}
		if got := bob.wish(gift); got.Open != 1 || got.PledgedCents != 500 {
			t.Errorf("wish = %+v, want the pledge kept and nothing taken", got)
		}
	})
	t.Run("a reservation refuses a pledge, and a release frees the wish", func(t *testing.T) {
		w := newWorld(t, false)
		gift := w.gift()
		alice, bob := w.visit(), w.visit()
		alice.reserve(gift, `{}`)
		if rec := bob.pledge(gift, `{"amount_cents":500}`); rec.Code != http.StatusConflict {
			t.Fatalf("pledge on a reserved wish = %d %s, want 409", rec.Code, rec.Body)
		}
		if rec := alice.release(gift); rec.Code != http.StatusNoContent {
			t.Fatalf("release = %d %s", rec.Code, rec.Body)
		}
		if rec := bob.pledge(gift, `{"amount_cents":500}`); rec.Code != http.StatusNoContent {
			t.Errorf("pledge after the release = %d %s, want 204", rec.Code, rec.Body)
		}
	})
	t.Run("a withdrawal frees the wish for a reservation", func(t *testing.T) {
		w := newWorld(t, false)
		gift := w.gift()
		alice, bob := w.visit(), w.visit()
		alice.pledge(gift, `{"amount_cents":500}`)
		if rec := alice.withdraw(gift); rec.Code != http.StatusNoContent {
			t.Fatalf("withdraw = %d %s", rec.Code, rec.Body)
		}
		if rec := bob.reserve(gift, `{}`); rec.Code != http.StatusNoContent {
			t.Errorf("reserve after the withdrawal = %d %s, want 204", rec.Code, rec.Body)
		}
	})
	t.Run("release and withdraw each touch their own kind", func(t *testing.T) {
		w := newWorld(t, false)
		gift := w.gift()
		alice, bob := w.visit(), w.visit()
		alice.pledge(gift, `{"amount_cents":500}`)
		if rec := alice.release(gift); rec.Code != http.StatusNotFound {
			t.Errorf("release of a pledge = %d, want 404", rec.Code)
		}
		if got := alice.wish(gift); got.PledgedCents != 500 {
			t.Errorf("a release removed the pledge: %+v", got)
		}
		// The wish 1 of the fixture holds a reservation of another guest.
		if rec := bob.withdraw(1); rec.Code != http.StatusNotFound {
			t.Errorf("withdraw of a reservation = %d, want 404", rec.Code)
		}
	})
}

// Any wish takes a pledge, also one without a price. It has no target then.
func TestAPledgeOnAWishWithoutAPriceIsAllowed(t *testing.T) {
	w := newWorld(t, false)
	alice := w.visit()
	if rec := alice.pledge(book, `{"amount_cents":2500,"name":"Alice"}`); rec.Code != http.StatusNoContent {
		t.Fatalf("pledge = %d %s, want 204", rec.Code, rec.Body)
	}
	got := alice.wish(book)
	if got.PriceCents != nil || got.PledgedCents != 2500 || len(got.Pledges) != 1 || !got.Mine {
		t.Errorf("wish = %+v, want 2500 pledged and no price", got)
	}
}

// A wish nobody pledged to carries no pledge data, whatever the store holds.
func TestAWishWithoutPledgesShowsNoPledges(t *testing.T) {
	w := newWorld(t, false)
	rec := w.get(w.path(w.token))
	var top struct {
		Wishes []struct {
			Pledges      []Pledge `json:"pledges"`
			PledgedCents int64    `json:"pledged_cents"`
		} `json:"wishes"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &top); err != nil {
		t.Fatal(err)
	}
	for i, wish := range top.Wishes {
		if wish.Pledges == nil || len(wish.Pledges) != 0 || wish.PledgedCents != 0 {
			t.Errorf("wish %d = %+v, want an empty list and 0", i, wish)
		}
	}
	if strings.Contains(rec.Body.String(), "Secret Santa") {
		t.Error("the name behind a reservation reached a guest")
	}
}

// A pledge carries a name and an amount and nothing that names a guest.
func TestAPledgeCarriesNoKeyAndNoIdentity(t *testing.T) {
	w := newWorld(t, false)
	gift := w.gift()
	alice := w.visit()
	alice.pledge(gift, `{"amount_cents":500,"name":"Alice"}`)
	rec := w.get(w.path(w.token), alice.cookie)
	var top struct {
		Wishes []struct {
			ID      int64                        `json:"id"`
			Pledges []map[string]json.RawMessage `json:"pledges"`
		} `json:"wishes"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &top); err != nil {
		t.Fatal(err)
	}
	for _, wish := range top.Wishes {
		if wish.ID != gift {
			continue
		}
		if len(wish.Pledges) != 1 {
			t.Fatalf("pledges = %v, want one", wish.Pledges)
		}
		if got := sortedKeys(wish.Pledges[0]); strings.Join(got, ",") != "amount_cents,mine,name" {
			t.Errorf("pledge keys = %v, want amount_cents, mine, name", got)
		}
	}
	if strings.Contains(rec.Body.String(), keyHash(alice.cookie.Value)) || strings.Contains(rec.Body.String(), alice.cookie.Value) {
		t.Error("the answer carries a guest key")
	}
}
