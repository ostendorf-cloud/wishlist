// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

package auth

// OIDC is the second way in. It is govue's oidc package over the same owner row
// as the own account: an identity is the pair issuer and subject, it points at
// an owners row, and the session it starts is the session of an own account
// (subject local:<owner id>), so the owner API cannot tell the two apart.
//
// Routes under Prefix + "/oidc":
//
//	GET  login     starts a sign in at the provider
//	GET  callback  ends a sign in, or a link, and redirects into the SPA
//	POST link      needs a session and the CSRF token, answers where to go
//	POST logout    ends the session, answers the provider's end session URL
//
// One callback URL serves both a sign in and a link, because the provider knows
// one redirect URL. The signed login cookie tells them apart: a link carries a
// marker in its next field, and a sign in never does (the sign in handlers take
// no next parameter, so a request cannot set one).

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"

	"github.com/ostendorf-cloud/govue/api"
	"github.com/ostendorf-cloud/govue/oidc"
	"github.com/ostendorf-cloud/govue/session"

	"github.com/ostendorf-cloud/wishlist/internal/accounts"
)

// Where the browser lands after the provider. They are routes of the SPA.
const (
	signedInPath = "/lists"
	// signInFailedPath is one answer for every reason, so a stranger learns
	// nothing about which identities exist.
	signInFailedPath = "/login?error=oidc"
	// linkedPath doubles as the marker of a link in the login cookie.
	linkedPath     = "/lists?oidc=linked"
	linkFailedPath = "/lists?oidc=link-failed"
)

// Session data keys of a session that came from the provider.
const (
	dataVia     = "via"
	viaOIDC     = "oidc"
	dataIDToken = "id_token"
)

var (
	errNoAccount     = errors.New("no owner for this identity")
	errNoSession     = errors.New("no session")
	errIdentityTaken = errors.New("identity belongs to another owner")
)

// Identities maps a provider identity to an owner. internal/accounts holds the
// implementation.
type Identities interface {
	// Owner returns the owner of the identity. With create, an unknown identity
	// gets a new owner. found is false for an unknown identity without create.
	Owner(ctx context.Context, issuer, subject string, create bool) (ownerID int64, found bool, err error)
	// Link adds the identity to the owner. It reports false when the identity
	// belongs to another owner.
	Link(ctx context.Context, ownerID int64, issuer, subject string) (bool, error)
}

// OIDCConfig is the provider. Nil in Config means no second way in.
type OIDCConfig struct {
	Provider *oidc.Provider
	// Issuer is the configured issuer URL, the first half of every identity.
	Issuer     string
	Identities Identities
	// PostLogoutURL is where the provider sends the browser after it ended its
	// own session. It must be registered at the provider.
	PostLogoutURL string
}

// flow is the OIDC half of Auth.
type flow struct {
	cfg      OIDCConfig
	sessions *session.Manager
	codec    *session.Codec
	logger   *slog.Logger
	// open lets an unknown identity create an owner, like a registration does.
	open bool

	signIn *oidc.Handlers
	link   *oidc.Handlers
}

func newFlow(cfg OIDCConfig, sessions *session.Manager, codec *session.Codec, logger *slog.Logger, open bool) (*flow, error) {
	if cfg.Provider == nil || cfg.Identities == nil || cfg.Issuer == "" {
		return nil, errors.New("oidc needs a provider, an issuer and an identity store")
	}
	f := &flow{cfg: cfg, sessions: sessions, codec: codec, logger: logger, open: open}
	var err error
	f.signIn, err = oidc.NewHandlers(oidc.HandlerConfig{
		Provider:     cfg.Provider,
		Logins:       codec,
		StartSession: f.startSignIn,
		Success:      signedInPath,
		// No next parameter: the marker of a link must not be settable by a
		// request.
		NoNext:  true,
		OnError: f.redirectOnError(signInFailedPath),
	})
	if err != nil {
		return nil, err
	}
	f.link, err = oidc.NewHandlers(oidc.HandlerConfig{
		Provider:     cfg.Provider,
		Logins:       codec,
		StartSession: f.finishLink,
		Success:      linkedPath,
		OnError:      f.redirectOnError(linkFailedPath),
	})
	if err != nil {
		return nil, err
	}
	return f, nil
}

// redirectOnError sends the browser to the SPA with the same marker whatever
// went wrong. The cause is in the log.
func (f *flow) redirectOnError(target string) func(http.ResponseWriter, *http.Request, error) {
	return func(w http.ResponseWriter, r *http.Request, err error) {
		f.logger.WarnContext(r.Context(), "oidc flow failed", "target", target, "provider_unavailable", errors.Is(err, oidc.ErrProvider))
		w.Header().Set("Cache-Control", "no-store")
		http.Redirect(w, r, target, http.StatusSeeOther)
	}
}

// startSignIn matches the identity by issuer and subject and nothing else. An
// unknown one gets an owner only while registration is open.
func (f *flow) startSignIn(ctx context.Context, w http.ResponseWriter, r *http.Request, id oidc.Identity) error {
	ownerID, found, err := f.cfg.Identities.Owner(ctx, f.cfg.Issuer, id.Subject, f.open)
	if err != nil {
		return err
	}
	if !found {
		return errNoAccount
	}
	if err := f.sessions.End(ctx, w, r); err != nil {
		return err
	}
	username := id.Username
	if username == "" {
		username = id.Email
	}
	_, err = f.sessions.Start(ctx, w, session.Session{
		Subject:  subjectPrefix + accounts.ID(ownerID),
		Username: username,
		Data:     map[string]string{dataVia: viaOIDC, dataIDToken: id.IDToken},
	})
	return err
}

// finishLink adds the identity to the owner of the session the callback
// carries. The session itself stays as it is.
func (f *flow) finishLink(ctx context.Context, _ http.ResponseWriter, r *http.Request, id oidc.Identity) error {
	ownerID, ok := ownerOf(r)
	if !ok {
		return errNoSession
	}
	linked, err := f.cfg.Identities.Link(ctx, ownerID, f.cfg.Issuer, id.Subject)
	if err != nil {
		return err
	}
	if !linked {
		return errIdentityTaken
	}
	return nil
}

// ownerOf is the owner of the session in the context: the owners row id of an
// own account or of an OIDC login, which share the subject.
func ownerOf(r *http.Request) (int64, bool) {
	s, ok := session.FromContext(r.Context())
	if !ok {
		return 0, false
	}
	id, found := strings.CutPrefix(s.Subject, subjectPrefix)
	if !found {
		return 0, false
	}
	return accounts.OwnerID(id)
}

// callback tells a link from a sign in by the signed login cookie. Reading the
// cookie clears it in the response, and the handler reads it from the request
// again, which still carries it.
func (f *flow) callback(w http.ResponseWriter, r *http.Request) {
	var login oidc.Login
	if err := f.codec.ReadLoginCookie(w, r, &login); err == nil && login.Next == linkedPath {
		f.link.Callback().ServeHTTP(w, r)
		return
	}
	f.signIn.Callback().ServeHTTP(w, r)
}

// redirect is the answer of the POST routes: where the browser goes next.
type redirect struct {
	Redirect string `json:"redirect"`
}

// startLink answers the provider URL a signed in owner follows to link an
// identity. It is a POST behind the CSRF check, so another site cannot make a
// browser start a link.
func (f *flow) startLink(w http.ResponseWriter, r *http.Request) error {
	w.Header().Set("Cache-Control", "no-store")
	if _, ok := ownerOf(r); !ok {
		return api.Unauthenticated("sign in first")
	}
	login, err := oidc.NewLogin(linkedPath)
	if err != nil {
		return api.Internal(fmt.Errorf("oidc login state: %w", err))
	}
	target, err := f.cfg.Provider.AuthCodeURL(r.Context(), login)
	if err != nil {
		return api.Unavailable("the login service is not available")
	}
	if err := f.codec.SetLoginCookie(w, login); err != nil {
		return api.Internal(fmt.Errorf("oidc login cookie: %w", err))
	}
	return api.Write(w, http.StatusOK, redirect{Redirect: target})
}

// logout ends the session. For a session that came from the provider it also
// answers the provider's end session URL, so the browser ends that session too.
// The empty answer means: nothing more to do.
func (f *flow) logout(w http.ResponseWriter, r *http.Request) error {
	w.Header().Set("Cache-Control", "no-store")
	s, ok := session.FromContext(r.Context())
	if err := f.sessions.End(r.Context(), w, r); err != nil {
		return api.Unavailable("the session store is not available")
	}
	var target string
	if ok && s.Data[dataVia] == viaOIDC && s.Data[dataIDToken] != "" {
		var err error
		target, err = f.cfg.Provider.LogoutURL(r.Context(), s.Data[dataIDToken], f.cfg.PostLogoutURL)
		if err != nil {
			// The session is gone here either way: the provider keeps its own.
			f.logger.WarnContext(r.Context(), "oidc end session url failed")
			target = ""
		}
	}
	return api.Write(w, http.StatusOK, redirect{Redirect: target})
}
