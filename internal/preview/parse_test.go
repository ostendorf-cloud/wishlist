// SPDX-License-Identifier: Apache-2.0

package preview

import (
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func ptr[T any](v T) *T { return &v }

func TestParse(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name     string
		file     string
		base     string
		title    string
		shop     string
		cents    *int64
		currency *string
		image    string
	}{
		{
			name: "json-ld product wins over open graph", file: "jsonld-product.html", base: "https://www.example.com/p/1",
			title: "Espresso machine", shop: "Example Shop", cents: ptr(int64(12990)), currency: ptr("EUR"),
			image: "https://shop.example/img/a.png",
		},
		{
			name: "json-ld product inside a graph", file: "jsonld-graph.html", base: "https://www.graph.example/p/1",
			title: "Graph product", shop: "graph.example", cents: ptr(int64(129950)), currency: ptr("USD"),
			image: "https://www.graph.example/media/p.jpg",
		},
		{
			name: "open graph only", file: "opengraph.html", base: "https://shop.example/p",
			title: "Open Graph title", shop: "OG Shop", cents: ptr(int64(129900)), currency: ptr("CHF"),
			image: "https://shop.example/og.png",
		},
		{name: "title only", file: "title-only.html", base: "https://shop.example/p", title: "Only a title", shop: "shop.example"},
		{
			name: "iso-8859-1 page and comma price", file: "latin1.html", base: "https://shop.example/p",
			title: "Grüße aus Köln", shop: "shop.example", cents: ptr(int64(12990)), currency: ptr("EUR"),
		},
		{name: "unreadable price", file: "bad-price.html", base: "https://shop.example/p", title: "Bad price", shop: "shop.example"},
		{
			name: "relative open graph image", file: "relative-image.html", base: "https://shop.example/a/b/page",
			title: "Relative", shop: "shop.example", image: "https://shop.example/a/img/cover.webp",
		},
		{name: "no data at all", file: "nothing.html", base: "https://www.shop.example/p", shop: "shop.example"},
		{
			name: "thomann page", file: "thomann-product.html", base: "https://www.thomann.de/de/x.htm",
			title: "📢 Waves eMotion LV1 Full Access Bundle", shop: "Musikhaus Thomann",
			image: "https://www.thomann.de/thumb/opengraph/pics/prod/656585.jpg",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			body, err := os.ReadFile(filepath.Join("testdata", tt.file))
			if err != nil {
				t.Fatal(err)
			}
			base, err := url.Parse(tt.base)
			if err != nil {
				t.Fatal(err)
			}
			got := parse(body, "text/html", base)
			if got.title != tt.title || got.shop != tt.shop || got.imageURL != tt.image {
				t.Errorf("parse = title %q shop %q image %q, want %q %q %q", got.title, got.shop, got.imageURL, tt.title, tt.shop, tt.image)
			}
			if !equalPtr(got.priceCents, tt.cents) || !equalPtr(got.currency, tt.currency) {
				t.Errorf("price = %v %v, want %v %v", deref(got.priceCents), deref(got.currency), deref(tt.cents), deref(tt.currency))
			}
		})
	}
}

func equalPtr[T comparable](a, b *T) bool {
	if a == nil || b == nil {
		return a == b
	}
	return *a == *b
}

func deref[T any](p *T) any {
	if p == nil {
		return nil
	}
	return *p
}

func TestParseCurrency(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name, amount, code string
		numeric            bool
		cents              *int64
		currency           *string
	}{
		{"valid", "10,00", "EUR", false, ptr(int64(1000)), ptr("EUR")},
		{"lower case code is lifted", "10", "eur", false, ptr(int64(1000)), ptr("EUR")},
		{"code of four letters", "10", "EURO", false, nil, nil},
		{"code with a digit", "10", "E1R", false, nil, nil},
		{"no code and no symbol", "10", "", false, nil, nil},
		{"symbol stands in for the code", "10 €", "", false, ptr(int64(1000)), ptr("EUR")},
		{"json number", "1299.5", "USD", true, ptr(int64(129950)), ptr("USD")},
		{"no price", "free", "EUR", false, nil, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			cents, cur := price(tt.amount, tt.code, tt.numeric)
			if !equalPtr(cents, tt.cents) || !equalPtr(cur, tt.currency) {
				t.Errorf("price = %v %v, want %v %v", deref(cents), deref(cur), deref(tt.cents), deref(tt.currency))
			}
		})
	}
}

func TestParseLimits(t *testing.T) {
	t.Parallel()
	long := strings.Repeat("ä", 500)
	body := `<html><head><title>` + long + `</title><meta property="og:site_name" content="` + long + `"></head></html>`
	got := parse([]byte(body), "text/html; charset=utf-8", nil)
	if n := len([]rune(got.title)); n != maxTitleRunes {
		t.Errorf("title has %d runes, want %d", n, maxTitleRunes)
	}
	if n := len([]rune(got.shop)); n != maxShopRunes {
		t.Errorf("shop has %d runes, want %d", n, maxShopRunes)
	}
}
