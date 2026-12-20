// SPDX-License-Identifier: Apache-2.0

package preview

import (
	"bytes"
	"net/url"
	"regexp"
	"strings"
	"unicode/utf8"

	"golang.org/x/net/html"
	"golang.org/x/net/html/charset"
)

const (
	maxTitleRunes = 200
	maxShopRunes  = 200
	// maxJSONLDBytes bounds one structured data block. A shop that puts its catalogue into one
	// block is not worth the memory.
	maxJSONLDBytes = 256 << 10
)

var currencyCode = regexp.MustCompile(`^[A-Z]{3}$`)

// parsed is what a page says about a product. The picture address is absolute but not yet checked.
type parsed struct {
	title      string
	shop       string
	priceCents *int64
	currency   *string
	imageURL   string
}

// meta collects what the scan of the document found.
type meta struct {
	props    map[string]string
	title    string
	jsonld   [][]byte
	titleSet bool
}

// parse reads the product from an HTML document. The body is decoded from the charset of the
// header or the document to UTF-8. base is the final address of the page. Structured data wins
// over Open Graph and product meta tags, which win over the document title.
func parse(body []byte, contentType string, base *url.URL) parsed {
	m := meta{props: map[string]string{}}
	r, err := charset.NewReader(bytes.NewReader(body), contentType)
	if err != nil {
		return parsed{}
	}
	doc, err := html.Parse(r)
	if err != nil {
		return parsed{}
	}
	m.scan(doc)

	product, _ := productFromJSONLD(m.jsonld)
	out := parsed{
		title: truncate(clean(firstNonEmpty(product.name, m.props["og:title"], m.title)), maxTitleRunes),
		shop:  truncate(clean(m.props["og:site_name"]), maxShopRunes),
	}
	if out.shop == "" && base != nil {
		out.shop = truncate(strings.TrimPrefix(strings.ToLower(base.Hostname()), "www."), maxShopRunes)
	}

	var amount, code string
	var numeric bool
	if len(product.offers) > 0 {
		o := product.offers[0]
		amount, code, numeric = o.amount, o.currency, o.numeric
	}
	if amount == "" {
		amount = firstNonEmpty(m.props["product:price:amount"], m.props["og:price:amount"])
		code = firstNonEmpty(m.props["product:price:currency"], m.props["og:price:currency"])
	}
	out.priceCents, out.currency = price(amount, code, numeric)

	image := ""
	if len(product.images) > 0 {
		image = product.images[0]
	}
	image = strings.TrimSpace(firstNonEmpty(image, m.props["og:image"], m.props["og:image:secure_url"]))
	if image != "" && base != nil {
		if ref, err := url.Parse(image); err == nil {
			out.imageURL = base.ResolveReference(ref).String()
		}
	}
	return out
}

// price turns the texts of a page into cents and a currency. Both are nil when the amount cannot be
// read. The currency is nil when it is not three upper case letters.
func price(amount, code string, numeric bool) (*int64, *string) {
	var cents int64
	var ok bool
	var symbol string
	if numeric {
		cents, ok = parseJSONNumber(amount)
	} else {
		cents, symbol, ok = parsePrice(amount)
	}
	if !ok {
		return nil, nil
	}
	code = strings.ToUpper(strings.TrimSpace(code))
	if code == "" {
		code = symbol
	}
	if !currencyCode.MatchString(code) {
		return nil, nil
	}
	return &cents, &code
}

func (m *meta) scan(n *html.Node) {
	if n.Type == html.ElementNode {
		switch n.Data {
		case "meta":
			key := strings.ToLower(attr(n, "property"))
			if key == "" {
				key = strings.ToLower(attr(n, "name"))
			}
			if _, seen := m.props[key]; key != "" && !seen {
				m.props[key] = attr(n, "content")
			}
		case "title":
			if !m.titleSet {
				m.title, m.titleSet = text(n), true
			}
		case "script":
			if strings.EqualFold(strings.TrimSpace(attr(n, "type")), "application/ld+json") && len(m.jsonld) < maxJSONLDBlocks {
				if data := text(n); len(data) <= maxJSONLDBytes {
					m.jsonld = append(m.jsonld, []byte(data))
				}
			}
		}
	}
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		m.scan(c)
	}
}

func attr(n *html.Node, key string) string {
	for _, a := range n.Attr {
		if strings.EqualFold(a.Key, key) {
			return a.Val
		}
	}
	return ""
}

func text(n *html.Node) string {
	var b strings.Builder
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		if c.Type == html.TextNode {
			b.WriteString(c.Data)
		}
	}
	return b.String()
}

// clean trims a text and collapses every run of white space into one space.
func clean(s string) string {
	return strings.Join(strings.Fields(s), " ")
}

func truncate(s string, maxRunes int) string {
	if utf8.RuneCountInString(s) <= maxRunes {
		return s
	}
	return string([]rune(s)[:maxRunes])
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}
