// SPDX-License-Identifier: Apache-2.0

// Package metrics holds the counters of the domain. None of them has a label: a label with a
// list, a wish or a guest would be unbounded, and a counter per reservation would tell the owner
// what the blind reservations hide.
package metrics

import "github.com/prometheus/client_golang/prometheus"

// Domain holds the counters of the wishlist.
type Domain struct {
	AccountsCreated prometheus.Counter
	ListsCreated    prometheus.Counter
	WishesCreated   prometheus.Counter
	ShareTokensSet  prometheus.Counter
	WishesReserved  prometheus.Counter
}

// New creates the counters and registers them on reg.
func New(reg prometheus.Registerer) *Domain {
	counter := func(name, help string) prometheus.Counter {
		c := prometheus.NewCounter(prometheus.CounterOpts{Name: name, Help: help})
		reg.MustRegister(c)
		return c
	}
	return &Domain{
		AccountsCreated: counter("wishlist_accounts_created_total", "Accounts created by signup."),
		ListsCreated:    counter("wishlist_lists_created_total", "Lists created."),
		WishesCreated:   counter("wishlist_wishes_created_total", "Wishes created."),
		ShareTokensSet:  counter("wishlist_share_tokens_set_total", "Share tokens set or rotated."),
		WishesReserved:  counter("wishlist_wishes_reserved_total", "Wishes reserved or bought by a guest."),
	}
}
