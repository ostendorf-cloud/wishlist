package owner

// The word is in a SQL string of the owner side.
const leaky = `SELECT count(*) FROM Reservations WHERE wish_id = $1`

// The other table of the guest side.
const leakyPledges = `SELECT sum(amount_cents) FROM Pledges WHERE wish_id = $1`

// A comment may talk about reservations, only a string is a query.
const fine = "SELECT 1"
