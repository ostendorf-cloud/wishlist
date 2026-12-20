// SPDX-License-Identifier: Apache-2.0

package auth_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/ostendorf-cloud/wishlist/internal/auth"
)

func TestLimiter(t *testing.T) {
	t.Parallel()
	now := time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)
	l := auth.NewLimiter(2, time.Minute, func() time.Time { return now })

	for i := range 2 {
		if ok, _ := l.Allow("a"); !ok {
			t.Fatalf("request %d of a was refused", i+1)
		}
	}
	ok, wait := l.Allow("a")
	if ok || wait != time.Minute {
		t.Errorf("third request of a = %v, %v; want refused with a wait of a minute", ok, wait)
	}
	if ok, _ := l.Allow("b"); !ok {
		t.Error("another client was refused")
	}
	if over, _ := l.Over("a"); !over {
		t.Error("Over says a is not over its limit")
	}
	now = now.Add(time.Minute)
	if ok, _ := l.Allow("a"); !ok {
		t.Error("a window later the client is still refused")
	}
}

func TestClientKey(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		remote string
		header string
		value  string
		want   string
	}{
		{"the connection", "203.0.113.7:5000", "", "", "203.0.113.7"},
		{"an IPv6 address counts by its /64", "[2001:db8:1:2:3:4:5:6]:5000", "", "", "2001:db8:1:2::/64"},
		{"a trusted header", "10.0.0.1:5000", "X-Forwarded-For", "198.51.100.1, 203.0.113.9", "203.0.113.9"},
		{"a header that is not an address", "10.0.0.1:5000", "X-Forwarded-For", "nonsense", "10.0.0.1"},
		{"a header nobody trusts", "10.0.0.1:5000", "", "198.51.100.1", "10.0.0.1"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			r, err := http.NewRequestWithContext(t.Context(), http.MethodGet, "/", nil)
			if err != nil {
				t.Fatal(err)
			}
			r.RemoteAddr = tt.remote
			if tt.value != "" {
				r.Header.Set("X-Forwarded-For", tt.value)
			}
			if got := auth.ClientKey(r, tt.header); got != tt.want {
				t.Errorf("ClientKey = %q, want %q", got, tt.want)
			}
		})
	}
}
