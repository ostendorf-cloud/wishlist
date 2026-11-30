// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

package guest

import (
	"errors"
	"fmt"
	"mime"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/ostendorf-cloud/govue/api"

	"github.com/ostendorf-cloud/wishlist/internal/store"
)

// Limits of what a guest sends, in runes where a person types the text.
const (
	maxBody       = 8 << 10
	maxQuantity   = 99
	maxCommentLen = 2000
	maxAuthorLen  = 60

	// A guest may write commentLimit comments on one list within commentWindow.
	// The owner reviews the number, see AGENTS.md.
	commentLimit  = 20
	commentWindow = time.Hour
)

// Field error codes and the reasons of a conflict. They are keys, not text: the
// SPA words them in the language of the visitor.
const (
	codeRequired = "required"
	codeTooLong  = "too_long"
	codeInvalid  = "invalid"

	reasonTaken  = "taken"
	reasonClosed = "closed"
	// reasonHasPledge: somebody pledged money to the wish, so it cannot be taken
	// in full.
	reasonHasPledge = "has_pledge"
	// reasonHasReservation: somebody took the wish in full, so no money can be
	// pledged to it.
	reasonHasReservation = "has_reservation"

	// reasonCommentLimit: the guest wrote commentLimit comments on this list
	// within commentWindow already.
	reasonCommentLimit = "comment_limit"
)

// ReserveRequest is the body of a reservation. An absent quantity is one.
type ReserveRequest struct {
	Quantity *int `json:"quantity"`
}

// PledgeRequest is the body of a pledge. AmountCents is whole cents, at least 1.
// Name is what the guest chose to show next to the amount, and may be empty.
type PledgeRequest struct {
	AmountCents *int64 `json:"amount_cents"`
	Name        string `json:"name"`
}

// CommentRequest is the body of a comment. Author is the name the guest chose
// to write under, and may be empty.
type CommentRequest struct {
	Body   string `json:"body"`
	Author string `json:"author"`
}

// reserve takes a wish for the guest, or changes the quantity they took. It is
// idempotent: the store keeps one row per guest and wish, so a second click or a
// reload takes nothing twice.
func (a *API) reserve(w http.ResponseWriter, r *http.Request) error {
	list, err := a.enter(r)
	if err != nil {
		return err
	}
	wishID, err := pathID(r)
	if err != nil {
		return err
	}
	var req ReserveRequest
	if err := decode(r, &req); err != nil {
		return err
	}
	quantity := 1
	if req.Quantity != nil {
		quantity = *req.Quantity
	}
	if quantity < 1 || quantity > maxQuantity {
		return invalid("quantity", codeInvalid)
	}

	// The store checks that the wish is on the list and that nobody pledged to
	// it: a pledge and a full reservation exclude each other, see pledge.
	key, _ := a.recognise(r)
	err = a.store.Reserve(r.Context(), list.ID, wishID, keyHash(key), "", store.StateReserved, quantity)
	if err != nil {
		return a.fail(err)
	}
	a.remember(w, key)
	api.NoContent(w)
	return nil
}

// release undoes the guest's own reservation. Somebody else's, a missing one and
// a wish of another list are one answer.
func (a *API) release(w http.ResponseWriter, r *http.Request) error {
	list, err := a.enter(r)
	if err != nil {
		return err
	}
	wishID, err := pathID(r)
	if err != nil {
		return err
	}
	key, _ := a.recognise(r)
	if err := a.store.Release(r.Context(), list.ID, wishID, keyHash(key)); err != nil {
		return a.fail(err)
	}
	a.remember(w, key)
	api.NoContent(w)
	return nil
}

// pledge sets what the guest pays towards a wish. Any wish takes one. A repeat
// sets it again: the store keeps one row per guest and wish. A wish that a guest
// took in full takes no pledge, and a wish with a pledge cannot be taken, so
// one wish never carries both. The sum of the pledges is never checked against
// the price, a pledge above the open rest is allowed and the page says so. The
// name is shown to the other guests, see Pledge in response.go.
func (a *API) pledge(w http.ResponseWriter, r *http.Request) error {
	list, err := a.enter(r)
	if err != nil {
		return err
	}
	wishID, err := pathID(r)
	if err != nil {
		return err
	}
	var req PledgeRequest
	if err := decode(r, &req); err != nil {
		return err
	}
	name := strings.TrimSpace(req.Name)
	switch {
	case req.AmountCents == nil:
		return invalid("amount_cents", codeRequired)
	case *req.AmountCents < 1 || *req.AmountCents > store.MaxAmountCents:
		return invalid("amount_cents", codeInvalid)
	case utf8.RuneCountInString(name) > maxAuthorLen:
		return invalid("name", codeTooLong)
	}

	key, _ := a.recognise(r)
	if err := a.store.Pledge(r.Context(), list.ID, wishID, keyHash(key), name, *req.AmountCents); err != nil {
		return a.fail(err)
	}
	a.remember(w, key)
	api.NoContent(w)
	return nil
}

// withdraw takes the guest's own pledge back. Somebody else's, a missing one and
// the guest's own full reservation are one answer.
func (a *API) withdraw(w http.ResponseWriter, r *http.Request) error {
	list, err := a.enter(r)
	if err != nil {
		return err
	}
	wishID, err := pathID(r)
	if err != nil {
		return err
	}
	key, _ := a.recognise(r)
	if err := a.store.Withdraw(r.Context(), list.ID, wishID, keyHash(key)); err != nil {
		return a.fail(err)
	}
	a.remember(w, key)
	api.NoContent(w)
	return nil
}

// comment writes a message the owner of the list and the other guests can
// read. The page says so next to the input. It is stored with visibility
// owner, which is what lets the owner read it and answer it. The answer
// reaches this guest only, see store.GuestComments.
func (a *API) comment(w http.ResponseWriter, r *http.Request) error {
	list, err := a.enter(r)
	if err != nil {
		return err
	}
	wishID, err := pathID(r)
	if err != nil {
		return err
	}
	var req CommentRequest
	if err := decode(r, &req); err != nil {
		return err
	}
	body := strings.TrimSpace(req.Body)
	author := strings.TrimSpace(req.Author)
	switch {
	case body == "":
		return invalid("body", codeRequired)
	case utf8.RuneCountInString(body) > maxCommentLen:
		return invalid("body", codeTooLong)
	case utf8.RuneCountInString(author) > maxAuthorLen:
		return invalid("author", codeTooLong)
	}

	key, _ := a.recognise(r)
	// The cap counts this guest's own comments on this list, so one guest cannot
	// fill a list. Two requests at the same moment may both pass and overshoot by
	// the few that were in flight, which the per address limit keeps small.
	written, err := a.store.CountGuestComments(r.Context(), list.ID, keyHash(key), commentWindow)
	if err != nil {
		return a.fail(err)
	}
	if written >= commentLimit {
		return conflict(reasonCommentLimit)
	}
	err = a.store.AddGuestComment(r.Context(), list.ID, wishID, keyHash(key), author, body, store.VisibleToOwner)
	if err != nil {
		return a.fail(err)
	}
	a.remember(w, key)
	api.NoContent(w)
	return nil
}

// uncomment deletes the guest's own comment. Somebody else's and a missing one
// are one answer.
func (a *API) uncomment(w http.ResponseWriter, r *http.Request) error {
	list, err := a.enter(r)
	if err != nil {
		return err
	}
	commentID, err := pathID(r)
	if err != nil {
		return err
	}
	key, _ := a.recognise(r)
	if err := a.store.DeleteComment(r.Context(), list.ID, commentID, keyHash(key)); err != nil {
		return a.fail(err)
	}
	a.remember(w, key)
	api.NoContent(w)
	return nil
}

// fail maps a store error to the answer. A missing row and a row of somebody
// else are the same refusal. The reasons of a conflict are what a guest may
// know anyway: the list page shows them.
func (a *API) fail(err error) error {
	switch {
	case errors.Is(err, store.ErrNotFound):
		return refusal
	case errors.Is(err, store.ErrClosed):
		return conflict(reasonClosed)
	case errors.Is(err, store.ErrTaken):
		return conflict(reasonTaken)
	case errors.Is(err, store.ErrHasPledge):
		return conflict(reasonHasPledge)
	case errors.Is(err, store.ErrHasReservation):
		return conflict(reasonHasReservation)
	case errors.Is(err, store.ErrInvalidQuantity):
		return invalid("quantity", codeInvalid)
	case errors.Is(err, store.ErrInvalidAmount):
		return invalid("amount_cents", codeInvalid)
	}
	return err
}

// pathID reads the numeric id of the path. A malformed one is the refusal: no
// row can have it.
func pathID(r *http.Request) (int64, error) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id < 1 {
		return 0, refusal
	}
	return id, nil
}

// decode reads a JSON body and requires the content type, so a form post cannot
// reach a handler.
func decode(r *http.Request, into any) error {
	mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || mediaType != "application/json" {
		return api.New(http.StatusUnsupportedMediaType, api.CodeUnsupportedMediaType,
			"content type must be application/json")
	}
	return api.DecodeLimit(r, into, maxBody)
}

// invalid is a field error. The field and the code are constants of this file,
// the details never carry anything a guest typed.
func invalid(field, code string) error {
	return api.Invalid("the request is not valid").WithDetails(map[string]any{field: code})
}

// conflict is a conflict with one reason key.
func conflict(reason string) error {
	return api.Conflict(fmt.Sprintf("not possible: %s", reason)).WithDetails(map[string]any{"reason": reason})
}
