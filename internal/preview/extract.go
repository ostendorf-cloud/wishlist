// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

package preview

import (
	"context"
	"html"
	"net/url"
	"strings"
	"unicode"
)

// Caps for everything that leaves this package. A page may claim any length.
const (
	maxTitleRunes       = 300
	maxDescriptionRunes = 2000
	maxShopRunes        = 200
	maxImageURLRunes    = 2000
	// maxJSONLDBytes bounds one structured data block. Shops that embed their
	// whole catalogue in one block are not worth the memory.
	maxJSONLDBytes = 256 << 10
)

// Result is what a page said about a product. Every field may be empty. It is
// data from an untrusted page: bounded, decoded to plain text, and nothing
// else was done to it.
type Result struct {
	Title       string
	Description string
	// ImageURL is an absolute http or https address. The picture itself is not
	// fetched.
	ImageURL string
	Shop     string
	// PriceCents and Currency are set together or not at all. A price without
	// a currency, an unreadable price and a price of zero are all absent.
	PriceCents *int64
	Currency   string
}

// Preview fetches the page at rawURL and reads the product from it. A page
// that says nothing is not an error: the Result is then empty.
func (f *Fetcher) Preview(ctx context.Context, rawURL string) (Result, error) {
	page, err := f.Fetch(ctx, rawURL)
	if err != nil {
		return Result{}, err
	}
	return Extract(page.URL, page.Body), nil
}

// Extract reads the product from an already fetched document. Structured data
// (schema.org JSON-LD) wins over the Open Graph and meta tags, which win over
// the document title. Nothing in the document is executed or followed.
func Extract(base *url.URL, document []byte) Result {
	m := scan(document)

	product, hasProduct := productFromJSONLD(m.jsonld)

	r := Result{
		Title:       cleanTitle(pick(product.name, m.ogTitle, m.twitterTitle, m.documentTitle), maxTitleRunes),
		Description: clean(pick(product.description, m.ogDescription, m.twitterDescription, m.metaDescription), maxDescriptionRunes),
		Shop:        clean(pick(m.ogSiteName, hostOf(base)), maxShopRunes),
	}
	images := m.images()
	if hasProduct {
		images = append(append([]string{}, product.images...), images...)
	}
	for _, candidate := range images {
		if r.ImageURL = imageURL(base, candidate); r.ImageURL != "" {
			break
		}
	}

	if cents, currency, ok := pickPrice(product, hasProduct, m); ok {
		r.PriceCents, r.Currency = &cents, currency
	}
	return r
}

// pickPrice returns the first source that gives an amount and a currency
// together. A source that lacks one of them is skipped as a whole: an amount
// from one place and a currency from another would be a guess.
func pickPrice(p product, hasProduct bool, m meta) (int64, string, bool) {
	if hasProduct {
		for _, o := range p.offers {
			if cents, currency, ok := priced(o.amount, o.currency, false); ok {
				return cents, currency, true
			}
		}
	}
	if cents, currency, ok := priced(m.productPrice, m.productCurrency, false); ok {
		return cents, currency, true
	}
	if cents, currency, ok := priced(m.ogPrice, m.ogCurrency, false); ok {
		return cents, currency, true
	}
	return priced(m.itempropPrice, m.itempropCurrency, m.itempropPrinted)
}

// priced reads one amount with its currency. The currency is the one named
// next to it, else the symbol or code inside the amount text. printed says the
// amount is text written for people, where a comma may be the decimal
// separator, and not a machine value with a dot.
func priced(amount, currency string, printed bool) (int64, string, bool) {
	amount = strings.TrimSpace(amount)
	if amount == "" {
		return 0, "", false
	}
	var (
		cents  int64
		symbol string
		ok     bool
	)
	if printed {
		cents, symbol, ok = parsePrice(text(amount))
	} else {
		cents, ok = decimalAmount(amount)
		symbol = priceCurrency(text(amount))
	}
	currency = pick(normalizeCurrency(currency), symbol)
	if !ok || currency == "" {
		return 0, "", false
	}
	return cents, currency, true
}

// decimalAmount reads an amount whose decimal separator is a dot, which is how
// JSON-LD, Open Graph and the content attribute of microdata write it. Text
// that is not such a number falls through to the printed price reader.
func decimalAmount(s string) (int64, bool) {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0, false
	}
	if !strings.ContainsAny(s, ",") && strings.Count(s, ".") <= 1 {
		if cents, ok := parseJSONNumber(s); ok {
			return cents, true
		}
	}
	cents, _, ok := parsePrice(text(s))
	return cents, ok
}

// meta holds what the scan found, before it is judged.
type meta struct {
	ogTitle, ogDescription, ogSiteName   string
	ogImage, ogImageSecure, twitterImage string
	twitterTitle, twitterDescription     string
	metaDescription                      string
	documentTitle                        string
	productPrice, productCurrency        string
	ogPrice, ogCurrency                  string
	itempropPrice, itempropCurrency      string
	// itempropPrinted is true when the price came from the text of an element,
	// which is written for people, not from a content attribute.
	itempropPrinted bool
	jsonld          [][]byte
}

func (m meta) images() []string {
	return []string{m.ogImageSecure, m.ogImage, m.twitterImage}
}

// scan is the tolerant scanner over a document. Shop pages are rarely valid
// HTML, so it never fails: a broken tag is skipped and the scan goes on. Its
// work is linear in the size of the document.
func scan(document []byte) meta {
	var m meta
	// A closing tag that is not there once is not there later either. Without
	// this a document of many unclosed tags would be scanned once per tag.
	noClose := map[string]bool{}

	for i := 0; i < len(document); {
		if document[i] != '<' {
			i++
			continue
		}
		name, attrs, next, ok := scanTag(document, i)
		i = next
		if !ok {
			continue
		}

		switch name {
		case "script":
			end := indexClose(document, i, name)
			if end < 0 {
				return m
			}
			if isJSONLD(attrs["type"]) && end-i <= maxJSONLDBytes && len(m.jsonld) < maxJSONLDBlocks {
				m.jsonld = append(m.jsonld, document[i:end])
			}
			i = indexAfterTagEnd(document, end)
			continue
		case "style":
			// Their contents are not markup and may contain anything.
			i = skipElement(document, i, name)
			continue
		case "title":
			if m.documentTitle == "" && !noClose[name] {
				if inner, after, found := elementText(document, i, name); found {
					m.documentTitle, i = inner, after
				} else {
					noClose[name] = true
				}
			}
			continue
		case "meta":
			key := strings.ToLower(strings.TrimSpace(pick(attrs["property"], attrs["name"], attrs["itemprop"])))
			content := strings.TrimSpace(attrs["content"])
			if content == "" {
				continue
			}
			switch key {
			case "og:title":
				setFirst(&m.ogTitle, content)
			case "og:description":
				setFirst(&m.ogDescription, content)
			case "og:site_name":
				setFirst(&m.ogSiteName, content)
			case "og:image", "og:image:url":
				setFirst(&m.ogImage, content)
			case "og:image:secure_url":
				setFirst(&m.ogImageSecure, content)
			case "twitter:title":
				setFirst(&m.twitterTitle, content)
			case "twitter:description":
				setFirst(&m.twitterDescription, content)
			case "twitter:image", "twitter:image:src":
				setFirst(&m.twitterImage, content)
			case "description":
				setFirst(&m.metaDescription, content)
			case "product:price:amount":
				setFirst(&m.productPrice, content)
			case "product:price:currency":
				setFirst(&m.productCurrency, content)
			case "og:price:amount":
				setFirst(&m.ogPrice, content)
			case "og:price:currency":
				setFirst(&m.ogCurrency, content)
			case "price":
				// <meta itemprop="price" content="12.99">
				setFirst(&m.itempropPrice, content)
			case "pricecurrency":
				setFirst(&m.itempropCurrency, content)
			}
			continue
		}

		// Microdata: <span itemprop="price">12,99</span>, with the amount in a
		// content attribute or as the element's text.
		switch strings.ToLower(strings.TrimSpace(attrs["itemprop"])) {
		case "price":
			if m.itempropPrice != "" {
				break
			}
			if content := strings.TrimSpace(attrs["content"]); content != "" {
				m.itempropPrice = content
			} else if !noClose[name] {
				if inner, after, found := elementText(document, i, name); found {
					m.itempropPrice, m.itempropPrinted, i = inner, true, after
				} else {
					noClose[name] = true
				}
			}
		case "pricecurrency":
			if content := strings.TrimSpace(attrs["content"]); content != "" {
				setFirst(&m.itempropCurrency, content)
			}
		}
	}
	return m
}

func isJSONLD(typeAttr string) bool {
	mediaType, _, _ := strings.Cut(typeAttr, ";")
	return strings.EqualFold(strings.TrimSpace(mediaType), "application/ld+json")
}

func pick(values ...string) string {
	for _, v := range values {
		if v != "" {
			return v
		}
	}
	return ""
}

// setFirst keeps the first value a page gives. Shops repeat tags with worse
// values further down.
func setFirst(dst *string, value string) {
	if *dst == "" {
		*dst = value
	}
}

// text unescapes entities and folds the whitespace a pretty printed page adds.
func text(s string) string {
	return strings.Join(strings.Fields(html.UnescapeString(s)), " ")
}

// clean is text, cut at maxRunes.
func clean(s string, maxRunes int) string {
	return cut(text(s), maxRunes)
}

// cleanTitle is clean for a title, without the promotion marker some shops put
// in front of the name in their Open Graph title, such as a megaphone. A title
// that is nothing but symbols is kept as it is.
func cleanTitle(s string, maxRunes int) string {
	s = text(s)
	if rest := strings.TrimLeftFunc(s, isTitleMarker); rest != "" {
		s = rest
	}
	return cut(s, maxRunes)
}

// isTitleMarker is a pictograph, the joiner and selector that build an emoji,
// or a space. The joiner (U+200D) and the selector (U+FE0F) are invisible, so
// they are written as escapes.
func isTitleMarker(r rune) bool {
	return unicode.Is(unicode.So, r) || r == '\U0000200d' || r == '\U0000fe0f' || unicode.IsSpace(r)
}

func cut(s string, maxRunes int) string {
	if r := []rune(s); len(r) > maxRunes {
		return strings.TrimSpace(string(r[:maxRunes]))
	}
	return s
}

// hostOf names the shop by its host when the page gives no site name.
func hostOf(u *url.URL) string {
	if u == nil {
		return ""
	}
	return strings.TrimPrefix(strings.ToLower(u.Hostname()), "www.")
}

// imageURL makes the picture absolute and drops anything that is not a web
// address: javascript: and data: above all.
func imageURL(base *url.URL, raw string) string {
	raw = text(raw)
	if raw == "" {
		return ""
	}
	u, err := url.Parse(raw)
	if err != nil {
		return ""
	}
	if base != nil {
		u = base.ResolveReference(u)
	}
	if scheme := strings.ToLower(u.Scheme); scheme != "http" && scheme != "https" {
		return ""
	}
	if u.Host == "" || u.User != nil {
		return ""
	}
	s := u.String()
	// A cut URL is a broken URL, so an absurd one is dropped instead.
	if len([]rune(s)) > maxImageURLRunes {
		return ""
	}
	return s
}

// scanTag reads the tag at document[i] ('<') and returns its lower case name,
// its attributes and the index behind it. ok is false for a comment, a
// doctype or a closing tag, which carry nothing.
func scanTag(document []byte, i int) (name string, attrs map[string]string, next int, ok bool) {
	j := i + 1
	if j >= len(document) {
		return "", nil, len(document), false
	}
	if matchFold(document[j:], "!--") {
		if end := indexFold(document, j+3, "-->"); end >= 0 {
			return "", nil, end + 3, false
		}
		return "", nil, len(document), false
	}
	if c := document[j]; c == '/' || c == '!' || c == '?' {
		return "", nil, indexAfterTagEnd(document, j), false
	}

	start := j
	for j < len(document) && isNameByte(document[j]) {
		j++
	}
	if j == start {
		return "", nil, i + 1, false
	}
	name = strings.ToLower(string(document[start:j]))
	attrs = map[string]string{}

	for j < len(document) {
		for j < len(document) && isSpaceByte(document[j]) {
			j++
		}
		if j >= len(document) {
			break
		}
		if document[j] == '>' {
			j++
			break
		}
		if document[j] == '/' {
			j++
			continue
		}
		attrStart := j
		for j < len(document) && !isSpaceByte(document[j]) && document[j] != '=' && document[j] != '>' && document[j] != '/' {
			j++
		}
		attr := strings.ToLower(string(document[attrStart:j]))
		if attr == "" {
			j++
			continue
		}
		value := ""
		k := j
		for k < len(document) && isSpaceByte(document[k]) {
			k++
		}
		if k < len(document) && document[k] == '=' {
			k++
			for k < len(document) && isSpaceByte(document[k]) {
				k++
			}
			if k < len(document) && (document[k] == '"' || document[k] == '\'') {
				quote := document[k]
				k++
				valueStart := k
				for k < len(document) && document[k] != quote {
					k++
				}
				value = string(document[valueStart:k])
				if k < len(document) {
					k++
				}
			} else {
				valueStart := k
				for k < len(document) && !isSpaceByte(document[k]) && document[k] != '>' {
					k++
				}
				value = string(document[valueStart:k])
			}
			j = k
		}
		if _, seen := attrs[attr]; !seen {
			attrs[attr] = value
		}
	}
	return name, attrs, j, true
}

// elementText returns the text of the element that starts at i, nested tags
// removed, and the index behind its closing tag.
func elementText(document []byte, i int, name string) (string, int, bool) {
	end := indexClose(document, i, name)
	if end < 0 {
		return "", i, false
	}
	return stripTags(document[i:end]), indexAfterTagEnd(document, end), true
}

// skipElement returns the index behind the closing tag of name.
func skipElement(document []byte, i int, name string) int {
	end := indexClose(document, i, name)
	if end < 0 {
		return len(document)
	}
	return indexAfterTagEnd(document, end)
}

func stripTags(b []byte) string {
	var out strings.Builder
	depth := 0
	for _, c := range b {
		switch {
		case c == '<':
			depth++
		case c == '>':
			if depth > 0 {
				depth--
			}
		case depth == 0:
			out.WriteByte(c)
		}
	}
	return out.String()
}

// indexClose finds "</name" from i on, case insensitively.
func indexClose(document []byte, i int, name string) int {
	for ; i+2+len(name) <= len(document); i++ {
		if document[i] == '<' && document[i+1] == '/' && matchFold(document[i+2:], name) {
			return i
		}
	}
	return -1
}

func indexFold(document []byte, i int, needle string) int {
	for ; i+len(needle) <= len(document); i++ {
		if matchFold(document[i:], needle) {
			return i
		}
	}
	return -1
}

// matchFold compares against a lower case needle.
func matchFold(document []byte, needle string) bool {
	if len(document) < len(needle) {
		return false
	}
	for k := 0; k < len(needle); k++ {
		if lowerByte(document[k]) != needle[k] {
			return false
		}
	}
	return true
}

// indexAfterTagEnd returns the index behind the next '>' from i on.
func indexAfterTagEnd(document []byte, i int) int {
	for ; i < len(document); i++ {
		if document[i] == '>' {
			return i + 1
		}
	}
	return len(document)
}

func lowerByte(c byte) byte {
	if c >= 'A' && c <= 'Z' {
		return c + 'a' - 'A'
	}
	return c
}

func isNameByte(c byte) bool {
	return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '-' || c == ':' || c == '_'
}

func isSpaceByte(c byte) bool {
	return c == ' ' || c == '\t' || c == '\n' || c == '\r' || c == '\f' || c == '\v'
}
