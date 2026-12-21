// SPDX-License-Identifier: Apache-2.0

// Package preview reads what a shop page publishes about a product, so that a link fills a wish.
// The link comes from a signed in owner but points anywhere, which makes the fetch a server side
// request forgery tool. Three things hold it in check: the dialer refuses every address that is not
// a public unicast address at the moment of the connection (guard.go, client.go), the fetch is
// bounded in redirects, time and size (client.go), and the page is untrusted text (parse.go).
package preview

import (
	"bytes"
	"context"
	"fmt"
	"image"
	_ "image/gif"  // Registers the decoder that image.DecodeConfig uses.
	_ "image/jpeg" // Registers the decoder that image.DecodeConfig uses.
	_ "image/png"  // Registers the decoder that image.DecodeConfig uses.
	"net/http"

	_ "golang.org/x/image/webp" // Registers the decoder that image.DecodeConfig uses.
)

const maxImageSide = 8000

var (
	pageTypes  = []string{"text/html", "application/xhtml+xml"}
	imageTypes = []string{"image/jpeg", "image/png", "image/webp", "image/gif"}
	// formatTypes maps the format name of the image package to the media type that is stored.
	formatTypes = map[string]string{"jpeg": "image/jpeg", "png": "image/png", "webp": "image/webp", "gif": "image/gif"}
)

// Image is a picture that passed every check.
type Image struct {
	ContentType string
	Data        []byte
}

// Result is what a page says about a product.
type Result struct {
	// URL is the final address of the page, after the redirects.
	URL        string
	Title      string
	Shop       string
	PriceCents *int64
	Currency   *string
	// Image is nil when the page names no picture or the picture failed a check.
	Image *Image
}

// Fetch gets the page at rawURL, reads the product from it and downloads its picture. A picture
// that cannot be fetched does not fail the preview.
func (c *Client) Fetch(ctx context.Context, rawURL string) (Result, error) {
	u, err := c.checkURL(rawURL)
	if err != nil {
		return Result{}, err
	}
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()

	page, err := c.get(ctx, u, "text/html,application/xhtml+xml", acceptLanguage(ctx), c.maxPage, pageTypes...)
	if err != nil {
		return Result{}, err
	}
	p := parse(page.body, page.contentType, page.url)
	res := Result{URL: page.url.String(), Title: p.title, Shop: p.shop, PriceCents: p.priceCents, Currency: p.currency}
	if p.imageURL != "" {
		if img, err := c.fetchImage(ctx, p.imageURL); err == nil {
			res.Image = &img
		}
	}
	return res, nil
}

func (c *Client) fetchImage(ctx context.Context, raw string) (Image, error) {
	u, err := c.checkURL(raw)
	if err != nil {
		return Image{}, err
	}
	r, err := c.get(ctx, u, "image/jpeg,image/png,image/webp,image/gif", "", c.maxImage, imageTypes...)
	if err != nil {
		return Image{}, err
	}
	sniffed := http.DetectContentType(r.body)
	if sniffed != r.mediaType {
		return Image{}, fmt.Errorf("%w: header says %s, bytes say %s", ErrFetch, r.mediaType, sniffed)
	}
	cfg, format, err := image.DecodeConfig(bytes.NewReader(r.body))
	if err != nil {
		return Image{}, fmt.Errorf("%w: %w", ErrFetch, err)
	}
	if formatTypes[format] != sniffed {
		return Image{}, fmt.Errorf("%w: format %s", ErrFetch, format)
	}
	if cfg.Width < 1 || cfg.Height < 1 || cfg.Width > maxImageSide || cfg.Height > maxImageSide {
		return Image{}, fmt.Errorf("%w: size %dx%d", ErrFetch, cfg.Width, cfg.Height)
	}
	return Image{ContentType: sniffed, Data: r.body}, nil
}
