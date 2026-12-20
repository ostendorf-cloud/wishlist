// SPDX-License-Identifier: Apache-2.0

package app_test

import (
	"bytes"
	"math"
	"net/http"
	"strings"
	"sync"
	"testing"

	"github.com/ostendorf-cloud/wishlist/internal/api/gen"
)

// pledgeFixture is a shared list with wishes that differ in what pledges need: a wish of one piece
// with a price of 10.00, one without a price, one with a price of 0 and one of two pieces.
type pledgeFixture struct {
	sharedFixture
	priced, noPrice, free, double gen.Wish
}

func newPledges(t *testing.T) pledgeFixture {
	t.Helper()
	f := newShared(t)
	return pledgeFixture{
		sharedFixture: f,
		priced:        f.owner.createWish(f.list, map[string]any{"title": "Bike", "price_cents": 1000}),
		noPrice:       f.owner.createWish(f.list, map[string]any{"title": "Mystery"}),
		free:          f.owner.createWish(f.list, map[string]any{"title": "Free", "price_cents": 0}),
		double:        f.owner.createWish(f.list, map[string]any{"title": "Mugs", "price_cents": 1000, "quantity": 2}),
	}
}

func (f pledgeFixture) pledgePath(w gen.Wish) string {
	return "/shared/" + f.token + "/wishes/" + w.Id.String() + "/pledge"
}

// guest returns a client that has opened the shared list and so has a key.
func (f pledgeFixture) guest(t *testing.T) *client {
	t.Helper()
	g := f.env.client()
	f.view(t, g)
	return g
}

func (f pledgeFixture) pledge(t *testing.T, g *client, w gen.Wish, amount int64, name string) gen.SharedWish {
	t.Helper()
	res := g.put(f.pledgePath(w), map[string]any{"amount_cents": amount, "name": name})
	if res.Status != http.StatusOK {
		t.Fatalf("pledge %d = %d %s", amount, res.Status, res.Body)
	}
	var out gen.SharedWish
	res.decode(t, &out)
	return out
}

func wantCode(t *testing.T, res response, status int, code gen.ErrorCode) {
	t.Helper()
	if res.Status != status || res.code(t) != code {
		t.Errorf("got %d %s, want %d %s", res.Status, res.Body, status, code)
	}
}

func TestGuestPledgeChangeAndWithdraw(t *testing.T) {
	t.Parallel()
	f := newPledges(t)
	anna, ben := f.guest(t), f.guest(t)

	w := f.pledge(t, anna, f.priced, 200, " Anna ")
	if w.PledgedCents != 200 || len(w.Pledges) != 1 || w.Pledges[0].Name != "Anna" || !w.Pledges[0].Mine {
		t.Errorf("after the first pledge = %+v", w)
	}
	w = f.pledge(t, ben, f.priced, 300, "")
	if w.PledgedCents != 500 || len(w.Pledges) != 2 {
		t.Fatalf("after the second pledge = %+v", w)
	}
	// Ben sees both, and only his own is marked, in the order they came.
	if w.Pledges[0].Name != "Anna" || w.Pledges[0].Mine || w.Pledges[1].Name != "" || !w.Pledges[1].Mine {
		t.Errorf("pledges seen by Ben = %+v", w.Pledges)
	}

	// A second PUT replaces the amount and the name and never adds a row.
	w = f.pledge(t, anna, f.priced, 250, "Anna B.")
	if w.PledgedCents != 550 || len(w.Pledges) != 2 || w.Pledges[0].Name != "Anna B." || w.Pledges[0].AmountCents != 250 {
		t.Errorf("after the change = %+v", w)
	}

	// The shared list shows the same, and a wish without pledges has an empty array and 0.
	l := f.view(t, ben)
	if seen := find(t, l, f.priced); seen.PledgedCents != 550 || len(seen.Pledges) != 2 || seen.Pledges[0].Mine || !seen.Pledges[1].Mine {
		t.Errorf("shared list shows %+v", seen)
	}
	if seen := find(t, l, f.single); seen.PledgedCents != 0 || seen.Pledges == nil || len(seen.Pledges) != 0 {
		t.Errorf("a wish without pledges = %+v", seen)
	}
	if res := f.guest(t).get("/shared/" + f.token); !bytes.Contains(res.Body, []byte(`"pledges":[]`)) {
		t.Errorf("a wish without pledges does not answer an empty array: %s", res.Body)
	}

	// A guest never withdraws the pledge of another guest.
	stranger := f.guest(t)
	wantCode(t, stranger.delete(f.pledgePath(f.priced)), http.StatusNotFound, gen.NotFound)
	if seen := find(t, f.view(t, ben), f.priced); seen.PledgedCents != 550 {
		t.Errorf("a foreign withdrawal changed the sum: %+v", seen)
	}

	res := anna.delete(f.pledgePath(f.priced))
	var after gen.SharedWish
	res.decode(t, &after)
	if res.Status != http.StatusOK || after.PledgedCents != 300 || len(after.Pledges) != 1 || after.Pledges[0].Mine {
		t.Errorf("withdraw = %d %+v", res.Status, after)
	}
	wantCode(t, anna.delete(f.pledgePath(f.priced)), http.StatusNotFound, gen.NotFound)
}

func TestPledgeCap(t *testing.T) {
	t.Parallel()
	f := newPledges(t)
	a, b, c := f.guest(t), f.guest(t), f.guest(t)

	f.pledge(t, a, f.priced, 400, "A")
	// Above the rest, for a new and for a raised pledge.
	wantCode(t, b.put(f.pledgePath(f.priced), map[string]any{"amount_cents": 601}), http.StatusConflict, gen.NotAvailable)
	w := f.pledge(t, b, f.priced, 600, "B")
	if w.PledgedCents != 1000 {
		t.Fatalf("the sum = %d, want the price", w.PledgedCents)
	}
	// Funded: nothing raises the sum, not even one cent from a third guest or a raise.
	wantCode(t, c.put(f.pledgePath(f.priced), map[string]any{"amount_cents": 1}), http.StatusConflict, gen.NotAvailable)
	wantCode(t, a.put(f.pledgePath(f.priced), map[string]any{"amount_cents": 401}), http.StatusConflict, gen.NotAvailable)
	// The same amount, with another name, is allowed on a funded wish.
	if w := f.pledge(t, a, f.priced, 400, "Anna"); w.PledgedCents != 1000 || w.Pledges[0].Name != "Anna" {
		t.Errorf("a rename on a funded wish = %+v", w)
	}
	// Lowering works, and frees the difference for others.
	if w := f.pledge(t, a, f.priced, 100, "Anna"); w.PledgedCents != 700 {
		t.Errorf("after lowering = %+v", w)
	}
	if w := f.pledge(t, c, f.priced, 300, "C"); w.PledgedCents != 1000 {
		t.Errorf("after the third guest filled the rest = %+v", w)
	}
}

func TestPledgeNeedsOnePieceAndAPrice(t *testing.T) {
	t.Parallel()
	f := newPledges(t)
	g := f.guest(t)
	for name, w := range map[string]gen.Wish{"no price": f.noPrice, "a price of 0": f.free, "two pieces": f.double} {
		wantCode(t, g.put(f.pledgePath(w), map[string]any{"amount_cents": 100}), http.StatusConflict, gen.NotPledgeable)
		if t.Failed() {
			t.Errorf("wish with %s", name)
		}
	}
}

func TestPledgeAndReservationExcludeEachOther(t *testing.T) {
	t.Parallel()
	f := newPledges(t)
	a, b := f.guest(t), f.guest(t)

	// A reservation, then a pledge: by another guest and by the same guest.
	if res := a.put(f.path(f.priced), map[string]any{}); res.Status != http.StatusOK {
		t.Fatalf("reserve = %d %s", res.Status, res.Body)
	}
	wantCode(t, b.put(f.pledgePath(f.priced), map[string]any{"amount_cents": 100}), http.StatusConflict, gen.HasReservation)
	wantCode(t, a.put(f.pledgePath(f.priced), map[string]any{"amount_cents": 100}), http.StatusConflict, gen.HasReservation)
	if res := a.delete(f.path(f.priced)); res.Status != http.StatusOK {
		t.Fatalf("release = %d %s", res.Status, res.Body)
	}
	f.pledge(t, b, f.priced, 100, "B")

	// A pledge, then a reservation: by another guest and by the same guest.
	wantCode(t, a.put(f.path(f.priced), map[string]any{}), http.StatusConflict, gen.HasPledge)
	wantCode(t, b.put(f.path(f.priced), map[string]any{}), http.StatusConflict, gen.HasPledge)
	if res := b.delete(f.pledgePath(f.priced)); res.Status != http.StatusOK {
		t.Fatalf("withdraw = %d %s", res.Status, res.Body)
	}
	if res := a.put(f.path(f.priced), map[string]any{}); res.Status != http.StatusOK {
		t.Errorf("reserve after the withdrawal = %d %s", res.Status, res.Body)
	}
}

func TestAHugePledgeCannotBreakTheCap(t *testing.T) {
	t.Parallel()
	f := newPledges(t)
	a, b, c := f.guest(t), f.guest(t), f.guest(t)
	f.pledge(t, a, f.priced, 1, "A")
	for _, amount := range []int64{math.MaxInt64, math.MaxInt64 - 1, 1_000_000_000_001} {
		res := b.put(f.pledgePath(f.priced), map[string]any{"amount_cents": amount})
		if res.Status != http.StatusBadRequest && res.Status != http.StatusConflict {
			t.Errorf("a pledge of %d = %d %s, want 400 or 409", amount, res.Status, res.Body)
		}
	}
	// The price may be huge too: the cap still holds and the sum stays intact.
	big := f.owner.createWish(f.list, map[string]any{"title": "Villa", "price_cents": int64(math.MaxInt64)})
	f.pledge(t, a, big, 1_000_000_000_000, "A")
	wantCode(t, b.put(f.pledgePath(big), map[string]any{"amount_cents": math.MaxInt64}), http.StatusBadRequest, gen.ValidationFailed)
	if w := f.pledge(t, c, f.priced, 999, "C"); w.PledgedCents != 1000 {
		t.Errorf("the sum = %d, want 1000", w.PledgedCents)
	}
	if seen := find(t, f.view(t, c), f.priced); seen.PledgedCents != 1000 || len(seen.Pledges) != 2 {
		t.Errorf("the wish shows %+v", seen)
	}
}

func TestPledgeOnAClosedList(t *testing.T) {
	t.Parallel()
	f := newPledges(t)
	g := f.guest(t)
	f.pledge(t, g, f.priced, 300, "G")
	if res := f.owner.patch("/lists/"+f.list.Id.String(), map[string]any{"reserve_open": false}); res.Status != http.StatusOK {
		t.Fatalf("close = %d", res.Status)
	}
	wantCode(t, f.guest(t).put(f.pledgePath(f.priced), map[string]any{"amount_cents": 100}), http.StatusForbidden, gen.ListClosed)
	wantCode(t, g.put(f.pledgePath(f.priced), map[string]any{"amount_cents": 200}), http.StatusForbidden, gen.ListClosed)
	res := g.delete(f.pledgePath(f.priced))
	if res.Status != http.StatusOK {
		t.Errorf("withdraw on a closed list = %d %s, want 200", res.Status, res.Body)
	}
}

func TestPledgeValidationAndUnknownTargets(t *testing.T) {
	t.Parallel()
	f := newPledges(t)
	g := f.guest(t)
	for _, tt := range []struct {
		name  string
		body  map[string]any
		field string
	}{
		{"zero", map[string]any{"amount_cents": 0}, "amount_cents"},
		{"negative", map[string]any{"amount_cents": -5}, "amount_cents"},
		{"missing", map[string]any{"name": "x"}, "amount_cents"},
		{"a long name", map[string]any{"amount_cents": 100, "name": strings.Repeat("n", 61)}, "name"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			res := g.put(f.pledgePath(f.priced), tt.body)
			var p gen.Problem
			res.decode(t, &p)
			if res.Status != http.StatusBadRequest || p.Code != gen.ValidationFailed || p.Errors == nil || len(*p.Errors) == 0 || (*p.Errors)[0].Field != tt.field {
				t.Errorf("= %d %s, want 400 validation_failed on %s", res.Status, res.Body, tt.field)
			}
		})
	}
	// A name of exactly 60 characters is fine.
	if w := f.pledge(t, g, f.priced, 100, strings.Repeat("n", 60)); len(w.Pledges) != 1 {
		t.Errorf("a name of 60 = %+v", w)
	}
	other := f.owner.createList("Other")
	foreign := f.owner.createWish(other, map[string]any{"title": "Not shared", "price_cents": 100})
	wantCode(t, g.put(f.pledgePath(foreign), map[string]any{"amount_cents": 100}), http.StatusNotFound, gen.NotFound)
	wantCode(t, g.put("/shared/nope/wishes/"+f.priced.Id.String()+"/pledge", map[string]any{"amount_cents": 100}), http.StatusNotFound, gen.NotFound)
	wantCode(t, g.delete("/shared/"+f.token+"/wishes/"+foreign.Id.String()+"/pledge"), http.StatusNotFound, gen.NotFound)
}

func TestOwnerEditsAWishThatHasPledges(t *testing.T) {
	t.Parallel()
	f := newPledges(t)
	a, b := f.guest(t), f.guest(t)
	f.pledge(t, a, f.priced, 600, "A")
	f.pledge(t, b, f.priced, 400, "B")

	// The price falls below the sum: the pledges stay, raises and new pledges are refused, lowering works.
	if res := f.owner.patch("/wishes/"+f.priced.Id.String(), map[string]any{"price_cents": 500}); res.Status != http.StatusOK {
		t.Fatalf("lower the price = %d %s", res.Status, res.Body)
	}
	if seen := find(t, f.view(t, a), f.priced); seen.PledgedCents != 1000 || len(seen.Pledges) != 2 {
		t.Errorf("the pledges changed with the price: %+v", seen)
	}
	wantCode(t, a.put(f.pledgePath(f.priced), map[string]any{"amount_cents": 601}), http.StatusConflict, gen.NotAvailable)
	wantCode(t, f.guest(t).put(f.pledgePath(f.priced), map[string]any{"amount_cents": 1}), http.StatusConflict, gen.NotAvailable)
	f.pledge(t, a, f.priced, 100, "A")

	// The wish is no longer pledgeable: new pledges and raises fail, lowering and withdrawing work.
	if res := f.owner.patch("/wishes/"+f.priced.Id.String(), map[string]any{"quantity": 2, "price_cents": 100000}); res.Status != http.StatusOK {
		t.Fatalf("quantity 2 = %d %s", res.Status, res.Body)
	}
	wantCode(t, f.guest(t).put(f.pledgePath(f.priced), map[string]any{"amount_cents": 1}), http.StatusConflict, gen.NotPledgeable)
	wantCode(t, a.put(f.pledgePath(f.priced), map[string]any{"amount_cents": 101}), http.StatusConflict, gen.NotPledgeable)
	f.pledge(t, a, f.priced, 50, "A")
	if res := b.delete(f.pledgePath(f.priced)); res.Status != http.StatusOK {
		t.Errorf("withdraw = %d %s", res.Status, res.Body)
	}

	// Deleting the wish removes its pledges: the table holds none for it.
	if res := f.owner.delete("/wishes/" + f.priced.Id.String()); res.Status != http.StatusNoContent && res.Status != http.StatusOK {
		t.Fatalf("delete the wish = %d %s", res.Status, res.Body)
	}
	wantCode(t, a.delete(f.pledgePath(f.priced)), http.StatusNotFound, gen.NotFound)
}

// TestReservationsAndPledgesHaveOneWinner sends reservations and pledges of distinct guests at one
// wish at once. Whatever the order, the wish ends with reservations only or with pledges only.
func TestReservationsAndPledgesHaveOneWinner(t *testing.T) {
	t.Parallel()
	f := newPledges(t)
	const n = 20
	guests := make([]*client, n)
	for i := range guests {
		guests[i] = f.guest(t)
	}
	statuses := make([]int, n)
	var wg sync.WaitGroup
	for i, g := range guests {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if i%2 == 0 {
				statuses[i] = g.put(f.pledgePath(f.priced), map[string]any{"amount_cents": 100}).Status
			} else {
				statuses[i] = g.put(f.path(f.priced), map[string]any{}).Status
			}
		}()
	}
	wg.Wait()

	var pledged, reserved int
	for i, s := range statuses {
		switch {
		case s == http.StatusOK && i%2 == 0:
			pledged++
		case s == http.StatusOK:
			reserved++
		case s != http.StatusConflict:
			t.Errorf("guest %d got %d", i, s)
		}
	}
	if pledged > 0 && reserved > 0 {
		t.Fatalf("%d pledges and %d reservations were both accepted", pledged, reserved)
	}
	if pledged+reserved == 0 {
		t.Fatal("nobody won")
	}
	seen := find(t, f.view(t, guests[0]), f.priced)
	if len(seen.Pledges) != pledged {
		t.Errorf("the wish shows %d pledges, %d were accepted", len(seen.Pledges), pledged)
	}
	if reserved > 0 && (seen.Available != 0 || len(seen.Pledges) != 0) {
		t.Errorf("the wish of a reservation shows %+v", seen)
	}
}

func TestParallelPledgesNeverExceedThePrice(t *testing.T) {
	t.Parallel()
	f := newPledges(t)
	const n = 20
	guests := make([]*client, n)
	for i := range guests {
		guests[i] = f.guest(t)
	}
	statuses := make([]int, n)
	var wg sync.WaitGroup
	for i, g := range guests {
		wg.Add(1)
		go func() {
			defer wg.Done()
			statuses[i] = g.put(f.pledgePath(f.priced), map[string]any{"amount_cents": 100}).Status
		}()
	}
	wg.Wait()
	var ok int
	for i, s := range statuses {
		switch s {
		case http.StatusOK:
			ok++
		case http.StatusConflict:
		default:
			t.Errorf("guest %d got %d", i, s)
		}
	}
	seen := find(t, f.view(t, guests[0]), f.priced)
	if ok != 10 || seen.PledgedCents != 1000 || len(seen.Pledges) != 10 {
		t.Errorf("%d accepted, the wish shows %d cents in %d pledges, want 10 and 1000", ok, seen.PledgedCents, len(seen.Pledges))
	}
}

// TestTheOwnerNeverSeesAPledge pledges as guests and then reads everything the owner can read: the
// answers are byte for byte what they were before.
func TestTheOwnerNeverSeesAPledge(t *testing.T) {
	t.Parallel()
	f := newPledges(t)
	paths := []string{
		"/lists", "/lists/" + f.list.Id.String(), "/me",
		"/wishes/" + f.priced.Id.String(), "/wishes/" + f.single.Id.String(),
	}
	read := func() map[string][]byte {
		out := map[string][]byte{}
		for _, p := range paths {
			res := f.owner.get(p)
			if res.Status != http.StatusOK {
				t.Fatalf("%s = %d", p, res.Status)
			}
			out[p] = res.Body
		}
		return out
	}
	before := read()

	f.pledge(t, f.guest(t), f.priced, 400, "Zebediah")
	f.pledge(t, f.guest(t), f.priced, 600, "Zora")

	for p, body := range read() {
		if !bytes.Equal(body, before[p]) {
			t.Errorf("%s changed after pledges:\n%s\n%s", p, before[p], body)
		}
		if contains(body, "Zebediah", "Zora", "pledge", "funded") {
			t.Errorf("%s shows a trace of a pledge: %s", p, body)
		}
	}
}
