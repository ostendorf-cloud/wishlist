// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

package preview

import (
	"context"
	"errors"
	"net"
)

// The reasons a preview finds nothing. They are stable keys, like the field
// error codes of the owner API: a client maps each to a text of its own, and
// none is free text.
//
// An address the guard refuses, a refused connection, a name that does not
// resolve and a redirect that leads nowhere are one reason, Unreachable. The
// owner sees that the shop could not be reached and cannot tell an internal
// host from a closed port, so the endpoint stays no way to probe the network
// of the server.
const (
	// ReasonUnreachable is a shop the server could not connect to.
	ReasonUnreachable = "unreachable"
	// ReasonTimeout is a shop that was too slow to answer or to send its page.
	ReasonTimeout = "timeout"
	// ReasonStatus is an answer other than 200.
	ReasonStatus = "status"
	// ReasonNotAPage is an answer that is not an HTML document.
	ReasonNotAPage = "not_a_page"
	// ReasonNothingFound is a page that was read and holds nothing usable.
	ReasonNothingFound = "nothing_found"
	// ReasonFailed is every other failure.
	ReasonFailed = "failed"
)

// ReasonOf names why a preview failed with err, as one of the Reason
// constants. The guard's verdict is checked before the timeouts, so a refused
// address is never reported as anything but Unreachable.
func ReasonOf(err error) string {
	var netErr net.Error
	switch {
	case errors.Is(err, ErrBlocked), errors.Is(err, ErrInvalidURL), errors.Is(err, ErrRedirect):
		return ReasonUnreachable
	case errors.Is(err, context.DeadlineExceeded), errors.As(err, &netErr) && netErr.Timeout():
		return ReasonTimeout
	case errors.Is(err, ErrStatus):
		return ReasonStatus
	case errors.Is(err, ErrContentType):
		return ReasonNotAPage
	case isNetworkError(err):
		return ReasonUnreachable
	default:
		return ReasonFailed
	}
}

// isNetworkError is a failed connection or name lookup.
func isNetworkError(err error) bool {
	var op *net.OpError
	var dns *net.DNSError
	return errors.As(err, &op) || errors.As(err, &dns)
}
