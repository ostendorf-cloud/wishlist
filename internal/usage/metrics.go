// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

// Package usage counts the business events of the service for Grafana: lists,
// wishes, share links, reservations, accounts and MCP tokens.
//
// The counters are wrappers around the interfaces the packages already take
// (owner.Store, guest.Store and the others), so the store, the handlers and the
// MCP tools know nothing about metrics and import no Prometheus. A counter
// moves once the wrapped write returned without an error, which for the
// audited and transactional writes is after the commit.
//
// No counter has a label. Nothing a request carries, such as an account, a
// list, a share token or a mail address, can reach a series.
package usage

// CounterFunc registers a counter with no labels under name and returns the
// function that adds one to it. govue's metrics.NewCounter, bound to a
// registry, is one.
type CounterFunc func(name, help string) func()

// Set holds the counters. Build it once in main with New and wrap each
// interface the wiring passes on.
type Set struct {
	listsCreated     func()
	wishesCreated    func()
	wishesDeleted    func()
	shareTokensSet   func()
	wishesReserved   func()
	accountsCreated  func()
	mcpTokensCreated func()
}

// New registers every counter through counter. A name that is registered twice
// panics in govue, so a second Set on one registry fails at startup.
func New(counter CounterFunc) *Set {
	return &Set{
		listsCreated: counter("wishlist_lists_created_total",
			"Wish lists created."),
		wishesCreated: counter("wishlist_wishes_created_total",
			"Wishes created, through the owner API and through the MCP endpoint."),
		wishesDeleted: counter("wishlist_wishes_deleted_total",
			"Wishes deleted, through the owner API and through the MCP endpoint."),
		shareTokensSet: counter("wishlist_share_tokens_set_total",
			"Share links set or rotated. Turning a link off is not counted."),
		wishesReserved: counter("wishlist_wishes_reserved_total",
			"Reservations written by guests, a change of an earlier reservation included."),
		accountsCreated: counter("wishlist_accounts_created_total",
			"Local accounts created by a signup."),
		mcpTokensCreated: counter("wishlist_mcp_tokens_created_total",
			"MCP tokens created."),
	}
}
