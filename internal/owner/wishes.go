// SPDX-License-Identifier: Apache-2.0

package owner

import (
	"context"
	"regexp"
	"time"

	"github.com/google/uuid"

	"github.com/ostendorf-cloud/wishlist/internal/api/gen"
	"github.com/ostendorf-cloud/wishlist/internal/db"
	"github.com/ostendorf-cloud/wishlist/internal/db/sqlcgen"
	"github.com/ostendorf-cloud/wishlist/internal/problem"
	"github.com/ostendorf-cloud/wishlist/internal/token"
)

var currencyCode = regexp.MustCompile(`^[A-Z]{3}$`)

// wishRow is the columns every wish query returns.
type wishRow struct {
	ID          uuid.UUID
	ListID      uuid.UUID
	Title       string
	Description string
	Url         string //nolint:revive // The name of the generated row, which this type converts from.
	Shop        string
	PriceCents  *int64
	Currency    string
	Priority    int16
	Quantity    int32
	Position    int32
	Archived    bool
	ImageID     *uuid.UUID
	// ImageKey is the object key of the picture. It never leaves the server: the API sends HasPicture.
	ImageKey  string
	CreatedAt time.Time
	UpdatedAt time.Time
}

// toWish turns a row into the API type. A wish has a picture only while the object store is on.
func (s *Service) toWish(r wishRow) gen.Wish {
	return gen.Wish{
		Id: r.ID, ListId: r.ListID, Title: r.Title, Description: r.Description, Url: r.Url, Shop: r.Shop,
		PriceCents: r.PriceCents, Currency: r.Currency, Priority: int(r.Priority), Quantity: int(r.Quantity),
		Position: int(r.Position), Archived: r.Archived, ImageId: r.ImageID, HasPicture: r.ImageKey != "" && s.pictures != nil,
		CreatedAt: r.CreatedAt.UTC(), UpdatedAt: r.UpdatedAt.UTC(),
	}
}

// wishFields is what a wish holds that the owner types.
type wishFields struct {
	title, description, url, shop string
	priceCents                    *int64
	currency                      string
	priority                      int16
	quantity                      int32
	imageID                       *uuid.UUID
}

func (f *wishFields) check(fields *[]gen.FieldError) {
	f.title = checkText(fields, "title", f.title, 200, true)
	f.description = checkText(fields, "description", f.description, 4000, false)
	f.shop = checkText(fields, "shop", f.shop, 200, false)
	f.url = checkLink(fields, f.url)
	if f.priceCents != nil && *f.priceCents < 0 {
		*fields = append(*fields, problem.Field("price_cents", gen.OutOfRange))
	}
	if !currencyCode.MatchString(f.currency) {
		*fields = append(*fields, problem.Field("currency", gen.InvalidFormat))
	}
	if f.priority < 0 || f.priority > 2 {
		*fields = append(*fields, problem.Field("priority", gen.OutOfRange))
	}
	if f.quantity < 1 || f.quantity > 999 {
		*fields = append(*fields, problem.Field("quantity", gen.OutOfRange))
	}
}

// checkImage records a field error when the picture is not one of the owner.
func (s *Service) checkImage(ctx context.Context, fields *[]gen.FieldError, owner uuid.UUID, id *uuid.UUID) error {
	if id == nil {
		return nil
	}
	ok, err := s.q.OwnerImageExists(ctx, sqlcgen.OwnerImageExistsParams{ID: *id, OwnerID: owner})
	if err != nil {
		return internal("check image", err)
	}
	if !ok {
		*fields = append(*fields, problem.Field("image_id", gen.InvalidFormat))
	}
	return nil
}

// CreateWish adds a wish at the end of a list.
func (s *Service) CreateWish(ctx context.Context, req gen.CreateWishRequestObject) (gen.CreateWishResponseObject, error) {
	owner, err := ownerID(ctx)
	if err != nil {
		return nil, err
	}
	if req.Body == nil {
		return nil, problem.Invalid(problem.Field("body", gen.Required))
	}
	b := req.Body
	f := wishFields{
		title: b.Title, description: deref(b.Description), url: deref(b.Url), shop: deref(b.Shop),
		priceCents: b.PriceCents, currency: "EUR", priority: 1, quantity: 1, imageID: b.ImageId,
	}
	if b.Currency != nil {
		f.currency = *b.Currency
	}
	if b.Priority != nil {
		f.priority = int16(min(max(*b.Priority, -1), 3)) //nolint:gosec // Clamped, then range checked below.
	}
	if b.Quantity != nil {
		f.quantity = int32(min(max(*b.Quantity, 0), 1000)) //nolint:gosec // Clamped, then range checked below.
	}
	var fields []gen.FieldError
	f.check(&fields)
	if err := s.checkImage(ctx, &fields, owner, f.imageID); err != nil {
		return nil, err
	}
	if len(fields) > 0 {
		return nil, problem.Invalid(fields...)
	}
	id, err := token.NewID()
	if err != nil {
		return nil, problem.ErrInternal.WithCause(err)
	}
	row, err := s.q.CreateWish(ctx, sqlcgen.CreateWishParams{
		ID: id, Title: f.title, Description: f.description, Url: f.url, Shop: f.shop, PriceCents: f.priceCents,
		Currency: f.currency, Priority: f.priority, Quantity: f.quantity, ImageID: f.imageID, Now: s.now(),
		ListID: req.ListId, OwnerID: owner,
	})
	if db.IsNoRows(err) {
		// The list is not there or belongs to another owner: the same answer for both.
		return nil, problem.ErrNotFound
	}
	if err != nil {
		return nil, internal("create wish", err)
	}
	s.metrics.WishesCreated.Inc()
	return gen.CreateWish201JSONResponse(s.toWish(wishRow(row))), nil
}

// GetWish returns one wish.
func (s *Service) GetWish(ctx context.Context, req gen.GetWishRequestObject) (gen.GetWishResponseObject, error) {
	owner, err := ownerID(ctx)
	if err != nil {
		return nil, err
	}
	row, err := s.q.GetWish(ctx, sqlcgen.GetWishParams{ID: req.WishId, OwnerID: owner})
	if db.IsNoRows(err) {
		return nil, problem.ErrNotFound
	}
	if err != nil {
		return nil, internal("get wish", err)
	}
	return gen.GetWish200JSONResponse(s.toWish(wishRow(row))), nil
}

// UpdateWish changes the fields of a wish that the body names.
func (s *Service) UpdateWish(ctx context.Context, req gen.UpdateWishRequestObject) (gen.UpdateWishResponseObject, error) {
	owner, err := ownerID(ctx)
	if err != nil {
		return nil, err
	}
	if req.Body == nil {
		return nil, problem.Invalid(problem.Field("body", gen.Required))
	}
	cur, err := s.q.GetWish(ctx, sqlcgen.GetWishParams{ID: req.WishId, OwnerID: owner})
	if db.IsNoRows(err) {
		return nil, problem.ErrNotFound
	}
	if err != nil {
		return nil, internal("get wish", err)
	}
	b := req.Body
	f := wishFields{
		title: cur.Title, description: cur.Description, url: cur.Url, shop: cur.Shop, priceCents: cur.PriceCents,
		currency: cur.Currency, priority: cur.Priority, quantity: cur.Quantity, imageID: cur.ImageID,
	}
	archived := cur.Archived
	if b.Title != nil {
		f.title = *b.Title
	}
	if b.Description != nil {
		f.description = *b.Description
	}
	if b.Url != nil {
		f.url = *b.Url
	}
	if b.Shop != nil {
		f.shop = *b.Shop
	}
	if b.PriceCents != nil {
		f.priceCents = b.PriceCents
	}
	if b.ClearPrice != nil && *b.ClearPrice {
		f.priceCents = nil
	}
	if b.Currency != nil {
		f.currency = *b.Currency
	}
	if b.Priority != nil {
		f.priority = int16(min(max(*b.Priority, -1), 3)) //nolint:gosec // Clamped, then range checked below.
	}
	if b.Quantity != nil {
		f.quantity = int32(min(max(*b.Quantity, 0), 1000)) //nolint:gosec // Clamped, then range checked below.
	}
	if b.Archived != nil {
		archived = *b.Archived
	}
	var fields []gen.FieldError
	if b.ImageId != nil {
		f.imageID = b.ImageId
		if err := s.checkImage(ctx, &fields, owner, f.imageID); err != nil {
			return nil, err
		}
	}
	if b.ClearImage != nil && *b.ClearImage {
		f.imageID = nil
	}
	f.check(&fields)
	if len(fields) > 0 {
		return nil, problem.Invalid(fields...)
	}
	row, err := s.q.UpdateWish(ctx, sqlcgen.UpdateWishParams{
		ID: req.WishId, OwnerID: owner, Title: f.title, Description: f.description, Url: f.url, Shop: f.shop,
		PriceCents: f.priceCents, Currency: f.currency, Priority: f.priority, Quantity: f.quantity,
		Archived: archived, ImageID: f.imageID, Now: s.now(),
	})
	if db.IsNoRows(err) {
		return nil, problem.ErrNotFound
	}
	if err != nil {
		return nil, internal("update wish", err)
	}
	return gen.UpdateWish200JSONResponse(s.toWish(wishRow(row))), nil
}

// DeleteWish deletes a wish and, after the commit, its picture.
func (s *Service) DeleteWish(ctx context.Context, req gen.DeleteWishRequestObject) (gen.DeleteWishResponseObject, error) {
	owner, err := ownerID(ctx)
	if err != nil {
		return nil, err
	}
	key, err := s.q.DeleteWish(ctx, sqlcgen.DeleteWishParams{ID: req.WishId, OwnerID: owner})
	if db.IsNoRows(err) {
		return nil, problem.ErrNotFound
	}
	if err != nil {
		return nil, internal("delete wish", err)
	}
	s.deleteObjects(ctx, key)
	return gen.DeleteWish204Response{}, nil
}
