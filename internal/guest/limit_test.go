// SPDX-License-Identifier: Apache-2.0

package guest

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestLimitKeyHasAFixedSize(t *testing.T) {
	t.Parallel()
	r := httptest.NewRequestWithContext(t.Context(), http.MethodDelete, "/", nil)
	r.RemoteAddr = "192.0.2.1:1234"
	short := limitKey(r, "", "abc")
	long := limitKey(r, "", strings.Repeat("x", 1<<20))
	if len(short) != len(long) {
		t.Errorf("key sizes differ: %d for a short token, %d for a long one", len(short), len(long))
	}
	if len(long) > 100 {
		t.Errorf("key of %d bytes, want a fixed small size", len(long))
	}
	if short == limitKey(r, "", "abd") {
		t.Error("different tokens share a key")
	}
	if strings.Contains(long, "xxxx") {
		t.Error("the key holds the raw token")
	}
}
