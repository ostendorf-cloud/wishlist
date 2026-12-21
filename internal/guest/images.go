// SPDX-License-Identifier: Apache-2.0

package guest

import (
	"bytes"
	"context"
	"net/http"

	"github.com/ostendorf-cloud/wishlist/internal/api/gen"
	"github.com/ostendorf-cloud/wishlist/internal/db"
	"github.com/ostendorf-cloud/wishlist/internal/db/sqlcgen"
	"github.com/ostendorf-cloud/wishlist/internal/problem"
)

// imageCacheControl overrides the no-store of the API. The bytes behind an image ID never change.
// The answer is private: the share link that unlocks it can be turned off.
const imageCacheControl = "private, max-age=31536000, immutable"

type imageResponse struct {
	gen.GetSharedImage200ImageResponse
}

func (r imageResponse) VisitGetSharedImageResponse(w http.ResponseWriter) error {
	w.Header().Set("Cache-Control", imageCacheControl)
	return r.GetSharedImage200ImageResponse.VisitGetSharedImageResponse(w)
}

// GetSharedImage returns the picture of a wish on the shared list.
func (s *Service) GetSharedImage(ctx context.Context, req gen.GetSharedImageRequestObject) (gen.GetSharedImageResponseObject, error) {
	row, err := s.q.GetSharedImage(ctx, sqlcgen.GetSharedImageParams{ImageID: req.ImageId, ShareToken: ptr(req.Token)})
	if db.IsNoRows(err) {
		return nil, problem.ErrNotFound
	}
	if err != nil {
		return nil, internal("get shared image", err)
	}
	return imageResponse{gen.GetSharedImage200ImageResponse{
		Body: bytes.NewReader(row.Data), ContentType: row.ContentType, ContentLength: int64(len(row.Data)),
	}}, nil
}
