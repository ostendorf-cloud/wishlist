// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

package owner

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/ostendorf-cloud/wishlist/internal/webapp/owner/dto"
	"github.com/ostendorf-cloud/wishlist/internal/webapp/owner/ownertest"
)

// fakeTokenLimit is the limit of the fake. The real number lives in
// internal/mcp, which this package must not import.
const fakeTokenLimit = 3

// fakeTokens keeps the live tokens of every owner and refuses a mint over the
// limit, like the real service, and records who asked.
type fakeTokens struct {
	mu      sync.Mutex
	live    map[int64][]TokenInfo
	next    int64
	minted  []int64
	lastTTL time.Duration
	now     time.Time
}

func newFakeTokens(now time.Time) *fakeTokens {
	return &fakeTokens{live: map[int64][]TokenInfo{}, now: now}
}

func (f *fakeTokens) Mint(_ context.Context, ownerID int64, name, scope string, ttl time.Duration) (string, TokenInfo, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if len(f.live[ownerID]) >= fakeTokenLimit {
		return "", TokenInfo{}, ErrTokenLimit
	}
	f.next++
	info := TokenInfo{ID: f.next, Name: name, Scope: scope, CreatedAt: f.now, ExpiresAt: f.now.Add(ttl)}
	f.live[ownerID] = append(f.live[ownerID], info)
	f.minted = append(f.minted, ownerID)
	f.lastTTL = ttl
	return "secret-for-test", info, nil
}

func (f *fakeTokens) List(_ context.Context, ownerID int64) ([]TokenInfo, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]TokenInfo(nil), f.live[ownerID]...), nil
}

func (f *fakeTokens) Revoke(_ context.Context, ownerID, tokenID int64) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	for i, t := range f.live[ownerID] {
		if t.ID == tokenID {
			f.live[ownerID] = append(f.live[ownerID][:i], f.live[ownerID][i+1:]...)
			return nil
		}
	}
	return ErrNoToken
}

func tokenWorld(t *testing.T, tokens Tokens) http.Handler {
	t.Helper()
	a, err := New(ownertest.New(), fakeResolver, nil, WithTokens(tokens))
	if err != nil {
		t.Fatal(err)
	}
	a.now = func() time.Time { return time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC) }
	mux := http.NewServeMux()
	a.Register(mux, func(h http.Handler) http.Handler { return h })
	return mux
}

// tokenDo calls the token routes. suffix is "" for the collection and "/<id>"
// for one token.
func tokenDo(t *testing.T, h http.Handler, method, suffix, body string, ownerID int) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), method, Prefix+"/mcp-tokens"+suffix, strings.NewReader(body))
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	req.Header.Set(ownerHeader, strconv.Itoa(ownerID))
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
			h := tokenWorld(t, tokens)

			rec := tokenDo(t, h, http.MethodPost, "", tc.body, 1)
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
			if got.Secret == "" || got.Token.ID == 0 || tokens.lastTTL != tc.wantTTL {
				t.Errorf("secret empty = %v, id = %d, ttl = %v, want a secret, an id and %v", got.Secret == "", got.Token.ID, tokens.lastTTL, tc.wantTTL)
			}
			if rec.Header().Get("Cache-Control") != "no-store" {
				t.Errorf("Cache-Control = %q, want no-store on a secret", rec.Header().Get("Cache-Control"))
			}
		})
	}
}

// The list never carries a secret, an owner sees only their own tokens, and a
// revoke names one token of the caller.
func TestListingAndRevokingMCPTokens(t *testing.T) {
	t.Parallel()

	tokens := newFakeTokens(time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC))
	h := tokenWorld(t, tokens)

	rec := tokenDo(t, h, http.MethodGet, "", "", 1)
	if got := decodeBody[dto.MCPTokenList](t, rec); rec.Code != 200 || got.Tokens == nil || len(got.Tokens) != 0 {
		t.Fatalf("before a mint: %d %s, want 200 with an empty list", rec.Code, rec.Body)
	}
	if rec := tokenDo(t, h, http.MethodDelete, "/1", "", 1); rec.Code != 404 {
		t.Errorf("revoke without a token = %d, want 404", rec.Code)
	}
	first := decodeBody[dto.MCPTokenCreated](t, tokenDo(t, h, http.MethodPost, "", `{"name":"laptop","scope":"write"}`, 1)).Token
	second := decodeBody[dto.MCPTokenCreated](t, tokenDo(t, h, http.MethodPost, "", `{"name":"phone","scope":"read"}`, 1)).Token

	rec = tokenDo(t, h, http.MethodGet, "", "", 1)
	got := decodeBody[dto.MCPTokenList](t, rec).Tokens
	if len(got) != 2 || got[0].ID != first.ID || got[0].Name != "laptop" || got[0].Scope != "write" || got[0].Expired || got[1].ID != second.ID {
		t.Errorf("list = %+v, want both tokens, the first one the laptop", got)
	}
	if strings.Contains(rec.Body.String(), "secret") {
		t.Errorf("list body %s names a secret", rec.Body)
	}
	if got := decodeBody[dto.MCPTokenList](t, tokenDo(t, h, http.MethodGet, "", "", 2)).Tokens; len(got) != 0 {
		t.Error("owner 2 sees the tokens of owner 1")
	}

	if rec := tokenDo(t, h, http.MethodDelete, "/"+strconv.FormatInt(first.ID, 10), "", 2); rec.Code != 404 {
		t.Errorf("owner 2 revoking = %d, want 404, nothing of owner 1 is theirs", rec.Code)
	}
	if rec := tokenDo(t, h, http.MethodDelete, "/"+strconv.FormatInt(first.ID, 10), "", 1); rec.Code != 204 {
		t.Errorf("revoke = %d, want 204", rec.Code)
	}
	if rec := tokenDo(t, h, http.MethodDelete, "/"+strconv.FormatInt(first.ID, 10), "", 1); rec.Code != 404 {
		t.Errorf("revoke twice = %d, want 404", rec.Code)
	}
	if rec := tokenDo(t, h, http.MethodDelete, "/abc", "", 1); rec.Code != 404 {
		t.Errorf("revoke a malformed id = %d, want 404", rec.Code)
	}
	got = decodeBody[dto.MCPTokenList](t, tokenDo(t, h, http.MethodGet, "", "", 1)).Tokens
	if len(got) != 1 || got[0].ID != second.ID {
		t.Errorf("list after the revoke = %+v, want only the phone", got)
	}
}

// A mint over the limit is a 409 with the stable reason, mints nothing, and a
// revoke frees a slot.
func TestTheTokenLimitIsAConflictAndARevokeFreesASlot(t *testing.T) {
	t.Parallel()

	tokens := newFakeTokens(time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC))
	h := tokenWorld(t, tokens)
	const body = `{"name":"c","scope":"read"}`

	var last dto.MCPToken
	for i := range fakeTokenLimit {
		rec := tokenDo(t, h, http.MethodPost, "", body, 1)
		if rec.Code != 201 {
			t.Fatalf("mint %d = %d %s, want 201", i+1, rec.Code, rec.Body)
		}
		last = decodeBody[dto.MCPTokenCreated](t, rec).Token
	}
	rec := tokenDo(t, h, http.MethodPost, "", body, 1)
	code, details := errorCode(t, rec)
	if rec.Code != 409 || code != "conflict" || details["reason"] != "token_limit" {
		t.Fatalf("over the limit = %d %s %v, want 409 conflict token_limit", rec.Code, code, details)
	}
	if strings.Contains(rec.Body.String(), "secret") {
		t.Errorf("the refusal body %s names a secret", rec.Body)
	}
	if got := len(tokens.minted); got != fakeTokenLimit {
		t.Errorf("minted = %d, want %d: the refused mint created a token", got, fakeTokenLimit)
	}
	// Another owner has a limit of their own.
	if rec := tokenDo(t, h, http.MethodPost, "", body, 2); rec.Code != 201 {
		t.Errorf("owner 2 mint = %d, want 201", rec.Code)
	}

	if rec := tokenDo(t, h, http.MethodDelete, "/"+strconv.FormatInt(last.ID, 10), "", 1); rec.Code != 204 {
		t.Fatalf("revoke = %d", rec.Code)
	}
	if rec := tokenDo(t, h, http.MethodPost, "", body, 1); rec.Code != 201 {
		t.Errorf("mint after a revoke = %d, want 201", rec.Code)
	}
}

func TestAnExpiredTokenIsShownAsExpired(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	tokens := newFakeTokens(now.Add(-48 * time.Hour))
	tokens.live[1] = []TokenInfo{{ID: 1, Name: "old", Scope: "read", CreatedAt: now.Add(-48 * time.Hour), ExpiresAt: now.Add(-time.Hour)}}
	h := tokenWorld(t, tokens)

	got := decodeBody[dto.MCPTokenList](t, tokenDo(t, h, http.MethodGet, "", "", 1)).Tokens
	if len(got) != 1 || !got[0].Expired {
		t.Errorf("list = %+v, want one expired token", got)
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
	for _, c := range []struct{ method, suffix, body string }{
		{http.MethodGet, "", ""}, {http.MethodPost, "", `{"name":"x","scope":"read"}`}, {http.MethodDelete, "/1", ""},
	} {
		if rec := tokenDo(t, mux, c.method, c.suffix, c.body, 1); rec.Code != 404 {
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
