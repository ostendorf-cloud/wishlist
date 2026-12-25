// SPDX-License-Identifier: Apache-2.0

// Package auth signs owners up and in, with an email address and a password or through an OpenID
// Connect provider, and keeps their sessions in PostgreSQL. Guests have no account: their key is
// handled in package guest.
package auth

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/mail"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/prometheus/client_golang/prometheus"

	"github.com/ostendorf-cloud/wishlist/internal/api/gen"
	"github.com/ostendorf-cloud/wishlist/internal/db"
	"github.com/ostendorf-cloud/wishlist/internal/db/sqlcgen"
	"github.com/ostendorf-cloud/wishlist/internal/problem"
	"github.com/ostendorf-cloud/wishlist/internal/reqctx"
	"github.com/ostendorf-cloud/wishlist/internal/token"
)

const (
	// CSRFHeader carries the CSRF token on every writing request of an owner.
	CSRFHeader = "X-CSRF-Token"

	minPasswordRunes = 10
	maxPasswordRunes = 200
	maxEmailLength   = 254
	tokenBytes       = 32
)

// Options configures a Service.
type Options struct {
	DB      *pgxpool.Pool
	Cookies Cookies
	Logger  *slog.Logger
	// Limiter limits signups and logins per client. Nil means no limit.
	Limiter *Limiter
	// ClientIPHeader names the header of a trusted proxy that holds the client address.
	ClientIPHeader string
	// AccountsCreated counts signups. Nil counts nothing.
	AccountsCreated prometheus.Counter
	// TOTPKey is the key of 32 bytes that encrypts the TOTP secrets.
	TOTPKey []byte
	// TokenFailures counts the requests with a bad API token. Nil counts nothing.
	TokenFailures prometheus.Counter
	// Now is the clock. It is time.Now when nil.
	Now func() time.Time
	// OIDC sets up the sign-in through an OpenID Connect provider. Nil means off.
	OIDC *OIDCOptions
	// SignupEnabled lets anyone create an account with an email address and a password.
	SignupEnabled bool
}

// Service holds the sessions and implements the operations signup, login and logout.
type Service struct {
	opts Options
	q    *sqlcgen.Queries
	// dummyHash is verified when a login names no account, so the answer takes as long as for a wrong password.
	dummyHash string
	box       *SecretBox
	oidc      *oidcFlow
}

// New returns a Service.
func New(opts Options) (*Service, error) {
	if opts.Now == nil {
		opts.Now = time.Now
	}
	if opts.Logger == nil {
		opts.Logger = slog.New(slog.DiscardHandler)
	}
	dummy, err := HashPassword("not a password of anybody")
	if err != nil {
		return nil, fmt.Errorf("make the dummy hash: %w", err)
	}
	box, err := NewSecretBox(opts.TOTPKey)
	if err != nil {
		return nil, fmt.Errorf("make the box of the TOTP secrets: %w", err)
	}
	s := &Service{opts: opts, q: sqlcgen.New(opts.DB), dummyHash: dummy, box: box}
	if opts.OIDC != nil {
		if s.oidc, err = newOIDCFlow(*opts.OIDC); err != nil {
			return nil, err
		}
	}
	return s, nil
}

// Cookies returns the cookie settings, which the guest handlers share.
func (s *Service) Cookies() Cookies { return s.opts.Cookies }

// GetSignupSettings tells the app whether sign-up is open.
func (s *Service) GetSignupSettings(_ context.Context, _ gen.GetSignupSettingsRequestObject) (gen.GetSignupSettingsResponseObject, error) {
	return gen.GetSignupSettings200JSONResponse{Enabled: s.opts.SignupEnabled}, nil
}

// Signup creates an account and signs it in, when sign-up is open.
func (s *Service) Signup(ctx context.Context, req gen.SignupRequestObject) (gen.SignupResponseObject, error) {
	// First of all, so the answer says nothing about the address or the request.
	if !s.opts.SignupEnabled {
		return nil, problem.ErrSignupClosed
	}
	if err := s.limit(ctx); err != nil {
		return nil, err
	}
	email, key, password, err := validateCredentials(req.Body)
	if err != nil {
		return nil, err
	}
	hash, err := HashPassword(password)
	if err != nil {
		return nil, problem.ErrInternal.WithCause(err)
	}
	id, err := token.NewID()
	if err != nil {
		return nil, problem.ErrInternal.WithCause(err)
	}
	owner, err := s.q.CreateOwner(ctx, sqlcgen.CreateOwnerParams{
		ID: id, Email: email, EmailKey: key, PasswordHash: &hash, Now: s.opts.Now(),
	})
	if db.IsUniqueViolation(err, "owners_email_key_key") {
		return nil, problem.ErrEmailTaken
	}
	if err != nil {
		return nil, problem.ErrInternal.WithCause(fmt.Errorf("create owner: %w", err))
	}
	if err := s.startSession(ctx, owner.ID); err != nil {
		return nil, err
	}
	if s.opts.AccountsCreated != nil {
		s.opts.AccountsCreated.Inc()
	}
	return gen.Signup201JSONResponse{Id: owner.ID, Email: owner.Email, TotpEnabled: false, HasPassword: true}, nil
}

// Login checks the password and starts a session.
func (s *Service) Login(ctx context.Context, req gen.LoginRequestObject) (gen.LoginResponseObject, error) {
	if err := s.limit(ctx); err != nil {
		return nil, err
	}
	if req.Body == nil {
		return nil, problem.Invalid(problem.Field("body", gen.Required))
	}
	if req.Body.Code != nil && req.Body.RecoveryCode != nil {
		return nil, problem.Invalid(problem.Field("recovery_code", gen.InvalidFormat))
	}
	key := emailKey(req.Body.Email)
	owner, err := s.q.GetOwnerByEmailKey(ctx, key)
	switch {
	case db.IsNoRows(err):
		_, _ = VerifyPassword(s.dummyHash, req.Body.Password)
		return nil, problem.ErrBadLogin
	case err != nil:
		return nil, problem.ErrInternal.WithCause(fmt.Errorf("get owner: %w", err))
	}
	if owner.PasswordHash == nil {
		// An owner who signed in through a provider has no password. Take as long as for a wrong one.
		_, _ = VerifyPassword(s.dummyHash, req.Body.Password)
		return nil, problem.ErrBadLogin
	}
	ok, err := VerifyPassword(*owner.PasswordHash, req.Body.Password)
	if err != nil {
		return nil, problem.ErrInternal.WithCause(err)
	}
	if !ok {
		return nil, problem.ErrBadLogin
	}
	if owner.TotpEnabled {
		if err := s.checkSecondFactor(ctx, owner.ID, req.Body.Code, req.Body.RecoveryCode); err != nil {
			return nil, err
		}
	}
	if err := s.startSession(ctx, owner.ID); err != nil {
		return nil, err
	}
	return gen.Login200JSONResponse{Id: owner.ID, Email: owner.Email, TotpEnabled: owner.TotpEnabled, HasPassword: true}, nil
}

// Logout ends the session of the request and clears the cookies.
func (s *Service) Logout(ctx context.Context, _ gen.LogoutRequestObject) (gen.LogoutResponseObject, error) {
	r, w := reqctx.Request(ctx), reqctx.Writer(ctx)
	if c, err := r.Cookie(s.opts.Cookies.SessionName()); err == nil {
		if err := s.q.DeleteSessionByTokenHash(ctx, token.Hash(c.Value)); err != nil {
			return nil, problem.ErrInternal.WithCause(fmt.Errorf("delete session: %w", err))
		}
	}
	s.opts.Cookies.ClearOwner(w)
	return gen.Logout204Response{}, nil
}

// Authenticate finds the session of a request. It answers unauthenticated for no cookie and for
// a session that is unknown or has expired.
func (s *Service) Authenticate(ctx context.Context, r *http.Request) (Session, error) {
	c, err := r.Cookie(s.opts.Cookies.SessionName())
	if err != nil || !token.Valid(c.Value, tokenBytes) {
		return Session{}, problem.ErrUnauthenticated
	}
	row, err := s.q.GetSessionByTokenHash(ctx, sqlcgen.GetSessionByTokenHashParams{
		TokenHash: token.Hash(c.Value), Now: s.opts.Now(),
	})
	if db.IsNoRows(err) {
		return Session{}, problem.ErrUnauthenticated
	}
	if err != nil {
		return Session{}, problem.ErrInternal.WithCause(fmt.Errorf("get session: %w", err))
	}
	return Session{OwnerID: row.OwnerID, Email: row.Email, TOTPEnabled: row.TotpEnabled, HasPassword: row.HasPassword, CSRFHash: row.CsrfHash}, nil
}

// CheckCSRF refuses a writing request whose header does not carry the token of the session.
func CheckCSRF(r *http.Request, s Session) error {
	got := r.Header.Get(CSRFHeader)
	if got == "" || !token.Equal(token.Hash(got), s.CSRFHash) {
		return problem.ErrForbidden
	}
	return nil
}

// RunCleanup deletes expired sessions and the refused calls older than 90 days every interval until ctx ends.
func (s *Service) RunCleanup(ctx context.Context, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			n, err := s.q.DeleteExpiredSessions(ctx, s.opts.Now())
			if err != nil && !errors.Is(err, context.Canceled) {
				s.opts.Logger.ErrorContext(ctx, "delete expired sessions", "error", err)
				continue
			}
			if n > 0 {
				s.opts.Logger.InfoContext(ctx, "expired sessions deleted", "count", n)
			}
			n, err = s.q.DeleteOldMcpRefusals(ctx, s.opts.Now().Add(-refusalRetention))
			if err != nil && !errors.Is(err, context.Canceled) {
				s.opts.Logger.ErrorContext(ctx, "delete old refused calls", "error", err)
				continue
			}
			if n > 0 {
				s.opts.Logger.InfoContext(ctx, "old refused calls deleted", "count", n)
			}
		}
	}
}

// startSession stores a new session and sets its cookies on the response.
func (s *Service) startSession(ctx context.Context, owner uuid.UUID) error {
	sessionToken, err := token.Random(tokenBytes)
	if err != nil {
		return problem.ErrInternal.WithCause(err)
	}
	csrfToken, err := token.Random(tokenBytes)
	if err != nil {
		return problem.ErrInternal.WithCause(err)
	}
	id, err := token.NewID()
	if err != nil {
		return problem.ErrInternal.WithCause(err)
	}
	now := s.opts.Now()
	err = s.q.CreateSession(ctx, sqlcgen.CreateSessionParams{
		ID: id, TokenHash: token.Hash(sessionToken), CsrfHash: token.Hash(csrfToken),
		OwnerID: owner, Now: now, ExpiresAt: now.Add(s.opts.Cookies.SessionTTL),
	})
	if err != nil {
		return problem.ErrInternal.WithCause(fmt.Errorf("create session: %w", err))
	}
	s.opts.Cookies.SetOwner(reqctx.Writer(ctx), sessionToken, csrfToken)
	return nil
}

func (s *Service) limit(ctx context.Context) error {
	if s.opts.Limiter == nil {
		return nil
	}
	r := reqctx.Request(ctx)
	if ok, wait := s.opts.Limiter.Allow(ClientKey(r, s.opts.ClientIPHeader)); !ok {
		return problem.RateLimited(wait)
	}
	return nil
}

// emailKey is the form of an address that the database compares: trimmed and lower case.
func emailKey(email string) string { return strings.ToLower(strings.TrimSpace(email)) }

func validateCredentials(body *gen.SignupJSONRequestBody) (email, key, password string, err error) {
	if body == nil {
		return "", "", "", problem.Invalid(problem.Field("body", gen.Required))
	}
	var fields []gen.FieldError
	email = strings.TrimSpace(body.Email)
	switch {
	case email == "":
		fields = append(fields, problem.Field("email", gen.Required))
	case !validEmail(email):
		fields = append(fields, problem.Field("email", gen.InvalidFormat))
	}
	fields = append(fields, passwordErrors("password", body.Password)...)
	if len(fields) > 0 {
		return "", "", "", problem.Invalid(fields...)
	}
	return email, emailKey(email), body.Password, nil
}

// passwordErrors are the rules for a new password, reported on the field of the given name.
func passwordErrors(field, password string) []gen.FieldError {
	switch n := utf8.RuneCountInString(password); {
	case n == 0:
		return []gen.FieldError{problem.Field(field, gen.Required)}
	case n < minPasswordRunes:
		return []gen.FieldError{problem.Field(field, gen.TooShort)}
	case n > maxPasswordRunes:
		return []gen.FieldError{problem.Field(field, gen.TooLong)}
	}
	return nil
}

// validEmail reports whether email is a plain address like ada@example.com.
func validEmail(email string) bool {
	addr, err := mail.ParseAddress(email)
	return err == nil && len(email) <= maxEmailLength && addr.Address == email &&
		strings.Contains(email[strings.LastIndex(email, "@"):], ".")
}
