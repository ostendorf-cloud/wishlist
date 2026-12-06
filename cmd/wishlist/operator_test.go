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

// legalWithTokens is a prerendered legal page as the build writes it: the
// meta tag placeholder, the tokens of operator.Fill in the text, and one
// optional line for a field the test operator sets and one it does not.
const legalWithTokens = `<!doctype html><html><head>` +
	`<meta name="wishlist-operator" content="` + operatorPlaceholder + `" />` +
	`</head><body><p>__GOVUE_OPERATOR_NAME__<br>__GOVUE_OPERATOR_STREET__<br>` +
	`__GOVUE_OPERATOR_POSTAL_CODE__ __GOVUE_OPERATOR_CITY__</p>` +
	`__GOVUE_OPERATOR_BEGIN_PHONE__<p>Phone: __GOVUE_OPERATOR_PHONE__</p>__GOVUE_OPERATOR_END_PHONE__` +
	`__GOVUE_OPERATOR_BEGIN_REGISTER__<p>Register: __GOVUE_OPERATOR_REGISTER__</p>__GOVUE_OPERATOR_END_REGISTER__` +
	`<p>__GOVUE_OPERATOR_EMAIL__</p></body></html>`

// shellFS is a build with every page that reads the operator, plus one that
// does not.
func shellFS() fstest.MapFS {
	dist := fstest.MapFS{"assets/app.js": {Data: []byte("console.log(1)")}}
	dist[operator.DefaultFile] = &fstest.MapFile{Data: []byte(shellWithPlaceholder)}
	for _, name := range legalPages() {
		dist[name] = &fstest.MapFile{Data: []byte(legalWithTokens)}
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

func TestWithOperatorFillsTheTextOfTheLegalPages(t *testing.T) {
	t.Parallel()

	dist, err := withOperator(shellFS(), testOperator)
	if err != nil {
		t.Fatalf("withOperator() error = %v", err)
	}

	for _, name := range legalPages() {
		data, err := fs.ReadFile(dist, name)
		if err != nil {
			t.Fatalf("ReadFile(%q) error = %v", name, err)
		}
		page := string(data)
		if strings.Contains(page, "__GOVUE_OPERATOR_") {
			t.Errorf("%s still carries a token", name)
		}
		// The name holds a quote, so a text node must carry it escaped.
		for _, want := range []string{
			"<p>" + html.EscapeString(testOperator.Name) + "<br>Musterstr. 12<br>12345 Musterstadt</p>",
			"<p>Phone: +49 30 1234567</p>",
			"<p>kontakt@example.invalid</p>",
		} {
			if !strings.Contains(page, want) {
				t.Errorf("%s lacks %q", name, want)
			}
		}
		if strings.Contains(page, "Register") {
			t.Errorf("%s keeps the line of the register, which the operator leaves empty", name)
		}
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

	noToken := shellFS()
	noToken["en/imprint/index.html"] = &fstest.MapFile{Data: []byte(shellWithPlaceholder)}
	unknownToken := shellFS()
	unknownToken["de/privacy/index.html"] = &fstest.MapFile{
		Data: []byte(shellWithPlaceholder + "__GOVUE_OPERATOR_NAMEE__"),
	}
	lineOfRequiredField := shellFS()
	lineOfRequiredField["de/privacy/index.html"] = &fstest.MapFile{
		Data: []byte(shellWithPlaceholder + "__GOVUE_OPERATOR_BEGIN_NAME__x__GOVUE_OPERATOR_END_NAME__"),
	}

	tests := []struct {
		name string
		dist fs.FS
		op   operator.Operator
		// wantIs is the sentinel the error must wrap, nil when the failure is
		// the build's and carries none.
		wantIs error
	}{
		{name: "no operator", dist: shellFS(), op: operator.Operator{}, wantIs: operator.ErrRequired},
		{name: "a legal page carries no token", dist: noToken, op: testOperator},
		{name: "a legal page carries an unknown token", dist: unknownToken, op: testOperator},
		{name: "a legal page has a line around a required field", dist: lineOfRequiredField, op: testOperator},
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
	for _, name := range legalPages() {
		data, err := fs.ReadFile(dist, name)
		if err != nil {
			t.Fatalf("ReadFile(%q) error = %v", name, err)
		}
		for _, token := range []string{"__GOVUE_OPERATOR_NAME__", "__GOVUE_OPERATOR_EMAIL__"} {
			if !strings.Contains(string(data), token) {
				t.Errorf("%s does not carry the token %s", name, token)
			}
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

// TestTheServedLegalPagesNameTheOperatorWithoutAScript reads the four pages
// as a visitor without JavaScript does: the markup with every tag removed.
// The meta tag is a tag, so only text reaches the check.
func TestTheServedLegalPagesNameTheOperatorWithoutAScript(t *testing.T) {
	t.Parallel()

	handler, err := buildHandler(slog.New(slog.DiscardHandler), handlerDeps{
		owners:   ownertest.New(),
		accounts: accounts.New(newFakeBackend()),
		cfg:      config.Config{Operator: testOperator},
	})
	if err != nil {
		t.Fatalf("buildHandler() error = %v", err)
	}

	tags := regexp.MustCompile(`(?s)<script.*?</script>|<[^>]*>`)
	tests := []struct {
		path string
		// absent are texts of optional lines the test operator leaves empty.
		absent []string
		// vat is the text the VAT line of the imprint carries, empty for the privacy page.
		vat string
	}{
		{path: "/de/imprint", absent: []string{"Vertreten durch", "Registereintrag"}, vat: "Umsatzsteuer-Identifikationsnummer"},
		{path: "/en/imprint", absent: []string{"Represented by", "Register entry"}, vat: "VAT identification number"},
		{path: "/de/privacy", absent: []string{"Datenschutz: "}},
		{path: "/en/privacy", absent: []string{"Data protection: "}},
	}
	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			t.Parallel()
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, tt.path, nil))
			if rec.Code != http.StatusOK {
				t.Fatalf("GET %s = %d, want 200", tt.path, rec.Code)
			}
			text := html.UnescapeString(tags.ReplaceAllString(rec.Body.String(), " "))

			if strings.Contains(text, "__GOVUE_OPERATOR_") {
				t.Errorf("GET %s serves a raw token", tt.path)
			}
			for _, want := range []string{
				testOperator.Name,
				testOperator.Street,
				testOperator.PostalCode + " " + testOperator.City,
				testOperator.Email,
				testOperator.Phone,
			} {
				if !strings.Contains(text, want) {
					t.Errorf("GET %s text lacks %q", tt.path, want)
				}
			}
			if tt.vat != "" && !strings.Contains(text, tt.vat) {
				t.Errorf("GET %s text lacks the VAT line %q", tt.path, tt.vat)
			}
			if tt.vat != "" && !strings.Contains(text, testOperator.VATID) {
				t.Errorf("GET %s text lacks the VAT id", tt.path)
			}
			for _, not := range tt.absent {
				if strings.Contains(text, not) {
					t.Errorf("GET %s text holds %q, a line of a field the operator leaves empty", tt.path, not)
				}
			}
		})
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
