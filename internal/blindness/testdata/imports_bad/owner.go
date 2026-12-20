package owner

import (
	"github.com/ostendorf-cloud/wishlist/internal/db/sqlcgen"
	"github.com/ostendorf-cloud/wishlist/internal/guest"
)

var _ = guest.New

func leak(q *sqlcgen.Queries) error {
	return q.UpsertReservation(sqlcgen.UpsertReservationParams{})
}
