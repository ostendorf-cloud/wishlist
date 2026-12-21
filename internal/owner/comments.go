// SPDX-License-Identifier: Apache-2.0

package owner

import (
	"context"
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"

	"github.com/ostendorf-cloud/wishlist/internal/api/gen"
	"github.com/ostendorf-cloud/wishlist/internal/db"
	"github.com/ostendorf-cloud/wishlist/internal/db/sqlcgen"
	"github.com/ostendorf-cloud/wishlist/internal/problem"
	"github.com/ostendorf-cloud/wishlist/internal/token"
)

const (
	maxComments = 1000
	// maxAnswers caps the answers to one comment. The owner has no rate limiter either, so the count is capped.
	maxAnswers = 50
	// maxAnswerRows bounds the answers one list answer holds.
	maxAnswerRows = maxComments * maxAnswers
	maxBodyRune   = 1000
)

// ListComments returns the comments on the wishes of a list with their answers: at most
// maxComments, the oldest first. Truncated says that more exist.
func (s *Service) ListComments(ctx context.Context, req gen.ListCommentsRequestObject) (gen.ListCommentsResponseObject, error) {
	owner, err := ownerID(ctx)
	if err != nil {
		return nil, err
	}
	if _, err := s.q.GetList(ctx, sqlcgen.GetListParams{ID: req.ListId, OwnerID: owner}); db.IsNoRows(err) {
		return nil, problem.ErrNotFound
	} else if err != nil {
		return nil, internal("get list", err)
	}
	comments, err := s.q.ListListComments(ctx, sqlcgen.ListListCommentsParams{ListID: req.ListId, OwnerID: owner, MaxRows: maxComments + 1})
	if err != nil {
		return nil, internal("list comments", err)
	}
	truncated := len(comments) > maxComments
	if truncated {
		comments = comments[:maxComments]
	}
	answers, err := s.q.ListListAnswers(ctx, sqlcgen.ListListAnswersParams{ListID: req.ListId, OwnerID: owner, MaxRows: maxAnswerRows})
	if err != nil {
		return nil, internal("list answers", err)
	}
	byComment := map[uuid.UUID][]gen.Answer{}
	for _, a := range answers {
		byComment[a.CommentID] = append(byComment[a.CommentID], gen.Answer{Id: a.ID, Body: a.Body, CreatedAt: a.CreatedAt.UTC()})
	}
	items := make([]gen.Comment, 0, len(comments))
	for _, c := range comments {
		replies := byComment[c.ID]
		if replies == nil {
			replies = []gen.Answer{}
		}
		items = append(items, gen.Comment{
			Id: c.ID, WishId: c.WishID, Name: c.Name, Body: c.Body, CreatedAt: c.CreatedAt.UTC(), Answers: replies,
		})
	}
	return gen.ListComments200JSONResponse{Items: items, Truncated: truncated}, nil
}

// AnswerComment adds an answer of the owner to a comment on one of their lists.
func (s *Service) AnswerComment(ctx context.Context, req gen.AnswerCommentRequestObject) (gen.AnswerCommentResponseObject, error) {
	owner, err := ownerID(ctx)
	if err != nil {
		return nil, err
	}
	if req.Body == nil {
		return nil, problem.Invalid(problem.Field("body", gen.Required))
	}
	body := strings.TrimSpace(req.Body.Body)
	switch {
	case body == "":
		return nil, problem.Invalid(problem.Field("body", gen.Required))
	case utf8.RuneCountInString(body) > maxBodyRune:
		return nil, problem.Invalid(problem.Field("body", gen.TooLong))
	}
	id, err := token.NewID()
	if err != nil {
		return nil, problem.ErrInternal.WithCause(err)
	}
	n, err := s.q.CountAnswers(ctx, sqlcgen.CountAnswersParams{CommentID: req.CommentId, OwnerID: owner})
	if err != nil {
		return nil, internal("count answers", err)
	}
	if n >= maxAnswers {
		return nil, problem.ErrAnswerLimit
	}
	row, err := s.q.CreateAnswer(ctx, sqlcgen.CreateAnswerParams{ID: id, CommentID: req.CommentId, OwnerID: owner, Body: body, Now: s.now()})
	if db.IsNoRows(err) {
		// The comment is not there or is on a list of another owner: the same answer for both.
		return nil, problem.ErrNotFound
	}
	if err != nil {
		return nil, internal("create answer", err)
	}
	return gen.AnswerComment201JSONResponse(gen.Answer{Id: row.ID, Body: row.Body, CreatedAt: row.CreatedAt.UTC()}), nil
}

// DeleteComment deletes a comment on a list of the owner with its answers.
func (s *Service) DeleteComment(ctx context.Context, req gen.DeleteCommentRequestObject) (gen.DeleteCommentResponseObject, error) {
	owner, err := ownerID(ctx)
	if err != nil {
		return nil, err
	}
	n, err := s.q.DeleteComment(ctx, sqlcgen.DeleteCommentParams{ID: req.CommentId, OwnerID: owner})
	if err != nil {
		return nil, internal("delete comment", err)
	}
	if n == 0 {
		return nil, problem.ErrNotFound
	}
	return gen.DeleteComment204Response{}, nil
}
