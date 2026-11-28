// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

package owner

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/ostendorf-cloud/wishlist/internal/preview"
	"github.com/ostendorf-cloud/wishlist/internal/webapp/owner/dto"
	"github.com/ostendorf-cloud/wishlist/internal/webapp/owner/ownertest"
)

// fakePreviewer answers from canned values and records what it was asked.
type fakePreviewer struct {
	mu     sync.Mutex
	result preview.Result
	err    error
	asked  []string
	// block, when set, holds every call until it is closed.
	block   chan struct{}
	entered chan struct{}
}

func (f *fakePreviewer) Preview(ctx context.Context, rawURL string) (preview.Result, error) {
	f.mu.Lock()
	f.asked = append(f.asked, rawURL)
	f.mu.Unlock()
	if f.entered != nil {
		f.entered <- struct{}{}
	}
	if f.block != nil {
		select {
		case <-f.block:
		case <-ctx.Done():
			return preview.Result{}, ctx.Err()
		}
	}
	return f.result, f.err
}

func (f *fakePreviewer) calls() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.asked)
}

// previewWorld serves the real owner chain with a fake previewer.
func previewWorld(t *testing.T, p Previewer, logger *slog.Logger) *world {
	t.Helper()
	fake := ownertest.New()
	var opts []Option
	if p != nil {
		opts = append(opts, WithPreviewer(p))
	}
	a, err := New(fake, fakeResolver, logger, opts...)
	if err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	a.Register(mux, func(h http.Handler) http.Handler { return h })
	return &world{h: mux, fake: fake}
}

func previewCall(owner int, url string) call {
	return call{method: "POST", path: "/link-preview", owner: owner, body: fmt.Sprintf(`{"url":%q}`, url)}
}

func TestLinkPreviewAnswersWhatThePageSaid(t *testing.T) {
	cents := int64(4999)
	p := &fakePreviewer{result: preview.Result{
		Title: "Desk lamp", Description: "Warm light", ImageURL: "https://shop.example/lamp.jpg",
		Shop: "Shop", PriceCents: &cents, Currency: "EUR",
	}}
	w := previewWorld(t, p, nil)

	rec := w.do(t, previewCall(alice, "https://shop.example/p/1"))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d %s", rec.Code, rec.Body)
	}
	got := decodeBody[dto.LinkPreview](t, rec)
	if !got.Fetched || got.Title != "Desk lamp" || got.Description != "Warm light" ||
		got.ImageURL != "https://shop.example/lamp.jpg" || got.Shop != "Shop" ||
		got.PriceCents == nil || *got.PriceCents != 4999 || got.Currency != "EUR" {
		t.Errorf("preview = %+v", got)
	}
	if len(p.asked) != 1 || p.asked[0] != "https://shop.example/p/1" {
		t.Errorf("asked = %v", p.asked)
	}
	if cc := rec.Header().Get("Cache-Control"); cc != "no-store" {
		t.Errorf("Cache-Control = %q, want no-store", cc)
	}
}

func TestLinkPreviewWithoutAPriceLeavesItNull(t *testing.T) {
	p := &fakePreviewer{result: preview.Result{Title: "Desk lamp", Shop: "shop.example"}}
	w := previewWorld(t, p, nil)

	rec := w.do(t, previewCall(alice, "https://shop.example/p/1"))
	if !strings.Contains(rec.Body.String(), `"price_cents":null`) {
		t.Errorf("body = %s, want price_cents null", rec.Body)
	}
	if got := decodeBody[dto.LinkPreview](t, rec); !got.Fetched || got.Currency != "" {
		t.Errorf("preview = %+v", got)
	}
}

func TestLinkPreviewIsNotFetchedWhenThePageHadNothing(t *testing.T) {
	// The shop name alone, taken from the host, is no reason to fill a form.
	p := &fakePreviewer{result: preview.Result{Shop: "shop.example"}}
	w := previewWorld(t, p, nil)

	rec := w.do(t, previewCall(alice, "https://shop.example/p/1"))
	if got := decodeBody[dto.LinkPreview](t, rec); rec.Code != 200 || got.Fetched ||
		got.Reason != preview.ReasonNothingFound {
		t.Errorf("= %d %+v, want 200 with fetched false and reason %q",
			rec.Code, got, preview.ReasonNothingFound)
	}
}

func TestLinkPreviewOfAFoundPageHasNoReason(t *testing.T) {
	p := &fakePreviewer{result: preview.Result{Title: "Desk lamp"}}
	w := previewWorld(t, p, nil)

	rec := w.do(t, previewCall(alice, "https://shop.example/p/1"))
	if got := decodeBody[dto.LinkPreview](t, rec); !got.Fetched || got.Reason != "" {
		t.Errorf("preview = %+v, want fetched with no reason", got)
	}
}

// A failed fetch is a 200 with a reason from the closed set. The set is what
// the SPA has a text for, so a new reason needs one there too.
func TestLinkPreviewTellsWhyAFetchFailed(t *testing.T) {
	failures := []struct {
		name string
		err  error
		want string
	}{
		{"blocked address", fmt.Errorf("dial: %w", preview.ErrBlocked), "unreachable"},
		{"invalid address", preview.ErrInvalidURL, "unreachable"},
		{"redirect", preview.ErrRedirect, "unreachable"},
		{"refused connection", &net.OpError{Op: "dial", Err: errors.New("connection refused")}, "unreachable"},
		{"status", fmt.Errorf("%w: 403", preview.ErrStatus), "status"},
		{"content type", preview.ErrContentType, "not_a_page"},
		{"deadline", context.DeadlineExceeded, "timeout"},
		{"anything else", errors.New("boom"), "failed"},
	}
	known := map[string]bool{
		"unreachable": true, "timeout": true, "status": true,
		"not_a_page": true, "nothing_found": true, "failed": true,
	}
	for _, tt := range failures {
		t.Run(tt.name, func(t *testing.T) {
			w := previewWorld(t, &fakePreviewer{err: tt.err}, nil)
			rec := w.do(t, previewCall(alice, "https://shop.example/p/1"))
			if rec.Code != http.StatusOK {
				t.Fatalf("status = %d %s, want 200", rec.Code, rec.Body)
			}
			got := decodeBody[dto.LinkPreview](t, rec)
			if got.Fetched || got.Reason != tt.want {
				t.Errorf("preview = %+v, want fetched false and reason %q", got, tt.want)
			}
			if !known[got.Reason] {
				t.Errorf("reason %q is not in the closed set", got.Reason)
			}
		})
	}
}

// A blocked address and a refused connection are the same answer, byte for
// byte: a caller cannot use the endpoint to tell an internal host from a
// closed port.
func TestLinkPreviewDoesNotTellABlockedAddressFromARefusedConnection(t *testing.T) {
	answer := func(err error) string {
		w := previewWorld(t, &fakePreviewer{err: err}, nil)
		return w.do(t, previewCall(alice, "https://shop.example/p/1")).Body.String()
	}
	blocked := answer(fmt.Errorf("dial: %w", preview.ErrBlocked))
	refused := answer(&net.OpError{Op: "dial", Err: errors.New("connection refused")})
	unresolved := answer(&net.DNSError{Err: "no such host", Name: "shop.example", IsNotFound: true})
	if blocked != refused || blocked != unresolved {
		t.Errorf("blocked %q, refused %q, unresolved %q differ", blocked, refused, unresolved)
	}
}

func TestLinkPreviewWithoutAPreviewerGivesAReason(t *testing.T) {
	w := previewWorld(t, nil, nil)
	rec := w.do(t, previewCall(alice, "https://shop.example/p/1"))
	if got := decodeBody[dto.LinkPreview](t, rec); got.Fetched || got.Reason != preview.ReasonFailed {
		t.Errorf("preview = %+v, want fetched false and reason %q", got, preview.ReasonFailed)
	}
}

// The log line carries the value the owner is shown.
func TestLinkPreviewLogsTheReasonTheOwnerSees(t *testing.T) {
	var buf bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&buf, nil))
	w := previewWorld(t, &fakePreviewer{err: fmt.Errorf("%w: 404", preview.ErrStatus)}, logger)

	rec := w.do(t, previewCall(alice, "https://shop.example/p/1"))
	got := decodeBody[dto.LinkPreview](t, rec)
	if want := "reason=" + got.Reason; got.Reason == "" || !strings.Contains(buf.String(), want) {
		t.Errorf("log %q lacks %q", buf.String(), want)
	}
}

func TestLinkPreviewLogsTheHostAndNothingMore(t *testing.T) {
	var buf bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&buf, nil))
	w := previewWorld(t, &fakePreviewer{err: preview.ErrBlocked}, logger)

	const link = "https://shop.example/secret/path?token=hunter2&name=Alice#frag"
	w.do(t, previewCall(alice, link))

	out := buf.String()
	if !strings.Contains(out, "shop.example") {
		t.Errorf("log %q lacks the host", out)
	}
	for _, leak := range []string{"secret", "hunter2", "Alice", "frag", "https://"} {
		if strings.Contains(out, leak) {
			t.Errorf("log %q contains %q", out, leak)
		}
	}
}

func TestLinkPreviewRefusesABadLinkBeforeFetching(t *testing.T) {
	tests := []struct {
		name string
		body string
		code string
	}{
		{"empty", `{"url":""}`, codeRequired},
		{"blank", `{"url":"   "}`, codeRequired},
		{"missing", `{}`, codeRequired},
		{"too long", `{"url":"https://shop.example/` + strings.Repeat("a", maxURL) + `"}`, codeTooLong},
		{"ftp", `{"url":"ftp://shop.example/p"}`, codeInvalid},
		{"javascript", `{"url":"javascript:alert(1)"}`, codeInvalid},
		{"file", `{"url":"file:///etc/passwd"}`, codeInvalid},
		{"no scheme", `{"url":"shop.example/p"}`, codeInvalid},
		{"credentials", `{"url":"https://user:pass@shop.example/p"}`, codeInvalid},
		{"no host", `{"url":"https:///p"}`, codeInvalid},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := &fakePreviewer{}
			w := previewWorld(t, p, nil)
			rec := w.do(t, call{method: "POST", path: "/link-preview", owner: alice, body: tt.body})
			_, details := errorCode(t, rec)
			if rec.Code != http.StatusBadRequest || len(details) != 1 || details["url"] != tt.code {
				t.Errorf("= %d %v, want 400 with url %s", rec.Code, details, tt.code)
			}
			if p.calls() != 0 {
				t.Errorf("the previewer was asked %d times", p.calls())
			}
		})
	}
}

func TestLinkPreviewRefusesAMalformedBody(t *testing.T) {
	tests := []struct {
		name string
		c    call
		want int
	}{
		{"unknown field", call{body: `{"url":"https://shop.example/p","owner":2}`}, 400},
		{"not json", call{body: `url=https://shop.example/p`}, 400},
		{"wrong content type", call{body: `{"url":"https://shop.example/p"}`, contentType: "text/plain"}, 415},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := &fakePreviewer{}
			w := previewWorld(t, p, nil)
			tt.c.method, tt.c.path, tt.c.owner = "POST", "/link-preview", alice
			if rec := w.do(t, tt.c); rec.Code != tt.want {
				t.Errorf("= %d %s, want %d", rec.Code, rec.Body, tt.want)
			}
			if p.calls() != 0 {
				t.Errorf("the previewer was asked %d times", p.calls())
			}
		})
	}
}

func TestLinkPreviewNeedsAnOwnerBeforeItFetches(t *testing.T) {
	p := &fakePreviewer{}
	w := previewWorld(t, p, nil)
	rec := w.do(t, previewCall(0, "https://shop.example/p/1"))
	if code, _ := errorCode(t, rec); rec.Code != 401 || code != "unauthenticated" {
		t.Errorf("= %d %s, want 401 unauthenticated", rec.Code, code)
	}
	if p.calls() != 0 {
		t.Errorf("the previewer was asked %d times", p.calls())
	}
}

func TestLinkPreviewWithoutAPreviewerFindsNothing(t *testing.T) {
	w := previewWorld(t, nil, nil)
	rec := w.do(t, previewCall(alice, "https://shop.example/p/1"))
	if got := decodeBody[dto.LinkPreview](t, rec); rec.Code != 200 || got.Fetched {
		t.Errorf("= %d %+v, want 200 with fetched false", rec.Code, got)
	}
	// A bad link is still refused: the answer does not depend on the setup.
	rec = w.do(t, call{method: "POST", path: "/link-preview", owner: alice, body: `{"url":"ftp://x"}`})
	if rec.Code != 400 {
		t.Errorf("bad link = %d, want 400", rec.Code)
	}
}

// The number of fetches in flight is bounded per owner and for the process.
func TestLinkPreviewBoundsTheFetchesInFlight(t *testing.T) {
	p := &fakePreviewer{block: make(chan struct{}), entered: make(chan struct{}, 64)}
	w := previewWorld(t, p, nil)

	var wg sync.WaitGroup
	start := func(owner int) {
		wg.Add(1)
		go func() {
			defer wg.Done()
			w.do(t, previewCall(owner, "https://shop.example/p/1"))
		}()
		<-p.entered
	}
	for range previewsPerOwner {
		start(alice)
	}

	rec := w.do(t, previewCall(alice, "https://shop.example/p/1"))
	if code, _ := errorCode(t, rec); rec.Code != http.StatusTooManyRequests || code != "too_many_requests" {
		t.Errorf("third request of one owner = %d %s, want 429", rec.Code, code)
	}
	if rec.Header().Get("Retry-After") == "" {
		t.Error("429 without Retry-After")
	}

	// Another owner still gets a slot, until the process is full.
	for i := 0; i < previewsTotal-previewsPerOwner; i++ {
		start(100 + i/previewsPerOwner)
	}
	rec = w.do(t, previewCall(999, "https://shop.example/p/1"))
	if rec.Code != http.StatusTooManyRequests {
		t.Errorf("request beyond the process cap = %d, want 429", rec.Code)
	}

	close(p.block)
	wg.Wait()

	// The slots are given back.
	p.block, p.entered = nil, nil
	if rec = w.do(t, previewCall(alice, "https://shop.example/p/1")); rec.Code != http.StatusOK {
		t.Errorf("after release = %d %s, want 200", rec.Code, rec.Body)
	}
}

// The rate of fetches per owner is limited over time, apart from the slots in
// flight. The clock is the limiter's own, so no test sleeps.
func TestLinkPreviewRateLimitsTheFetchesPerOwner(t *testing.T) {
	p := &fakePreviewer{}
	a, err := New(ownertest.New(), fakeResolver, nil, WithPreviewer(p))
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2030, 1, 1, 12, 0, 0, 0, time.UTC)
	a.previewRate.Now = func() time.Time { return now }
	mux := http.NewServeMux()
	a.Register(mux, func(h http.Handler) http.Handler { return h })
	w := &world{h: mux}

	link := "https://shop.example/p/1"
	for i := range previewBurst {
		if rec := w.do(t, previewCall(alice, link)); rec.Code != http.StatusOK {
			t.Fatalf("request %d = %d, want 200 inside the burst", i, rec.Code)
		}
	}

	rec := w.do(t, previewCall(alice, link))
	if code, _ := errorCode(t, rec); rec.Code != http.StatusTooManyRequests || code != "too_many_requests" {
		t.Fatalf("request beyond the burst = %d %s, want 429", rec.Code, code)
	}
	if rec.Header().Get("Retry-After") == "" {
		t.Error("429 without Retry-After")
	}
	if got := p.calls(); got != previewBurst {
		t.Errorf("fetches = %d, want %d: a refused request must not fetch", got, previewBurst)
	}

	// A bad link is refused before it costs a token, and another owner has
	// a budget of their own.
	if rec := w.do(t, previewCall(alice, "ftp://shop.example/p/1")); rec.Code != http.StatusBadRequest {
		t.Errorf("bad link while limited = %d, want 400", rec.Code)
	}
	if rec := w.do(t, previewCall(mallory, link)); rec.Code != http.StatusOK {
		t.Errorf("another owner = %d, want 200", rec.Code)
	}

	// One token comes back after previewPer/previewBurst.
	now = now.Add(previewPer / previewBurst)
	if rec := w.do(t, previewCall(alice, link)); rec.Code != http.StatusOK {
		t.Errorf("after the wait = %d, want 200", rec.Code)
	}
	if rec := w.do(t, previewCall(alice, link)); rec.Code != http.StatusTooManyRequests {
		t.Errorf("second request after one token = %d, want 429", rec.Code)
	}
}

func TestLinkPreviewReleasesItsSlotOnAFailure(t *testing.T) {
	p := &fakePreviewer{err: errors.New("boom")}
	w := previewWorld(t, p, nil)
	for i := range previewsPerOwner + 3 {
		rec := w.do(t, previewCall(alice, "https://shop.example/p/"+strconv.Itoa(i)))
		if rec.Code != http.StatusOK {
			t.Fatalf("request %d = %d, want 200: a failed fetch kept its slot", i, rec.Code)
		}
	}
}

func TestLinkPreviewStopsWhenTheRequestIsCancelled(t *testing.T) {
	p := &fakePreviewer{block: make(chan struct{}), entered: make(chan struct{}, 1)}
	w := previewWorld(t, p, nil)

	ctx, cancel := context.WithCancel(t.Context())
	req := httptest.NewRequestWithContext(ctx, "POST", Prefix+"/link-preview",
		strings.NewReader(`{"url":"https://shop.example/p/1"}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set(ownerHeader, strconv.Itoa(alice))
	rec := httptest.NewRecorder()
	done := make(chan struct{})
	go func() {
		defer close(done)
		w.h.ServeHTTP(rec, req)
	}()
	<-p.entered
	cancel()
	<-done
	if got := decodeBody[dto.LinkPreview](t, rec); got.Fetched {
		t.Errorf("preview = %+v after cancel", got)
	}
}

// The slots type on its own: a release is safe to repeat.
func TestSlotsReleaseOnce(t *testing.T) {
	var s slots
	release, ok := s.acquire(1)
	if !ok {
		t.Fatal("first acquire refused")
	}
	release()
	release()
	if s.total != 0 || len(s.perOwner) != 0 {
		t.Errorf("after a double release: total %d, owners %v", s.total, s.perOwner)
	}
}
