// SPDX-License-Identifier: Apache-2.0

// Package owner implements the operations of a signed-in owner: lists and wishes.
//
// Nothing here may learn what guests took (ADR 0001 of the old repository). The package does not
// import package guest, calls no guest query of sqlcgen and names no table of what guests took.
// Tests in package blindness enforce all three.
package owner

import (
	"context"
	"fmt"
	"log/slog"
	"net/url"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	oapitypes "github.com/oapi-codegen/runtime/types"

	"github.com/ostendorf-cloud/wishlist/internal/api/gen"
	"github.com/ostendorf-cloud/wishlist/internal/auth"
	"github.com/ostendorf-cloud/wishlist/internal/db"
	"github.com/ostendorf-cloud/wishlist/internal/db/sqlcgen"
	"github.com/ostendorf-cloud/wishlist/internal/metrics"
	"github.com/ostendorf-cloud/wishlist/internal/picture"
	"github.com/ostendorf-cloud/wishlist/internal/problem"
	"github.com/ostendorf-cloud/wishlist/internal/token"
)

const (
	// maxLists and maxWishes bound what one answer holds.
	maxLists  = 500
	maxWishes = 1000

	shareTokenBytes = 24
	dateLayout      = "2006-01-02"
)

// Options configures a Service.
type Options struct {
	DB      *pgxpool.Pool
	Metrics *metrics.Domain
	// Pictures is the object store of the wish pictures. Nil turns pictures off.
	Pictures picture.Store
	// Previewer fetches the page of a shop link. Without one, a preview fails.
	Previewer Previewer
	// Account confirms the deletion of an account. *auth.Service is one.
	Account Account
	// Logger receives the cause of a failed preview and what an operation cannot report to the
	// caller, such as a failed delete of an object. It is slog.Default when nil.
	Logger *slog.Logger
	// Now is the clock. It is time.Now when nil.
	Now func() time.Time
}

// Service implements the owner operations of the API.
type Service struct {
	pool     *pgxpool.Pool
	q        *sqlcgen.Queries
	metrics  *metrics.Domain
	pictures picture.Store
	previews Previewer
	account  Account
	limiter  *auth.Limiter
	log      *slog.Logger
	now      func() time.Time
}

// New returns a Service.
func New(opts Options) *Service {
	now := opts.Now
	if now == nil {
		now = time.Now
	}
	logger := opts.Logger
	if logger == nil {
		logger = slog.Default()
	}
	return &Service{
		pool: opts.DB, q: sqlcgen.New(opts.DB), metrics: opts.Metrics, pictures: opts.Pictures, previews: opts.Previewer,
		account: opts.Account,
		limiter: auth.NewLimiter(previewLimit, previewWindow, opts.Now), log: logger, now: now,
	}
}

// ownerID is the owner of the session. The edge refuses a request without one before a handler runs.
func ownerID(ctx context.Context) (uuid.UUID, error) {
	s, ok := auth.SessionFrom(ctx)
	if !ok {
		return uuid.UUID{}, problem.ErrUnauthenticated
	}
	return s.OwnerID, nil
}

// GetMe returns the signed-in owner.
func (s *Service) GetMe(ctx context.Context, _ gen.GetMeRequestObject) (gen.GetMeResponseObject, error) {
	sess, ok := auth.SessionFrom(ctx)
	if !ok {
		return nil, problem.ErrUnauthenticated
	}
	return gen.GetMe200JSONResponse{Id: sess.OwnerID, Email: sess.Email, TotpEnabled: sess.TOTPEnabled, HasPassword: sess.HasPassword}, nil
}

func internal(what string, err error) error {
	return problem.ErrInternal.WithCause(fmt.Errorf("%s: %w", what, err))
}

// listRow is the columns every list query returns, so one function turns them into the API type.
type listRow struct {
	ID          uuid.UUID
	Title       string
	Occasion    string
	EventDate   *time.Time
	Greeting    string
	ShareToken  *string
	ReserveOpen bool
	Archived    bool
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

func toList(r listRow, wishCount int) gen.List {
	return gen.List{
		Id: r.ID, Title: r.Title, Occasion: r.Occasion, EventDate: toDate(r.EventDate), Greeting: r.Greeting,
		ShareToken: r.ShareToken, ReserveOpen: r.ReserveOpen, Archived: r.Archived, WishCount: wishCount,
		CreatedAt: r.CreatedAt.UTC(), UpdatedAt: r.UpdatedAt.UTC(),
	}
}

func toDate(t *time.Time) *oapitypes.Date {
	if t == nil {
		return nil
	}
	return &oapitypes.Date{Time: *t}
}

func fromDate(d *oapitypes.Date) *time.Time {
	if d == nil {
		return nil
	}
	t := time.Date(d.Year(), d.Month(), d.Day(), 0, 0, 0, 0, time.UTC)
	return &t
}

// ListLists returns the lists of the owner.
func (s *Service) ListLists(ctx context.Context, _ gen.ListListsRequestObject) (gen.ListListsResponseObject, error) {
	owner, err := ownerID(ctx)
	if err != nil {
		return nil, err
	}
	rows, err := s.q.ListLists(ctx, sqlcgen.ListListsParams{OwnerID: owner, MaxRows: maxLists})
	if err != nil {
		return nil, internal("list lists", err)
	}
	items := make([]gen.List, 0, len(rows))
	for _, r := range rows {
		items = append(items, toList(listRow{
			ID: r.ID, Title: r.Title, Occasion: r.Occasion, EventDate: r.EventDate, Greeting: r.Greeting,
			ShareToken: r.ShareToken, ReserveOpen: r.ReserveOpen, Archived: r.Archived,
			CreatedAt: r.CreatedAt, UpdatedAt: r.UpdatedAt,
		}, int(r.WishCount)))
	}
	return gen.ListLists200JSONResponse{Items: items}, nil
}

// CreateList creates a list.
func (s *Service) CreateList(ctx context.Context, req gen.CreateListRequestObject) (gen.CreateListResponseObject, error) {
	owner, err := ownerID(ctx)
	if err != nil {
		return nil, err
	}
	if req.Body == nil {
		return nil, problem.Invalid(problem.Field("body", gen.Required))
	}
	b := req.Body
	var fields []gen.FieldError
	title := checkText(&fields, "title", b.Title, 200, true)
	occasion := checkText(&fields, "occasion", deref(b.Occasion), 200, false)
	greeting := checkText(&fields, "greeting", deref(b.Greeting), 2000, false)
	if len(fields) > 0 {
		return nil, problem.Invalid(fields...)
	}
	id, err := token.NewID()
	if err != nil {
		return nil, problem.ErrInternal.WithCause(err)
	}
	row, err := s.q.CreateList(ctx, sqlcgen.CreateListParams{
		ID: id, OwnerID: owner, Title: title, Occasion: occasion, EventDate: fromDate(b.EventDate),
		Greeting: greeting, Now: s.now(),
	})
	if err != nil {
		return nil, internal("create list", err)
	}
	s.metrics.ListsCreated.Inc()
	return gen.CreateList201JSONResponse(toList(listRow(row), 0)), nil
}

// GetList returns a list with its wishes.
func (s *Service) GetList(ctx context.Context, req gen.GetListRequestObject) (gen.GetListResponseObject, error) {
	owner, err := ownerID(ctx)
	if err != nil {
		return nil, err
	}
	list, err := s.q.GetList(ctx, sqlcgen.GetListParams{ID: req.ListId, OwnerID: owner})
	if db.IsNoRows(err) {
		return nil, problem.ErrNotFound
	}
	if err != nil {
		return nil, internal("get list", err)
	}
	rows, err := s.q.ListWishes(ctx, sqlcgen.ListWishesParams{ListID: req.ListId, OwnerID: owner, MaxRows: maxWishes})
	if err != nil {
		return nil, internal("list wishes", err)
	}
	wishes := make([]gen.Wish, 0, len(rows))
	active := 0
	for _, w := range rows {
		wishes = append(wishes, s.toWish(wishRow(w)))
		if !w.Archived {
			active++
		}
	}
	return gen.GetList200JSONResponse{List: toList(listRow(list), active), Wishes: wishes}, nil
}

// UpdateList changes the fields of a list that the body names.
func (s *Service) UpdateList(ctx context.Context, req gen.UpdateListRequestObject) (gen.UpdateListResponseObject, error) {
	owner, err := ownerID(ctx)
	if err != nil {
		return nil, err
	}
	if req.Body == nil {
		return nil, problem.Invalid(problem.Field("body", gen.Required))
	}
	cur, err := s.q.GetList(ctx, sqlcgen.GetListParams{ID: req.ListId, OwnerID: owner})
	if db.IsNoRows(err) {
		return nil, problem.ErrNotFound
	}
	if err != nil {
		return nil, internal("get list", err)
	}
	b := req.Body
	p := sqlcgen.UpdateListParams{
		ID: req.ListId, OwnerID: owner, Title: cur.Title, Occasion: cur.Occasion, EventDate: cur.EventDate,
		Greeting: cur.Greeting, ReserveOpen: cur.ReserveOpen, Archived: cur.Archived, Now: s.now(),
	}
	var fields []gen.FieldError
	if b.Title != nil {
		p.Title = checkText(&fields, "title", *b.Title, 200, true)
	}
	if b.Occasion != nil {
		p.Occasion = checkText(&fields, "occasion", *b.Occasion, 200, false)
	}
	if b.Greeting != nil {
		p.Greeting = checkText(&fields, "greeting", *b.Greeting, 2000, false)
	}
	if b.EventDate != nil {
		if *b.EventDate == "" {
			p.EventDate = nil
		} else if d, err := time.Parse(dateLayout, *b.EventDate); err != nil {
			fields = append(fields, problem.Field("event_date", gen.InvalidFormat))
		} else {
			p.EventDate = &d
		}
	}
	if b.ReserveOpen != nil {
		p.ReserveOpen = *b.ReserveOpen
	}
	if b.Archived != nil {
		p.Archived = *b.Archived
	}
	if len(fields) > 0 {
		return nil, problem.Invalid(fields...)
	}
	row, err := s.q.UpdateList(ctx, p)
	if db.IsNoRows(err) {
		return nil, problem.ErrNotFound
	}
	if err != nil {
		return nil, internal("update list", err)
	}
	return gen.UpdateList200JSONResponse(toList(listRow(row), 0)), nil
}

// DeleteList deletes a list with its wishes and, after the commit, their pictures.
func (s *Service) DeleteList(ctx context.Context, req gen.DeleteListRequestObject) (gen.DeleteListResponseObject, error) {
	owner, err := ownerID(ctx)
	if err != nil {
		return nil, err
	}
	var keys []string
	var n int64
	err = db.InTx(ctx, s.pool, func(q *sqlcgen.Queries) error {
		// The keys are read first: the delete cascades to the wishes and takes them along.
		var err error
		keys, err = q.ListImageKeysOfList(ctx, sqlcgen.ListImageKeysOfListParams{ListID: req.ListId, OwnerID: owner})
		if err != nil {
			return internal("list the pictures of the list", err)
		}
		n, err = q.DeleteList(ctx, sqlcgen.DeleteListParams{ID: req.ListId, OwnerID: owner})
		if err != nil {
			return internal("delete list", err)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	if n == 0 {
		return nil, problem.ErrNotFound
	}
	s.deleteObjects(ctx, keys...)
	return gen.DeleteList204Response{}, nil
}

// ShareList gives a list a new share token.
func (s *Service) ShareList(ctx context.Context, req gen.ShareListRequestObject) (gen.ShareListResponseObject, error) {
	owner, err := ownerID(ctx)
	if err != nil {
		return nil, err
	}
	tok, err := token.Random(shareTokenBytes)
	if err != nil {
		return nil, problem.ErrInternal.WithCause(err)
	}
	row, err := s.q.SetShareToken(ctx, sqlcgen.SetShareTokenParams{
		ID: req.ListId, OwnerID: owner, ShareToken: &tok, Now: s.now(),
	})
	if db.IsNoRows(err) {
		return nil, problem.ErrNotFound
	}
	if err != nil {
		return nil, internal("set share token", err)
	}
	s.metrics.ShareTokensSet.Inc()
	return gen.ShareList200JSONResponse(toList(listRow(row), 0)), nil
}

// UnshareList turns the share link of a list off.
func (s *Service) UnshareList(ctx context.Context, req gen.UnshareListRequestObject) (gen.UnshareListResponseObject, error) {
	owner, err := ownerID(ctx)
	if err != nil {
		return nil, err
	}
	row, err := s.q.SetShareToken(ctx, sqlcgen.SetShareTokenParams{
		ID: req.ListId, OwnerID: owner, ShareToken: nil, Now: s.now(),
	})
	if db.IsNoRows(err) {
		return nil, problem.ErrNotFound
	}
	if err != nil {
		return nil, internal("clear share token", err)
	}
	return gen.UnshareList200JSONResponse(toList(listRow(row), 0)), nil
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

// checkText trims a text and records a field error when it is empty but required or too long.
func checkText(fields *[]gen.FieldError, name, value string, maxRunes int, required bool) string {
	value = strings.TrimSpace(value)
	switch {
	case value == "" && required:
		*fields = append(*fields, problem.Field(name, gen.Required))
	case utf8.RuneCountInString(value) > maxRunes:
		*fields = append(*fields, problem.Field(name, gen.TooLong))
	}
	return value
}

// checkLink accepts an empty link or an http or https address. Anything else, such as javascript:
// or data:, never reaches a guest who clicks it.
func checkLink(fields *[]gen.FieldError, value string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return ""
	}
	if utf8.RuneCountInString(value) > 2000 {
		*fields = append(*fields, problem.Field("url", gen.TooLong))
		return value
	}
	u, err := url.Parse(value)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		*fields = append(*fields, problem.Field("url", gen.InvalidFormat))
	}
	return value
}
