// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

package owner

import (
	"context"
	"net/http"
	"net/url"
	"strconv"
	"sync"
	"time"

	"github.com/ostendorf-cloud/govue/api"

	"github.com/ostendorf-cloud/wishlist/internal/preview"
	"github.com/ostendorf-cloud/wishlist/internal/webapp/owner/dto"
)

// Concurrent previews. The server connects to an address a person typed, so
// the number of fetches in flight is bounded per owner and for the whole
// process, on top of the route chain's rate limit.
const (
	previewsPerOwner = 2
	previewsTotal    = 8
	// previewRetryAfter is what a request refused for lack of a slot is told
	// to wait.
	previewRetryAfter = 5 * time.Second
)

// The rate of fetches per owner. A person fills in one form at a time and
// reads each result before the next link, so ten a minute is more than a
// human needs, and a session that loops is held to one fetch every six
// seconds instead of the route chain's 300 a minute.
const (
	previewBurst    = 10
	previewPer      = time.Minute
	previewRateKeys = 10_000
)

// Previewer reads a product page. *preview.Fetcher satisfies it. Its Fetcher
// refuses every address that is not public, which is the one mechanism that
// keeps this endpoint from being a way into the cluster's network.
type Previewer interface {
	Preview(ctx context.Context, rawURL string) (preview.Result, error)
}

// Option changes how New builds the API.
type Option func(*API)

// WithPreviewer turns on the link preview. Without it the endpoint answers
// every valid link with nothing found, and nothing is fetched.
func WithPreviewer(p Previewer) Option {
	return func(a *API) { a.previewer = p }
}

// slots bounds the previews in flight.
type slots struct {
	mu       sync.Mutex
	perOwner map[int64]int
	total    int
}

// acquire reserves a slot for the owner. The returned func gives it back and
// is safe to call once. ok is false when the owner or the process is full.
func (s *slots) acquire(owner int64) (release func(), ok bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.perOwner[owner] >= previewsPerOwner || s.total >= previewsTotal {
		return nil, false
	}
	if s.perOwner == nil {
		s.perOwner = map[int64]int{}
	}
	s.perOwner[owner]++
	s.total++
	var once sync.Once
	return func() {
		once.Do(func() {
			s.mu.Lock()
			defer s.mu.Unlock()
			if s.perOwner[owner]--; s.perOwner[owner] <= 0 {
				delete(s.perOwner, owner)
			}
			s.total--
		})
	}, true
}

// linkPreview answers what a product page says about itself.
//
// The link is validated before anything else, so a bad link is a 400 that
// never depends on the network. A failure after that is a 200 with nothing
// found and a coarse reason, one of the preview.Reason keys, so the owner
// knows what to try. A blocked address, a refused connection and a name that
// does not resolve share one reason, so the endpoint cannot be used to find
// out what the server can reach. The same reason goes to the log, with the
// host and nothing more.
func (a *API) linkPreview(r *http.Request, owner int64) (dto.LinkPreview, error) {
	var req dto.LinkPreviewRequest
	if err := decode(r, &req); err != nil {
		return dto.LinkPreview{}, err
	}
	f := fieldErrors{}
	link := text(f, "url", req.URL, maxURL, true)
	if _, bad := f["url"]; !bad && !webLink(link) {
		f["url"] = codeInvalid
	}
	if err := f.err(); err != nil {
		return dto.LinkPreview{}, err
	}
	if a.previewer == nil {
		return dto.LinkPreview{Reason: preview.ReasonFailed}, nil
	}

	// The rate is taken before the slot, so a refused request holds nothing.
	// Only a link that would be fetched costs a token.
	if ok, wait := a.previewRate.Take(strconv.FormatInt(owner, 10)); !ok {
		return dto.LinkPreview{}, api.TooManyRequests(wait)
	}

	release, ok := a.previews.acquire(owner)
	if !ok {
		return dto.LinkPreview{}, api.TooManyRequests(previewRetryAfter)
	}
	defer release()

	res, err := a.previewer.Preview(r.Context(), link)
	if err != nil {
		reason := preview.ReasonOf(err)
		a.logger.InfoContext(r.Context(), "link preview failed",
			"host", hostOf(link), "reason", reason)
		return dto.LinkPreview{Reason: reason}, nil
	}
	return linkPreviewDTO(res), nil
}

// linkPreviewDTO copies a page's result. A page that gave nothing usable is
// not fetched and says so with ReasonNothingFound.
func linkPreviewDTO(res preview.Result) dto.LinkPreview {
	out := dto.LinkPreview{
		Title:       res.Title,
		Description: res.Description,
		ImageURL:    res.ImageURL,
		Shop:        res.Shop,
		PriceCents:  res.PriceCents,
		Currency:    res.Currency,
	}
	out.Fetched = out.Title != "" || out.Description != "" || out.ImageURL != "" || out.PriceCents != nil
	if !out.Fetched {
		out.Reason = preview.ReasonNothingFound
	}
	return out
}

// hostOf names the host of a link for the log. The path and the query can
// carry a person's own words and stay out.
func hostOf(link string) string {
	u, err := url.Parse(link)
	if err != nil {
		return ""
	}
	return u.Hostname()
}
