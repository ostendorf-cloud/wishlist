// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

package owner

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/ostendorf-cloud/wishlist/internal/webapp/owner/dto"
	"github.com/ostendorf-cloud/wishlist/internal/webapp/owner/ownertest"
)

// fakeTokens keeps one token per owner, like the real store, and records who
// asked.
type fakeTokens struct {
	mu      sync.Mutex
	live    map[int64]TokenInfo
	minted  []int64
	lastTTL time.Duration
	now     time.Time
}

func newFakeTokens(now time.Time) *fakeTokens {
	return &fakeTokens{live: map[int64]TokenInfo{}, now: now}
}

func (f *fakeTokens) Mint(_ context.Context, ownerID int64, name, scope string, ttl time.Duration) (string, TokenInfo, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	info := TokenInfo{Name: name, Scope: scope, CreatedAt: f.now, ExpiresAt: f.now.Add(ttl)}
	f.live[ownerID] = info
	f.minted = append(f.minted, ownerID)
	f.lastTTL = ttl
	return "secret-for-test", info, nil
}

func (f *fakeTokens) Current(_ context.Context, ownerID int64) (TokenInfo, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	info, ok := f.live[ownerID]
	if !ok {
		return TokenInfo{}, ErrNoToken
	}
	return info, nil
}

func (f *fakeTokens) Revoke(_ context.Context, ownerID int64) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if _, ok := f.live[ownerID]; !ok {
		return ErrNoToken
	}
	delete(f.live, ownerID)
	return nil
}

func tokenWorld(t *testing.T, tokens Tokens) (http.Handler, *API) {
	t.Helper()
	a, err := New(ownertest.New(), fakeResolver, nil, WithTokens(tokens))
	if err != nil {
		t.Fatal(err)
	}
	a.now = func() time.Time { return time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC) }
	mux := http.NewServeMux()
	a.Register(mux, func(h http.Handler) http.Handler { return h })
	return mux, a
}

func tokenDo(t *testing.T, h http.Handler, method, body string, ownerID int) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), method, Prefix+"/mcp-token", strings.NewReader(body))
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	req.Header.Set(ownerHeader, string(rune('0'+ownerID)))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestMintingAnMCPToken(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name       string
		body       string
		wantStatus int
		wantField  string
		wantTTL    time.Duration
	}{
		{name: "read token with the default lifetime", body: `{"name":"laptop","scope":"read"}`, wantStatus: 201, wantTTL: 90 * 24 * time.Hour},
		{name: "write token with a lifetime", body: `{"name":"laptop","scope":"write","expires_in_days":30}`, wantStatus: 201, wantTTL: 30 * 24 * time.Hour},
		{name: "no name", body: `{"scope":"read"}`, wantStatus: 400, wantField: "name"},
		{name: "name too long", body: `{"name":"` + strings.Repeat("x", 101) + `","scope":"read"}`, wantStatus: 400, wantField: "name"},
		{name: "no scope", body: `{"name":"x"}`, wantStatus: 400, wantField: "scope"},
		{name: "unknown scope", body: `{"name":"x","scope":"admin"}`, wantStatus: 400, wantField: "scope"},
		{name: "lifetime of zero days", body: `{"name":"x","scope":"read","expires_in_days":0}`, wantStatus: 400, wantField: "expires_in_days"},
		{name: "lifetime over a year", body: `{"name":"x","scope":"read","expires_in_days":366}`, wantStatus: 400, wantField: "expires_in_days"},
		{name: "owner id in the body is refused", body: `{"name":"x","scope":"read","owner_id":2}`, wantStatus: 400},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			tokens := newFakeTokens(time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC))
			h, _ := tokenWorld(t, tokens)

			rec := tokenDo(t, h, http.MethodPost, tc.body, 1)
			if rec.Code != tc.wantStatus {
				t.Fatalf("status = %d, want %d: %s", rec.Code, tc.wantStatus, rec.Body)
			}
			if tc.wantStatus != 201 {
				if len(tokens.minted) != 0 {
					t.Errorf("a refused request minted a token")
				}
				if tc.wantField != "" {
					if _, details := errorCode(t, rec); details[tc.wantField] == nil {
						t.Errorf("details = %v, want a problem under %q", details, tc.wantField)
					}
				}
				return
			}
			got := decodeBody[dto.MCPTokenCreated](t, rec)
			if got.Secret == "" || tokens.lastTTL != tc.wantTTL {
				t.Errorf("secret empty = %v, ttl = %v, want a secret and %v", got.Secret == "", tokens.lastTTL, tc.wantTTL)
			}
			if rec.Header().Get("Cache-Control") != "no-store" {
				t.Errorf("Cache-Control = %q, want no-store on a secret", rec.Header().Get("Cache-Control"))
			}
		})
	}
}

// The status route never carries the secret, and a mint by one owner is not
// visible to another.
func TestReadingAndRevokingTheMCPToken(t *testing.T) {
	t.Parallel()

	tokens := newFakeTokens(time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC))
	h, _ := tokenWorld(t, tokens)

	if rec := tokenDo(t, h, http.MethodGet, "", 1); rec.Code != 200 || decodeBody[dto.MCPTokenStatus](t, rec).Token != nil {
		t.Fatalf("before a mint: %d %s, want 200 with a null token", rec.Code, rec.Body)
	}
	if rec := tokenDo(t, h, http.MethodDelete, "", 1); rec.Code != 404 {
		t.Errorf("revoke without a token = %d, want 404", rec.Code)
	}
	if rec := tokenDo(t, h, http.MethodPost, `{"name":"laptop","scope":"write"}`, 1); rec.Code != 201 {
		t.Fatalf("mint = %d", rec.Code)
	}

	rec := tokenDo(t, h, http.MethodGet, "", 1)
	got := decodeBody[dto.MCPTokenStatus](t, rec).Token
	if got == nil || got.Name != "laptop" || got.Scope != "write" || got.Expired {
		t.Errorf("status = %+v, want the live write token", got)
	}
	if strings.Contains(rec.Body.String(), "secret") {
		t.Errorf("status body %s names a secret", rec.Body)
	}
	if rec := tokenDo(t, h, http.MethodGet, "", 2); decodeBody[dto.MCPTokenStatus](t, rec).Token != nil {
		t.Error("owner 2 sees the token of owner 1")
	}

	if rec := tokenDo(t, h, http.MethodDelete, "", 2); rec.Code != 404 {
		t.Errorf("owner 2 revoking = %d, want 404, nothing of owner 1 is theirs", rec.Code)
	}
	if rec := tokenDo(t, h, http.MethodDelete, "", 1); rec.Code != 204 {
		t.Errorf("revoke = %d, want 204", rec.Code)
	}
	if rec := tokenDo(t, h, http.MethodGet, "", 1); decodeBody[dto.MCPTokenStatus](t, rec).Token != nil {
		t.Error("the token is still live after the revoke")
	}
}

func TestAnExpiredTokenIsShownAsExpired(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	tokens := newFakeTokens(now.Add(-48 * time.Hour))
	tokens.live[1] = TokenInfo{Name: "old", Scope: "read", CreatedAt: now.Add(-48 * time.Hour), ExpiresAt: now.Add(-time.Hour)}
	h, _ := tokenWorld(t, tokens)

	got := decodeBody[dto.MCPTokenStatus](t, tokenDo(t, h, http.MethodGet, "", 1)).Token
	if got == nil || !got.Expired {
		t.Errorf("status = %+v, want expired", got)
	}
}

// Without a Tokens backend the routes refuse like a row that does not exist.
func TestTheTokenRoutesAreOffWithoutABackend(t *testing.T) {
	t.Parallel()

	a, err := New(ownertest.New(), fakeResolver, nil)
	if err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	a.Register(mux, func(h http.Handler) http.Handler { return h })
	for _, c := range []struct{ method, body string }{
		{http.MethodGet, ""}, {http.MethodPost, `{"name":"x","scope":"read"}`}, {http.MethodDelete, ""},
	} {
		if rec := tokenDo(t, mux, c.method, c.body, 1); rec.Code != 404 {
			t.Errorf("%s = %d, want 404", c.method, rec.Code)
		}
	}
}

func TestCheckWishReportsFieldCodes(t *testing.T) {
	t.Parallel()

	neg := int64(-1)
	cases := []struct {
		name string
		req  dto.WishRequest
		want map[string]string
	}{
		{"valid", dto.WishRequest{Title: "Book"}, map[string]string{}},
		{"no title", dto.WishRequest{}, map[string]string{"title": "required"}},
		{"javascript link", dto.WishRequest{Title: "x", URL: "javascript:alert(1)"}, map[string]string{"url": "invalid"}},
		{"negative price", dto.WishRequest{Title: "x", PriceCents: &neg}, map[string]string{"price_cents": "invalid"}},
		{"bad currency", dto.WishRequest{Title: "x", Currency: "euro"}, map[string]string{"currency": "invalid"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			in, got := CheckWish(tc.req)
			if len(got) != len(tc.want) {
				t.Fatalf("CheckWish() problems = %v, want %v", got, tc.want)
			}
			for k, v := range tc.want {
				if got[k] != v {
					t.Errorf("problem %q = %q, want %q", k, got[k], v)
				}
			}
			if len(tc.want) == 0 && (in.Currency != "EUR" || in.Quantity != 1) {
				t.Errorf("defaults = %q %d, want EUR 1", in.Currency, in.Quantity)
			}
		})
	}
}
