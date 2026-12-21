// SPDX-License-Identifier: Apache-2.0

package owner

import (
	"bytes"
	"context"
	"net/http"

	"github.com/ostendorf-cloud/wishlist/internal/api/gen"
	"github.com/ostendorf-cloud/wishlist/internal/db"
	"github.com/ostendorf-cloud/wishlist/internal/db/sqlcgen"
	"github.com/ostendorf-cloud/wishlist/internal/problem"
)

// imageCacheControl overrides the no-store of the API. The bytes behind an image ID never change,
// and the answer is for the signed-in owner only.
const imageCacheControl = "private, max-age=31536000, immutable"

type imageResponse struct {
	gen.GetImage200ImageResponse
}

func (r imageResponse) VisitGetImageResponse(w http.ResponseWriter) error {
	w.Header().Set("Cache-Control", imageCacheControl)
	return r.GetImage200ImageResponse.VisitGetImageResponse(w)
}

// GetImage returns a picture that a preview of the owner stored.
func (s *Service) GetImage(ctx context.Context, req gen.GetImageRequestObject) (gen.GetImageResponseObject, error) {
	owner, err := ownerID(ctx)
	if err != nil {
		return nil, err
	}
	row, err := s.q.GetOwnerImage(ctx, sqlcgen.GetOwnerImageParams{ID: req.ImageId, OwnerID: owner})
	if db.IsNoRows(err) {
		return nil, problem.ErrNotFound
	}
	if err != nil {
		return nil, internal("get image", err)
	}
	return imageResponse{gen.GetImage200ImageResponse{
		Body: bytes.NewReader(row.Data), ContentType: row.ContentType, ContentLength: int64(len(row.Data)),
	}}, nil
}
