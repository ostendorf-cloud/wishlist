// SPDX-License-Identifier: Apache-2.0

package app_test

import (
	"net/http"
	"strconv"
	"testing"
	"time"

	"github.com/ostendorf-cloud/wishlist/internal/api/gen"
	"github.com/ostendorf-cloud/wishlist/internal/config"
)

const guestWriteLimit = 3

func limitedShared(t *testing.T) pledgeFixture {
	t.Helper()
	f := newSharedWith(t, func(c *config.Config) { c.GuestWrites = guestWriteLimit })
	return pledgeFixture{
		sharedFixture: f,
		priced:        f.owner.createWish(f.list, map[string]any{"title": "Bike", "price_cents": 1000}),
	}
}

func (f pledgeFixture) commentOnce(c *client) response {
	return c.post(f.commentsPath(f.single), map[string]any{"body": "hello"})
}

func wantRateLimited(t *testing.T, what string, res response) {
	t.Helper()
	if res.Status != http.StatusTooManyRequests || res.code(t) != gen.RateLimited {
		t.Fatalf("%s = %d %s, want 429 rate_limited", what, res.Status, res.Body)
	}
	if secs, err := strconv.Atoi(res.Header.Get("Retry-After")); err != nil || secs < 1 {
		t.Errorf("%s: Retry-After = %q, want at least 1", what, res.Header.Get("Retry-After"))
	}
}

func TestGuestWritesAreRateLimited(t *testing.T) {
	t.Parallel()
	f := limitedShared(t)
	g := f.env.client()
	for i := range guestWriteLimit {
		if res := f.commentOnce(g); res.Status != http.StatusCreated {
			t.Fatalf("comment %d = %d %s", i+1, res.Status, res.Body)
		}
	}
	wantRateLimited(t, "the 4th comment", f.commentOnce(g))
}

func TestGuestLimitSurvivesANewGuestKey(t *testing.T) {
	t.Parallel()
	f := limitedShared(t)
	for range guestWriteLimit {
		f.commentOnce(f.env.client())
	}
	// A client without the guest cookie gets a new key and is still refused.
	wantRateLimited(t, "a comment of a new guest", f.commentOnce(f.env.client()))
}

func TestGuestLimitIsPerList(t *testing.T) {
	t.Parallel()
	f := limitedShared(t)
	g := f.env.client()
	for range guestWriteLimit {
		f.commentOnce(g)
	}
	wantRateLimited(t, "the 4th comment", f.commentOnce(g))

	other := f.owner.createList("Wedding")
	wish := f.owner.createWish(other, map[string]any{"title": "Vase"})
	token := f.owner.share(other)
	res := g.post("/shared/"+token+"/wishes/"+wish.Id.String()+"/comments", map[string]any{"body": "hello"})
	if res.Status != http.StatusCreated {
		t.Errorf("a comment on another list = %d %s, want 201", res.Status, res.Body)
	}
}

func TestGuestWritesShareOneBudget(t *testing.T) {
	t.Parallel()
	f := limitedShared(t)
	g := f.guest(t)
	steps := []struct {
		name string
		do   func() response
		want int
	}{
		{"reserve", func() response { return g.put(f.path(f.single), map[string]any{"quantity": 1, "state": "reserved"}) }, http.StatusOK},
		{"release", func() response { return g.delete(f.path(f.single)) }, http.StatusOK},
		{"pledge", func() response { return g.put(f.pledgePath(f.priced), map[string]any{"amount_cents": 100}) }, http.StatusOK},
	}
	for _, s := range steps {
		if res := s.do(); res.Status != s.want {
			t.Fatalf("%s = %d %s, want %d", s.name, res.Status, res.Body, s.want)
		}
	}
	for _, s := range []struct {
		name string
		do   func() response
	}{
		{"withdraw", func() response { return g.delete(f.pledgePath(f.priced)) }},
		{"reserve", func() response { return g.put(f.path(f.single), map[string]any{"quantity": 1, "state": "reserved"}) }},
		{"release", func() response { return g.delete(f.path(f.single)) }},
		{"pledge", func() response { return g.put(f.pledgePath(f.priced), map[string]any{"amount_cents": 100}) }},
		{"comment", func() response { return f.commentOnce(g) }},
		{"delete comment", func() response {
			return g.delete(f.commentsPath(f.single) + "/00000000-0000-0000-0000-000000000000")
		}},
	} {
		wantRateLimited(t, s.name, s.do())
	}
}

func TestGuestLimitLeavesReadsAndAuthAlone(t *testing.T) {
	t.Parallel()
	f := limitedShared(t)
	g := f.env.client()
	for range guestWriteLimit {
		f.commentOnce(g)
	}
	wantRateLimited(t, "the 4th comment", f.commentOnce(g))
	if res := g.get("/shared/" + f.token); res.Status != http.StatusOK {
		t.Errorf("the shared list past the limit = %d, want 200", res.Status)
	}
	login := f.env.client().post("/auth/login", map[string]string{"email": "ada@example.com", "password": password})
	if login.Status != http.StatusOK {
		t.Errorf("login past the guest limit = %d %s, want 200", login.Status, login.Body)
	}
}

func TestGuestLimitResetsAfterTheWindow(t *testing.T) {
	t.Parallel()
	f := limitedShared(t)
	g := f.env.client()
	for range guestWriteLimit {
		f.commentOnce(g)
	}
	wantRateLimited(t, "the 4th comment", f.commentOnce(g))
	f.env.clock.Advance(time.Hour)
	if res := f.commentOnce(g); res.Status != http.StatusCreated {
		t.Errorf("a comment after the window = %d %s, want 201", res.Status, res.Body)
	}
}
