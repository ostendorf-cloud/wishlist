// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"encoding/json"
	"errors"
	"html"
	"io/fs"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/ostendorf-cloud/govue/operator"

	"github.com/ostendorf-cloud/wishlist/internal/accounts"
	"github.com/ostendorf-cloud/wishlist/internal/config"
	"github.com/ostendorf-cloud/wishlist/internal/webapp/owner/ownertest"
)

// testOperator is the operator every test rig serves. It carries a character
// that the attribute escaping must handle, so a page that is not escaped
// correctly fails the round trip.
var testOperator = operator.Operator{
	Name:       `Erika "E." Mustermann`,
	Street:     "Musterstr. 12",
	PostalCode: "12345",
	City:       "Musterstadt",
	Email:      "kontakt@example.invalid",
	Phone:      "+49 30 1234567",
	VATID:      "DE123456789",
}

// shellWithPlaceholder is a page as the build writes it.
const shellWithPlaceholder = `<!doctype html><html><head>` +
	`<meta name="wishlist-operator" content="` + operatorPlaceholder + `" />` +
	`</head><body></body></html>`

// shellFS is a build with every page that reads the operator, plus one that
// does not.
func shellFS() fstest.MapFS {
	dist := fstest.MapFS{"assets/app.js": {Data: []byte("console.log(1)")}}
	for _, name := range operatorPages() {
		dist[name] = &fstest.MapFile{Data: []byte(shellWithPlaceholder)}
	}
	return dist
}

// operatorOf reads the operator back out of the meta tag of a page, the way
// the browser does: the attribute value, unescaped, parsed as JSON.
func operatorOf(t *testing.T, page string) operator.Operator {
	t.Helper()
	m := regexp.MustCompile(`<meta name="wishlist-operator" content="([^"]*)"`).FindStringSubmatch(page)
	if m == nil {
		t.Fatalf("page has no operator meta tag:\n%s", page)
	}
	var got operator.Operator
	if err := json.Unmarshal([]byte(html.UnescapeString(m[1])), &got); err != nil {
		t.Fatalf("operator meta tag is not JSON: %v", err)
	}
	return got
}

func TestWithOperatorWritesTheOperatorIntoEveryPageThatReadsIt(t *testing.T) {
	t.Parallel()

	dist, err := withOperator(shellFS(), testOperator)
	if err != nil {
		t.Fatalf("withOperator() error = %v", err)
	}

	for _, name := range operatorPages() {
		data, err := fs.ReadFile(dist, name)
		if err != nil {
			t.Fatalf("ReadFile(%q) error = %v", name, err)
		}
		page := string(data)
		if strings.Contains(page, operatorPlaceholder) {
			t.Errorf("%s still carries the placeholder", name)
		}
		if got := operatorOf(t, page); got != testOperator {
			t.Errorf("%s operator = %+v, want %+v", name, got, testOperator)
		}
	}

	asset, err := fs.ReadFile(dist, "assets/app.js")
	if err != nil || string(asset) != "console.log(1)" {
		t.Errorf("assets/app.js = %q, %v, want it unchanged", asset, err)
	}
}

func TestOperatorPagesNamesTheShellAndTheFourLegalPages(t *testing.T) {
	t.Parallel()

	want := []string{
		"index.html",
		"de/imprint/index.html",
		"de/privacy/index.html",
		"en/imprint/index.html",
		"en/privacy/index.html",
	}
	got := operatorPages()
	if len(got) != len(want) {
		t.Fatalf("operatorPages() = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("operatorPages()[%d] = %q, want %q", i, got[i], want[i])
		}
	}
}

func TestWithOperatorRefusesWhatWouldServeAnImprintWithoutAnOperator(t *testing.T) {
	t.Parallel()

	missingPage := shellFS()
	delete(missingPage, "en/privacy/index.html")
	noPlaceholder := shellFS()
	noPlaceholder["de/imprint/index.html"] = &fstest.MapFile{Data: []byte("<html></html>")}

	tests := []struct {
		name string
		dist fs.FS
		op   operator.Operator
		// wantIs is the sentinel the error must wrap, nil when the failure is
		// the build's and carries none.
		wantIs error
	}{
		{name: "no operator", dist: shellFS(), op: operator.Operator{}, wantIs: operator.ErrRequired},
		{name: "a page is missing", dist: missingPage, op: testOperator},
		{name: "a page lacks the placeholder", dist: noPlaceholder, op: testOperator},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			dist, err := withOperator(tt.dist, tt.op)
			if err == nil {
				t.Fatalf("withOperator() = %v, nil, want an error", dist)
			}
			if tt.wantIs != nil && !errors.Is(err, tt.wantIs) {
				t.Errorf("withOperator() error = %v, want it to wrap %v", err, tt.wantIs)
			}
		})
	}
}

// TestTheBuildCarriesThePlaceholderOnEveryPageThatReadsTheOperator keeps the
// build and withOperator in step: a page the prerender stops writing, or a
// shell that loses its meta tag, fails here and not at the first start.
func TestTheBuildCarriesThePlaceholderOnEveryPageThatReadsTheOperator(t *testing.T) {
	t.Parallel()

	dist, err := fs.Sub(distFS, "dist")
	if err != nil {
		t.Fatalf("fs.Sub(distFS, \"dist\") error = %v", err)
	}
	for _, name := range operatorPages() {
		data, err := fs.ReadFile(dist, name)
		if err != nil {
			t.Fatalf("ReadFile(%q) error = %v", name, err)
		}
		if !strings.Contains(string(data), operatorPlaceholder) {
			t.Errorf("%s does not carry %s", name, operatorPlaceholder)
		}
	}
	if _, err := withOperator(dist, testOperator); err != nil {
		t.Errorf("withOperator(embedded dist) error = %v", err)
	}
}

func TestTheServedPagesCarryTheConfiguredOperator(t *testing.T) {
	t.Parallel()

	handler, err := buildHandler(slog.New(slog.DiscardHandler), handlerDeps{
		owners:   ownertest.New(),
		accounts: accounts.New(newFakeBackend()),
		cfg:      config.Config{Operator: testOperator},
	})
	if err != nil {
		t.Fatalf("buildHandler() error = %v", err)
	}

	for _, path := range []string{"/", "/de/imprint", "/en/imprint", "/de/privacy", "/en/privacy"} {
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, path, nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("GET %s = %d, want 200", path, rec.Code)
		}
		body := rec.Body.String()
		if strings.Contains(body, operatorPlaceholder) {
			t.Errorf("GET %s still carries the placeholder", path)
		}
		if got := operatorOf(t, body); got != testOperator {
			t.Errorf("GET %s operator = %+v, want %+v", path, got, testOperator)
		}
	}
}

func TestStartRefusesAnInvalidOperator(t *testing.T) {
	t.Parallel()

	_, err := buildHandler(slog.New(slog.DiscardHandler), handlerDeps{
		owners:   ownertest.New(),
		accounts: accounts.New(newFakeBackend()),
		cfg:      config.Config{},
	})
	if !errors.Is(err, operator.ErrRequired) {
		t.Errorf("buildHandler() with no operator error = %v, want it to wrap %v", err, operator.ErrRequired)
	}
}
