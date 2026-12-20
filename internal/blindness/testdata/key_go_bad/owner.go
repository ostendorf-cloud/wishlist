package owner

// The column is in a SQL string of the owner side.
const leaky = `SELECT guest_key_hash FROM comments WHERE wish_id = $1`

// A comment may talk about guest_key_hash, only a string is a query.
const fine = "SELECT 1"
