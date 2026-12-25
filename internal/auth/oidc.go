// SPDX-License-Identifier: Apache-2.0

package auth

import (
	"context"
	"crypto/subtle"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
	"github.com/google/uuid"
	"golang.org/x/oauth2"

	"github.com/ostendorf-cloud/wishlist/internal/api/gen"
	"github.com/ostendorf-cloud/wishlist/internal/db"
	"github.com/ostendorf-cloud/wishlist/internal/db/sqlcgen"
	"github.com/ostendorf-cloud/wishlist/internal/problem"
	"github.com/ostendorf-cloud/wishlist/internal/reqctx"
	"github.com/ostendorf-cloud/wishlist/internal/token"
)

const (
	providerTimeout = 10 * time.Second
	defaultLocale   = "en-US"
)

// OIDCOptions is the one OpenID Connect provider of an installation.
type OIDCOptions struct {
	// Issuer is the URL of the provider. The discovery document is read from it.
	Issuer string
	// ClientID and ClientSecret are the credentials of this server at the provider.
	ClientID     string
	ClientSecret string
	// Name is shown on the sign-in button.
	Name string
	// RedirectURL is the callback the provider returns the browser to.
	RedirectURL string
	// AppOrigin is the origin of the app. Every redirect into the app starts with it.
	AppOrigin string
	// RequiredClaim names a claim of the ID token that must hold RequiredValue on every sign-in.
	// Both empty means no limit.
	RequiredClaim string
	RequiredValue string
}

// oidcFlow holds the provider. The first request discovers it, so a provider that is down at start
// does not stop the server.
type oidcFlow struct {
	opts OIDCOptions
	http *http.Client

	mu       sync.Mutex
	provider *oidc.Provider
}

func newOIDCFlow(opts OIDCOptions) (*oidcFlow, error) {
	if opts.Issuer == "" || opts.ClientID == "" || opts.RedirectURL == "" || opts.AppOrigin == "" {
		return nil, errors.New("oidc: the issuer, the client ID, the redirect URL and the app origin are required")
	}
	if (opts.RequiredClaim == "") != (opts.RequiredValue == "") {
		return nil, errors.New("oidc: the required claim and the required value are set together")
	}
	return &oidcFlow{opts: opts, http: &http.Client{Timeout: providerTimeout}}, nil
}

func (f *oidcFlow) discover(ctx context.Context) (*oidc.Provider, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.provider != nil {
		return f.provider, nil
	}
	p, err := oidc.NewProvider(oidc.ClientContext(ctx, f.http), f.opts.Issuer)
	if err != nil {
		return nil, err
	}
	f.provider = p
	return p, nil
}

func (f *oidcFlow) oauth(p *oidc.Provider) *oauth2.Config {
	return &oauth2.Config{
		ClientID: f.opts.ClientID, ClientSecret: f.opts.ClientSecret, RedirectURL: f.opts.RedirectURL,
		Endpoint: p.Endpoint(), Scopes: []string{oidc.ScopeOpenID, "email"},
	}
}

// loginState is what the browser carries from the start to the callback.
type loginState struct {
	State    string `json:"s"`
	Nonce    string `json:"n"`
	Verifier string `json:"v"`
	Locale   string `json:"l"`
}

func (l loginState) encode() (string, error) {
	raw, err := json.Marshal(l)
	return base64.RawURLEncoding.EncodeToString(raw), err
}

func decodeLoginState(value string) (loginState, error) {
	var l loginState
	raw, err := base64.RawURLEncoding.DecodeString(value)
	if err != nil {
		return l, err
	}
	err = json.Unmarshal(raw, &l)
	return l, err
}

// locale takes the language from the allowlist and falls back to English.
func locale(v string) string {
	if v == "de-DE" || v == "en-US" {
		return v
	}
	return defaultLocale
}

// landing builds a URL into the app. Nothing in it comes from the request but the locale of the allowlist.
func (f *oidcFlow) landing(loc, path string) string {
	return strings.TrimRight(f.opts.AppOrigin, "/") + "/" + locale(loc) + path
}

// GetOidcSettings tells the login page whether a provider is set.
func (s *Service) GetOidcSettings(_ context.Context, _ gen.GetOidcSettingsRequestObject) (gen.GetOidcSettingsResponseObject, error) {
	if s.oidc == nil {
		return gen.GetOidcSettings200JSONResponse{}, nil
	}
	return gen.GetOidcSettings200JSONResponse{Enabled: true, Name: s.oidc.opts.Name}, nil
}

// StartOidcLogin sends the browser to the provider.
func (s *Service) StartOidcLogin(ctx context.Context, req gen.StartOidcLoginRequestObject) (gen.StartOidcLoginResponseObject, error) {
	if s.oidc == nil {
		return nil, problem.ErrNotFound
	}
	if err := s.limit(ctx); err != nil {
		return nil, err
	}
	loc := defaultLocale
	if req.Params.Locale != nil {
		loc = locale(string(*req.Params.Locale))
	}
	w := reqctx.Writer(ctx)
	provider, err := s.oidc.discover(ctx)
	if err != nil {
		s.opts.Logger.ErrorContext(ctx, "oidc discovery failed", "error", err)
		return s.refuseLogin(loc), nil
	}
	state, err := newLoginState(loc)
	if err != nil {
		return nil, problem.ErrInternal.WithCause(err)
	}
	value, err := state.encode()
	if err != nil {
		return nil, problem.ErrInternal.WithCause(err)
	}
	s.opts.Cookies.SetOIDC(w, value)
	to := s.oidc.oauth(provider).AuthCodeURL(state.State,
		oauth2.S256ChallengeOption(state.Verifier), oidc.Nonce(state.Nonce))
	return gen.StartOidcLogin303Response{Headers: gen.StartOidcLogin303ResponseHeaders{Location: &to}}, nil
}

func newLoginState(loc string) (loginState, error) {
	state, err := token.Random(tokenBytes)
	if err != nil {
		return loginState{}, err
	}
	nonce, err := token.Random(tokenBytes)
	if err != nil {
		return loginState{}, err
	}
	return loginState{State: state, Nonce: nonce, Verifier: oauth2.GenerateVerifier(), Locale: loc}, nil
}

// FinishOidcLogin ends the sign-in. Every answer is a redirect into the app.
func (s *Service) FinishOidcLogin(ctx context.Context, req gen.FinishOidcLoginRequestObject) (gen.FinishOidcLoginResponseObject, error) {
	if s.oidc == nil {
		return nil, problem.ErrNotFound
	}
	if err := s.limit(ctx); err != nil {
		return nil, err
	}
	r, w := reqctx.Request(ctx), reqctx.Writer(ctx)
	// The state is good for one try, whatever the outcome.
	s.opts.Cookies.ClearOIDC(w)

	loc := defaultLocale
	c, err := r.Cookie(s.opts.Cookies.OIDCName())
	if err != nil {
		return s.refuse(ctx, loc, "no login cookie"), nil
	}
	state, err := decodeLoginState(c.Value)
	if err != nil {
		return s.refuse(ctx, loc, "login cookie is not readable"), nil
	}
	loc = locale(state.Locale)

	p := req.Params
	switch {
	case p.Error != nil && *p.Error != "":
		return s.refuse(ctx, loc, "the provider answered with an error: "+logSafe(*p.Error)), nil
	case p.State == nil || subtle.ConstantTimeCompare([]byte(*p.State), []byte(state.State)) != 1 || state.State == "":
		return s.refuse(ctx, loc, "state does not match"), nil
	case p.Code == nil || *p.Code == "":
		return s.refuse(ctx, loc, "no code"), nil
	}

	claims, reason, err := s.exchange(ctx, state, *p.Code)
	if err != nil {
		s.opts.Logger.WarnContext(ctx, "oidc code exchange failed", "reason", reason, "error", err)
		return s.refuse(ctx, loc, reason), nil
	}
	// Before the owner is looked up: an account without the value is not signed in, linked or created.
	if !claims.Allowed {
		return s.refuse(ctx, loc, "the ID token does not hold the required value in the claim "+s.oidc.opts.RequiredClaim), nil
	}
	ownerID, reason, err := s.resolveOwner(ctx, claims)
	if err != nil {
		var pe *problem.Error
		if errors.As(err, &pe) {
			return nil, err
		}
		s.opts.Logger.WarnContext(ctx, "oidc owner lookup failed", "reason", reason, "error", err)
		return s.refuse(ctx, loc, reason), nil
	}
	if ownerID == nil {
		return s.refuse(ctx, loc, reason), nil
	}
	if err := s.startSession(ctx, *ownerID); err != nil {
		return nil, err
	}
	to := s.oidc.landing(loc, "/")
	return gen.FinishOidcLogin303Response{Headers: gen.FinishOidcLogin303ResponseHeaders{Location: &to}}, nil
}

// idClaims are the claims of a checked ID token that the sign-in uses.
type idClaims struct {
	Issuer        string
	Subject       string
	Email         string
	EmailVerified bool
	// Allowed reports whether the token holds the required value, or none is required.
	Allowed bool
}

// exchange trades the code for tokens and checks the ID token: signature, issuer, audience,
// expiry and nonce. reason is the text for the log when err is set.
func (s *Service) exchange(ctx context.Context, state loginState, code string) (idClaims, string, error) {
	provider, err := s.oidc.discover(ctx)
	if err != nil {
		return idClaims{}, "discovery failed", err
	}
	hctx := oidc.ClientContext(ctx, s.oidc.http)
	tok, err := s.oidc.oauth(provider).Exchange(hctx, code, oauth2.VerifierOption(state.Verifier))
	if err != nil {
		return idClaims{}, "code exchange failed", err
	}
	raw, _ := tok.Extra("id_token").(string)
	if raw == "" {
		return idClaims{}, "no ID token", errors.New("the token response has no id_token")
	}
	idToken, err := provider.Verifier(&oidc.Config{ClientID: s.oidc.opts.ClientID}).Verify(hctx, raw)
	if err != nil {
		return idClaims{}, "ID token is not valid", err
	}
	if state.Nonce == "" || subtle.ConstantTimeCompare([]byte(idToken.Nonce), []byte(state.Nonce)) != 1 {
		return idClaims{}, "nonce does not match", errors.New("nonce does not match")
	}
	var body struct {
		Email string `json:"email"`
		// Some providers send the flag as the text "true".
		EmailVerified any `json:"email_verified"`
	}
	if err := idToken.Claims(&body); err != nil {
		return idClaims{}, "claims are not readable", err
	}
	email := strings.TrimSpace(body.Email)
	if !validEmail(email) {
		return idClaims{}, "no valid email claim", errors.New("the email claim is missing or invalid")
	}
	if idToken.Subject == "" {
		return idClaims{}, "no subject", errors.New("the subject is empty")
	}
	allowed := true
	if s.oidc.opts.RequiredClaim != "" {
		var all map[string]any
		if err := idToken.Claims(&all); err != nil {
			return idClaims{}, "claims are not readable", err
		}
		allowed = holds(all[s.oidc.opts.RequiredClaim], s.oidc.opts.RequiredValue)
	}
	verified := body.EmailVerified == true || body.EmailVerified == "true"
	return idClaims{Issuer: idToken.Issuer, Subject: idToken.Subject, Email: email, EmailVerified: verified, Allowed: allowed}, "", nil
}

// holds reports whether a claim is the text want, or a list that has it as a text.
func holds(claim any, want string) bool {
	switch v := claim.(type) {
	case string:
		return v == want
	case []any:
		return slices.Contains(v, any(want))
	}
	return false
}

// resolveOwner finds, links or creates the owner of the identity. It returns a nil owner and the
// reason for the log when the sign-in is not allowed.
func (s *Service) resolveOwner(ctx context.Context, c idClaims) (*uuid.UUID, string, error) {
	known, err := s.q.GetOwnerByIdentity(ctx, sqlcgen.GetOwnerByIdentityParams{Issuer: c.Issuer, Subject: c.Subject})
	switch {
	case err == nil:
		// A provider cannot answer for the second factor an owner chose. That owner signs in with the password and a code.
		if known.TotpEnabled {
			return nil, "the owner has a second factor", nil
		}
		return &known.OwnerID, "", nil
	case !db.IsNoRows(err):
		return nil, "identity lookup failed", problem.ErrInternal.WithCause(fmt.Errorf("get identity: %w", err))
	}
	// A new identity needs an address the provider has confirmed: to link it to an owner, and to create one.
	if !c.EmailVerified {
		return nil, "the email address is not verified", nil
	}
	key := emailKey(c.Email)
	now := s.opts.Now()
	identityID, err := token.NewID()
	if err != nil {
		return nil, "", problem.ErrInternal.WithCause(err)
	}
	identity := sqlcgen.CreateOwnerIdentityParams{ID: identityID, Issuer: c.Issuer, Subject: c.Subject, Now: now}

	existing, err := s.q.GetOwnerByEmailKey(ctx, key)
	switch {
	case err == nil:
		// Linking would give a way in that skips the second factor the owner turned on.
		if existing.TotpEnabled {
			return nil, "the owner has a second factor", nil
		}
		identity.OwnerID = existing.ID
		err := db.InTx(ctx, s.opts.DB, func(q *sqlcgen.Queries) error {
			if err := q.CreateOwnerIdentity(ctx, identity); err != nil {
				return err
			}
			if existing.PasswordHash == nil {
				return nil
			}
			return takeOver(ctx, q, existing.ID, now)
		})
		if err != nil {
			return nil, "identity could not be linked", err
		}
		return &existing.ID, "", nil
	case !db.IsNoRows(err):
		return nil, "owner lookup failed", problem.ErrInternal.WithCause(fmt.Errorf("get owner: %w", err))
	}

	ownerID, err := token.NewID()
	if err != nil {
		return nil, "", problem.ErrInternal.WithCause(err)
	}
	identity.OwnerID = ownerID
	err = db.InTx(ctx, s.opts.DB, func(q *sqlcgen.Queries) error {
		if _, err := q.CreateOwner(ctx, sqlcgen.CreateOwnerParams{ID: ownerID, Email: c.Email, EmailKey: key, Now: now}); err != nil {
			return err
		}
		return q.CreateOwnerIdentity(ctx, identity)
	})
	if err != nil {
		// A parallel callback for the same address or subject won: this one is refused.
		return nil, "owner could not be created", err
	}
	if s.opts.AccountsCreated != nil {
		s.opts.AccountsCreated.Inc()
	}
	return &ownerID, "", nil
}

// refuse logs why, and sends the browser to the login page. The reason is the same for the person in every case.
func (s *Service) refuse(ctx context.Context, loc, reason string) gen.FinishOidcLoginResponseObject {
	s.opts.Logger.WarnContext(ctx, "oidc sign-in refused", "reason", reason)
	to := s.oidc.landing(loc, "/login?error=oidc")
	return gen.FinishOidcLogin303Response{Headers: gen.FinishOidcLogin303ResponseHeaders{Location: &to}}
}

// refuseLogin sends the browser to the login page when the sign-in could not start.
func (s *Service) refuseLogin(loc string) gen.StartOidcLoginResponseObject {
	to := s.oidc.landing(loc, "/login?error=oidc")
	return gen.StartOidcLogin303Response{Headers: gen.StartOidcLogin303ResponseHeaders{Location: &to}}
}

// logSafe keeps a value from the request short and on one line before it goes into the log.
func logSafe(v string) string {
	v = url.QueryEscape(v)
	if len(v) > 64 {
		v = v[:64]
	}
	return v
}

// takeOver makes the provider the only way into an account that had a password. Sign-up does not
// check that the person owns the address, so the password may be one of somebody else who signed up
// with it first. The password, every session, the second factor and every API token of the account
// end here; the person the provider vouches for keeps the lists.
func takeOver(ctx context.Context, q *sqlcgen.Queries, owner uuid.UUID, now time.Time) error {
	if err := q.ClearOwnerPassword(ctx, sqlcgen.ClearOwnerPasswordParams{ID: owner, Now: now}); err != nil {
		return fmt.Errorf("clear the password: %w", err)
	}
	if err := q.DeleteSessionsOfOwner(ctx, owner); err != nil {
		return fmt.Errorf("delete the sessions: %w", err)
	}
	if _, err := q.DeleteTOTP(ctx, owner); err != nil {
		return fmt.Errorf("delete the second factor: %w", err)
	}
	if err := q.DeleteRecoveryCodes(ctx, owner); err != nil {
		return fmt.Errorf("delete the recovery codes: %w", err)
	}
	if err := q.RevokeApiTokensOfOwner(ctx, sqlcgen.RevokeApiTokensOfOwnerParams{OwnerID: owner, Now: &now}); err != nil {
		return fmt.Errorf("revoke the API tokens: %w", err)
	}
	return nil
}
