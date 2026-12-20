package owner

type commentRow struct{ GuestKeyHash []byte }

// The owner reads the key of a guest from a row.
func key(c commentRow) []byte {
	return c.GuestKeyHash
}
