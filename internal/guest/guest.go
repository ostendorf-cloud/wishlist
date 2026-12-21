// SPDX-License-Identifier: Apache-2.0

// Package guest implements the operations of a guest who opened a share link: look at the list,
// reserve or release wishes, pledge money for them or withdraw a pledge, and comment on them. A guest
// has no account. Their identity is a random key in a cookie of their own, and the database only ever
// sees its SHA-256 hash.
//
// This is the one package that reads or writes what guests took or pledged. Package owner must not
// import it.
package guest

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ostendorf-cloud/wishlist/internal/api/gen"
	"github.com/ostendorf-cloud/wishlist/internal/auth"
	"github.com/ostendorf-cloud/wishlist/internal/db"
	"github.com/ostendorf-cloud/wishlist/internal/db/sqlcgen"
	"github.com/ostendorf-cloud/wishlist/internal/metrics"
	"github.com/ostendorf-cloud/wishlist/internal/picture"
	"github.com/ostendorf-cloud/wishlist/internal/problem"
	"github.com/ostendorf-cloud/wishlist/internal/reqctx"
	"github.com/ostendorf-cloud/wishlist/internal/token"
)

const (
	keyBytes    = 32
	maxWishes   = 1000
	maxNameRune = 60
)

// Options configures a Service.
type Options struct {
	DB      *pgxpool.Pool
	Cookies auth.Cookies
	Metrics *metrics.Domain
	// Limiter counts the writes of the guests. Nil means no limit.
	Limiter *auth.Limiter
	// ClientIPHeader names the header that holds the client address behind a proxy. See auth.ClientKey.
	ClientIPHeader string
	// Pictures is the object store of the wish pictures. Nil turns pictures off.
	Pictures picture.Store
	// Logger receives what an operation cannot report to the caller. It discards when nil.
	Logger *slog.Logger
	// Now is the clock. It is time.Now when nil.
	Now func() time.Time
}

// Service implements the guest operations of the API.
type Service struct {
	pool    *pgxpool.Pool
	q       *sqlcgen.Queries
	cookies auth.Cookies
	metrics *metrics.Domain
	// pictures is nil while pictures are off.
	pictures picture.Store
	logger   *slog.Logger
	// limiter counts the writes of the guests. Nil means no limit.
	limiter *auth.Limiter
	// clientIPHeader is the header of the client address for the limiter.
	clientIPHeader string
	now            func() time.Time
}

// New returns a Service.
func New(opts Options) *Service {
	now := opts.Now
	if now == nil {
		now = time.Now
	}
	logger := opts.Logger
	if logger == nil {
		logger = slog.New(slog.DiscardHandler)
	}
	return &Service{
		pool: opts.DB, q: sqlcgen.New(opts.DB), cookies: opts.Cookies, metrics: opts.Metrics,
		pictures: opts.Pictures, logger: logger,
		limiter: opts.Limiter, clientIPHeader: opts.ClientIPHeader, now: now,
	}
}

// limit counts a write of the guest against the budget of their address on this list.
func (s *Service) limit(ctx context.Context, shareToken string) error {
	if s.limiter == nil {
		return nil
	}
	if ok, wait := s.limiter.Allow(limitKey(reqctx.Request(ctx), s.clientIPHeader, shareToken)); !ok {
		return problem.RateLimited(wait)
	}
	return nil
}

// limitKey is the key of the limiter: the client address and a digest of the share token. The token
// comes from the path and may be any length, so only a digest of fixed size is kept in memory.
func limitKey(r *http.Request, clientIPHeader, shareToken string) string {
	sum := sha256.Sum256([]byte(shareToken))
	return auth.ClientKey(r, clientIPHeader) + "|" + hex.EncodeToString(sum[:])
}

// identity returns the hash of the key of the guest. When the request has no valid key and mint is
// set, it makes one and sets the cookie. Without a key and without mint it returns the hash of
// nothing, which no row holds.
func (s *Service) identity(ctx context.Context, mint bool) ([]byte, error) {
	r, w := reqctx.Request(ctx), reqctx.Writer(ctx)
	if c, err := r.Cookie(s.cookies.GuestName()); err == nil && token.Valid(c.Value, keyBytes) {
		return token.Hash(c.Value), nil
	}
	if !mint {
		return token.Hash(""), nil
	}
	key, err := token.Random(keyBytes)
	if err != nil {
		return nil, problem.ErrInternal.WithCause(err)
	}
	s.cookies.SetGuest(w, key)
	return token.Hash(key), nil
}

func ptr[T any](v T) *T { return &v }

func internal(what string, err error) error {
	return problem.ErrInternal.WithCause(fmt.Errorf("%s: %w", what, err))
}

// wishRow is the columns of a wish as a guest sees it.
type wishRow struct {
	ID           uuid.UUID
	Title        string
	Description  string
	Url          string //nolint:revive // The name of the generated row, which this type converts from.
	Shop         string
	PriceCents   *int64
	Currency     string
	Priority     int16
	Quantity     int32
	ImageID      *uuid.UUID
	ImageKey     string
	Taken        int32
	MineQuantity int32
	MineState    string
	MineName     string
}

// toSharedWish turns a row into the API type. HasPicture comes from the wish alone.
func (s *Service) toSharedWish(r wishRow, pledges []gen.SharedPledge) gen.SharedWish {
	w := gen.SharedWish{
		Id: r.ID, Title: r.Title, Description: r.Description, Url: r.Url, Shop: r.Shop, PriceCents: r.PriceCents,
		Currency: r.Currency, Priority: int(r.Priority), Quantity: int(r.Quantity), ImageId: r.ImageID,
		Available: max(int(r.Quantity)-int(r.Taken), 0), HasPicture: r.ImageKey != "" && s.pictures != nil,
		Pledges: pledges, Comments: []gen.SharedComment{},
	}
	for _, p := range pledges {
		w.PledgedCents += p.AmountCents
	}
	if r.MineQuantity > 0 {
		w.Mine = &gen.SharedMine{Quantity: int(r.MineQuantity), State: gen.ReservationState(r.MineState), Name: r.MineName}
	}
	return w
}

// GetSharedList returns the shared list with what is available, and the reservations of the viewer.
func (s *Service) GetSharedList(ctx context.Context, req gen.GetSharedListRequestObject) (gen.GetSharedListResponseObject, error) {
	list, err := s.q.GetSharedList(ctx, ptr(req.Token))
	if db.IsNoRows(err) {
		return nil, problem.ErrNotFound
	}
	if err != nil {
		return nil, internal("get shared list", err)
	}
	guestKey, err := s.identity(ctx, true)
	if err != nil {
		return nil, err
	}
	rows, err := s.q.ListSharedWishes(ctx, sqlcgen.ListSharedWishesParams{
		ListID: list.ID, GuestKeyHash: guestKey, MaxRows: maxWishes,
	})
	if err != nil {
		return nil, internal("list shared wishes", err)
	}
	pledgeRows, err := s.q.ListSharedPledges(ctx, sqlcgen.ListSharedPledgesParams{ListID: list.ID, GuestKeyHash: guestKey})
	if err != nil {
		return nil, internal("list shared pledges", err)
	}
	pledges := map[uuid.UUID][]gen.SharedPledge{}
	for _, p := range pledgeRows {
		pledges[p.WishID] = append(pledges[p.WishID], toSharedPledge(p.GuestName, p.AmountCents, p.Mine))
	}
	comments, err := s.listThread(ctx, list.ID, guestKey)
	if err != nil {
		return nil, err
	}
	wishes := make([]gen.SharedWish, 0, len(rows))
	for _, r := range rows {
		w := s.toSharedWish(wishRow(r), pledgesOrEmpty(pledges[r.ID]))
		w.Comments = comments.forWish(r.ID)
		wishes = append(wishes, w)
	}
	out := gen.SharedList{
		Title: list.Title, Occasion: list.Occasion, Greeting: list.Greeting, ReserveOpen: list.ReserveOpen, Wishes: wishes,
	}
	if list.EventDate != nil {
		out.EventDate = toDate(*list.EventDate)
	}
	return gen.GetSharedList200JSONResponse(out), nil
}

// ReserveWish takes pieces of a wish for the guest. A second call changes the first reservation.
func (s *Service) ReserveWish(ctx context.Context, req gen.ReserveWishRequestObject) (gen.ReserveWishResponseObject, error) {
	if err := s.limit(ctx, req.Token); err != nil {
		return nil, err
	}
	quantity, state, name, err := validate(req.Body)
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
	var existed bool
	err = db.InTx(ctx, s.pool, func(q *sqlcgen.Queries) error {
		// The lock makes two guests who take the last piece at once wait for each other.
		wish, err := q.LockSharedWish(ctx, sqlcgen.LockSharedWishParams{WishID: req.WishId, ShareToken: ptr(req.Token)})
		if db.IsNoRows(err) {
			return problem.ErrNotFound
		}
		if err != nil {
			return internal("lock wish", err)
		}
		if !wish.ReserveOpen {
			return problem.ErrListClosed
		}
		// The wish row is locked, so a pledge cannot arrive between this look and the write.
		pledged, err := q.HasPledges(ctx, req.WishId)
		if err != nil {
			return internal("look for pledges", err)
		}
		if pledged {
			return problem.ErrHasPledge
		}
		others, err := q.CountTakenByOthers(ctx, sqlcgen.CountTakenByOthersParams{WishID: req.WishId, GuestKeyHash: guestKey})
		if err != nil {
			return internal("count taken", err)
		}
		if int(others)+quantity > int(wish.Quantity) {
			return problem.ErrNotAvailable
		}
		existed, err = q.HasReservation(ctx, sqlcgen.HasReservationParams{WishID: req.WishId, GuestKeyHash: guestKey})
		if err != nil {
			return internal("look for the reservation", err)
		}
		_, err = q.UpsertReservation(ctx, sqlcgen.UpsertReservationParams{
			ID: id, WishID: req.WishId, GuestKeyHash: guestKey, GuestName: name, Quantity: int32(quantity), //nolint:gosec // Checked by validate.
			State: state, Now: s.now(),
		})
		if err != nil {
			return internal("save the reservation", err)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	if !existed {
		s.metrics.WishesReserved.Inc()
	}
	view, err := s.view(ctx, req.Token, req.WishId, guestKey)
	if err != nil {
		return nil, err
	}
	return gen.ReserveWish200JSONResponse(view), nil
}

// ReleaseWish gives back the reservation of the guest. It never touches the reservation of another guest.
func (s *Service) ReleaseWish(ctx context.Context, req gen.ReleaseWishRequestObject) (gen.ReleaseWishResponseObject, error) {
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
	n, err := s.q.DeleteReservation(ctx, sqlcgen.DeleteReservationParams{WishID: req.WishId, GuestKeyHash: guestKey})
	if err != nil {
		return nil, internal("delete the reservation", err)
	}
	if n == 0 {
		return nil, problem.ErrNotFound
	}
	view, err := s.view(ctx, req.Token, req.WishId, guestKey)
	if err != nil {
		return nil, err
	}
	return gen.ReleaseWish200JSONResponse(view), nil
}

func (s *Service) view(ctx context.Context, shareToken string, wishID uuid.UUID, guestKey []byte) (gen.SharedWish, error) {
	row, err := s.q.GetSharedWish(ctx, sqlcgen.GetSharedWishParams{WishID: wishID, ShareToken: &shareToken, GuestKeyHash: guestKey})
	if db.IsNoRows(err) {
		return gen.SharedWish{}, problem.ErrNotFound
	}
	if err != nil {
		return gen.SharedWish{}, internal("get shared wish", err)
	}
	pledges, err := s.q.ListPledgesOfWish(ctx, sqlcgen.ListPledgesOfWishParams{WishID: wishID, GuestKeyHash: guestKey})
	if err != nil {
		return gen.SharedWish{}, internal("list pledges of the wish", err)
	}
	shared := make([]gen.SharedPledge, 0, len(pledges))
	for _, p := range pledges {
		shared = append(shared, toSharedPledge(p.GuestName, p.AmountCents, p.Mine))
	}
	out := s.toSharedWish(wishRow(row), shared)
	if out.Comments, err = s.wishThread(ctx, wishID, guestKey); err != nil {
		return gen.SharedWish{}, err
	}
	return out, nil
}

func validate(body *gen.ReserveWishJSONRequestBody) (quantity int, state, name string, err error) {
	quantity, state = 1, string(gen.Reserved)
	if body == nil {
		return quantity, state, "", nil
	}
	var fields []gen.FieldError
	if body.Quantity != nil {
		quantity = *body.Quantity
		if quantity < 1 || quantity > 999 {
			fields = append(fields, problem.Field("quantity", gen.OutOfRange))
		}
	}
	if body.State != nil {
		state = string(*body.State)
		if !body.State.Valid() {
			fields = append(fields, problem.Field("state", gen.InvalidFormat))
		}
	}
	if body.Name != nil {
		name = strings.TrimSpace(*body.Name)
		if utf8.RuneCountInString(name) > maxNameRune {
			fields = append(fields, problem.Field("name", gen.TooLong))
		}
	}
	if len(fields) > 0 {
		return 0, "", "", problem.Invalid(fields...)
	}
	return quantity, state, name, nil
}
