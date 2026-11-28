// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

package webapp

import (
	"net/http"
	"strings"
	"sync/atomic"
	"testing"
	"testing/fstest"

	"github.com/ostendorf-cloud/govue/api"

	"github.com/ostendorf-cloud/wishlist/internal/webapp/owner/ownertest"
)

const probePath = "/api/v1/guest/probe"

// probeGuests stands in for the guest API: one route that answers 200.
type probeGuests struct{}

func (probeGuests) Register(mux *http.ServeMux, wrap func(http.Handler) http.Handler) {
	mux.Handle("GET "+probePath, wrap(api.Handle(func(w http.ResponseWriter, _ *http.Request) error {
		return api.Write(w, http.StatusOK, map[string]string{"ok": "yes"})
	})))
}

// countingAuth counts how often the session middleware runs.
type countingAuth struct{ sessions atomic.Int32 }

func (a *countingAuth) SessionMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		a.sessions.Add(1)
		next.ServeHTTP(w, r)
	})
}

func (*countingAuth) ClientLimit(next http.Handler) http.Handler { return next }

func (*countingAuth) Mount(*http.ServeMux, func(http.Handler) http.Handler, func(http.Handler) http.Handler) {
}

func guestHandler(t *testing.T, auth Auth, guests GuestRoutes) http.Handler {
	t.Helper()
	h, err := Handler(Config{
		Store:    ownertest.New(),
		GuestAPI: guests,
		Owner:    func(*http.Request) (int64, bool) { return 1, true },
		Auth:     auth,
		Dist: fstest.MapFS{
			"index.html": {Data: []byte("<html>spa</html>")},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	return h
}

// A guest route reads the session so the guest API can refuse the owner of a
// list on its own link, see internal/guest. The route chain of the owner API
// and the guest route are the same, so the session is read once per request.
func TestAGuestRouteReadsTheSessionForTheOwnerCheck(t *testing.T) {
	auth := &countingAuth{}
	h := guestHandler(t, auth, probeGuests{})

	rec := serve(t, h, "GET", probePath, "", map[string]string{"Cookie": "__Host-session=anything"})
	if rec.Code != 200 {
		t.Fatalf("guest route = %d %s", rec.Code, rec.Body)
	}
	if n := auth.sessions.Load(); n != 1 {
		t.Errorf("the session middleware ran %d times on a guest route, want 1", n)
	}
}

func TestAGuestRouteKeepsTheOriginCheckAndTheRateLimitChain(t *testing.T) {
	h := guestHandler(t, nil, probeGuests{})
	if rec := serve(t, h, "GET", probePath, "", nil); rec.Code != 200 {
		t.Errorf("a plain read = %d", rec.Code)
	}
	// A read is safe, so the protector lets a cross site fetch through: the
	// token in the path is the only credential and nothing is borrowed from a
	// session.
	rec := serve(t, h, "GET", probePath, "", map[string]string{"Sec-Fetch-Site": "cross-site"})
	if rec.Code != 200 {
		t.Errorf("a cross site read = %d, want 200", rec.Code)
	}

	// The rate limit is in the chain: the two reads above took tokens of the
	// bucket, so the request that follows the burst is the first one refused.
	last := 2
	for ; last < rateBurst; last++ {
		if rec := serve(t, h, "GET", probePath, "", nil); rec.Code != 200 {
			t.Fatalf("request %d = %d, want 200 inside the burst", last+1, rec.Code)
		}
	}
	if rec := serve(t, h, "GET", probePath, "", nil); rec.Code != http.StatusTooManyRequests {
		t.Errorf("request %d = %d, want 429", last+1, rec.Code)
	}
}

func TestWithoutGuestsNoGuestRouteExists(t *testing.T) {
	h := guestHandler(t, nil, nil)
	rec := serve(t, h, "GET", probePath, "", nil)
	if rec.Code != 404 || !strings.Contains(rec.Body.String(), `"not_found"`) {
		t.Errorf("= %d %s, want the JSON 404", rec.Code, rec.Body)
	}
}

func TestTheGuestPageIsAnSPARoute(t *testing.T) {
	h := guestHandler(t, nil, nil)
	for _, target := range []string{"/s/" + strings.Repeat("a", 32), "/S/" + strings.Repeat("a", 32)} {
		if rec := serve(t, h, "GET", target, "", nil); rec.Code != 200 || !strings.Contains(rec.Body.String(), "spa") {
			t.Errorf("%s = %d %q", target, rec.Code, rec.Body)
		}
	}
	if rec := serve(t, h, "GET", "/sx", "", nil); rec.Code != 404 {
		t.Errorf("/sx = %d, a prefix is not a route", rec.Code)
	}
}
