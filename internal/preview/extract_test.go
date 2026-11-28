// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

package preview

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"testing"
)

func mustURL(t *testing.T, raw string) *url.URL {
	t.Helper()
	u, err := url.Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	return u
}

// want is a Result with the price as a plain number, where 0 means absent. A
// zero price is never a valid result, so the shorthand loses nothing.
type want struct {
	title, description, image, shop string
	cents                           int64
	currency                        string
}

func (w want) result() Result {
	r := Result{Title: w.title, Description: w.description, ImageURL: w.image, Shop: w.shop, Currency: w.currency}
	if w.cents != 0 {
		r.PriceCents = &w.cents
	}
	return r
}

func sameResult(a, b Result) bool {
	if (a.PriceCents == nil) != (b.PriceCents == nil) {
		return false
	}
	if a.PriceCents != nil && *a.PriceCents != *b.PriceCents {
		return false
	}
	a.PriceCents, b.PriceCents = nil, nil
	return a == b
}

func describe(r Result) string {
	cents := "none"
	if r.PriceCents != nil {
		cents = strconv.FormatInt(*r.PriceCents, 10)
	}
	return fmt.Sprintf("title=%q description=%q image=%q shop=%q cents=%s currency=%q",
		r.Title, r.Description, r.ImageURL, r.Shop, cents, r.Currency)
}

func TestExtract(t *testing.T) {
	t.Parallel()
	base := mustURL(t, "https://www.example-shop.test/p/lamp-4711?ref=x")

	tests := []struct {
		name string
		doc  string
		want want
	}{
		{
			name: "json-ld product with a numeric price",
			doc: `<html><head><title>Lamp | Example Shop</title>
<script type="application/ld+json">
{"@context":"https://schema.org","@type":"Product","name":"Oak Desk Lamp",
 "description":"Warm light, solid oak.",
 "image":["/img/lamp-1.jpg","/img/lamp-2.jpg"],
 "offers":{"@type":"Offer","price":49.9,"priceCurrency":"EUR"}}
</script></head></html>`,
			want: want{
				title: "Oak Desk Lamp", description: "Warm light, solid oak.",
				image: "https://www.example-shop.test/img/lamp-1.jpg", shop: "example-shop.test",
				cents: 4990, currency: "EUR",
			},
		},
		{
			name: "json-ld product inside a graph with an offer list and string price",
			doc: `<script type="application/ld+json">{"@graph":[
{"@type":"WebSite","name":"Example Shop"},
{"@type":["Product","Thing"],"name":"Standing Desk","image":{"@type":"ImageObject","url":"https://cdn.example-shop.test/desk.png"},
 "offers":[{"@type":"Offer","price":"1299.00","priceCurrency":"EUR"},{"@type":"Offer","price":"1399.00","priceCurrency":"EUR"}]}]}</script>`,
			want: want{
				title: "Standing Desk", image: "https://cdn.example-shop.test/desk.png",
				shop: "example-shop.test", cents: 129900, currency: "EUR",
			},
		},
		{
			name: "json-ld aggregate offer uses the low price",
			doc: `<script type="application/ld+json">{"@type":"Product","name":"Kettle",
"offers":{"@type":"AggregateOffer","lowPrice":"24.5","highPrice":"39","priceCurrency":"GBP"}}</script>`,
			want: want{title: "Kettle", shop: "example-shop.test", cents: 2450, currency: "GBP"},
		},
		{
			name: "json-ld price in a price specification",
			doc: `<script type="application/ld+json">{"@type":"Product","name":"Bike Bell",
"offers":{"@type":"Offer","priceSpecification":{"price":"7.50","priceCurrency":"CHF"}}}</script>`,
			want: want{title: "Bike Bell", shop: "example-shop.test", cents: 750, currency: "CHF"},
		},
		{
			name: "json-ld product group takes the price of a variant",
			doc: `<script type="application/ld+json">{"@type":"ProductGroup","name":"T-Shirt",
"hasVariant":[{"@type":"Product","name":"T-Shirt S","offers":{"price":19.99,"priceCurrency":"USD"}}]}</script>`,
			want: want{title: "T-Shirt", shop: "example-shop.test", cents: 1999, currency: "USD"},
		},
		{
			name: "a broken json-ld block does not hide the next one",
			doc: `<script type="application/ld+json">{"@type":"Product", "name": </script>
<script type="application/ld+json">{"@type":"Product","name":"Good","offers":{"price":5,"priceCurrency":"EUR"}}</script>`,
			want: want{title: "Good", shop: "example-shop.test", cents: 500, currency: "EUR"},
		},
		{
			name: "json-ld that is no product falls back to the open graph tags",
			doc: `<meta property="og:title" content="Fallback Title">
<script type="application/ld+json">{"@type":"Organization","name":"Example Shop Inc"}</script>`,
			want: want{title: "Fallback Title", shop: "example-shop.test"},
		},
		{
			name: "open graph and product meta tags",
			doc: `<head><title>ignored</title>
<meta property="og:title" content="Tom &amp; Jerry Mug">
<meta property="og:description" content="  Ceramic,
   350 ml  ">
<meta property="og:site_name" content="Mug World">
<meta property="og:image" content="//cdn.example-shop.test/mug.jpg">
<meta property="product:price:amount" content="12.99">
<meta property="product:price:currency" content="eur"></head>`,
			want: want{
				title: "Tom & Jerry Mug", description: "Ceramic, 350 ml", shop: "Mug World",
				image: "https://cdn.example-shop.test/mug.jpg", cents: 1299, currency: "EUR",
			},
		},
		{
			name: "the secure image wins and the first tag wins",
			doc: `<meta property="og:image" content="http://cdn.example-shop.test/plain.jpg">
<meta property="og:image:secure_url" content="https://cdn.example-shop.test/secure.jpg">
<meta property="og:title" content="First"><meta property="og:title" content="Second">`,
			want: want{title: "First", image: "https://cdn.example-shop.test/secure.jpg", shop: "example-shop.test"},
		},
		{
			name: "document title and twitter tags fill the gaps",
			doc: `<title>Plain Page</title><meta name="twitter:description" content="Short text">
<meta name="twitter:image" content="/t.png">`,
			want: want{title: "Plain Page", description: "Short text", image: "https://www.example-shop.test/t.png", shop: "example-shop.test"},
		},
		{
			name: "a meta description is the last resort for the description",
			doc:  `<title>Page</title><meta name="description" content="From the search snippet">`,
			want: want{title: "Page", description: "From the search snippet", shop: "example-shop.test"},
		},
		{
			name: "microdata price in an element, printed the German way",
			doc:  `<div><span itemprop="price">1.299,00 &euro;</span></div>`,
			want: want{shop: "example-shop.test", cents: 129900, currency: "EUR"},
		},
		{
			name: "microdata price in a content attribute with its currency",
			doc: `<div itemprop="offers"><meta itemprop="price" content="19.90">
<meta itemprop="priceCurrency" content="SEK"></div>`,
			want: want{shop: "example-shop.test", cents: 1990, currency: "SEK"},
		},
		{
			name: "a printed price with a dollar sign",
			doc:  `<span itemprop="price"><b>$</b> 1,299.99</span>`,
			want: want{shop: "example-shop.test", cents: 129999, currency: "USD"},
		},
		{
			name: "a price without a currency is dropped",
			doc:  `<title>Gadget</title><meta property="product:price:amount" content="12.99">`,
			want: want{title: "Gadget", shop: "example-shop.test"},
		},
		{
			name: "a json-ld price without a currency yields to a complete source",
			doc: `<script type="application/ld+json">{"@type":"Product","name":"Gadget","offers":{"price":10}}</script>
<meta property="og:price:amount" content="11.00"><meta property="og:price:currency" content="EUR">`,
			want: want{title: "Gadget", shop: "example-shop.test", cents: 1100, currency: "EUR"},
		},
		{
			name: "a price of zero is absent",
			doc:  `<meta property="product:price:amount" content="0.00"><meta property="product:price:currency" content="EUR">`,
			want: want{shop: "example-shop.test"},
		},
		{
			name: "a negative price is absent",
			doc:  `<meta property="product:price:amount" content="-5.00"><meta property="product:price:currency" content="EUR">`,
			want: want{shop: "example-shop.test"},
		},
		{
			name: "an unreadable price is absent",
			doc:  `<meta property="product:price:amount" content="on request"><meta property="product:price:currency" content="EUR">`,
			want: want{shop: "example-shop.test"},
		},
		{
			name: "an absurd price is absent",
			doc:  `<meta property="product:price:amount" content="99999999999999999999.00"><meta property="product:price:currency" content="EUR">`,
			want: want{shop: "example-shop.test"},
		},
		{
			name: "a currency that is not a code is ignored",
			doc:  `<meta property="product:price:amount" content="5.00"><meta property="product:price:currency" content="<script>">`,
			want: want{shop: "example-shop.test"},
		},
		{
			name: "a javascript image is dropped",
			doc:  `<meta property="og:image" content="javascript:alert(1)"><meta property="og:title" content="T">`,
			want: want{title: "T", shop: "example-shop.test"},
		},
		{
			name: "a data image is dropped",
			doc:  `<meta property="og:image" content="data:image/svg+xml,&lt;svg onload=alert(1)&gt;"><meta property="og:title" content="T">`,
			want: want{title: "T", shop: "example-shop.test"},
		},
		{
			name: "an image address with credentials is dropped",
			doc:  `<meta property="og:image" content="https://user:pw@cdn.example-shop.test/a.jpg"><meta property="og:title" content="T">`,
			want: want{title: "T", shop: "example-shop.test"},
		},
		{
			name: "a bad first image yields to the next candidate",
			doc: `<meta property="og:image:secure_url" content="ftp://cdn.example-shop.test/a.jpg">
<meta property="twitter:image" content="https://cdn.example-shop.test/b.jpg">`,
			want: want{image: "https://cdn.example-shop.test/b.jpg", shop: "example-shop.test"},
		},
		{
			name: "markup inside a script is not read",
			doc: `<title>Real Title</title>
<script>var tpl = "<meta property='og:title' content='Injected'><span itemprop='price'>1.00 EUR</span>";</script>
<style>/* <meta property="og:site_name" content="Injected"> */</style>`,
			want: want{title: "Real Title", shop: "example-shop.test"},
		},
		{
			name: "a commented out tag is not read",
			doc:  `<!-- <meta property="og:title" content="Old"> --><meta property="og:title" content="New">`,
			want: want{title: "New", shop: "example-shop.test"},
		},
		{
			name: "mixed case tags and unquoted attributes",
			doc:  `<META PROPERTY=og:title CONTENT=Loud><Title>x</Title>`,
			want: want{title: "Loud", shop: "example-shop.test"},
		},
		{
			name: "markup in a title is text",
			doc:  `<meta property="og:title" content="&lt;img src=x onerror=alert(1)&gt;">`,
			want: want{title: "<img src=x onerror=alert(1)>", shop: "example-shop.test"},
		},
		{
			name: "a promotion marker in front of the title is dropped",
			doc:  `<meta property="og:title" content="📢 Studio Monitor">`,
			want: want{title: "Studio Monitor", shop: "example-shop.test"},
		},
		{
			name: "an emoji with a selector and a joiner in front of the title is dropped",
			doc:  `<meta property="og:title" content="&#128104;&#8205;&#127908;&#65039; Microphone &amp; Stand">`,
			want: want{title: "Microphone & Stand", shop: "example-shop.test"},
		},
		{
			name: "a symbol inside the title stays",
			doc:  `<meta property="og:title" content="Studio Monitor 📢 Sale">`,
			want: want{title: "Studio Monitor 📢 Sale", shop: "example-shop.test"},
		},
		{
			name: "a title of nothing but symbols stays",
			doc:  `<meta property="og:title" content="📢">`,
			want: want{title: "📢", shop: "example-shop.test"},
		},
		{
			name: "a page that says nothing",
			doc:  `<html><body><p>hello</p></body></html>`,
			want: want{shop: "example-shop.test"},
		},
		{
			name: "an empty document",
			doc:  ``,
			want: want{shop: "example-shop.test"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := Extract(base, []byte(tt.doc))
			if want := tt.want.result(); !sameResult(got, want) {
				t.Errorf("Extract:\n got  %s\n want %s", describe(got), describe(want))
			}
		})
	}
}

func TestExtractCapsTheFieldLengths(t *testing.T) {
	t.Parallel()
	long := strings.Repeat("ü", 5000)
	doc := `<meta property="og:title" content="` + long + `">` +
		`<meta property="og:description" content="` + long + `">` +
		`<meta property="og:site_name" content="` + long + `">` +
		`<meta property="og:image" content="https://cdn.example-shop.test/` + strings.Repeat("a", 3000) + `.jpg">`
	got := Extract(mustURL(t, "https://example-shop.test/"), []byte(doc))

	for _, c := range []struct {
		field string
		got   int
		want  int
	}{
		{"title", len([]rune(got.Title)), maxTitleRunes},
		{"description", len([]rune(got.Description)), maxDescriptionRunes},
		{"shop", len([]rune(got.Shop)), maxShopRunes},
	} {
		if c.got != c.want {
			t.Errorf("%s has %d runes, want %d", c.field, c.got, c.want)
		}
	}
	if got.ImageURL != "" {
		t.Errorf("an image address of %d runes was kept", len(got.ImageURL))
	}
}

func TestExtractIgnoresAnOversizedJSONLDBlock(t *testing.T) {
	t.Parallel()
	pad := strings.Repeat(" ", maxJSONLDBytes)
	doc := `<title>Fallback</title><script type="application/ld+json">{"@type":"Product","name":"Huge"` + pad + `}</script>`
	got := Extract(mustURL(t, "https://example-shop.test/"), []byte(doc))
	if got.Title != "Fallback" {
		t.Errorf("Title = %q, want the document title: the oversized block was read", got.Title)
	}
}

func TestExtractReadsOnlyTheFirstJSONLDBlocks(t *testing.T) {
	t.Parallel()
	var doc strings.Builder
	for range maxJSONLDBlocks {
		doc.WriteString(`<script type="application/ld+json">{"@type":"Organization"}</script>`)
	}
	doc.WriteString(`<script type="application/ld+json">{"@type":"Product","name":"Late"}</script>`)
	doc.WriteString(`<title>Fallback</title>`)
	got := Extract(mustURL(t, "https://example-shop.test/"), []byte(doc.String()))
	if got.Title != "Fallback" {
		t.Errorf("Title = %q, want the document title: a block past the cap was read", got.Title)
	}
}

func TestExtractSurvivesDeeplyNestedJSONLD(t *testing.T) {
	t.Parallel()
	nested := strings.Repeat(`{"@graph":`, 5000) + `{"@type":"Product","name":"Deep"}` + strings.Repeat(`}`, 5000)
	doc := `<title>Fallback</title><script type="application/ld+json">` + nested + `</script>`
	got := Extract(mustURL(t, "https://example-shop.test/"), []byte(doc))
	if got.Title != "Fallback" {
		t.Errorf("Title = %q, want the document title: the walk went past its depth bound", got.Title)
	}
}

// A document made of unclosed tags must not be scanned once per tag. Without
// the memo of missing closing tags this test runs for minutes, so a failure
// shows as a timeout.
func TestExtractIsLinearOnUnclosedTags(t *testing.T) {
	t.Parallel()
	for name, unit := range map[string]string{
		"title":    "<title>",
		"price":    `<span itemprop="price">`,
		"script":   "<script>",
		"tag soup": `<a b="`,
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			doc := []byte(strings.Repeat(unit, (1<<20)/len(unit)))
			Extract(mustURL(t, "https://example-shop.test/"), doc)
		})
	}
}

func TestPreviewReadsAServedPage(t *testing.T) {
	t.Parallel()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		writeHTML(w, `<meta property="og:title" content="Served Lamp"><meta property="og:image" content="/lamp.jpg">`+
			`<meta property="product:price:amount" content="30"><meta property="product:price:currency" content="EUR">`)
	}))
	t.Cleanup(srv.Close)

	got, err := serverFetcher(t, srv, Config{}).Preview(context.Background(), srv.URL+"/item")
	if err != nil {
		t.Fatalf("Preview: %v", err)
	}
	w := want{title: "Served Lamp", image: srv.URL + "/lamp.jpg", shop: "127.0.0.1", cents: 3000, currency: "EUR"}
	if !sameResult(got, w.result()) {
		t.Errorf("Preview:\n got  %s\n want %s", describe(got), describe(w.result()))
	}
}

func TestPreviewPassesTheFetchError(t *testing.T) {
	t.Parallel()
	_, err := New(Config{}).Preview(context.Background(), "ftp://example-shop.test/x")
	if !errors.Is(err, ErrInvalidURL) {
		t.Errorf("Preview(ftp) = %v, want ErrInvalidURL", err)
	}
}
