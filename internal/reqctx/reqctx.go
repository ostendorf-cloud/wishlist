// SPDX-License-Identifier: Apache-2.0

// Package reqctx hands the response writer and the request to a handler of the generated strict
// server, which sees neither. A handler needs them to read and set cookies.
package reqctx

import (
	"context"
	"net/http"
)

type key int

const (
	keyWriter key = iota
	keyRequest
)

// With returns a context that carries the writer and the request.
func With(ctx context.Context, w http.ResponseWriter, r *http.Request) context.Context {
	ctx = context.WithValue(ctx, keyWriter, w)
	return context.WithValue(ctx, keyRequest, r)
}

// Writer returns the response writer. Set headers on it before the handler returns.
func Writer(ctx context.Context) http.ResponseWriter {
	w, _ := ctx.Value(keyWriter).(http.ResponseWriter)
	return w
}

// Request returns the request.
func Request(ctx context.Context) *http.Request {
	r, _ := ctx.Value(keyRequest).(*http.Request)
	return r
}
