// SPDX-License-Identifier: Apache-2.0

package owner

import (
	"context"
	"errors"
	"net/http"

	"github.com/ostendorf-cloud/wishlist/internal/api/gen"
	"github.com/ostendorf-cloud/wishlist/internal/db"
	"github.com/ostendorf-cloud/wishlist/internal/db/sqlcgen"
	"github.com/ostendorf-cloud/wishlist/internal/picture"
	"github.com/ostendorf-cloud/wishlist/internal/problem"
	"github.com/ostendorf-cloud/wishlist/internal/reqctx"
)

// pictureAnswer is the answer of GetWishPicture. It writes the headers of internal/picture, which the
// generated response types do not know (Content-Disposition and the 304 without a body).
type pictureAnswer struct{ picture.Response }

func (a pictureAnswer) VisitGetWishPictureResponse(w http.ResponseWriter) error {
	return a.Write(w)
}

// SetWishPicture stores the body as the picture of a wish. The new object is written first and the
// row changed second, so a failed upload leaves the old picture. The old object goes after the commit.
func (s *Service) SetWishPicture(ctx context.Context, req gen.SetWishPictureRequestObject) (gen.SetWishPictureResponseObject, error) {
	owner, err := ownerID(ctx)
	if err != nil {
		return nil, err
	}
	if s.pictures == nil {
		return nil, problem.ErrPicturesOff
	}
	// The wish is looked at before a byte is stored: another owner's wish never costs an object.
	if _, err := s.q.GetWishImageKey(ctx, sqlcgen.GetWishImageKeyParams{ID: req.WishId, OwnerID: owner}); db.IsNoRows(err) {
		return nil, problem.ErrNotFound
	} else if err != nil {
		return nil, internal("get wish", err)
	}
	body := req.Body
	if body == nil {
		// The contract names application/octet-stream, and the generated code fills Body only for
		// it. The server ignores the type the client sent, so any other type is read the same way.
		body = reqctx.Request(ctx).Body
	}
	img, err := picture.Inspect(body)
	if err != nil {
		return nil, pictureError(err)
	}
	key, err := picture.NewKey()
	if err != nil {
		return nil, problem.ErrInternal.WithCause(err)
	}
	if err := s.pictures.Put(ctx, key, img.Type, img.Data); err != nil {
		return nil, internal("store the picture", err)
	}
	var row sqlcgen.Wish
	var old string
	err = db.InTx(ctx, s.pool, func(q *sqlcgen.Queries) error {
		var err error
		old, err = q.LockWishImageKey(ctx, sqlcgen.LockWishImageKeyParams{ID: req.WishId, OwnerID: owner})
		if db.IsNoRows(err) {
			return problem.ErrNotFound
		}
		if err != nil {
			return internal("lock wish", err)
		}
		row, err = q.SetWishImageKey(ctx, sqlcgen.SetWishImageKeyParams{
			ID: req.WishId, OwnerID: owner, ImageKey: key, Now: s.now(),
		})
		if err != nil {
			return internal("set the picture", err)
		}
		return nil
	})
	if err != nil {
		// The row does not point at the new object: take it back out of the store.
		s.deleteObjects(ctx, key)
		return nil, err
	}
	s.deleteObjects(ctx, old)
	return gen.SetWishPicture200JSONResponse(s.toWish(wishRow(row))), nil
}

// DeleteWishPicture removes the picture of a wish. A wish without one answers the same.
func (s *Service) DeleteWishPicture(ctx context.Context, req gen.DeleteWishPictureRequestObject) (gen.DeleteWishPictureResponseObject, error) {
	owner, err := ownerID(ctx)
	if err != nil {
		return nil, err
	}
	if s.pictures == nil {
		return nil, problem.ErrPicturesOff
	}
	var old string
	var row sqlcgen.Wish
	err = db.InTx(ctx, s.pool, func(q *sqlcgen.Queries) error {
		var err error
		old, err = q.LockWishImageKey(ctx, sqlcgen.LockWishImageKeyParams{ID: req.WishId, OwnerID: owner})
		if db.IsNoRows(err) {
			return problem.ErrNotFound
		}
		if err != nil {
			return internal("lock wish", err)
		}
		if old == "" {
			// Nothing to remove, and nothing to change: the time of the wish stays.
			w, err := q.GetWish(ctx, sqlcgen.GetWishParams{ID: req.WishId, OwnerID: owner})
			if err != nil {
				return internal("get wish", err)
			}
			row = w
			return nil
		}
		row, err = q.SetWishImageKey(ctx, sqlcgen.SetWishImageKeyParams{
			ID: req.WishId, OwnerID: owner, ImageKey: "", Now: s.now(),
		})
		if err != nil {
			return internal("remove the picture", err)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	s.deleteObjects(ctx, old)
	return gen.DeleteWishPicture200JSONResponse(s.toWish(wishRow(row))), nil
}

// GetWishPicture sends the picture of a wish of the owner. The lookup is the access check: a wish of
// another owner, a wish without a picture and an object that is gone give the same 404.
func (s *Service) GetWishPicture(ctx context.Context, req gen.GetWishPictureRequestObject) (gen.GetWishPictureResponseObject, error) {
	owner, err := ownerID(ctx)
	if err != nil {
		return nil, err
	}
	if s.pictures == nil {
		return nil, problem.ErrPicturesOff
	}
	key, err := s.q.GetWishImageKey(ctx, sqlcgen.GetWishImageKeyParams{ID: req.WishId, OwnerID: owner})
	if db.IsNoRows(err) {
		return nil, problem.ErrNotFound
	}
	if err != nil {
		return nil, internal("get the picture key", err)
	}
	var inm string
	if req.Params.IfNoneMatch != nil {
		inm = *req.Params.IfNoneMatch
	}
	res, err := picture.Serve(ctx, s.pictures, key, inm, s.logger)
	if errors.Is(err, picture.ErrNotFound) {
		return nil, problem.ErrNotFound
	}
	if err != nil {
		return nil, internal("serve the picture", err)
	}
	return pictureAnswer{res}, nil
}

// pictureError turns the refusal of picture.Inspect into the answer.
func pictureError(err error) error {
	var tooLarge *http.MaxBytesError
	field := func(code gen.FieldErrorCode) error { return problem.Invalid(problem.Field("picture", code)) }
	switch {
	case errors.As(err, &tooLarge), errors.Is(err, picture.ErrTooLarge):
		return problem.ErrPayloadTooLarge
	case errors.Is(err, picture.ErrEmpty):
		return field(gen.Required)
	case errors.Is(err, picture.ErrUnsupported):
		return field(gen.UnsupportedType)
	case errors.Is(err, picture.ErrUnreadable):
		return field(gen.InvalidFormat)
	case errors.Is(err, picture.ErrDimensions):
		return field(gen.OutOfRange)
	default:
		return problem.ErrInternal.WithCause(err)
	}
}

// deleteObjects removes objects after the database changed. A failure is logged and leaves an
// orphan: nothing refers to the object any more, and the answer to the owner is already decided.
func (s *Service) deleteObjects(ctx context.Context, keys ...string) {
	if s.pictures == nil {
		return
	}
	// The request may be over by now: the delete must not depend on it.
	ctx = context.WithoutCancel(ctx)
	for _, key := range keys {
		if key == "" {
			continue
		}
		if err := s.pictures.Delete(ctx, key); err != nil {
			s.logger.WarnContext(ctx, "delete picture object", "error", err)
		}
	}
}
