// SPDX-License-Identifier: Apache-2.0

package mcp

import (
	"context"
	"net/http"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/ostendorf-cloud/wishlist/internal/auth"
)

// Authenticator finds the owner and the API token of a request.
type Authenticator interface {
	AuthenticateToken(ctx context.Context, r *http.Request) (auth.Session, auth.TokenInfo, error)
}

type tokenKey struct{}

func withToken(ctx context.Context, t auth.TokenInfo) context.Context {
	return context.WithValue(ctx, tokenKey{}, t)
}

func tokenFrom(ctx context.Context) (auth.TokenInfo, bool) {
	t, ok := ctx.Value(tokenKey{}).(auth.TokenInfo)
	return t, ok
}

// Handler returns the http.Handler of the endpoint. It checks the bearer token of every request:
// without a valid one the answer is the problem of fail and no tool runs. The session of the cookie
// opens nothing here. The transport is stateless and answers in JSON, so no replica holds a session.
func (s *Server) Handler(authn Authenticator, fail func(http.ResponseWriter, *http.Request, error)) http.Handler {
	inner := sdk.NewStreamableHTTPHandler(func(*http.Request) *sdk.Server { return s.sdk }, &sdk.StreamableHTTPOptions{
		Stateless:    true,
		JSONResponse: true,
		Logger:       s.opts.Logger,
	})
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		sess, ti, err := authn.AuthenticateToken(r.Context(), r)
		if err != nil {
			fail(w, r, err)
			return
		}
		ctx := withToken(auth.WithSession(r.Context(), sess), ti)
		inner.ServeHTTP(w, r.WithContext(ctx))
	})
}
