// SPDX-License-Identifier: Apache-2.0

// Package problem holds the error a handler returns for the HTTP edge. The edge turns it into an
// application/problem+json answer with a stable code.
package problem

import (
	"net/http"
	"strconv"
	"time"

	"github.com/ostendorf-cloud/wishlist/internal/api/gen"
)

// StatusByCode is the one table of HTTP statuses per error code of the contract.
var StatusByCode = map[gen.ErrorCode]int{
	gen.Unauthenticated:  http.StatusUnauthorized,
	gen.Forbidden:        http.StatusForbidden,
	gen.OriginNotAllowed: http.StatusForbidden,
	gen.NotFound:         http.StatusNotFound,
	gen.ValidationFailed: http.StatusBadRequest,
	gen.Conflict:         http.StatusConflict,
	gen.AnswerLimit:      http.StatusConflict,
	gen.EmailTaken:       http.StatusConflict,
	gen.SignupClosed:     http.StatusForbidden,
	gen.ListClosed:       http.StatusForbidden,
	gen.NotAvailable:     http.StatusConflict,
	gen.HasReservation:   http.StatusConflict,
	gen.HasPledge:        http.StatusConflict,
	gen.NotPledgeable:    http.StatusConflict,
	gen.CommentLimit:     http.StatusConflict,
	gen.PreviewFailed:    http.StatusUnprocessableEntity,
	gen.PayloadTooLarge:  http.StatusRequestEntityTooLarge,
	gen.RateLimited:      http.StatusTooManyRequests,
	gen.PicturesOff:      http.StatusServiceUnavailable,
	gen.TotpRequired:     http.StatusUnauthorized,
	gen.TotpInvalid:      http.StatusUnauthorized,
	gen.TotpNotPending:   http.StatusConflict,
	gen.TotpEnabled:      http.StatusConflict,
	gen.Internal:         http.StatusInternalServerError,
}

// Error is an error with a stable code. A handler returns it, and the edge turns it into the answer.
type Error struct {
	// Code is the stable, machine readable code from the contract.
	Code gen.ErrorCode
	// Status overrides the status of the code when it is not zero.
	Status int
	// Title is a short, fixed text. It never holds internal details.
	Title string
	// Detail is an optional fixed text for the person, safe to show.
	Detail string
	// Fields lists the fields that failed validation.
	Fields []gen.FieldError
	// Header holds extra response headers, for example Retry-After.
	Header http.Header
	// Err is the cause. It is logged and never sent.
	Err error
}

// Error implements the error interface.
func (e *Error) Error() string {
	if e.Err != nil {
		return string(e.Code) + ": " + e.Title + ": " + e.Err.Error()
	}
	return string(e.Code) + ": " + e.Title
}

// Unwrap returns the cause.
func (e *Error) Unwrap() error { return e.Err }

// WithCause returns a copy of e that carries err as its cause.
func (e *Error) WithCause(err error) *Error {
	c := *e
	c.Err = err
	return &c
}

// The errors the edge and the handlers answer with.
var (
	ErrUnauthenticated   = &Error{Code: gen.Unauthenticated, Title: "Sign in to continue"}
	ErrBadLogin          = &Error{Code: gen.Unauthenticated, Title: "The email address or the password is wrong"}
	ErrForbidden         = &Error{Code: gen.Forbidden, Title: "The request is not allowed"}
	ErrNotFound          = &Error{Code: gen.NotFound, Title: "The resource does not exist"}
	ErrMethodNotAllowed  = &Error{Code: gen.NotFound, Status: http.StatusMethodNotAllowed, Title: "The method is not allowed for this resource"}
	ErrOriginNotAllowed  = &Error{Code: gen.OriginNotAllowed, Title: "The origin is not allowed"}
	ErrHostNotAllowed    = &Error{Code: gen.ValidationFailed, Status: http.StatusMisdirectedRequest, Title: "The host is not allowed"}
	ErrPayloadTooLarge   = &Error{Code: gen.PayloadTooLarge, Title: "The request body is too large"}
	ErrServiceNotReady   = &Error{Code: gen.Internal, Status: http.StatusServiceUnavailable, Title: "The service is not ready"}
	ErrInternal          = &Error{Code: gen.Internal, Title: "The server failed to handle the request"}
	ErrValidation        = &Error{Code: gen.ValidationFailed, Title: "The request is not valid"}
	ErrEmailTaken        = &Error{Code: gen.EmailTaken, Title: "An account with this email address exists"}
	ErrSignupClosed      = &Error{Code: gen.SignupClosed, Title: "New accounts are turned off on this server"}
	ErrListClosed        = &Error{Code: gen.ListClosed, Title: "The list is closed for reservations"}
	ErrNotAvailable      = &Error{Code: gen.NotAvailable, Title: "Not enough pieces of the wish are left"}
	ErrConflict          = &Error{Code: gen.Conflict, Title: "The request conflicts with what is stored"}
	ErrAnswerLimit       = &Error{Code: gen.AnswerLimit, Title: "The comment holds the most answers allowed"}
	ErrHasReservation    = &Error{Code: gen.HasReservation, Title: "The wish has a reservation, so it takes no pledges"}
	ErrHasPledge         = &Error{Code: gen.HasPledge, Title: "The wish has pledges, so it cannot be reserved"}
	ErrNotPledgeable     = &Error{Code: gen.NotPledgeable, Title: "The wish cannot take pledges"}
	ErrCommentLimit      = &Error{Code: gen.CommentLimit, Title: "No more comments are possible on this wish"}
	ErrPreviewFailed     = &Error{Code: gen.PreviewFailed, Title: "The page of the link could not be read"}
	ErrRateLimited       = &Error{Code: gen.RateLimited, Title: "Too many attempts, try again later"}
	ErrPicturesOff       = &Error{Code: gen.PicturesOff, Title: "Pictures are turned off on this server"}
	ErrTOTPRequired      = &Error{Code: gen.TotpRequired, Title: "A code of the second factor is required"}
	ErrTOTPInvalid       = &Error{Code: gen.TotpInvalid, Title: "The code is wrong or was used before"}
	ErrTOTPNotPending    = &Error{Code: gen.TotpNotPending, Title: "No second factor is waiting for a code"}
	ErrTOTPNotEnabled    = &Error{Code: gen.Conflict, Title: "The second factor is not on"}
	ErrTOTPNeedsPassword = &Error{Code: gen.Conflict, Title: "A second factor needs an account with a password"}
	ErrNoPassword        = &Error{Code: gen.Conflict, Title: "The account has no password"}
	ErrTOTPEnabled       = &Error{Code: gen.TotpEnabled, Title: "The second factor is already on"}
)

// Invalid builds a validation error that names fields.
func Invalid(fields ...gen.FieldError) *Error {
	e := *ErrValidation
	e.Fields = fields
	return &e
}

// Field builds one field error.
func Field(field string, code gen.FieldErrorCode) gen.FieldError {
	return gen.FieldError{Field: field, Code: code}
}

// RateLimited is the answer rate_limited with a Retry-After header for the wait.
func RateLimited(wait time.Duration) error {
	e := *ErrRateLimited
	secs := max(int(wait.Seconds())+1, 1)
	e.Header = http.Header{"Retry-After": {strconv.Itoa(secs)}}
	return &e
}
