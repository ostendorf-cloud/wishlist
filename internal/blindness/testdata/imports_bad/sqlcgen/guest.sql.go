package sqlcgen

type UpsertReservationParams struct{}

type UpsertPledgeParams struct{}

type Queries struct{}

func (q *Queries) UpsertReservation(p UpsertReservationParams) error { return nil }

func (q *Queries) UpsertPledge(p UpsertPledgeParams) error { return nil }

func (q *Queries) privateHelper() {}
