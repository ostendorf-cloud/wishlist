// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

package mcp

import (
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/ostendorf-cloud/wishlist/internal/blindness"
	"github.com/ostendorf-cloud/wishlist/internal/store"
	"github.com/ostendorf-cloud/wishlist/internal/webapp/owner"
	"github.com/ostendorf-cloud/wishlist/internal/webapp/owner/dto"
)

func storeWish(id, listID int64, title, imageKey string) store.Wish {
	return store.Wish{
		ID: id, ListID: listID, Title: title, Currency: "EUR", Priority: 1, Quantity: 1,
		ImageKey: imageKey, UpdatedAt: time.Unix(1_700_000_000, 0).UTC(),
	}
}

func dtoWish(title string, quantity int) dto.WishRequest {
	return dto.WishRequest{Title: title, Quantity: &quantity}
}

// The names the owner API's blindness test allows. This package allows none:
// the switch of a list is not a view field here.
var noNames = map[string]bool{}

func TestNoToolResultCanReachAReservation(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	if len(r.srv.tools) < 5 {
		t.Fatalf("only %d tools in the table", len(r.srv.tools))
	}
	roots := map[string]reflect.Type{"error result": reflect.TypeFor[ErrorResult]()}
	for _, tool := range r.srv.tools {
		roots[tool.name] = tool.resultType
	}
	for name, root := range roots {
		if v := blindness.Violations(root, noNames); len(v) > 0 {
			t.Errorf("%s: %s", name, strings.Join(v, "; "))
		}
	}
}

func TestTheWalkSeesAReservationInAToolResult(t *testing.T) {
	t.Parallel()
	type leaky struct {
		Store store.List        `json:"list"`
		Taken bool              `json:"taken"`
		Any   any               `json:"extra"`
		Raw   map[string]string `json:"raw"`
	}
	if v := blindness.Violations(reflect.TypeFor[leaky](), noNames); len(v) < 4 {
		t.Fatalf("the walk found %d problems in a leaky result, want at least 4: %v", len(v), v)
	}
}

var leakWords = regexp.MustCompile(`(?i)reserv|guest|taken|bought|pledge|claim|purchas|share|token`)

// TestNoToolOutputCarriesAReservation runs every tool against data that has a
// share token and the reserve switch set, and looks for a trace of either in
// every byte that comes back.
func TestNoToolOutputCarriesAReservation(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	secret := r.mint(t, ownerA, "write")
	r.owner.wishes[1] = storeWish(1, 1, "Lamp", "")
	r.owner.nextWish = 1

	outputs := []struct {
		name string
		tool string
		args any
	}{
		{"lists", "list_wishlists", nil},
		{"items", "list_items", map[string]any{"list_id": 1}},
		{"add", "add_item", map[string]any{"list_id": 1, "title": "Kettle"}},
		{"change", "change_item", map[string]any{"item_id": 1, "title": "Pot"}},
		{"remove", "remove_item", map[string]any{"item_id": 1}},
		{"refused", "list_items", map[string]any{"list_id": 2}},
		{"invalid", "add_item", map[string]any{"list_id": 1}},
	}
	for _, o := range outputs {
		got := r.call(t, secret, o.tool, o.args)
		raw, err := json.Marshal(got)
		if err != nil {
			t.Fatal(err)
		}
		if m := leakWords.FindString(string(raw)); m != "" {
			t.Errorf("%s: the output holds %q: %s", o.name, m, raw)
		}
	}
}

func TestViewsCopyOnlyWhatTheOwnerSeesInTheApp(t *testing.T) {
	t.Parallel()
	day := time.Date(2026, 12, 24, 0, 0, 0, 0, time.UTC)
	got := wishlistView(store.List{
		ID: 3, OwnerID: 9, Title: "Xmas", Occasion: "xmas", Greeting: "hi", EventDate: &day,
		ShareToken: "secret-share", ReserveOpen: true, Archived: true, WishCount: 4,
	})
	raw, err := json.Marshal(got)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(raw), "secret-share") || strings.Contains(string(raw), "reserve") {
		t.Fatalf("the list view leaks: %s", raw)
	}
	if got.EventDate == nil || *got.EventDate != "2026-12-24" || got.ItemCount != 4 || !got.Archived {
		t.Fatalf("view = %+v", got)
	}
	item := itemView(storeWish(1, 2, "x", "key-123"))
	raw, _ = json.Marshal(item)
	if strings.Contains(string(raw), "key-123") || !item.HasPicture {
		t.Fatalf("the picture key must not leave, only its presence: %s", raw)
	}
}

func TestEveryToolSchemaMatchesItsArguments(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	for _, tool := range r.srv.tools {
		var schema struct {
			Properties           map[string]json.RawMessage `json:"properties"`
			Required             []string                   `json:"required"`
			AdditionalProperties bool                       `json:"additionalProperties"`
		}
		if err := json.Unmarshal(tool.schema, &schema); err != nil {
			t.Fatalf("%s: schema: %v", tool.name, err)
		}
		if schema.AdditionalProperties {
			t.Errorf("%s: the schema allows unknown properties, the decoder does not", tool.name)
		}
		fields := map[string]bool{}
		for i := range tool.argsType.NumField() {
			name, _, _ := strings.Cut(tool.argsType.Field(i).Tag.Get("json"), ",")
			fields[name] = true
			if _, ok := schema.Properties[name]; !ok {
				t.Errorf("%s: argument %q is not in the schema", tool.name, name)
			}
		}
		for name := range schema.Properties {
			if !fields[name] {
				t.Errorf("%s: schema property %q is not an argument", tool.name, name)
			}
		}
		for _, name := range schema.Required {
			if !fields[name] {
				t.Errorf("%s: required %q is not an argument", tool.name, name)
			}
		}
		if tool.description == "" || tool.scope == "" {
			t.Errorf("%s: description or scope missing", tool.name)
		}
		if tool.writes != (tool.scope == ScopeWrite) {
			t.Errorf("%s: writes = %v with scope %q", tool.name, tool.writes, tool.scope)
		}
	}
}

func TestServiceMintsReadsAndRevokes(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	r := newRig(t)
	svc := r.srv.Tokens()

	if got, err := svc.List(ctx, ownerA); err != nil || len(got) != 0 {
		t.Fatalf("List without a token = %+v, %v", got, err)
	}
	if err := svc.Revoke(ctx, ownerA, 1); !errors.Is(err, owner.ErrNoToken) {
		t.Fatalf("Revoke without a token: %v", err)
	}

	secret, info, err := svc.Mint(ctx, ownerA, "laptop", "read", 48*time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(secret, SecretPrefix) {
		t.Fatalf("secret has no prefix %q", SecretPrefix)
	}
	if info.Name != "laptop" || info.Scope != "read" || !info.ExpiresAt.Equal(r.clock.Add(48*time.Hour)) {
		t.Fatalf("info = %+v", info)
	}
	if got, err := svc.List(ctx, ownerA); err != nil || len(got) != 1 || got[0].ID != info.ID || got[0].Name != "laptop" {
		t.Fatalf("List = %+v, %v", got, err)
	}
	if got, err := svc.List(ctx, ownerB); err != nil || len(got) != 0 {
		t.Fatalf("the token of A is visible to B: %+v, %v", got, err)
	}
	if err := svc.Revoke(ctx, ownerB, info.ID); !errors.Is(err, owner.ErrNoToken) {
		t.Fatalf("B revoked the token of A: %v", err)
	}
	if err := svc.Revoke(ctx, ownerA, info.ID); err != nil {
		t.Fatal(err)
	}
	if err := svc.Revoke(ctx, ownerA, info.ID); !errors.Is(err, owner.ErrNoToken) {
		t.Fatalf("a second revoke: %v", err)
	}
	if got, err := svc.List(ctx, ownerA); err != nil || len(got) != 0 {
		t.Fatalf("List after revoke = %+v, %v", got, err)
	}
	if _, _, err := svc.Mint(ctx, ownerA, "x", "admin", time.Hour); err == nil {
		t.Fatal("Mint accepted a scope that does not exist")
	}
}

// An owner holds up to MaxLiveTokens tokens. A mint revokes nothing, the next
// one is refused, and a revoke frees a slot. Another owner is not counted.
func TestAnOwnerHoldsUpToTheLimitOfLiveTokens(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	r := newRig(t)
	svc := r.srv.Tokens()

	secrets := make([]string, 0, MaxLiveTokens)
	ids := make([]int64, 0, MaxLiveTokens)
	for i := range MaxLiveTokens {
		secret, info, err := svc.Mint(ctx, ownerA, "client", "read", time.Hour)
		if err != nil {
			t.Fatalf("mint %d of %d: %v", i+1, MaxLiveTokens, err)
		}
		secrets = append(secrets, secret)
		ids = append(ids, info.ID)
	}
	if got, err := svc.List(ctx, ownerA); err != nil || len(got) != MaxLiveTokens {
		t.Fatalf("List = %d tokens, %v, want %d: a mint revoked one", len(got), err, MaxLiveTokens)
	}
	for i, s := range secrets {
		if rec := r.post(s, pingBody); rec.Code != 200 {
			t.Fatalf("token %d answers %d after the later mints, want 200", i+1, rec.Code)
		}
	}

	if _, _, err := svc.Mint(ctx, ownerA, "one too many", "read", time.Hour); !errors.Is(err, owner.ErrTokenLimit) {
		t.Fatalf("mint %d: %v, want owner.ErrTokenLimit", MaxLiveTokens+1, err)
	}
	if got, _ := svc.List(ctx, ownerA); len(got) != MaxLiveTokens {
		t.Fatalf("the refused mint left %d tokens", len(got))
	}
	if _, _, err := svc.Mint(ctx, ownerB, "other owner", "read", time.Hour); err != nil {
		t.Fatalf("the tokens of A count for B: %v", err)
	}

	if err := svc.Revoke(ctx, ownerA, ids[3]); err != nil {
		t.Fatal(err)
	}
	if rec := r.post(secrets[3], pingBody); rec.Code != 401 {
		t.Fatalf("the revoked token answers %d, want 401", rec.Code)
	}
	if rec := r.post(secrets[4], pingBody); rec.Code != 200 {
		t.Fatalf("a revoke ended another token: %d", rec.Code)
	}
	if _, _, err := svc.Mint(ctx, ownerA, "after a revoke", "read", time.Hour); err != nil {
		t.Fatalf("a revoke freed no slot: %v", err)
	}
}

// MaxLiveTokens is the number the owner decided on. A change is a decision of
// the owner and a change of the ADR and the privacy text.
func TestTheLimitOfLiveTokensIsTen(t *testing.T) {
	t.Parallel()
	if MaxLiveTokens != 10 {
		t.Fatalf("MaxLiveTokens = %d, want 10: change ADR 0002 and the privacy text with it", MaxLiveTokens)
	}
}

func TestIDsRoundTrip(t *testing.T) {
	t.Parallel()
	tests := []struct {
		in      string
		want    int64
		wantErr bool
	}{
		{in: "1", want: 1},
		{in: "9007199254740993", want: 9007199254740993},
		{in: "0", wantErr: true},
		{in: "-4", wantErr: true},
		{in: "", wantErr: true},
		{in: "7a", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.in, func(t *testing.T) {
			t.Parallel()
			got, err := parseID(tt.in)
			if (err != nil) != tt.wantErr || got != tt.want {
				t.Fatalf("parseID(%q) = %d, %v", tt.in, got, err)
			}
			if err == nil && formatID(got) != tt.in {
				t.Fatalf("formatID does not round trip: %q", formatID(got))
			}
		})
	}
}
