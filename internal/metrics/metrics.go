// SPDX-License-Identifier: Apache-2.0

// Package metrics holds the counters of the domain. Only one has a label, and its values are a
// fixed list: a label with a list, a wish or a guest would be unbounded, and a counter per
// reservation would tell the owner what the blind reservations hide.
package metrics

import "github.com/prometheus/client_golang/prometheus"

// Domain holds the counters of the wishlist.
type Domain struct {
	AccountsCreated prometheus.Counter
	ListsCreated    prometheus.Counter
	WishesCreated   prometheus.Counter
	ShareTokensSet  prometheus.Counter
	WishesReserved  prometheus.Counter
	// WishPreviews counts the previews of shop links by result: ok, invalid, failed or limited.
	WishPreviews    *prometheus.CounterVec
	APITokens       prometheus.Counter
	McpRefusals     prometheus.Counter
	McpAuthFailures prometheus.Counter
}

// New creates the counters and registers them on reg.
func New(reg prometheus.Registerer) *Domain {
	counter := func(name, help string) prometheus.Counter {
		c := prometheus.NewCounter(prometheus.CounterOpts{Name: name, Help: help})
		reg.MustRegister(c)
		return c
	}
	previews := prometheus.NewCounterVec(prometheus.CounterOpts{
		Name: "wishlist_wish_previews_total", Help: "Previews of shop links by result.",
	}, []string{"result"})
	reg.MustRegister(previews)
	for _, r := range []string{"ok", "invalid", "failed", "limited"} {
		previews.WithLabelValues(r)
	}
	return &Domain{
		WishPreviews:    previews,
		AccountsCreated: counter("wishlist_accounts_created_total", "Accounts created by signup."),
		ListsCreated:    counter("wishlist_lists_created_total", "Lists created."),
		WishesCreated:   counter("wishlist_wishes_created_total", "Wishes created."),
		ShareTokensSet:  counter("wishlist_share_tokens_set_total", "Share tokens set or rotated."),
		WishesReserved:  counter("wishlist_wishes_reserved_total", "Wishes reserved or bought by a guest."),
		APITokens:       counter("wishlist_api_tokens_created_total", "API tokens created."),
		McpRefusals:     counter("wishlist_mcp_refusals_total", "MCP calls refused for a valid token."),
		McpAuthFailures: counter("wishlist_mcp_auth_failures_total", "MCP requests with a missing, unknown or revoked token."),
	}
}
