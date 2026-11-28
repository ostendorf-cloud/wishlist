// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

package preview

import (
	"os"
	"path/filepath"
	"testing"
)

// TestExtractReadsARealShopPage runs the reader over a captured product page,
// so a change to the scanner is checked against markup nobody wrote for a test.
// The page has Open Graph tags and schema.org microdata and no JSON-LD. Its
// Open Graph title carries a megaphone that the visitor never sees, and its
// price is the plain number 10990 in a content attribute, shown as 10.990 EUR.
func TestExtractReadsARealShopPage(t *testing.T) {
	t.Parallel()
	document, err := os.ReadFile(filepath.Join("testdata", "thomann-product.html"))
	if err != nil {
		t.Fatal(err)
	}
	base := mustURL(t, "https://www.thomann.de/de/waves_emotion_lv1_full_access_bundle.htm")

	got := Extract(base, document)

	w := want{
		title: "Waves eMotion LV1 Full Access Bundle",
		description: "Waves eMotion LV1 Full Access Bundle bestehend aus Waves eMotion LV1 Classic, " +
			"Waves Ionic 24 Stagebox, Waves eMotion LV1 - 80 Channel Exp., Waves Live",
		image: "https://www.thomann.de/thumb/opengraph/pics/prod/656585.jpg",
		shop:  "Musikhaus Thomann",
		cents: 1_099_000, currency: "EUR",
	}
	if !sameResult(got, w.result()) {
		t.Errorf("Extract:\n got  %s\n want %s", describe(got), describe(w.result()))
	}
}
