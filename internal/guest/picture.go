// SPDX-License-Identifier: Apache-2.0

package guest

import (
	"context"
	"errors"
	"net/http"

	"github.com/ostendorf-cloud/wishlist/internal/api/gen"
	"github.com/ostendorf-cloud/wishlist/internal/db"
	"github.com/ostendorf-cloud/wishlist/internal/db/sqlcgen"
	"github.com/ostendorf-cloud/wishlist/internal/picture"
	"github.com/ostendorf-cloud/wishlist/internal/problem"
)

// pictureAnswer is the answer of GetSharedWishPicture. It writes the headers of internal/picture,
// which the generated response types do not know.
type pictureAnswer struct{ picture.Response }

func (a pictureAnswer) VisitGetSharedWishPictureResponse(w http.ResponseWriter) error {
	return a.Write(w)
}

// GetSharedWishPicture sends the picture of a wish on a shared list.
//
// The lookup reads the wish and its list and nothing else, so a taken wish and a free wish give the
// same answer. The operation reads no guest key, makes none and sets no cookie: a view of a picture
// leaves nothing behind that the owner could read. Every refusal is the same 404: a token that opens
// nothing, a wish of another list, an archived wish, a wish without a picture and a missing object.
func (s *Service) GetSharedWishPicture(ctx context.Context, req gen.GetSharedWishPictureRequestObject) (gen.GetSharedWishPictureResponseObject, error) {
	if s.pictures == nil {
		return nil, problem.ErrPicturesOff
	}
	key, err := s.q.GetSharedWishImageKey(ctx, sqlcgen.GetSharedWishImageKeyParams{WishID: req.WishId, ShareToken: ptr(req.Token)})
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
