// SPDX-License-Identifier: Apache-2.0

package preview

import (
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"
)

// The cause of a failed fetch goes to the log. It must not quote the path or the query of the link.
func TestErrorsDoNotQuoteTheLink(t *testing.T) {
	t.Parallel()
	closed := serve(t, map[string]http.HandlerFunc{})
	closedURL := closed.URL
	closed.Close()
	redirecting := serve(t, map[string]http.HandlerFunc{"/": func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "ftp://example.com/secret/other?token=xyz", http.StatusFound)
	}})
	slow := serve(t, map[string]http.HandlerFunc{"/": func(_ http.ResponseWriter, r *http.Request) {
		select {
		case <-r.Context().Done():
		case <-time.After(3 * time.Second):
		}
	}})
	for name, base := range map[string]string{"closed port": closedURL, "refused redirect": redirecting.URL, "timeout": slow.URL} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			u, err := url.Parse(base)
			if err != nil {
				t.Fatal(err)
			}
			c := testClient(Options{HeaderTimeout: 100 * time.Millisecond}, closed)
			c.extraPort = u.Port()
			_, err = c.Fetch(t.Context(), base+"/secret/path?token=abc")
			if err == nil {
				t.Fatal("no error")
			}
			if text := err.Error(); strings.Contains(text, "secret") || strings.Contains(text, "token") {
				t.Errorf("the error quotes the link: %s", text)
			}
		})
	}
}
