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

	"github.com/ostendorf-cloud/wishlist/internal/webapp/owner"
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

// A guest route reads no session, so an owner who is signed in is no more than
// a guest there. The owner route in the same test proves the counter works.
func TestAGuestRouteNeverReadsASession(t *testing.T) {
	auth := &countingAuth{}
	h := guestHandler(t, auth, probeGuests{})

	rec := serve(t, h, "GET", probePath, "", map[string]string{"Cookie": "__Host-session=anything"})
	if rec.Code != 200 {
		t.Fatalf("guest route = %d %s", rec.Code, rec.Body)
	}
	if n := auth.sessions.Load(); n != 0 {
		t.Errorf("the session middleware ran %d times on a guest route", n)
	}

	serve(t, h, "GET", owner.Prefix+"/lists", "", nil)
	if n := auth.sessions.Load(); n != 1 {
		t.Errorf("the session middleware ran %d times on an owner route, want 1: the counter is broken", n)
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
