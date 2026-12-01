// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

// Package dto holds every type the owner API sends or receives.
//
// The response types are explicit and never a store struct passed through: a
// field added to a store type later does not reach the wire until somebody adds
// it here. The blindness test in the parent package walks every response type
// by reflection and fails when one can reach a reservation, a guest wish or a
// guest list (docs/adr/0001-blind-reservations.md). Nothing in this package
// may import internal/store.
package dto

import "time"

// List is one list of the owner.
type List struct {
	ID       int64  `json:"id"`
	Title    string `json:"title"`
	Occasion string `json:"occasion"`
	Greeting string `json:"greeting"`
	// EventDate is YYYY-MM-DD, or null.
	EventDate *string `json:"event_date"`
	// ReserveOpen is the owner's own switch: whether guests may still take
	// wishes. It is a setting, not data about what was taken.
	ReserveOpen bool `json:"reserve_open"`
	Archived    bool `json:"archived"`
	// Shared says whether a guest link exists. ShareToken is the token in it,
	// empty when there is none: the owner hands the link out, so the owner
	// reads it.
	Shared     bool   `json:"shared"`
	ShareToken string `json:"share_token"`
	// WishCount counts the live wishes, filled by the overview only.
	WishCount int       `json:"wish_count"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Wish is one wish of a list.
type Wish struct {
	ID          int64  `json:"id"`
	ListID      int64  `json:"list_id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	URL         string `json:"url"`
	Shop        string `json:"shop"`
	PriceCents  *int64 `json:"price_cents"`
	Currency    string `json:"currency"`
	// ImageURL is the address of the shop's picture, or empty. It is text of
	// an untrusted page: never fetched by the server, never rendered as HTML.
	ImageURL string `json:"image_url"`
	// HasPicture is true when an uploaded picture is kept for the wish. The
	// object key stays on the server: the picture is read from
	// GET /wishes/{id}/picture, which answers the bytes.
	HasPicture bool      `json:"has_picture"`
	Priority   int       `json:"priority"`
	Quantity   int       `json:"quantity"`
	Position   int       `json:"position"`
	Archived   bool      `json:"archived"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

// ListOverview answers GET /lists.
type ListOverview struct {
	Lists []List `json:"lists"`
}

// ListDetail answers GET /lists/{id}: the list and its wishes in order.
type ListDetail struct {
	List   List   `json:"list"`
	Wishes []Wish `json:"wishes"`
}

// ListRequest creates or replaces a list. An absent reserve_open is true on
// create and unchanged on update.
type ListRequest struct {
	Title       string `json:"title"`
	Occasion    string `json:"occasion"`
	Greeting    string `json:"greeting"`
	EventDate   string `json:"event_date"`
	ReserveOpen *bool  `json:"reserve_open"`
}

// WishRequest creates or replaces a wish. Absent currency, priority and
// quantity mean EUR, 1 and 1.
type WishRequest struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	URL         string `json:"url"`
	Shop        string `json:"shop"`
	PriceCents  *int64 `json:"price_cents"`
	Currency    string `json:"currency"`
	// ImageURL is an absolute http or https address of at most 2000
	// characters, or empty. The edit replaces it like every other field.
	ImageURL string `json:"image_url"`
	Priority *int   `json:"priority"`
	Quantity *int   `json:"quantity"`
}

// ArchiveRequest sets or clears the archived flag.
type ArchiveRequest struct {
	Archived bool `json:"archived"`
}

// MoveRequest swaps a wish with its neighbour: direction is "up" or "down".
type MoveRequest struct {
	Direction string `json:"direction"`
}

// LinkPreviewRequest names the product page to read.
type LinkPreviewRequest struct {
	URL string `json:"url"`
}

// LinkPreview is what a product page said about itself. Fetched is false
// when nothing usable came back, and Reason then holds one of a closed set of
// keys (unreachable, timeout, status, not_a_page, nothing_found, failed),
// never text. A blocked address and a refused connection are both
// unreachable, on purpose: the caller cannot tell an internal host from a
// closed port. Reason is empty when Fetched is true. Every text is data of an
// untrusted page, bounded in length, and meant for a form field the owner
// reviews. ImageURL is an address only: the picture is not fetched or stored.
// PriceCents and Currency come together or not at all.
type LinkPreview struct {
	Fetched     bool   `json:"fetched"`
	Reason      string `json:"reason"`
	Title       string `json:"title"`
	Description string `json:"description"`
	ImageURL    string `json:"image_url"`
	Shop        string `json:"shop"`
	PriceCents  *int64 `json:"price_cents"`
	Currency    string `json:"currency"`
}

// Comment is one message on a wish the owner reads: a guest's comment, or the
// owner's own reply. Author is the name the guest typed, or empty, and it says
// nothing the guest did not write. A comment carries no key of its writer and
// no reservation, and the owner cannot tell which comments another guest saw.
// ReplyTo is the id of the comment a reply answers, 0 for a guest's comment.
type Comment struct {
	ID        int64     `json:"id"`
	Author    string    `json:"author"`
	Body      string    `json:"body"`
	FromOwner bool      `json:"from_owner"`
	ReplyTo   int64     `json:"reply_to"`
	CreatedAt time.Time `json:"created_at"`
}

// CommentList answers GET /wishes/{id}/comments: the comments of a wish,
// oldest first.
type CommentList struct {
	Comments []Comment `json:"comments"`
}

// ReplyRequest answers a guest's comment.
type ReplyRequest struct {
	Body string `json:"body"`
}

// MCPTokenRequest mints the owner's token for the MCP endpoint. Scope is
// "read" or "write". An absent expires_in_days is 90.
type MCPTokenRequest struct {
	Name          string `json:"name"`
	Scope         string `json:"scope"`
	ExpiresInDays *int   `json:"expires_in_days"`
}

// MCPToken is what the owner reads about a token that is not revoked. It
// never holds the secret: that is shown once, at the mint.
type MCPToken struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	Scope     string    `json:"scope"`
	ExpiresAt time.Time `json:"expires_at"`
	CreatedAt time.Time `json:"created_at"`
	// Expired is true when the token is past its end and no longer works.
	Expired bool `json:"expired"`
}

// MCPTokenList answers GET /mcp-tokens: the tokens that are not revoked,
// oldest first. It is empty, never null, when the owner has none.
type MCPTokenList struct {
	Tokens []MCPToken `json:"tokens"`
}

// MCPTokenCreated answers the mint. Secret is shown this once and is never
// stored or read back, so a lost one means a new mint.
type MCPTokenCreated struct {
	Secret string   `json:"secret"`
	Token  MCPToken `json:"token"`
}

// RelocateRequest moves a wish to the end of another list of the same owner.
type RelocateRequest struct {
	ListID int64 `json:"list_id"`
}
