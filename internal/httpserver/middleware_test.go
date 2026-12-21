// SPDX-License-Identifier: Apache-2.0

package httpserver

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/ostendorf-cloud/wishlist/internal/picture"
)

func TestBodyLimit(t *testing.T) {
	t.Parallel()
	tests := []struct {
		method, path string
		want         int64
	}{
		{http.MethodPut, "/api/wishes/019a0000-0000-7000-8000-000000000000/picture", picture.MaxBytes + 1},
		{http.MethodPost, "/api/wishes/019a0000-0000-7000-8000-000000000000/picture", MaxBodyBytes},
		{http.MethodPatch, "/api/wishes/019a0000-0000-7000-8000-000000000000", MaxBodyBytes},
		{http.MethodPut, "/api/wishes/019a0000-0000-7000-8000-000000000000", MaxBodyBytes},
		{http.MethodPut, "/api/wishes//picture", MaxBodyBytes},
		{http.MethodPut, "/api/wishes/a/b/picture", MaxBodyBytes},
		{http.MethodPut, "/api/lists/019a0000-0000-7000-8000-000000000000/picture", MaxBodyBytes},
		{http.MethodPut, "/wishes/019a0000-0000-7000-8000-000000000000/picture", MaxBodyBytes},
		{http.MethodPut, "/api/shared/token/wishes/019a0000-0000-7000-8000-000000000000/reservation", MaxBodyBytes},
	}
	for _, tt := range tests {
		t.Run(tt.method+" "+tt.path, func(t *testing.T) {
			t.Parallel()
			var limit int64
			h := bodyLimitMiddleware()(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
				// Read until the reader refuses: the size of the refusal is the limit.
				buf := make([]byte, 1<<10)
				for {
					n, err := r.Body.Read(buf)
					limit += int64(n)
					if err != nil {
						return
					}
				}
			}))
			req := httptest.NewRequestWithContext(t.Context(), tt.method, tt.path, bytes.NewReader(make([]byte, 7<<20)))
			h.ServeHTTP(httptest.NewRecorder(), req)
			if limit != tt.want {
				t.Fatalf("read %d bytes, want the limit %d", limit, tt.want)
			}
		})
	}
}
