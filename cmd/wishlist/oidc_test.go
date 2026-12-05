// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

package main

// The OIDC sign in, end to end through the real public handler against a fake
// provider answered in process. The identities live in fakeBackend, so these
// run everywhere. The SQL behind them is proven in internal/store.

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/ostendorf-cloud/govue/oidc"

	"github.com/ostendorf-cloud/wishlist/internal/auth"
	"github.com/ostendorf-cloud/wishlist/internal/config"
)

const (
	idpIssuer   = "https://idp.example.test/realms/apps"
	idpClientID = "wishlist"
	idpSiteURL  = "https://wishlist.example.test"
	idpLogout   = idpIssuer + "/protocol/openid-connect/logout"
)

// idp is a fake provider. The test sets who the next token names.
type idp struct {
	t   *testing.T
	key *ecdsa.PrivateKey
	now func() time.Time

	mu       sync.Mutex
	nonce    string
	subject  string
	username string
	email    string
}

func newIDP(t *testing.T, now func() time.Time) *idp {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	return &idp{t: t, key: key, now: now}
}

// as sets the identity of the next token.
func (p *idp) as(subject, username, email string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.subject, p.username, p.email = subject, username, email
}

func (p *idp) client() *http.Client {
	return &http.Client{Transport: idpTransport{p.handler()}}
}

type idpTransport struct{ h http.Handler }

func (t idpTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	rec := httptest.NewRecorder()
	t.h.ServeHTTP(rec, r)
	resp := rec.Result()
	resp.Request = r
	return resp, nil
}

func (p *idp) handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /realms/apps/.well-known/openid-configuration", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, map[string]string{
			"issuer":                 idpIssuer,
			"authorization_endpoint": idpIssuer + "/protocol/openid-connect/auth",
			"token_endpoint":         idpIssuer + "/protocol/openid-connect/token",
			"jwks_uri":               idpIssuer + "/protocol/openid-connect/certs",
			"end_session_endpoint":   idpLogout,
		})
	})
	mux.HandleFunc("GET /realms/apps/protocol/openid-connect/certs", func(w http.ResponseWriter, _ *http.Request) {
		point, err := p.key.PublicKey.Bytes()
		if err != nil {
			p.t.Error(err)
			return
		}
		writeJSON(w, map[string]any{"keys": []map[string]string{{
			"kid": "k1", "kty": "EC", "use": "sig", "crv": "P-256",
			"x": base64.RawURLEncoding.EncodeToString(point[1:33]),
			"y": base64.RawURLEncoding.EncodeToString(point[33:]),
		}}})
	})
	mux.HandleFunc("POST /realms/apps/protocol/openid-connect/token", func(w http.ResponseWriter, _ *http.Request) {
		p.mu.Lock()
		defer p.mu.Unlock()
		now := p.now()
		writeJSON(w, map[string]string{"id_token": p.sign(map[string]any{
			"iss":                idpIssuer,
			"sub":                p.subject,
			"aud":                idpClientID,
			"azp":                idpClientID,
			"exp":                now.Add(5 * time.Minute).Unix(),
			"iat":                now.Unix(),
			"nonce":              p.nonce,
			"preferred_username": p.username,
			"email":              p.email,
		})})
	})
	return mux
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v)
}

func (p *idp) sign(claims map[string]any) string {
	enc := func(v any) string {
		raw, err := json.Marshal(v)
		if err != nil {
			p.t.Fatal(err)
		}
		return base64.RawURLEncoding.EncodeToString(raw)
	}
	signing := enc(map[string]string{"alg": "ES256", "typ": "JWT", "kid": "k1"}) + "." + enc(claims)
	digest := sha256.Sum256([]byte(signing))
	r, s, err := ecdsa.Sign(rand.Reader, p.key, digest[:])
	if err != nil {
		p.t.Fatal(err)
	}
	sig := make([]byte, 64)
	r.FillBytes(sig[:32])
	s.FillBytes(sig[32:])
	return signing + "." + base64.RawURLEncoding.EncodeToString(sig)
}

// oidcRig is a rig with the provider turned on.
type oidcRig struct {
	rig
	idp     *idp
	backend *fakeBackend
}

func newOIDCRig(t *testing.T, open bool) oidcRig {
	t.Helper()
	backend := newFakeBackend()
	cfg := config.Config{
		RegistrationOpen: open,
		AllowPlainHTTP:   true,
		Operator:         testOperator,
		SiteURL:          idpSiteURL,
		OIDC:             config.OIDC{Issuer: idpIssuer, ClientID: idpClientID, ClientSecret: "not-a-real-secret"},
	}
	var p *idp
	r := newRigWith(t, backend, cfg, func(a *auth.Config) {
		p = newIDP(t, a.Now)
		// The wiring in main builds the provider from the config. The test
		// swaps it for one that talks to the fake and runs on the rig's clock.
		provider, err := oidc.New(oidc.Config{
			Issuer:       idpIssuer,
			ClientID:     idpClientID,
			ClientSecret: "not-a-real-secret",
			RedirectURL:  idpSiteURL + auth.Prefix + "/oidc/callback",
			HTTPClient:   p.client(),
			Now:          a.Now,
		})
		if err != nil {
			t.Fatal(err)
		}
		a.OIDC.Provider = provider
	})
	return oidcRig{rig: r, idp: p, backend: backend}
}

// oidcLogin walks a browser through the provider as the identity the fake
// holds, and returns the answer of the callback. path starts the flow.
func (r oidcRig) oidcLogin(b *browser, start *httptest.ResponseRecorder) *httptest.ResponseRecorder {
	b.t.Helper()
	if start.Code != http.StatusSeeOther {
		b.t.Fatalf("the start answered %d, want a redirect to the provider", start.Code)
	}
	target, err := url.Parse(start.Header().Get("Location"))
	if err != nil || !strings.HasPrefix(target.String(), idpIssuer+"/protocol/openid-connect/auth") {
		b.t.Fatalf("the start redirects to %q", start.Header().Get("Location"))
	}
	return r.callback(b, target.Query().Get("state"), target.Query().Get("nonce"))
}

func (r oidcRig) callback(b *browser, state, nonce string) *httptest.ResponseRecorder {
	b.t.Helper()
	r.idp.mu.Lock()
	r.idp.nonce = nonce
	r.idp.mu.Unlock()
	return b.do(http.MethodGet, auth.Prefix+"/oidc/callback?code=c1&state="+url.QueryEscape(state), nil, "")
}

// signIn is the whole sign in as one identity.
func (r oidcRig) signIn(b *browser, subject, username, email string) *httptest.ResponseRecorder {
	b.t.Helper()
	r.idp.as(subject, username, email)
	return r.oidcLogin(b, b.do(http.MethodGet, auth.Prefix+"/oidc/login", nil, ""))
}

// link walks a signed in browser through the provider to link an identity.
func (r oidcRig) link(b *browser, subject string) *httptest.ResponseRecorder {
	b.t.Helper()
	r.idp.as(subject, "linked-name", "linked@example.invalid")
	rec := b.do(http.MethodPost, auth.Prefix+"/oidc/link", nil, b.token())
	if rec.Code != http.StatusOK {
		b.t.Fatalf("link start = %d %s", rec.Code, rec.Body)
	}
	var out struct {
		Redirect string `json:"redirect"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		b.t.Fatal(err)
	}
	target, err := url.Parse(out.Redirect)
	if err != nil {
		b.t.Fatal(err)
	}
	return r.callback(b, target.Query().Get("state"), target.Query().Get("nonce"))
}

func (b *browser) listsBody() string {
	b.t.Helper()
	rec := b.do(http.MethodGet, "/api/v1/owner/lists", nil, "")
	if rec.Code != http.StatusOK {
		b.t.Fatalf("GET lists = %d", rec.Code)
	}
	return rec.Body.String()
}

func (b *browser) createList(title string) {
	b.t.Helper()
	if rec := b.do(http.MethodPost, "/api/v1/owner/lists", map[string]any{"title": title}, b.token()); rec.Code != http.StatusCreated {
		b.t.Fatalf("create list = %d %s", rec.Code, rec.Body)
	}
}

func location(rec *httptest.ResponseRecorder) string { return rec.Header().Get("Location") }

func TestNoProviderMeansNoOIDCRoutes(t *testing.T) {
	t.Parallel()
	r := newRig(t, newFakeBackend(), true, nil)
	b := newBrowser(t, r.h)
	if b.info().OIDCEnabled {
		t.Error("oidc_enabled is true without a provider")
	}
	for _, path := range []string{"/oidc/login", "/oidc/callback"} {
		if rec := b.do(http.MethodGet, auth.Prefix+path, nil, ""); rec.Code == http.StatusSeeOther || rec.Code == http.StatusFound {
			t.Errorf("GET %s redirected without a provider", path)
		}
	}
}

func TestOIDCSignInStartsTheSessionOfAnOwner(t *testing.T) {
	t.Parallel()
	r := newOIDCRig(t, true)
	b := newBrowser(t, r.h)
	if !b.info().OIDCEnabled {
		t.Fatal("oidc_enabled is false with a provider")
	}
	rec := r.signIn(b, "sub-1", "simon", "simon@example.invalid")
	if rec.Code != http.StatusSeeOther || location(rec) != "/lists" {
		t.Fatalf("callback = %d to %q, want a redirect to /lists", rec.Code, location(rec))
	}
	info := b.info()
	if !info.SignedIn || !info.ViaOIDC || info.CSRFToken == "" {
		t.Fatalf("session = %+v, want a signed in OIDC session with a token", info)
	}
	b.createList("Birthday")
	if !strings.Contains(b.listsBody(), "Birthday") {
		t.Error("the owner API does not serve the owner of the OIDC session")
	}
}

func TestARenameAtTheProviderCreatesNoSecondOwner(t *testing.T) {
	t.Parallel()
	r := newOIDCRig(t, true)
	b := newBrowser(t, r.h)
	r.signIn(b, "sub-1", "old-name", "old@example.invalid")
	b.createList("Birthday")
	b.do(http.MethodPost, auth.Prefix+"/oidc/logout", nil, b.token())

	r.signIn(b, "sub-1", "new-name", "new@example.invalid")
	if !strings.Contains(b.listsBody(), "Birthday") {
		t.Error("the same subject under a new name is another owner")
	}
}

func TestAnOwnerWithTheSameEmailAddressIsNotMerged(t *testing.T) {
	t.Parallel()
	r := newOIDCRig(t, true)
	own := newBrowser(t, r.h)
	r.register(t, own, testLogin)
	own.createList("Secret list of the own account")

	other := newBrowser(t, r.h)
	if rec := r.signIn(other, "sub-9", "alice", testLogin); location(rec) != "/lists" {
		t.Fatalf("callback to %q", location(rec))
	}
	if strings.Contains(other.listsBody(), "Secret list") {
		t.Fatal("an identity with the email address of an own account got that account")
	}
}

func TestAnUnknownIdentityNeedsOpenRegistration(t *testing.T) {
	t.Parallel()
	r := newOIDCRig(t, false)
	b := newBrowser(t, r.h)
	rec := r.signIn(b, "sub-1", "simon", "simon@example.invalid")
	if rec.Code != http.StatusSeeOther || location(rec) != "/login?error=oidc" {
		t.Fatalf("callback = %d to %q, want the one failure redirect", rec.Code, location(rec))
	}
	if b.info().SignedIn {
		t.Error("a refused identity got a session")
	}
}

func TestALinkedIdentitySignsInAsTheOwnAccount(t *testing.T) {
	t.Parallel()
	r2 := newOIDCRig(t, true)
	own := newBrowser(t, r2.h)
	r2.register(t, own, testLogin)
	own.createList("Birthday")

	if rec := r2.link(own, "sub-1"); location(rec) != "/lists?oidc=linked" {
		t.Fatalf("link callback to %q, want the linked marker", location(rec))
	}
	if !own.info().SignedIn || own.info().ViaOIDC {
		t.Error("a link changed the session it ran in")
	}

	again := newBrowser(t, r2.h)
	if rec := r2.signIn(again, "sub-1", "whoever", "who@example.invalid"); location(rec) != "/lists" {
		t.Fatalf("callback to %q", location(rec))
	}
	if !strings.Contains(again.listsBody(), "Birthday") {
		t.Error("the linked identity does not reach the own account")
	}
}

func TestAnIdentityOfAnotherOwnerCannotBeLinked(t *testing.T) {
	t.Parallel()
	r := newOIDCRig(t, true)
	first := newBrowser(t, r.h)
	r.signIn(first, "sub-1", "first", "first@example.invalid")
	first.createList("Of the first")

	second := newBrowser(t, r.h)
	r.register(t, second, testLogin)
	if rec := r.link(second, "sub-1"); location(rec) != "/lists?oidc=link-failed" {
		t.Fatalf("link callback to %q, want the failure marker", location(rec))
	}
	again := newBrowser(t, r.h)
	r.signIn(again, "sub-1", "first", "first@example.invalid")
	if !strings.Contains(again.listsBody(), "Of the first") {
		t.Error("the identity moved to another owner")
	}
}

func TestStartingALinkNeedsASessionAndTheToken(t *testing.T) {
	t.Parallel()
	r := newOIDCRig(t, true)
	anon := newBrowser(t, r.h)
	if rec := anon.do(http.MethodPost, auth.Prefix+"/oidc/link", nil, ""); rec.Code != http.StatusUnauthorized {
		t.Errorf("link without a session = %d, want 401", rec.Code)
	}
	own := newBrowser(t, r.h)
	r.register(t, own, testLogin)
	if rec := own.do(http.MethodPost, auth.Prefix+"/oidc/link", nil, ""); rec.Code != http.StatusForbidden {
		t.Errorf("link without the CSRF token = %d, want 403", rec.Code)
	}
}

func TestARequestCannotMakeASignInALink(t *testing.T) {
	t.Parallel()
	r := newOIDCRig(t, true)
	own := newBrowser(t, r.h)
	r.register(t, own, testLogin)
	own.createList("Of the own account")

	// A signed in browser starts a plain sign in and asks for the link marker.
	r.idp.as("sub-evil", "evil", "evil@example.invalid")
	start := own.do(http.MethodGet, auth.Prefix+"/oidc/login?next="+url.QueryEscape("/lists?oidc=linked"), nil, "")
	if rec := r.oidcLogin(own, start); location(rec) != "/lists" {
		t.Fatalf("callback to %q, want a plain sign in", location(rec))
	}
	// It signed in as a new owner and linked nothing to the own account.
	if strings.Contains(own.listsBody(), "Of the own account") {
		t.Error("the sign in was handled as a link and joined the own account")
	}
}

func TestLogoutOfAnOIDCSessionAnswersTheProviderURL(t *testing.T) {
	t.Parallel()
	r := newOIDCRig(t, true)
	b := newBrowser(t, r.h)
	r.signIn(b, "sub-1", "simon", "simon@example.invalid")
	rec := b.do(http.MethodPost, auth.Prefix+"/oidc/logout", nil, b.token())
	var out struct {
		Redirect string `json:"redirect"`
	}
	if rec.Code != http.StatusOK || json.Unmarshal(rec.Body.Bytes(), &out) != nil {
		t.Fatalf("logout = %d %s", rec.Code, rec.Body)
	}
	if !strings.HasPrefix(out.Redirect, idpLogout) || !strings.Contains(out.Redirect, "id_token_hint=") {
		t.Errorf("redirect = %q, want the end session URL of the provider", out.Redirect)
	}
	if b.info().SignedIn {
		t.Error("the session survived the logout")
	}
}

func TestLogoutOfAnOwnSessionHasNoProviderURL(t *testing.T) {
	t.Parallel()
	r := newOIDCRig(t, true)
	b := newBrowser(t, r.h)
	r.register(t, b, testLogin)
	rec := b.do(http.MethodPost, auth.Prefix+"/oidc/logout", nil, b.token())
	var out struct {
		Redirect string `json:"redirect"`
	}
	if rec.Code != http.StatusOK || json.Unmarshal(rec.Body.Bytes(), &out) != nil || out.Redirect != "" {
		t.Fatalf("logout = %d %s, want an empty redirect", rec.Code, rec.Body)
	}
}

func TestAFailedProviderAnswerIsOneRedirect(t *testing.T) {
	t.Parallel()
	r := newOIDCRig(t, true)
	b := newBrowser(t, r.h)
	// No login cookie: a callback nobody started.
	rec := b.do(http.MethodGet, auth.Prefix+"/oidc/callback?code=c1&state=forged", nil, "")
	if rec.Code != http.StatusSeeOther || location(rec) != "/login?error=oidc" {
		t.Fatalf("callback = %d to %q, want the failure redirect", rec.Code, location(rec))
	}
	if b.info().SignedIn {
		t.Error("a forged callback got a session")
	}
}
