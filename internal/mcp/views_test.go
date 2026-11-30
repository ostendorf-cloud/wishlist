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

	if _, err := svc.Current(ctx, ownerA); !errors.Is(err, owner.ErrNoToken) {
		t.Fatalf("Current without a token: %v", err)
	}
	if err := svc.Revoke(ctx, ownerA); !errors.Is(err, owner.ErrNoToken) {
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
	if got, err := svc.Current(ctx, ownerA); err != nil || got.Name != "laptop" {
		t.Fatalf("Current = %+v, %v", got, err)
	}
	if _, err := svc.Current(ctx, ownerB); !errors.Is(err, owner.ErrNoToken) {
		t.Fatalf("the token of A is visible to B: %v", err)
	}
	if err := svc.Revoke(ctx, ownerB); !errors.Is(err, owner.ErrNoToken) {
		t.Fatalf("B revoked the token of A: %v", err)
	}
	if err := svc.Revoke(ctx, ownerA); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Current(ctx, ownerA); !errors.Is(err, owner.ErrNoToken) {
		t.Fatalf("Current after revoke: %v", err)
	}
	if _, _, err := svc.Mint(ctx, ownerA, "x", "admin", time.Hour); err == nil {
		t.Fatal("Mint accepted a scope that does not exist")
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
