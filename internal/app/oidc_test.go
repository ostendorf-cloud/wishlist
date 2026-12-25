// SPDX-License-Identifier: Apache-2.0

package app_test

import (
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"maps"
	"math/big"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/ostendorf-cloud/wishlist/internal/api/gen"
	"github.com/ostendorf-cloud/wishlist/internal/config"
)

const oidcClientID = "wishlist"

// fakeProvider is an OpenID Connect provider written by hand. A test decides which claims the ID
// token of a sign-in carries.
type fakeProvider struct {
	t      *testing.T
	server *httptest.Server
	key    *rsa.PrivateKey

	mu    sync.Mutex
	codes map[string]pendingCode
}

type pendingCode struct {
	claims    map[string]any
	challenge string
}

func newFakeProvider(t *testing.T) *fakeProvider {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	p := &fakeProvider{t: t, key: key, codes: map[string]pendingCode{}}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /.well-known/openid-configuration", func(w http.ResponseWriter, _ *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"issuer":                                p.server.URL,
			"authorization_endpoint":                p.server.URL + "/authorize",
			"token_endpoint":                        p.server.URL + "/token",
			"jwks_uri":                              p.server.URL + "/jwks",
			"id_token_signing_alg_values_supported": []string{"RS256"},
		})
	})
	mux.HandleFunc("GET /jwks", func(w http.ResponseWriter, _ *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{"keys": []map[string]string{{
			"kty": "RSA", "alg": "RS256", "use": "sig", "kid": "k1",
			"n": base64.RawURLEncoding.EncodeToString(key.N.Bytes()),
			"e": base64.RawURLEncoding.EncodeToString(big.NewInt(int64(key.E)).Bytes()),
		}}})
	})
	mux.HandleFunc("POST /token", p.token)
	p.server = httptest.NewServer(mux)
	t.Cleanup(p.server.Close)
	return p
}

// token trades a code for an ID token, after the PKCE check.
func (p *fakeProvider) token(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	p.mu.Lock()
	pending, ok := p.codes[r.PostForm.Get("code")]
	delete(p.codes, r.PostForm.Get("code"))
	p.mu.Unlock()
	sum := sha256.Sum256([]byte(r.PostForm.Get("code_verifier")))
	if !ok || base64.RawURLEncoding.EncodeToString(sum[:]) != pending.challenge || r.PostForm.Get("redirect_uri") != oidcRedirect {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"error":"invalid_grant"}`))
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{
		"access_token": "access", "token_type": "Bearer", "id_token": p.sign(pending.claims),
	})
}

func (p *fakeProvider) sign(claims map[string]any) string {
	p.t.Helper()
	enc := func(v any) string {
		raw, err := json.Marshal(v)
		if err != nil {
			p.t.Fatal(err)
		}
		return base64.RawURLEncoding.EncodeToString(raw)
	}
	signing := enc(map[string]string{"alg": "RS256", "typ": "JWT", "kid": "k1"}) + "." + enc(claims)
	sum := sha256.Sum256([]byte(signing))
	sig, err := rsa.SignPKCS1v15(rand.Reader, p.key, crypto.SHA256, sum[:])
	if err != nil {
		p.t.Fatal(err)
	}
	return signing + "." + base64.RawURLEncoding.EncodeToString(sig)
}

const oidcRedirect = origin + "/api/auth/oidc/callback"

func withOIDC(p *fakeProvider) option {
	return func(c *config.Config) {
		c.OIDC = config.OIDC{
			Issuer: p.server.URL, ClientID: oidcClientID, ClientSecret: "secret",
			Name: "Test provider", RedirectURL: oidcRedirect,
		}
	}
}

// signIn is what a person's browser does: start at the app, let the provider authenticate, and
// return to the callback. change edits the claims of the ID token and the callback query.
type signIn struct {
	sub      string
	email    string
	verified any
	locale   string
	// claims edits the ID token. query edits the callback parameters.
	claims func(map[string]any)
	query  func(url.Values)
	// before runs after the start and before the callback.
	before func(*client)
}

func (s signIn) run(t *testing.T, p *fakeProvider, c *client) response {
	t.Helper()
	path := "/auth/oidc/login"
	if s.locale != "" {
		path += "?locale=" + s.locale
	}
	start := c.get(path)
	if start.Status != http.StatusSeeOther {
		t.Fatalf("login = %d %s", start.Status, start.Body)
	}
	auth, err := url.Parse(start.Header.Get("Location"))
	if err != nil || !strings.HasPrefix(auth.String(), p.server.URL+"/authorize") {
		t.Fatalf("login sent the browser to %q", start.Header.Get("Location"))
	}
	q := auth.Query()
	if q.Get("code_challenge_method") != "S256" || q.Get("response_type") != "code" || q.Get("client_id") != oidcClientID ||
		q.Get("scope") != "openid email" || q.Get("redirect_uri") != oidcRedirect || q.Get("state") == "" || q.Get("nonce") == "" {
		t.Fatalf("authorization URL = %s", auth)
	}
	claims := map[string]any{
		"iss": p.server.URL, "aud": oidcClientID, "sub": s.sub, "email": s.email, "nonce": q.Get("nonce"),
		"iat": time.Now().Unix(), "exp": time.Now().Add(time.Hour).Unix(),
	}
	if s.verified != nil {
		claims["email_verified"] = s.verified
	}
	if s.claims != nil {
		s.claims(claims)
	}
	code := "code-" + s.sub
	p.mu.Lock()
	p.codes[code] = pendingCode{claims: claims, challenge: q.Get("code_challenge")}
	p.mu.Unlock()

	if s.before != nil {
		s.before(c)
	}
	cb := url.Values{"code": {code}, "state": {q.Get("state")}}
	if s.query != nil {
		s.query(cb)
	}
	return c.get("/auth/oidc/callback?" + cb.Encode())
}

func requireLanding(t *testing.T, res response, want string) {
	t.Helper()
	if res.Status != http.StatusSeeOther || res.Header.Get("Location") != want {
		t.Fatalf("callback = %d to %q, want 303 to %q (%s)", res.Status, res.Header.Get("Location"), want, res.Body)
	}
}

func requireSignedIn(t *testing.T, c *client) gen.Owner {
	t.Helper()
	res := c.get("/me")
	if res.Status != http.StatusOK {
		t.Fatalf("me = %d %s", res.Status, res.Body)
	}
	var o gen.Owner
	res.decode(t, &o)
	return o
}

const failure = origin + "/en-US/login?error=oidc"

func TestOIDCOff(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	c := e.client()
	res := c.get("/auth/oidc")
	if res.Status != http.StatusOK {
		t.Fatalf("settings = %d %s", res.Status, res.Body)
	}
	var settings gen.OidcSettings
	res.decode(t, &settings)
	if settings.Enabled || settings.Name != "" {
		t.Errorf("settings = %+v, want off and no name", settings)
	}
	for _, path := range []string{"/auth/oidc/login", "/auth/oidc/callback?code=x&state=y"} {
		if res := c.get(path); res.Status != http.StatusNotFound || res.code(t) != gen.NotFound {
			t.Errorf("GET %s = %d %s, want 404", path, res.Status, res.Body)
		}
	}
}

func TestOIDCSettings(t *testing.T) {
	t.Parallel()
	p := newFakeProvider(t)
	c := newEnv(t, withOIDC(p)).client()
	var settings gen.OidcSettings
	c.get("/auth/oidc").decode(t, &settings)
	if !settings.Enabled || settings.Name != "Test provider" {
		t.Errorf("settings = %+v", settings)
	}
}

func TestOIDCCreatesAnOwner(t *testing.T) {
	t.Parallel()
	p := newFakeProvider(t)
	e := newEnv(t, withOIDC(p))
	c := e.client()

	res := signIn{sub: "sub-1", email: "Ada@Example.com", verified: true}.run(t, p, c)
	requireLanding(t, res, origin+"/en-US/")
	if ck, ok := c.cookies["wishlist_session"]; !ok || !ck.HttpOnly {
		t.Fatal("the callback set no session cookie")
	}
	if _, ok := c.cookies["wishlist_oidc"]; ok {
		t.Error("the login cookie was not cleared")
	}
	owner := requireSignedIn(t, c)
	if owner.Email != "Ada@Example.com" {
		t.Errorf("email = %q", owner.Email)
	}
	if got := e.counter("wishlist_accounts_created_total"); got != 1 {
		t.Errorf("accounts counter = %v, want 1", got)
	}
	// The owner API cannot tell how the owner came in.
	if res := c.post("/lists", map[string]any{"title": "Birthday"}); res.Status != http.StatusCreated {
		t.Errorf("create list = %d %s", res.Status, res.Body)
	}
	// There is no password to sign in with.
	other := e.client()
	res = other.post("/auth/login", map[string]string{"email": "ada@example.com", "password": password})
	if res.Status != http.StatusUnauthorized || res.code(t) != gen.Unauthenticated {
		t.Errorf("password login = %d %s, want the bad-login problem", res.Status, res.Body)
	}
	if n := e.count("SELECT count(*) FROM owners WHERE password_hash IS NULL"); n != 1 {
		t.Errorf("owners without a password = %d, want 1", n)
	}
}

func TestOIDCSameSubjectIsTheSameOwner(t *testing.T) {
	t.Parallel()
	p := newFakeProvider(t)
	e := newEnv(t, withOIDC(p))
	first := e.client()
	requireLanding(t, signIn{sub: "sub-1", email: "ada@example.com", verified: true}.run(t, p, first), origin+"/en-US/")
	want := requireSignedIn(t, first)

	// The address changed at the provider, and is not even verified: the subject decides.
	second := e.client()
	requireLanding(t, signIn{sub: "sub-1", email: "ada@new.example.com"}.run(t, p, second), origin+"/en-US/")
	if got := requireSignedIn(t, second); got.Id != want.Id || got.Email != want.Email {
		t.Errorf("owner = %+v, want %+v", got, want)
	}
	if n := e.count("SELECT count(*) FROM owners"); n != 1 {
		t.Errorf("owners = %d, want 1", n)
	}
}

// A password sign-up does not prove that the person owns the address. When the real owner of the
// address signs in through the provider, the account is theirs alone: whoever signed up with the
// address first loses the password, the sessions, a pending second factor and the API tokens.
func TestOIDCLinkMakesTheProviderTheOnlyWayIn(t *testing.T) {
	t.Parallel()
	p := newFakeProvider(t)
	e := newEnv(t, withOIDC(p))

	attacker := e.client()
	owner := attacker.signup("ada@example.com")
	list := attacker.createList("Birthday")
	token := attacker.createToken("laptop", "write")
	if res := attacker.post("/me/totp/setup", nil); res.Status != http.StatusOK {
		t.Fatalf("setup = %d %s", res.Status, res.Body)
	}

	c := e.client()
	requireLanding(t, signIn{sub: "sub-1", email: "ADA@example.com", verified: true}.run(t, p, c), origin+"/en-US/")
	if got := requireSignedIn(t, c); got.Id != owner.Id || got.HasPassword {
		t.Errorf("owner = %+v, want the existing %v without a password", got, owner.Id)
	}
	if res := c.get("/lists/" + list.Id.String()); res.Status != http.StatusOK {
		t.Errorf("the list after the link = %d, want the owner to keep it", res.Status)
	}
	if n := e.count("SELECT count(*) FROM owners"); n != 1 {
		t.Errorf("owners = %d, want 1", n)
	}
	if n := e.count("SELECT count(*) FROM owner_identities WHERE owner_id = $1", owner.Id); n != 1 {
		t.Errorf("identities = %d, want 1", n)
	}

	if res := attacker.get("/me"); res.Status != http.StatusUnauthorized {
		t.Errorf("the old session = %d, want 401", res.Status)
	}
	res := e.client().post("/auth/login", map[string]string{"email": "ada@example.com", "password": password})
	if res.Status != http.StatusUnauthorized || res.code(t) != gen.Unauthenticated {
		t.Errorf("password login = %d %s, want the bad-login problem", res.Status, res.Body)
	}
	if n := e.count("SELECT count(*) FROM owner_totp"); n != 0 {
		t.Errorf("second factors = %d, want 0", n)
	}
	if n := e.count("SELECT count(*) FROM api_tokens WHERE owner_id = $1 AND revoked_at IS NULL", owner.Id); n != 0 {
		t.Errorf("active API tokens = %d, want 0 (token %v)", n, token.Id)
	}
}

func TestOIDCNeedsAVerifiedEmail(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name     string
		verified any
		existing bool
	}{
		{"link, flag false", false, true},
		{"link, flag missing", nil, true},
		{"link, flag as the wrong text", "yes", true},
		{"create, flag false", false, false},
		{"create, flag missing", nil, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			p := newFakeProvider(t)
			e := newEnv(t, withOIDC(p))
			owners := 0
			if tt.existing {
				e.client().signup("ada@example.com")
				owners = 1
			}
			c := e.client()
			requireLanding(t, signIn{sub: "sub-1", email: "ada@example.com", verified: tt.verified}.run(t, p, c), failure)
			if _, ok := c.cookies["wishlist_session"]; ok {
				t.Error("a session was started")
			}
			if res := c.get("/me"); res.Status != http.StatusUnauthorized {
				t.Errorf("me = %d, want 401", res.Status)
			}
			if n := e.count("SELECT count(*) FROM owner_identities"); n != 0 {
				t.Errorf("identities = %d, want 0", n)
			}
			if n := e.count("SELECT count(*) FROM owners"); n != owners {
				t.Errorf("owners = %d, want %d", n, owners)
			}
		})
	}
}

func TestOIDCVerifiedAsText(t *testing.T) {
	t.Parallel()
	p := newFakeProvider(t)
	e := newEnv(t, withOIDC(p))
	c := e.client()
	requireLanding(t, signIn{sub: "sub-1", email: "ada@example.com", verified: "true"}.run(t, p, c), origin+"/en-US/")
}

func TestOIDCRefusals(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		in   signIn
	}{
		{"wrong state", signIn{query: func(q url.Values) { q.Set("state", "other") }}},
		{"no state", signIn{query: func(q url.Values) { q.Del("state") }}},
		{"no code", signIn{query: func(q url.Values) { q.Del("code") }}},
		{"unknown code", signIn{query: func(q url.Values) { q.Set("code", "forged") }}},
		{"no login cookie", signIn{before: func(c *client) { delete(c.cookies, "wishlist_oidc") }}},
		{"garbled login cookie", signIn{before: func(c *client) {
			c.cookies["wishlist_oidc"].Value = "%%%" //nolint:gosec // The test garbles the cookie it got; the attributes are the server's.
		}}},
		{"provider error", signIn{query: func(q url.Values) { q.Set("error", "access_denied"); q.Del("code") }}},
		{"wrong nonce", signIn{claims: func(c map[string]any) { c["nonce"] = "other" }}},
		{"no nonce", signIn{claims: func(c map[string]any) { delete(c, "nonce") }}},
		{"foreign issuer", signIn{claims: func(c map[string]any) { c["iss"] = "https://evil.example.com" }}},
		{"foreign audience", signIn{claims: func(c map[string]any) { c["aud"] = "other-client" }}},
		{"expired", signIn{claims: func(c map[string]any) { c["exp"] = time.Now().Add(-time.Hour).Unix() }}},
		{"no email", signIn{claims: func(c map[string]any) { delete(c, "email") }}},
		{"bad email", signIn{claims: func(c map[string]any) { c["email"] = "not an address" }}},
		{"no subject", signIn{claims: func(c map[string]any) { c["sub"] = "" }}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			p := newFakeProvider(t)
			e := newEnv(t, withOIDC(p))
			c := e.client()
			in := tt.in
			in.sub, in.email, in.verified = "sub-1", "ada@example.com", true
			requireLanding(t, in.run(t, p, c), failure)
			if _, ok := c.cookies["wishlist_session"]; ok {
				t.Error("a session was started")
			}
			if _, ok := c.cookies["wishlist_oidc"]; ok {
				t.Error("the login cookie was not cleared")
			}
			if n := e.count("SELECT count(*) FROM owners"); n != 0 {
				t.Errorf("owners = %d, want 0", n)
			}
		})
	}
}

func TestOIDCLoginCookieIsOneUse(t *testing.T) {
	t.Parallel()
	p := newFakeProvider(t)
	e := newEnv(t, withOIDC(p))
	c := e.client()
	var saved *http.Cookie
	requireLanding(t, signIn{sub: "sub-1", email: "ada@example.com", verified: true, before: func(c *client) {
		cp := *c.cookies["wishlist_oidc"]
		saved = &cp
	}}.run(t, p, c), origin+"/en-US/")
	// A replay of the callback with the old cookie finds no code at the provider.
	c.cookies["wishlist_oidc"] = saved
	res := c.get("/auth/oidc/callback?code=code-sub-1&state=x")
	requireLanding(t, res, failure)
}

func TestOIDCLocale(t *testing.T) {
	t.Parallel()
	p := newFakeProvider(t)
	e := newEnv(t, withOIDC(p))
	tests := []struct {
		locale, ok, fail string
	}{
		{"de-DE", origin + "/de-DE/", origin + "/de-DE/login?error=oidc"},
		{"en-US", origin + "/en-US/", failure},
		{"fr", origin + "/en-US/", failure},
		{"", origin + "/en-US/", failure},
	}
	for i, tt := range tests {
		sub := "sub-" + string(rune('a'+i))
		requireLanding(t, signIn{sub: sub, email: sub + "@example.com", verified: true, locale: tt.locale}.run(t, p, e.client()), tt.ok)
		requireLanding(t, signIn{
			sub: sub, email: sub + "@example.com", verified: true, locale: tt.locale,
			claims: func(c map[string]any) { c["nonce"] = "other" },
		}.run(t, p, e.client()), tt.fail)
	}
}

func TestOIDCLoginCookieAttributes(t *testing.T) {
	t.Parallel()
	p := newFakeProvider(t)
	e := newEnv(t, withOIDC(p))
	c := e.client()
	if res := c.get("/auth/oidc/login?locale=de-DE"); res.Status != http.StatusSeeOther {
		t.Fatalf("login = %d", res.Status)
	}
	ck := c.cookies["wishlist_oidc"]
	if ck == nil || !ck.HttpOnly || ck.SameSite != http.SameSiteLaxMode || ck.MaxAge != 600 || ck.Path != "/" {
		t.Errorf("login cookie = %+v, want HttpOnly, Lax, Path=/ and 10 minutes", ck)
	}
}

func TestOIDCProviderDown(t *testing.T) {
	t.Parallel()
	p := newFakeProvider(t)
	opt := withOIDC(p)
	p.server.Close()
	e := newEnv(t, opt)
	res := e.client().get("/auth/oidc/login?locale=de-DE")
	requireLanding(t, res, origin+"/de-DE/login?error=oidc")
}

func TestSignupWithTheEmailOfAnOIDCOwner(t *testing.T) {
	t.Parallel()
	p := newFakeProvider(t)
	e := newEnv(t, withOIDC(p))
	requireLanding(t, signIn{sub: "sub-1", email: "ada@example.com", verified: true}.run(t, p, e.client()), origin+"/en-US/")
	res := e.client().post("/auth/signup", map[string]string{"email": "ada@example.com", "password": password})
	if res.Status != http.StatusConflict || res.code(t) != gen.EmailTaken {
		t.Errorf("signup = %d %s, want 409 email_taken", res.Status, res.Body)
	}
}

func TestOIDCDoesNotLinkAnOwnerWithASecondFactor(t *testing.T) {
	t.Parallel()
	p := newFakeProvider(t)
	e := newEnv(t, withOIDC(p))
	owner := e.client()
	owner.signup(totpEmail)
	owner.enableTotp()

	c := e.client()
	requireLanding(t, signIn{sub: "sub-1", email: totpEmail, verified: true}.run(t, p, c), failure)
	if _, ok := c.cookies["wishlist_session"]; ok {
		t.Error("a session was started")
	}
	if n := e.count("SELECT count(*) FROM owner_identities"); n != 0 {
		t.Errorf("identities = %d, want 0", n)
	}
}

func TestOIDCRefusesAKnownIdentityOfAnOwnerWithASecondFactor(t *testing.T) {
	t.Parallel()
	p := newFakeProvider(t)
	e := newEnv(t, withOIDC(p))
	owner := e.client()
	owner.signup(totpEmail)
	owner.enableTotp()
	// A link through the provider ends the password, so no operation leads to this state. The guard
	// is for a row that got there another way.
	if _, err := e.pool.Exec(t.Context(), `INSERT INTO owner_identities (id, issuer, subject, owner_id, created_at, updated_at)
		SELECT gen_random_uuid(), $1, 'sub-1', id, now(), now() FROM owners`, p.server.URL); err != nil {
		t.Fatal(err)
	}

	c := e.client()
	requireLanding(t, signIn{sub: "sub-1", email: totpEmail, verified: true}.run(t, p, c), failure)
	if _, ok := c.cookies["wishlist_session"]; ok {
		t.Error("a session was started")
	}
}

func TestOIDCOnlyOwnerCannotTurnOnASecondFactor(t *testing.T) {
	t.Parallel()
	p := newFakeProvider(t)
	e := newEnv(t, withOIDC(p))
	c := e.client()
	requireLanding(t, signIn{sub: "sub-1", email: "ada@example.com", verified: true}.run(t, p, c), origin+"/en-US/")
	if me := requireSignedIn(t, c); me.HasPassword {
		t.Error("/me says the owner has a password")
	}
	res := c.post("/me/totp/setup", nil)
	if res.Status != http.StatusConflict || res.code(t) != gen.Conflict {
		t.Errorf("setup = %d %s, want 409", res.Status, res.Body)
	}
	if n := e.count("SELECT count(*) FROM owner_totp"); n != 0 {
		t.Errorf("second factors = %d, want 0", n)
	}
}

// withRequired limits the provider sign-in to accounts that hold value in claim.
func withRequired(claim, value string) option {
	return func(c *config.Config) { c.OIDC.RequiredClaim, c.OIDC.RequiredValue = claim, value }
}

func TestOIDCRequiredValue(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		claim   string
		claims  map[string]any
		allowed bool
	}{
		{"list with the value", "groups", map[string]any{"groups": []any{"Family", "Wishlist"}}, true},
		{"text with the value", "groups", map[string]any{"groups": "Wishlist"}, true},
		{"another claim name", "roles", map[string]any{"roles": []any{"Wishlist"}}, true},
		{"the value in another claim", "roles", map[string]any{"groups": []any{"Wishlist"}}, false},
		{"list without the value", "groups", map[string]any{"groups": []any{"Family"}}, false},
		{"empty list", "groups", map[string]any{"groups": []any{}}, false},
		{"missing claim", "groups", nil, false},
		{"another case", "groups", map[string]any{"groups": []any{"wishlist"}}, false},
		{"text that only contains the value", "groups", map[string]any{"groups": "Family Wishlist"}, false},
		{"wrong type", "groups", map[string]any{"groups": map[string]any{"Wishlist": true}}, false},
		{"list of another type", "groups", map[string]any{"groups": []any{map[string]any{"name": "Wishlist"}}}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			p := newFakeProvider(t)
			e := newEnv(t, withOIDC(p), withRequired(tt.claim, "Wishlist"))
			c := e.client()
			res := signIn{sub: "sub-1", email: "ada@example.com", verified: true, claims: func(c map[string]any) {
				maps.Copy(c, tt.claims)
			}}.run(t, p, c)
			if tt.allowed {
				requireLanding(t, res, origin+"/en-US/")
				requireSignedIn(t, c)
				return
			}
			requireLanding(t, res, failure)
			if _, ok := c.cookies["wishlist_session"]; ok {
				t.Error("a session was started")
			}
			for _, table := range []string{"sessions", "owners", "owner_identities"} {
				if n := e.count("SELECT count(*) FROM " + table); n != 0 {
					t.Errorf("%s = %d, want 0", table, n)
				}
			}
		})
	}
}

func TestOIDCKnownIdentityThatLostTheGroup(t *testing.T) {
	t.Parallel()
	p := newFakeProvider(t)
	e := newEnv(t, withOIDC(p), withRequired("groups", "Wishlist"))
	member := func(c map[string]any) { c["groups"] = []any{"Wishlist"} }
	requireLanding(t, signIn{sub: "sub-1", email: "ada@example.com", verified: true, claims: member}.run(t, p, e.client()), origin+"/en-US/")

	c := e.client()
	requireLanding(t, signIn{sub: "sub-1", email: "ada@example.com", verified: true}.run(t, p, c), failure)
	if _, ok := c.cookies["wishlist_session"]; ok {
		t.Error("a session was started")
	}
	if n := e.count("SELECT count(*) FROM sessions"); n != 1 {
		t.Errorf("sessions = %d, want only the one of the first sign-in", n)
	}
}

func TestOIDCDoesNotLinkWithoutTheGroup(t *testing.T) {
	t.Parallel()
	p := newFakeProvider(t)
	e := newEnv(t, withOIDC(p), withRequired("groups", "Wishlist"))
	owner := e.client()
	owner.signup("ada@example.com")

	requireLanding(t, signIn{sub: "sub-1", email: "ada@example.com", verified: true}.run(t, p, e.client()), failure)
	if n := e.count("SELECT count(*) FROM owner_identities"); n != 0 {
		t.Errorf("identities = %d, want 0", n)
	}
	requireSignedIn(t, owner)
	res := e.client().post("/auth/login", map[string]string{"email": "ada@example.com", "password": password})
	if res.Status != http.StatusOK {
		t.Errorf("password login = %d %s, want the password kept", res.Status, res.Body)
	}
}

func TestPasswordOwnerHasAPassword(t *testing.T) {
	t.Parallel()
	c := newEnv(t).client()
	c.signup("ada@example.com")
	if me := requireSignedIn(t, c); !me.HasPassword {
		t.Error("/me says the owner has no password")
	}
}
