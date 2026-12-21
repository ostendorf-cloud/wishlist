// SPDX-License-Identifier: Apache-2.0

package owner

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"github.com/google/uuid"

	"github.com/ostendorf-cloud/wishlist/internal/api/gen"
	"github.com/ostendorf-cloud/wishlist/internal/db/sqlcgen"
	"github.com/ostendorf-cloud/wishlist/internal/preview"
	"github.com/ostendorf-cloud/wishlist/internal/problem"
	"github.com/ostendorf-cloud/wishlist/internal/reqctx"
	"github.com/ostendorf-cloud/wishlist/internal/token"
)

const (
	// previewLimit is how many previews one owner may make in previewWindow.
	previewLimit  = 20
	previewWindow = 10 * time.Minute
	// staleImageAge is how long a picture that no wish uses is kept.
	staleImageAge = 24 * time.Hour
)

// Previewer fetches the page of a shop link. The server wires preview.Client, and tests a fake.
type Previewer interface {
	Fetch(ctx context.Context, rawURL string) (preview.Result, error)
}

// PreviewWish reads a product from a shop link and stores its picture for the owner. It creates no
// wish: the owner saves the fields with createWish or updateWish.
func (s *Service) PreviewWish(ctx context.Context, req gen.PreviewWishRequestObject) (gen.PreviewWishResponseObject, error) {
	owner, err := ownerID(ctx)
	if err != nil {
		return nil, err
	}
	if req.Body == nil {
		return nil, problem.Invalid(problem.Field("body", gen.Required))
	}
	link := req.Body.Url
	if err := preview.CheckURL(link); err != nil {
		s.metrics.WishPreviews.WithLabelValues("invalid").Inc()
		return nil, problem.Invalid(problem.Field("url", gen.InvalidFormat))
	}
	if ok, wait := s.limiter.Allow(owner.String()); !ok {
		s.metrics.WishPreviews.WithLabelValues("limited").Inc()
		e := *problem.ErrRateLimited
		e.Header = http.Header{"Retry-After": {strconv.Itoa(max(int(wait.Seconds())+1, 1))}}
		return nil, &e
	}
	if s.previews == nil {
		s.metrics.WishPreviews.WithLabelValues("failed").Inc()
		return nil, problem.ErrPreviewFailed
	}
	fetchCtx := ctx
	if lang := reqctx.Request(ctx).Header.Get("Accept-Language"); lang != "" {
		fetchCtx = preview.WithAcceptLanguage(ctx, lang)
	}
	res, err := s.previews.Fetch(fetchCtx, link)
	switch {
	case errors.Is(err, preview.ErrInvalidURL):
		s.metrics.WishPreviews.WithLabelValues("invalid").Inc()
		return nil, problem.Invalid(problem.Field("url", gen.InvalidFormat))
	case err != nil:
		s.metrics.WishPreviews.WithLabelValues("failed").Inc()
		// The host only: the path and the query of a link can hold what the owner did not mean to log.
		s.log.InfoContext(ctx, "preview failed", "host", hostOf(link), "error", err)
		return nil, problem.ErrPreviewFailed.WithCause(err)
	}

	out := gen.WishPreview{Url: res.URL, Title: res.Title, Shop: res.Shop, PriceCents: res.PriceCents, Currency: res.Currency}
	if res.Image != nil {
		id, err := s.storeImage(ctx, owner, res.Image)
		if err != nil {
			return nil, err
		}
		out.ImageId = &id
	}
	s.metrics.WishPreviews.WithLabelValues("ok").Inc()
	return gen.PreviewWish200JSONResponse(out), nil
}

// storeImage removes the stale pictures of the owner and stores the new one.
func (s *Service) storeImage(ctx context.Context, owner uuid.UUID, img *preview.Image) (uuid.UUID, error) {
	now := s.now()
	if _, err := s.q.DeleteStaleImages(ctx, sqlcgen.DeleteStaleImagesParams{OwnerID: owner, Cutoff: now.Add(-staleImageAge)}); err != nil {
		return uuid.UUID{}, internal("delete stale images", err)
	}
	id, err := token.NewID()
	if err != nil {
		return uuid.UUID{}, problem.ErrInternal.WithCause(err)
	}
	err = s.q.CreateImage(ctx, sqlcgen.CreateImageParams{
		ID: id, OwnerID: owner, ContentType: img.ContentType, Data: img.Data, Now: now,
	})
	if err != nil {
		return uuid.UUID{}, internal("create image", err)
	}
	return id, nil
}

// hostOf returns the host of a link, or an empty string.
func hostOf(link string) string {
	u, err := url.Parse(link)
	if err != nil {
		return ""
	}
	return u.Hostname()
}
