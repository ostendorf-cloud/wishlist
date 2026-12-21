// SPDX-License-Identifier: Apache-2.0

package mcp

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
	oapitypes "github.com/oapi-codegen/runtime/types"

	"github.com/ostendorf-cloud/wishlist/internal/api/gen"
	"github.com/ostendorf-cloud/wishlist/internal/problem"
)

const dateLayout = "2006-01-02"

// ListView is a list as a tool returns it. It is the owner shape of a list, without its share token:
// an agent has no use for the link, and a link in a transcript is a link that leaks.
type ListView struct {
	ID        string  `json:"id" jsonschema:"The ID of the list."`
	Title     string  `json:"title"`
	Occasion  string  `json:"occasion"`
	EventDate *string `json:"event_date" jsonschema:"The date of the event as YYYY-MM-DD, or null."`
	Greeting  string  `json:"greeting"`
	Archived  bool    `json:"archived"`
	WishCount int     `json:"wish_count" jsonschema:"The number of wishes that are not archived."`
	CreatedAt string  `json:"created_at"`
	UpdatedAt string  `json:"updated_at"`
}

// WishView is a wish as a tool returns it: the owner shape of a wish.
type WishView struct {
	ID          string `json:"id" jsonschema:"The ID of the wish."`
	ListID      string `json:"list_id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	URL         string `json:"url"`
	Shop        string `json:"shop"`
	PriceCents  *int64 `json:"price_cents" jsonschema:"The price in the smallest unit of the currency, or null."`
	Currency    string `json:"currency"`
	Priority    int    `json:"priority" jsonschema:"0 is low, 1 is normal, 2 is high."`
	Quantity    int    `json:"quantity"`
	Position    int    `json:"position"`
	Archived    bool   `json:"archived"`
	CreatedAt   string `json:"created_at"`
	UpdatedAt   string `json:"updated_at"`
}

// ListsOutput is the result of list_lists.
type ListsOutput struct {
	Lists []ListView `json:"lists"`
}

// ListDetailOutput is the result of get_list.
type ListDetailOutput struct {
	List   ListView   `json:"list"`
	Wishes []WishView `json:"wishes"`
}

// DeletedOutput is the result of delete_wish.
type DeletedOutput struct {
	Deleted bool `json:"deleted"`
}

// The inputs of the tools. A name that holds a pointer is optional.
type (
	noInput   struct{}
	listInput struct {
		ListID string `json:"list_id" jsonschema:"The ID of the list."`
	}
	wishInput struct {
		WishID string `json:"wish_id" jsonschema:"The ID of the wish."`
	}
	createListInput struct {
		Title     string  `json:"title" jsonschema:"At most 200 characters."`
		Occasion  *string `json:"occasion,omitempty"`
		EventDate *string `json:"event_date,omitempty" jsonschema:"A date as YYYY-MM-DD."`
		Greeting  *string `json:"greeting,omitempty"`
	}
	updateListInput struct {
		ListID    string  `json:"list_id" jsonschema:"The ID of the list."`
		Title     *string `json:"title,omitempty"`
		Occasion  *string `json:"occasion,omitempty"`
		EventDate *string `json:"event_date,omitempty" jsonschema:"A date as YYYY-MM-DD, or an empty text to clear it."`
		Greeting  *string `json:"greeting,omitempty"`
	}
	createWishInput struct {
		ListID      string  `json:"list_id" jsonschema:"The ID of the list that gets the wish."`
		Title       string  `json:"title" jsonschema:"At most 200 characters."`
		Description *string `json:"description,omitempty"`
		URL         *string `json:"url,omitempty" jsonschema:"An http or https address of the wish."`
		Shop        *string `json:"shop,omitempty"`
		PriceCents  *int64  `json:"price_cents,omitempty" jsonschema:"The price in the smallest unit of the currency."`
		Currency    *string `json:"currency,omitempty" jsonschema:"A code of three capital letters. The default is EUR."`
		Priority    *int    `json:"priority,omitempty" jsonschema:"0 is low, 1 is normal, 2 is high. The default is 1."`
		Quantity    *int    `json:"quantity,omitempty" jsonschema:"How many pieces, from 1 to 999. The default is 1."`
	}
	updateWishInput struct {
		WishID      string  `json:"wish_id" jsonschema:"The ID of the wish."`
		Title       *string `json:"title,omitempty"`
		Description *string `json:"description,omitempty"`
		URL         *string `json:"url,omitempty"`
		Shop        *string `json:"shop,omitempty"`
		PriceCents  *int64  `json:"price_cents,omitempty"`
		ClearPrice  *bool   `json:"clear_price,omitempty" jsonschema:"True removes the price."`
		Currency    *string `json:"currency,omitempty"`
		Priority    *int    `json:"priority,omitempty"`
		Quantity    *int    `json:"quantity,omitempty"`
	}
)

// add registers a tool. run does the work for the owner of the token. A tool that writes is refused
// for a token of the scope read before run starts.
func add[In, Out any](s *Server, name, description string, write bool, run func(ctx context.Context, in In) (Out, error)) {
	if write {
		s.writeTools[name] = true
	}
	tool := &sdk.Tool{Name: name, Description: description, Annotations: &sdk.ToolAnnotations{ReadOnlyHint: !write}}
	sdk.AddTool(s.sdk, tool, func(ctx context.Context, _ *sdk.CallToolRequest, in In) (*sdk.CallToolResult, Out, error) {
		var zero Out
		ti, ok := tokenFrom(ctx)
		if !ok {
			return nil, zero, errors.New("no API token")
		}
		if write && !ti.CanWrite() {
			s.refuse(ctx, name, reasonScope)
			return nil, zero, errors.New("this token has the scope read, so it cannot change anything: create a token with the scope write")
		}
		out, err := run(ctx, in)
		if err != nil {
			return nil, zero, s.toolError(ctx, name, err)
		}
		return nil, out, nil
	})
}

// toolError turns an error of the owner service into the text a client reads, and audits a refusal.
// The text holds the fixed title and the names of the fields, never a value that came with the call.
func (s *Server) toolError(ctx context.Context, tool string, err error) error {
	var p *problem.Error
	if !errors.As(err, &p) {
		s.opts.Logger.ErrorContext(ctx, "mcp tool failed", "tool", tool, "error", err)
		return errors.New("the server failed to handle the call")
	}
	if reason := reasonOf(err); reason != "" {
		s.refuse(ctx, tool, reason)
	} else {
		s.opts.Logger.ErrorContext(ctx, "mcp tool failed", "tool", tool, "error", err)
	}
	var b strings.Builder
	b.WriteString(p.Title)
	for _, f := range p.Fields {
		fmt.Fprintf(&b, "; %s: %s", f.Field, f.Code)
	}
	if p.Detail != "" {
		b.WriteString("; " + p.Detail)
	}
	return errors.New(b.String())
}

func (s *Server) registerTools() {
	svc := s.opts.Owner
	add(s, "list_lists", "List the wish lists of the owner, the newest first.", false,
		func(ctx context.Context, _ noInput) (ListsOutput, error) {
			res, err := svc.ListLists(ctx, gen.ListListsRequestObject{})
			if err != nil {
				return ListsOutput{}, err
			}
			page, ok := res.(gen.ListLists200JSONResponse)
			if !ok {
				return ListsOutput{}, problem.ErrInternal
			}
			out := ListsOutput{Lists: make([]ListView, 0, len(page.Items))}
			for _, l := range page.Items {
				out.Lists = append(out.Lists, listView(l))
			}
			return out, nil
		})

	add(s, "get_list", "Get one list of the owner with all its wishes.", false,
		func(ctx context.Context, in listInput) (ListDetailOutput, error) {
			id, err := parseID("list_id", in.ListID)
			if err != nil {
				return ListDetailOutput{}, err
			}
			res, err := svc.GetList(ctx, gen.GetListRequestObject{ListId: id})
			if err != nil {
				return ListDetailOutput{}, err
			}
			detail, ok := res.(gen.GetList200JSONResponse)
			if !ok {
				return ListDetailOutput{}, problem.ErrInternal
			}
			out := ListDetailOutput{List: listView(detail.List), Wishes: make([]WishView, 0, len(detail.Wishes))}
			for _, w := range detail.Wishes {
				out.Wishes = append(out.Wishes, wishView(w))
			}
			return out, nil
		})

	add(s, "create_list", "Create a wish list. It is not shared with anybody.", true,
		func(ctx context.Context, in createListInput) (ListView, error) {
			body := gen.ListCreate{Title: in.Title, Occasion: in.Occasion, Greeting: in.Greeting}
			if in.EventDate != nil {
				d, err := time.Parse(dateLayout, *in.EventDate)
				if err != nil {
					return ListView{}, problem.Invalid(problem.Field("event_date", gen.InvalidFormat))
				}
				body.EventDate = &oapitypes.Date{Time: d}
			}
			res, err := svc.CreateList(ctx, gen.CreateListRequestObject{Body: &body})
			if err != nil {
				return ListView{}, err
			}
			created, ok := res.(gen.CreateList201JSONResponse)
			if !ok {
				return ListView{}, problem.ErrInternal
			}
			return listView(gen.List(created)), nil
		})

	add(s, "update_list", "Change the title, the occasion, the date or the greeting of a list. A field that is left out stays as it is.", true,
		func(ctx context.Context, in updateListInput) (ListView, error) {
			id, err := parseID("list_id", in.ListID)
			if err != nil {
				return ListView{}, err
			}
			body := gen.ListUpdate{Title: in.Title, Occasion: in.Occasion, EventDate: in.EventDate, Greeting: in.Greeting}
			res, err := svc.UpdateList(ctx, gen.UpdateListRequestObject{ListId: id, Body: &body})
			if err != nil {
				return ListView{}, err
			}
			updated, ok := res.(gen.UpdateList200JSONResponse)
			if !ok {
				return ListView{}, problem.ErrInternal
			}
			return listView(gen.List(updated)), nil
		})

	add(s, "create_wish", "Add a wish to the end of a list.", true,
		func(ctx context.Context, in createWishInput) (WishView, error) {
			id, err := parseID("list_id", in.ListID)
			if err != nil {
				return WishView{}, err
			}
			body := gen.WishCreate{
				Title: in.Title, Description: in.Description, Url: in.URL, Shop: in.Shop, PriceCents: in.PriceCents,
				Currency: in.Currency, Priority: in.Priority, Quantity: in.Quantity,
			}
			res, err := svc.CreateWish(ctx, gen.CreateWishRequestObject{ListId: id, Body: &body})
			if err != nil {
				return WishView{}, err
			}
			created, ok := res.(gen.CreateWish201JSONResponse)
			if !ok {
				return WishView{}, problem.ErrInternal
			}
			return wishView(gen.Wish(created)), nil
		})

	add(s, "update_wish", "Change a wish. A field that is left out stays as it is.", true,
		func(ctx context.Context, in updateWishInput) (WishView, error) {
			id, err := parseID("wish_id", in.WishID)
			if err != nil {
				return WishView{}, err
			}
			body := gen.WishUpdate{
				Title: in.Title, Description: in.Description, Url: in.URL, Shop: in.Shop, PriceCents: in.PriceCents,
				ClearPrice: in.ClearPrice, Currency: in.Currency, Priority: in.Priority, Quantity: in.Quantity,
			}
			res, err := svc.UpdateWish(ctx, gen.UpdateWishRequestObject{WishId: id, Body: &body})
			if err != nil {
				return WishView{}, err
			}
			updated, ok := res.(gen.UpdateWish200JSONResponse)
			if !ok {
				return WishView{}, problem.ErrInternal
			}
			return wishView(gen.Wish(updated)), nil
		})

	add(s, "delete_wish", "Delete a wish for good.", true,
		func(ctx context.Context, in wishInput) (DeletedOutput, error) {
			id, err := parseID("wish_id", in.WishID)
			if err != nil {
				return DeletedOutput{}, err
			}
			if _, err := svc.DeleteWish(ctx, gen.DeleteWishRequestObject{WishId: id}); err != nil {
				return DeletedOutput{}, err
			}
			return DeletedOutput{Deleted: true}, nil
		})
}

func parseID(field, value string) (uuid.UUID, error) {
	id, err := uuid.Parse(value)
	if err != nil {
		return uuid.UUID{}, problem.Invalid(problem.Field(field, gen.InvalidFormat))
	}
	return id, nil
}

func listView(l gen.List) ListView {
	v := ListView{
		ID: l.Id.String(), Title: l.Title, Occasion: l.Occasion, Greeting: l.Greeting, Archived: l.Archived,
		WishCount: l.WishCount, CreatedAt: l.CreatedAt.Format(time.RFC3339), UpdatedAt: l.UpdatedAt.Format(time.RFC3339),
	}
	if l.EventDate != nil {
		d := l.EventDate.Format(dateLayout)
		v.EventDate = &d
	}
	return v
}

func wishView(w gen.Wish) WishView {
	return WishView{
		ID: w.Id.String(), ListID: w.ListId.String(), Title: w.Title, Description: w.Description, URL: w.Url,
		Shop: w.Shop, PriceCents: w.PriceCents, Currency: w.Currency, Priority: w.Priority, Quantity: w.Quantity,
		Position: w.Position, Archived: w.Archived, CreatedAt: w.CreatedAt.Format(time.RFC3339),
		UpdatedAt: w.UpdatedAt.Format(time.RFC3339),
	}
}
