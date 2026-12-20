package sqlcgen

type UpsertReservationParams struct{}

type Queries struct{}

func (q *Queries) UpsertReservation(p UpsertReservationParams) error { return nil }

func (q *Queries) privateHelper() {}
