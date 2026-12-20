// SPDX-License-Identifier: Apache-2.0

package preview

import (
	"bytes"
	"encoding/json"
	"slices"
	"strings"
)

// Bounds on what a hostile page can make the walk do. A real product block is
// a few levels deep and holds a handful of offers.
const (
	maxJSONLDBlocks = 16
	maxJSONLDDepth  = 12
	maxOffers       = 8
	maxVariants     = 5
)

// product is what the structured data of a page says about the product.
type product struct {
	name, description string
	images            []string
	offers            []offer
}

// offer is one price as the page wrote it. schema.org writes the decimal
// separator as a dot, in a number or in a string.
type offer struct {
	amount   string
	currency string
	// numeric is true when the page wrote the amount as a JSON number, whose dot is always the
	// decimal separator.
	numeric bool
}

// productFromJSONLD returns the first schema.org Product found in the blocks,
// or false. Blocks that are not valid JSON are skipped: shops write them by
// hand and one broken block must not hide a good one.
func productFromJSONLD(blocks [][]byte) (product, bool) {
	for _, block := range blocks[:min(len(blocks), maxJSONLDBlocks)] {
		dec := json.NewDecoder(bytes.NewReader(bytes.TrimSpace(block)))
		dec.UseNumber()
		var v any
		if err := dec.Decode(&v); err != nil {
			continue
		}
		if p, ok := findProduct(v, 0); ok {
			return p, true
		}
	}
	return product{}, false
}

func findProduct(v any, depth int) (product, bool) {
	if depth > maxJSONLDDepth {
		return product{}, false
	}
	switch n := v.(type) {
	case []any:
		for _, item := range n {
			if p, ok := findProduct(item, depth+1); ok {
				return p, true
			}
		}
	case map[string]any:
		if isProduct(n) {
			if p := toProduct(n, depth); p.name != "" {
				return p, true
			}
		}
		for _, key := range []string{"@graph", "mainEntity"} {
			if p, ok := findProduct(n[key], depth+1); ok {
				return p, true
			}
		}
	}
	return product{}, false
}

// isProduct reports whether the node's @type names a product. The type is a
// string or a list of strings, with or without the schema.org prefix.
func isProduct(m map[string]any) bool {
	var types []string
	switch t := m["@type"].(type) {
	case string:
		types = []string{t}
	case []any:
		for _, e := range t {
			if s, ok := e.(string); ok {
				types = append(types, s)
			}
		}
	}
	for _, t := range types {
		t = t[strings.LastIndexAny(t, "/:")+1:]
		if slices.Contains([]string{"Product", "ProductGroup", "IndividualProduct", "Vehicle"}, t) {
			return true
		}
	}
	return false
}

func toProduct(m map[string]any, depth int) product {
	p := product{
		name:        stringOf(m["name"]),
		description: stringOf(m["description"]),
		images:      imagesOf(m["image"], 0),
		offers:      offersOf(m["offers"], depth+1),
	}
	// A group of variants carries the price on a variant.
	if len(p.offers) == 0 {
		if variants, ok := m["hasVariant"].([]any); ok {
			for _, v := range variants[:min(len(variants), maxVariants)] {
				if vm, ok := v.(map[string]any); ok {
					p.offers = append(p.offers, offersOf(vm["offers"], depth+1)...)
				}
			}
		}
	}
	return p
}

// offersOf collects the offers of an Offer, an AggregateOffer or a list of
// them. The price sits in price, lowPrice or a priceSpecification.
func offersOf(v any, depth int) []offer {
	if depth > maxJSONLDDepth {
		return nil
	}
	var out []offer
	switch n := v.(type) {
	case []any:
		for _, item := range n {
			out = append(out, offersOf(item, depth+1)...)
			if len(out) >= maxOffers {
				break
			}
		}
	case map[string]any:
		spec := firstMap(n["priceSpecification"])
		o := offer{currency: firstString(n["priceCurrency"], spec["priceCurrency"])}
		for _, candidate := range []any{n["price"], n["lowPrice"], spec["price"]} {
			if amount := amountOf(candidate); amount != "" {
				_, o.numeric = candidate.(json.Number)
				o.amount = amount
				break
			}
		}
		if o.amount != "" {
			out = append(out, o)
		}
		out = append(out, offersOf(n["offers"], depth+1)...)
	}
	return out[:min(len(out), maxOffers)]
}

func amountOf(v any) string {
	switch n := v.(type) {
	case json.Number:
		return n.String()
	case string:
		return n
	}
	return ""
}

// imagesOf reads the image of a product: a URL, a list of them, or an
// ImageObject with a url.
func imagesOf(v any, depth int) []string {
	if depth > 3 {
		return nil
	}
	switch n := v.(type) {
	case string:
		return []string{n}
	case []any:
		var out []string
		for _, item := range n {
			out = append(out, imagesOf(item, depth+1)...)
		}
		return out
	case map[string]any:
		return imagesOf(firstAny(n["url"], n["contentUrl"]), depth+1)
	}
	return nil
}

func stringOf(v any) string {
	s, _ := v.(string)
	return s
}

func firstString(values ...any) string {
	for _, v := range values {
		if s := stringOf(v); s != "" {
			return s
		}
	}
	return ""
}

func firstAny(values ...any) any {
	for _, v := range values {
		if v != nil {
			return v
		}
	}
	return nil
}

// firstMap returns the object itself, or the first object of a list, or nil.
// Reading a nil map is safe.
func firstMap(v any) map[string]any {
	switch n := v.(type) {
	case map[string]any:
		return n
	case []any:
		for _, item := range n {
			if m, ok := item.(map[string]any); ok {
				return m
			}
		}
	}
	return nil
}
