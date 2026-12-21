// SPDX-License-Identifier: Apache-2.0

package guest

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
	maxBodyRune = 1000
	// maxMyComments caps the comments of one guest key on one wish. It bounds one key. The limiter
	// of the guest writes bounds how fast new keys can write.
	maxMyComments = 50
	// maxWishComments caps all comments on one wish, so many guest keys together cannot grow the
	// table without a bound.
	maxWishComments = 200
	// maxAnswers is the cap on the answers to one comment, which the owner side enforces.
	maxAnswers = 50
	// maxListComments and maxListAnswers bound what one answer for a whole list holds.
	maxListComments = 5000
	maxListAnswers  = 20000
)

// thread is the comments of the viewer and the answers to them, ready to attach to wishes.
type thread struct {
	byWish map[uuid.UUID][]gen.SharedComment
}

func newThread(comments []commentRow, answers []answerRow) thread {
	byComment := map[uuid.UUID][]gen.Answer{}
	for _, a := range answers {
		byComment[a.CommentID] = append(byComment[a.CommentID], gen.Answer{Id: a.ID, Body: a.Body, CreatedAt: a.CreatedAt.UTC()})
	}
	t := thread{byWish: map[uuid.UUID][]gen.SharedComment{}}
	for _, c := range comments {
		replies := byComment[c.ID]
		if replies == nil {
			replies = []gen.Answer{}
		}
		t.byWish[c.WishID] = append(t.byWish[c.WishID], gen.SharedComment{
			Id: c.ID, Name: c.Name, Body: c.Body, CreatedAt: c.CreatedAt.UTC(), Answers: replies,
		})
	}
	return t
}

// forWish returns the comments on one wish. It is never nil, so the JSON holds an empty list.
func (t thread) forWish(id uuid.UUID) []gen.SharedComment {
	if c := t.byWish[id]; c != nil {
		return c
	}
	return []gen.SharedComment{}
}

// CommentWish adds a comment of the guest on a wish. It works on a list that is closed for
// reservations.
func (s *Service) CommentWish(ctx context.Context, req gen.CommentWishRequestObject) (gen.CommentWishResponseObject, error) {
	if err := s.limit(ctx, req.Token); err != nil {
		return nil, err
	}
	body, name, err := validateComment(req.Body)
	if err != nil {
		return nil, err
	}
	guestKey, err := s.identity(ctx, true)
	if err != nil {
		return nil, err
	}
	id, err := token.NewID()
	if err != nil {
		return nil, problem.ErrInternal.WithCause(err)
	}
	err = db.InTx(ctx, s.pool, func(q *sqlcgen.Queries) error {
		// The lock makes two comments on one wish at the same moment wait for each other, so both caps hold.
		if _, err := q.LockSharedWish(ctx, sqlcgen.LockSharedWishParams{WishID: req.WishId, ShareToken: ptr(req.Token)}); db.IsNoRows(err) {
			return problem.ErrNotFound
		} else if err != nil {
			return internal("lock wish", err)
		}
		n, err := q.CountMyComments(ctx, sqlcgen.CountMyCommentsParams{WishID: req.WishId, GuestKeyHash: guestKey})
		if err != nil {
			return internal("count comments", err)
		}
		if n >= maxMyComments {
			return problem.ErrCommentLimit
		}
		total, err := q.CountWishComments(ctx, req.WishId)
		if err != nil {
			return internal("count wish comments", err)
		}
		if total >= maxWishComments {
			return problem.ErrCommentLimit
		}
		if _, err := q.CreateComment(ctx, sqlcgen.CreateCommentParams{
			ID: id, WishID: req.WishId, GuestKeyHash: guestKey, Name: name, Body: body, Now: s.now(),
		}); err != nil {
			return internal("create comment", err)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	view, err := s.view(ctx, req.Token, req.WishId, guestKey)
	if err != nil {
		return nil, err
	}
	return gen.CommentWish201JSONResponse(view), nil
}

// DeleteMyComment deletes a comment of the guest with its answers. The comment of another guest is
// not found.
func (s *Service) DeleteMyComment(ctx context.Context, req gen.DeleteMyCommentRequestObject) (gen.DeleteMyCommentResponseObject, error) {
	if err := s.limit(ctx, req.Token); err != nil {
		return nil, err
	}
	guestKey, err := s.identity(ctx, false)
	if err != nil {
		return nil, err
	}
	if _, err := s.q.SharedWishInList(ctx, sqlcgen.SharedWishInListParams{WishID: req.WishId, ShareToken: ptr(req.Token)}); db.IsNoRows(err) {
		return nil, problem.ErrNotFound
	} else if err != nil {
		return nil, internal("find wish", err)
	}
	n, err := s.q.DeleteMyComment(ctx, sqlcgen.DeleteMyCommentParams{ID: req.CommentId, WishID: req.WishId, GuestKeyHash: guestKey})
	if err != nil {
		return nil, internal("delete the comment", err)
	}
	if n == 0 {
		return nil, problem.ErrNotFound
	}
	view, err := s.view(ctx, req.Token, req.WishId, guestKey)
	if err != nil {
		return nil, err
	}
	return gen.DeleteMyComment200JSONResponse(view), nil
}

type (
	commentRow = sqlcgen.ListMyCommentsRow
	answerRow  = sqlcgen.ListMyAnswersRow
)

// listThread loads the comments of the viewer on a list. A visitor without a key has none.
func (s *Service) listThread(ctx context.Context, listID uuid.UUID, guestKey []byte) (thread, error) {
	comments, err := s.q.ListMyComments(ctx, sqlcgen.ListMyCommentsParams{ListID: listID, GuestKeyHash: guestKey, MaxRows: maxListComments})
	if err != nil {
		return thread{}, internal("list comments", err)
	}
	answers, err := s.q.ListMyAnswers(ctx, sqlcgen.ListMyAnswersParams{ListID: listID, GuestKeyHash: guestKey, MaxRows: maxListAnswers})
	if err != nil {
		return thread{}, internal("list answers", err)
	}
	return newThread(comments, answers), nil
}

// wishThread loads the comments of the viewer on one wish.
func (s *Service) wishThread(ctx context.Context, wishID uuid.UUID, guestKey []byte) ([]gen.SharedComment, error) {
	comments, err := s.q.ListMyWishComments(ctx, sqlcgen.ListMyWishCommentsParams{WishID: wishID, GuestKeyHash: guestKey, MaxRows: maxMyComments})
	if err != nil {
		return nil, internal("list comments", err)
	}
	answers, err := s.q.ListMyWishAnswers(ctx, sqlcgen.ListMyWishAnswersParams{WishID: wishID, GuestKeyHash: guestKey, MaxRows: maxMyComments * maxAnswers})
	if err != nil {
		return nil, internal("list answers", err)
	}
	rows := make([]commentRow, 0, len(comments))
	for _, c := range comments {
		rows = append(rows, commentRow(c))
	}
	replies := make([]answerRow, 0, len(answers))
	for _, a := range answers {
		replies = append(replies, answerRow(a))
	}
	return newThread(rows, replies).forWish(wishID), nil
}

func validateComment(body *gen.CommentWishJSONRequestBody) (text, name string, err error) {
	if body == nil {
		return "", "", problem.Invalid(problem.Field("body", gen.Required))
	}
	var fields []gen.FieldError
	text = strings.TrimSpace(body.Body)
	switch {
	case text == "":
		fields = append(fields, problem.Field("body", gen.Required))
	case utf8.RuneCountInString(text) > maxBodyRune:
		fields = append(fields, problem.Field("body", gen.TooLong))
	}
	if body.Name != nil {
		name = strings.TrimSpace(*body.Name)
		if utf8.RuneCountInString(name) > maxNameRune {
			fields = append(fields, problem.Field("name", gen.TooLong))
		}
	}
	if len(fields) > 0 {
		return "", "", problem.Invalid(fields...)
	}
	return text, name, nil
}
