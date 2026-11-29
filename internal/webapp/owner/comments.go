// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

package owner

import (
	"net/http"

	"github.com/ostendorf-cloud/wishlist/internal/webapp/owner/dto"
)

// The owner reads the comments guests wrote for them and answers them. Both
// routes return dto types without a reservation: a comment is text a guest
// chose to write, and the page tells the guest the owner reads it.

// listComments answers GET /wishes/{id}/comments.
func (a *API) listComments(r *http.Request, owner int64) (dto.CommentList, error) {
	id, err := pathID(r)
	if err != nil {
		return dto.CommentList{}, err
	}
	comments, err := a.store.OwnerComments(r.Context(), owner, id)
	if err != nil {
		return dto.CommentList{}, fail(err)
	}
	return dto.CommentList{Comments: commentDTOs(comments)}, nil
}

// replyToComment answers POST /comments/{id}/reply. The body is checked before
// the store is asked, so a bad body answers the same whether the comment
// exists or not.
func (a *API) replyToComment(r *http.Request, owner int64) (dto.Comment, error) {
	id, err := pathID(r)
	if err != nil {
		return dto.Comment{}, err
	}
	var req dto.ReplyRequest
	if err := decode(r, &req); err != nil {
		return dto.Comment{}, err
	}
	f := fieldErrors{}
	body := text(f, "body", req.Body, maxReply, true)
	if err := f.err(); err != nil {
		return dto.Comment{}, err
	}
	reply, err := a.store.AddOwnerReply(r.Context(), owner, id, body)
	if err != nil {
		return dto.Comment{}, fail(err)
	}
	return commentDTO(reply), nil
}
