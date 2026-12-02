// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

package mcp

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/ostendorf-cloud/govue/api"

	"github.com/ostendorf-cloud/wishlist/internal/webapp/owner"
)

const (
	ownerA = int64(7)
	ownerB = int64(8)
)

// rig is a server over the fakes, mounted on a mux like the wiring does it.
type rig struct {
	srv    *Server
	mux    *http.ServeMux
	owner  *fakeOwner
	tokens *fakeTokens
	pics   *fakePictures
	clock  time.Time
	ctx    context.Context //nolint:containedctx // a test rig lives as long as its test
}

func newRig(t *testing.T) *rig {
	t.Helper()
	r := &rig{ctx: t.Context(), owner: newFakeOwner(), tokens: newFakeTokens(), pics: &fakePictures{}, clock: time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC)}
	srv, err := New(Config{Owner: r.owner, Tokens: r.tokens, Pictures: r.pics, Now: func() time.Time { return r.clock }})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	r.srv = srv
	r.mux = http.NewServeMux()
	srv.Register(r.mux, func(h http.Handler) http.Handler { return h })
	r.owner.addList(1, ownerA, "birthday")
	r.owner.addList(2, ownerB, "other")
	return r
}

// mint returns the secret of a new token of the owner.
func (r *rig) mint(t *testing.T, ownerID int64, scope string) string {
	t.Helper()
	secret, _ := r.mintToken(t, ownerID, scope)
	return secret
}

// mintToken is mint that also returns the id of the token.
func (r *rig) mintToken(t *testing.T, ownerID int64, scope string) (secret string, id int64) {
	t.Helper()
	secret, info, err := r.srv.Tokens().Mint(context.Background(), ownerID, "test", scope, 24*time.Hour)
	if err != nil {
		t.Fatalf("Mint: %v", err)
	}
	return secret, info.ID
}

func (r *rig) post(secret, body string, header ...string) *httptest.ResponseRecorder {
	return r.postFrom("", secret, body, header...)
}

// postFrom is post from the given client address, host and port. Empty keeps
// the one httptest sets, so the failure budget of that address is shared.
func (r *rig) postFrom(addr, secret, body string, header ...string) *httptest.ResponseRecorder {
	req := httptest.NewRequestWithContext(r.ctx, http.MethodPost, Pattern, strings.NewReader(body))
	if addr != "" {
		req.RemoteAddr = addr
	}
	// The SDK's transport wants both, even for a server that never streams.
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/event-stream")
	if secret != "" {
		req.Header.Set("Authorization", "Bearer "+secret)
	}
	for i := 0; i+1 < len(header); i += 2 {
		req.Header.Set(header[i], header[i+1])
	}
	rec := httptest.NewRecorder()
	r.mux.ServeHTTP(rec, req)
	return rec
}

// codeInvalidParams is the JSON-RPC code the SDK sends for an unknown tool.
const codeInvalidParams = -32602

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type rpcReply struct {
	Result json.RawMessage `json:"result"`
	Error  *rpcError       `json:"error"`
}

type toolReply struct {
	Content           []toolContent   `json:"content"`
	StructuredContent json.RawMessage `json:"structuredContent"`
	IsError           bool            `json:"isError"`
}

func decodeRPC(t *testing.T, rec *httptest.ResponseRecorder) rpcReply {
	t.Helper()
	var out rpcReply
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatalf("response is not JSON: %v: %s", err, rec.Body.String())
	}
	return out
}

// call runs tools/call and returns the tool's reply. The HTTP status must be 200.
func (r *rig) call(t *testing.T, secret, tool string, args any) toolReply {
	t.Helper()
	params, err := json.Marshal(map[string]any{"name": tool, "arguments": args})
	if err != nil {
		t.Fatal(err)
	}
	body := `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":` + string(params) + `}`
	rec := r.post(secret, body)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body %s", rec.Code, rec.Body.String())
	}
	reply := decodeRPC(t, rec)
	if reply.Error != nil {
		t.Fatalf("rpc error %d", reply.Error.Code)
	}
	var out toolReply
	if err := json.Unmarshal(reply.Result, &out); err != nil {
		t.Fatalf("result: %v", err)
	}
	return out
}

func (tr toolReply) errorKey(t *testing.T) string {
	t.Helper()
	if !tr.IsError {
		t.Fatalf("call succeeded: %s", tr.StructuredContent)
	}
	var e ErrorResult
	if err := json.Unmarshal(tr.StructuredContent, &e); err != nil {
		t.Fatal(err)
	}
	return e.Error
}

// TestTheGuardCapsTheBody pins the cap handed to govue's mcpauth. The adapter
// refuses a long body and a batch too, but as plain text. The error envelope
// of govue's api package says the guard refused first, so the guard has a cap
// and the adapter is not the only one.
func TestTheGuardCapsTheBody(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name       string
		body       string
		wantStatus int
		wantCode   string
	}{
		{name: "over the cap", body: `{"jsonrpc":"2.0","id":1,"method":"ping","params":"` + strings.Repeat("a", maxBody) + `"}`, wantStatus: http.StatusRequestEntityTooLarge, wantCode: api.CodeRequestTooLarge},
		{name: "a batch", body: `[{"jsonrpc":"2.0","id":1,"method":"ping"}]`, wantStatus: http.StatusBadRequest, wantCode: api.CodeInvalidArgument},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			r := newRig(t)
			rec := r.post(r.mint(t, ownerA, "read"), tt.body)
			if rec.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d: %s", rec.Code, tt.wantStatus, rec.Body.String())
			}
			var got struct {
				Error struct {
					Code string `json:"code"`
				} `json:"error"`
			}
			if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
				t.Fatalf("response is not the error envelope: %v: %s", err, rec.Body.String())
			}
			if got.Error.Code != tt.wantCode {
				t.Fatalf("code = %q, want %q", got.Error.Code, tt.wantCode)
			}
		})
	}
}

func TestProtocol(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name       string
		method     string
		body       string
		header     []string
		wantStatus int
		wantCode   int
	}{
		{name: "initialize", body: `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18"}}`, wantStatus: 200},
		{name: "ping", body: `{"jsonrpc":"2.0","id":"a","method":"ping"}`, wantStatus: 200},
		{name: "notification", body: `{"jsonrpc":"2.0","method":"notifications/initialized"}`, wantStatus: 202},
		// Run against SDK v1.7.0: a method it does not know is a plain 400, and the
		// methods of the features this server does not have answer an empty list.
		{name: "unknown method", body: `{"jsonrpc":"2.0","id":1,"method":"nothing/here"}`, wantStatus: 400},
		{name: "resources are empty", body: `{"jsonrpc":"2.0","id":1,"method":"resources/list"}`, wantStatus: 200},
		{name: "prompts are empty", body: `{"jsonrpc":"2.0","id":1,"method":"prompts/list"}`, wantStatus: 200},
		// The SDK takes a batch when the request names no protocol version or an
		// old one, so the adapter refuses it before the SDK sees it.
		{name: "batch", body: `[{"jsonrpc":"2.0","id":1,"method":"ping"}]`, wantStatus: 400},
		{name: "batch with a padded start", body: " \n[{\"jsonrpc\":\"2.0\",\"id\":1,\"method\":\"ping\"}]", wantStatus: 400},
		{name: "batch of an old version", body: `[{"jsonrpc":"2.0","id":1,"method":"ping"}]`, header: []string{"Mcp-Protocol-Version", "2025-03-26"}, wantStatus: 400},
		{name: "not json", body: `{`, wantStatus: 400},
		{name: "empty body", body: ``, wantStatus: 400},
		{name: "unknown protocol header", body: `{"jsonrpc":"2.0","id":1,"method":"ping"}`, header: []string{"Mcp-Protocol-Version", "1999-01-01"}, wantStatus: 400},
		{name: "too large", body: `{"jsonrpc":"2.0","id":1,"method":"ping","params":"` + strings.Repeat("a", maxBody) + `"}`, wantStatus: 413},
		{name: "a stream request", body: `{"jsonrpc":"2.0","id":1,"method":"subscriptions/listen"}`, wantStatus: 400},
		{name: "no content type", body: `{"jsonrpc":"2.0","id":1,"method":"ping"}`, header: []string{"Content-Type", "text/plain"}, wantStatus: 415},
		{name: "no accept", body: `{"jsonrpc":"2.0","id":1,"method":"ping"}`, header: []string{"Accept", "application/json"}, wantStatus: 400},
		{name: "unknown tool", body: `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"drop_everything"}}`, wantStatus: 200, wantCode: codeInvalidParams},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			r := newRig(t)
			secret := r.mint(t, ownerA, "read")
			rec := r.post(secret, tt.body, tt.header...)
			if rec.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d: %s", rec.Code, tt.wantStatus, rec.Body.String())
			}
			if tt.wantStatus == http.StatusOK {
				got := decodeRPC(t, rec)
				switch {
				case tt.wantCode != 0 && (got.Error == nil || got.Error.Code != tt.wantCode):
					t.Fatalf("error = %+v, want code %d", got.Error, tt.wantCode)
				case tt.wantCode == 0 && got.Error != nil:
					t.Fatalf("unexpected error %+v", got.Error)
				}
			}
			if tt.wantStatus == http.StatusAccepted && rec.Body.Len() != 0 {
				t.Fatalf("a notification got a body: %s", rec.Body.String())
			}
		})
	}
}

// The refusal of a stream request must rest on the method the SDK reads. A body
// whose keys differ in letter case or repeat the method key is read one way by
// a case insensitive decoder and another way by the SDK, which matches keys
// exactly.
func TestTheAdapterAndTheSDKReadTheMethodTheSameWay(t *testing.T) {
	t.Parallel()
	// The per request metadata of protocol 2026-07-28. Without it the SDK
	// refuses the request for its own reasons and the test would prove nothing.
	const params = `"params":{"_meta":{"io.modelcontextprotocol/protocolVersion":"2026-07-28",` +
		`"io.modelcontextprotocol/clientInfo":{"name":"test","version":"1"},` +
		`"io.modelcontextprotocol/clientCapabilities":{}},"notifications":{}}`
	tests := []struct {
		name string
		// keys are the method keys of the body, in order.
		keys string
		// sdkMethod is the method the SDK reads from them. The request names it in
		// the Mcp-Method header, which this protocol version requires.
		sdkMethod  string
		wantStatus int
	}{
		{name: "plain method", keys: `"method":"subscriptions/listen"`, sdkMethod: "subscriptions/listen", wantStatus: http.StatusBadRequest},
		{name: "other key in another case after the method", keys: `"method":"subscriptions/listen","Method":"tools/list"`, sdkMethod: "subscriptions/listen", wantStatus: http.StatusBadRequest},
		{name: "other key in another case before the method", keys: `"Method":"tools/list","method":"subscriptions/listen"`, sdkMethod: "subscriptions/listen", wantStatus: http.StatusBadRequest},
		{name: "upper case key after the method", keys: `"method":"subscriptions/listen","METHOD":"tools/list"`, sdkMethod: "subscriptions/listen", wantStatus: http.StatusBadRequest},
		{name: "method key repeated, the stream request last", keys: `"method":"tools/list","method":"subscriptions/listen"`, sdkMethod: "subscriptions/listen", wantStatus: http.StatusBadRequest},
		{name: "method key repeated, the stream request first", keys: `"method":"subscriptions/listen","method":"tools/list"`, sdkMethod: "tools/list", wantStatus: http.StatusOK},
		{name: "plain tools list", keys: `"method":"tools/list"`, sdkMethod: "tools/list", wantStatus: http.StatusOK},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			r := newRig(t)
			secret := r.mint(t, ownerA, "read")
			body := `{"jsonrpc":"2.0","id":1,` + tt.keys + `,` + params + `}`
			// A body that reaches the SDK as a stream request holds the answer
			// open until the request ends, so the request carries a deadline.
			ctx, cancel := context.WithTimeout(t.Context(), 2*time.Second)
			defer cancel()
			req := httptest.NewRequestWithContext(ctx, http.MethodPost, Pattern, strings.NewReader(body))
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("Accept", "application/json, text/event-stream")
			req.Header.Set("Authorization", "Bearer "+secret)
			req.Header.Set("Mcp-Protocol-Version", "2026-07-28")
			req.Header.Set("Mcp-Method", tt.sdkMethod)
			rec := httptest.NewRecorder()
			r.mux.ServeHTTP(rec, req)
			if rec.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d: %s", rec.Code, tt.wantStatus, rec.Body.String())
			}
		})
	}
}

func TestInitializeSendsTheInstructionsAndOnlyTools(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	rec := r.post(r.mint(t, ownerA, "read"), `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18","capabilities":{},"clientInfo":{"name":"test","version":"1"}}}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d: %s", rec.Code, rec.Body.String())
	}
	var res struct {
		Instructions string `json:"instructions"`
		Capabilities struct {
			Tools     *struct{ ListChanged bool } `json:"tools"`
			Logging   *struct{}                   `json:"logging"`
			Prompts   *struct{}                   `json:"prompts"`
			Resources *struct{}                   `json:"resources"`
		} `json:"capabilities"`
	}
	if err := json.Unmarshal(decodeRPC(t, rec).Result, &res); err != nil {
		t.Fatal(err)
	}
	if res.Instructions != instructions {
		t.Errorf("instructions = %q", res.Instructions)
	}
	c := res.Capabilities
	if c.Tools == nil || c.Tools.ListChanged || c.Logging != nil || c.Prompts != nil || c.Resources != nil {
		t.Errorf("capabilities = %+v, want tools only and no list change", c)
	}
}

func TestACallNeedsNoInitializeBefore(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	// Stateless: no session carries over, so the first request may be a call.
	got := r.call(t, r.mint(t, ownerA, "read"), "list_wishlists", nil)
	if got.IsError {
		t.Fatalf("list_wishlists: %s", got.StructuredContent)
	}
}

func TestTheSDKAnswerCarriesNoSession(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	rec := r.post(r.mint(t, ownerA, "read"), `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18","capabilities":{},"clientInfo":{"name":"test","version":"1"}}}`)
	if id := rec.Header().Get("Mcp-Session-Id"); id != "" {
		t.Fatalf("Mcp-Session-Id = %q, the server keeps no session", id)
	}
	if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "application/json") {
		t.Fatalf("Content-Type = %q, want a JSON answer and no stream", ct)
	}
}

func TestTheEndpointNeedsAUsableToken(t *testing.T) {
	t.Parallel()
	ping := `{"jsonrpc":"2.0","id":1,"method":"ping"}`
	tests := []struct {
		name   string
		secret func(r *rig, t *testing.T) string
		header []string
		want   int
	}{
		{name: "no token", secret: func(*rig, *testing.T) string { return "" }, want: 401},
		{name: "unknown token", secret: func(*rig, *testing.T) string { return SecretPrefix + strings.Repeat("a", 43) }, want: 401},
		{name: "valid token", secret: func(r *rig, t *testing.T) string { return r.mint(t, ownerA, "read") }, want: 200},
		{name: "revoked token", want: 401, secret: func(r *rig, t *testing.T) string {
			s, id := r.mintToken(t, ownerA, "read")
			if err := r.srv.Tokens().Revoke(context.Background(), ownerA, id); err != nil {
				t.Fatal(err)
			}
			return s
		}},
		// A later mint revokes nothing: the first token still works.
		{name: "token of an owner with a second token", want: 200, secret: func(r *rig, t *testing.T) string {
			first := r.mint(t, ownerA, "read")
			r.mint(t, ownerA, "write")
			return first
		}},
		{name: "expired token", want: 401, secret: func(r *rig, t *testing.T) string {
			s := r.mint(t, ownerA, "read")
			r.clock = r.clock.Add(48 * time.Hour)
			return s
		}},
		{name: "browser origin", want: 403, header: []string{"Origin", "https://evil.example"}, secret: func(r *rig, t *testing.T) string { return r.mint(t, ownerA, "read") }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			r := newRig(t)
			rec := r.post(tt.secret(r, t), ping, tt.header...)
			if rec.Code != tt.want {
				t.Fatalf("status = %d, want %d: %s", rec.Code, tt.want, rec.Body.String())
			}
		})
	}
}

func TestAStreamRequestIsRefusedWithoutAToken(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	rec := httptest.NewRecorder()
	r.mux.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, Pattern, nil))
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("status = %d, want 405", rec.Code)
	}
	if rec.Header().Get("Allow") != http.MethodPost {
		t.Fatalf("Allow = %q", rec.Header().Get("Allow"))
	}
}

func TestToolsListFollowsTheScope(t *testing.T) {
	t.Parallel()
	// The SDK lists tools sorted by name.
	read := []string{"list_items", "list_wishlists"}
	write := []string{"add_item", "change_item", "list_items", "list_wishlists", "remove_item"}
	tests := []struct {
		name  string
		scope string
		want  []string
	}{
		{name: "read", scope: "read", want: read},
		{name: "write", scope: "write", want: write},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			r := newRig(t)
			rec := r.post(r.mint(t, ownerA, tt.scope), `{"jsonrpc":"2.0","id":1,"method":"tools/list"}`)
			var res struct {
				Tools []struct {
					Name        string          `json:"name"`
					InputSchema json.RawMessage `json:"inputSchema"`
				} `json:"tools"`
			}
			if err := json.Unmarshal(decodeRPC(t, rec).Result, &res); err != nil {
				t.Fatal(err)
			}
			var got []string
			for _, tool := range res.Tools {
				got = append(got, tool.Name)
				if !json.Valid(tool.InputSchema) {
					t.Errorf("%s: input schema is not JSON", tool.Name)
				}
			}
			if strings.Join(got, ",") != strings.Join(tt.want, ",") {
				t.Fatalf("tools = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestAWriteTokenRunsTheWholeCycle(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	secret := r.mint(t, ownerA, "write")

	added := r.call(t, secret, "add_item", map[string]any{"list_id": 1, "title": "Kettle", "price_cents": 4999, "url": "https://shop.example/kettle"})
	if added.IsError {
		t.Fatalf("add_item: %s", added.StructuredContent)
	}
	var item ItemResult
	if err := json.Unmarshal(added.StructuredContent, &item); err != nil {
		t.Fatal(err)
	}
	if item.Item.Title != "Kettle" || item.Item.PriceCents == nil || *item.Item.PriceCents != 4999 || item.Item.Currency == "" {
		t.Fatalf("item = %+v", item.Item)
	}

	// A partial change keeps what it does not name.
	changed := r.call(t, secret, "change_item", map[string]any{"item_id": item.Item.ID, "shop": "Shop"})
	if changed.IsError {
		t.Fatalf("change_item: %s", changed.StructuredContent)
	}
	var after ItemResult
	if err := json.Unmarshal(changed.StructuredContent, &after); err != nil {
		t.Fatal(err)
	}
	if after.Item.Shop != "Shop" || after.Item.Title != "Kettle" || after.Item.URL != "https://shop.example/kettle" {
		t.Fatalf("partial change lost a field: %+v", after.Item)
	}
	if after.Item.PriceCents == nil || *after.Item.PriceCents != 4999 {
		t.Fatalf("partial change lost the price: %+v", after.Item.PriceCents)
	}

	cleared := r.call(t, secret, "change_item", map[string]any{"item_id": item.Item.ID, "clear_price": true})
	var noPrice ItemResult
	if err := json.Unmarshal(cleared.StructuredContent, &noPrice); err != nil {
		t.Fatal(err)
	}
	if cleared.IsError || noPrice.Item.PriceCents != nil {
		t.Fatalf("clear_price: %s", cleared.StructuredContent)
	}

	listed := r.call(t, secret, "list_items", map[string]any{"list_id": 1})
	var items ItemsResult
	if err := json.Unmarshal(listed.StructuredContent, &items); err != nil {
		t.Fatal(err)
	}
	if len(items.Items) != 1 || items.Wishlist.Title != "birthday" {
		t.Fatalf("list_items = %+v", items)
	}

	lists := r.call(t, secret, "list_wishlists", nil)
	var all WishlistsResult
	if err := json.Unmarshal(lists.StructuredContent, &all); err != nil {
		t.Fatal(err)
	}
	if len(all.Wishlists) != 1 || all.Wishlists[0].ItemCount != 1 {
		t.Fatalf("list_wishlists = %+v", all)
	}

	removed := r.call(t, secret, "remove_item", map[string]any{"item_id": item.Item.ID})
	if removed.IsError {
		t.Fatalf("remove_item: %s", removed.StructuredContent)
	}
	if len(r.owner.wishes) != 0 {
		t.Fatalf("the item is still stored: %+v", r.owner.wishes)
	}
}

func TestRemovingAnItemDeletesItsPicture(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		picErr error
	}{
		{name: "deleted"},
		{name: "delete fails", picErr: errBoom},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			r := newRig(t)
			r.pics.err = tt.picErr
			r.owner.wishes[5] = storeWish(5, 1, "Lamp", "pictures/5")
			r.owner.nextWish = 5
			got := r.call(t, r.mint(t, ownerA, "write"), "remove_item", map[string]any{"item_id": 5})
			if got.IsError {
				t.Fatalf("a picture that stays must not fail the call: %s", got.StructuredContent)
			}
			if len(r.pics.deleted) != 1 || r.pics.deleted[0] != "pictures/5" {
				t.Fatalf("deleted = %v", r.pics.deleted)
			}
		})
	}
}

func TestACallThatIsRefusedHasAStableKey(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		tool string
		args any
		want string
	}{
		{name: "title missing", tool: "add_item", args: map[string]any{"list_id": 1}, want: keyInvalid},
		{name: "title too long", tool: "add_item", args: map[string]any{"list_id": 1, "title": strings.Repeat("x", 301)}, want: keyInvalid},
		{name: "bad url", tool: "add_item", args: map[string]any{"list_id": 1, "title": "x", "url": "javascript:alert(1)"}, want: keyInvalid},
		{name: "list id missing", tool: "add_item", args: map[string]any{"title": "x"}, want: keyInvalid},
		{name: "unknown field", tool: "add_item", args: map[string]any{"list_id": 1, "title": "x", "reserved": true}, want: keyInvalid},
		{name: "owner id is not an argument", tool: "list_wishlists", args: map[string]any{"owner_id": ownerB}, want: keyInvalid},
		{name: "owner id on add", tool: "add_item", args: map[string]any{"list_id": 1, "title": "x", "owner_id": ownerB}, want: keyInvalid},
		{name: "wrong type", tool: "list_items", args: map[string]any{"list_id": "one"}, want: keyInvalid},
		{name: "foreign list", tool: "list_items", args: map[string]any{"list_id": 2}, want: keyNotFound},
		{name: "foreign list on add", tool: "add_item", args: map[string]any{"list_id": 2, "title": "x"}, want: keyNotFound},
		{name: "missing item", tool: "change_item", args: map[string]any{"item_id": 99, "title": "x"}, want: keyNotFound},
		{name: "remove missing item", tool: "remove_item", args: map[string]any{"item_id": 99}, want: keyNotFound},
		{name: "price and clear price", tool: "change_item", args: map[string]any{"item_id": 1, "price_cents": 5, "clear_price": true}, want: keyInvalid},
		{name: "change to an empty title", tool: "change_item", args: map[string]any{"item_id": 1, "title": ""}, want: keyInvalid},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			r := newRig(t)
			r.owner.wishes[1] = storeWish(1, 1, "Lamp", "")
			r.owner.nextWish = 1
			got := r.call(t, r.mint(t, ownerA, "write"), tt.tool, tt.args)
			if key := got.errorKey(t); key != tt.want {
				t.Fatalf("error = %q, want %q", key, tt.want)
			}
		})
	}
}

func TestAFieldProblemUsesTheCodesOfTheOwnerAPI(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	got := r.call(t, r.mint(t, ownerA, "write"), "add_item", map[string]any{"list_id": 1, "title": strings.Repeat("x", 301), "quantity": 500})
	var e ErrorResult
	if err := json.Unmarshal(got.StructuredContent, &e); err != nil {
		t.Fatal(err)
	}
	if len(e.Problems) == 0 {
		t.Fatalf("no problems: %s", got.StructuredContent)
	}
	// The rule body is the owner API's, so its answer is ours.
	_, want := owner.CheckWish(dtoWish(strings.Repeat("x", 301), 500))
	for _, p := range e.Problems {
		if want[p.Field] != p.Code {
			t.Errorf("problem %+v is not what the owner API says: %v", p, want)
		}
	}
	if len(e.Problems) != len(want) {
		t.Errorf("problems = %+v, owner API says %v", e.Problems, want)
	}
}

func TestAReadTokenCannotWrite(t *testing.T) {
	t.Parallel()
	for _, tool := range []string{"add_item", "change_item", "remove_item"} {
		t.Run(tool, func(t *testing.T) {
			t.Parallel()
			r := newRig(t)
			r.owner.wishes[1] = storeWish(1, 1, "Lamp", "")
			r.owner.nextWish = 1
			args := map[string]any{"list_id": 1, "item_id": 1, "title": "changed"}
			if tool == "remove_item" {
				args = map[string]any{"item_id": 1}
			}
			got := r.call(t, r.mint(t, ownerA, "read"), tool, args)
			if key := got.errorKey(t); key != keyScope {
				t.Fatalf("error = %q, want %q", key, keyScope)
			}
			if w := r.owner.wishes[1]; w.Title != "Lamp" || len(r.owner.wishes) != 1 {
				t.Fatalf("a read token changed data: %+v", r.owner.wishes)
			}
			rows := r.tokens.rows()
			if len(rows) != 1 || rows[0].Outcome != outcomeRefused || rows[0].Tool != tool {
				t.Fatalf("audit = %+v", rows)
			}
		})
	}
}

func TestACallToAnUnknownToolIsAuditedAndRefused(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	rec := r.post(r.mint(t, ownerA, "write"), `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"drop_everything","arguments":{}}}`)
	got := decodeRPC(t, rec)
	if got.Error == nil || got.Error.Code != codeInvalidParams {
		t.Fatalf("reply = %+v, want a protocol error %d", got, codeInvalidParams)
	}
	rows := r.tokens.rows()
	if len(rows) != 1 || rows[0].Tool != "unknown" || rows[0].Outcome != outcomeRefused || rows[0].Subject != "" {
		t.Fatalf("audit = %+v, want one refused row for unknown", rows)
	}
}

func TestToolsListOnlyNamesToolsOfTheScopeWithHints(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	rec := r.post(r.mint(t, ownerA, "write"), `{"jsonrpc":"2.0","id":1,"method":"tools/list"}`)
	var res struct {
		Tools []struct {
			Name        string `json:"name"`
			Annotations struct {
				ReadOnly    bool  `json:"readOnlyHint"`
				Destructive *bool `json:"destructiveHint"`
				OpenWorld   *bool `json:"openWorldHint"`
			} `json:"annotations"`
		} `json:"tools"`
	}
	if err := json.Unmarshal(decodeRPC(t, rec).Result, &res); err != nil {
		t.Fatal(err)
	}
	if len(res.Tools) == 0 {
		t.Fatal("no tools listed")
	}
	for _, tool := range res.Tools {
		if tool.Annotations.Destructive == nil || tool.Annotations.OpenWorld == nil {
			t.Errorf("%s: the hints must always be sent", tool.Name)
			continue
		}
		if want := tool.Name == "remove_item"; *tool.Annotations.Destructive != want {
			t.Errorf("%s: destructive = %v, want %v", tool.Name, *tool.Annotations.Destructive, want)
		}
		if *tool.Annotations.OpenWorld {
			t.Errorf("%s: open world is true, a tool reaches only the owner's own data", tool.Name)
		}
	}
}

func TestTheOwnerIsTheOwnerOfTheToken(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	secretA := r.mint(t, ownerA, "write")
	secretB := r.mint(t, ownerB, "write")

	for _, c := range []struct {
		secret string
		want   string
	}{{secretA, "birthday"}, {secretB, "other"}} {
		got := r.call(t, c.secret, "list_wishlists", nil)
		var res WishlistsResult
		if err := json.Unmarshal(got.StructuredContent, &res); err != nil {
			t.Fatal(err)
		}
		if len(res.Wishlists) != 1 || res.Wishlists[0].Title != c.want {
			t.Fatalf("lists = %+v, want only %q", res.Wishlists, c.want)
		}
	}
	// A write through the token of A reaches only a list of A.
	r.call(t, secretA, "add_item", map[string]any{"list_id": 1, "title": "mine"})
	r.call(t, secretA, "add_item", map[string]any{"list_id": 2, "title": "theirs"})
	for _, w := range r.owner.wishes {
		if r.owner.lists[w.ListID].OwnerID != ownerA {
			t.Fatalf("wish %+v landed on a list of somebody else", w)
		}
	}
	for _, id := range r.owner.seen {
		if id != ownerA && id != ownerB {
			t.Fatalf("store asked for owner %d", id)
		}
	}
}

func TestNoToolTakesAnOwnerId(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	for _, tool := range r.srv.tools {
		for i := range tool.argsType.NumField() {
			f := tool.argsType.Field(i)
			name := strings.ToLower(f.Name + " " + f.Tag.Get("json"))
			if strings.Contains(name, "owner") || strings.Contains(name, "account") || strings.Contains(name, "user") {
				t.Errorf("%s takes %s, the owner comes from the token", tool.name, f.Name)
			}
		}
		if strings.Contains(strings.ToLower(string(tool.schema)), "owner") {
			t.Errorf("%s: the schema names an owner", tool.name)
		}
	}
}

func TestEveryCallWritesOneAuditRow(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	secret := r.mint(t, ownerA, "write")
	r.call(t, secret, "list_wishlists", nil)
	r.call(t, secret, "list_items", map[string]any{"list_id": 1})
	r.call(t, secret, "list_items", map[string]any{"list_id": 2})
	added := r.call(t, secret, "add_item", map[string]any{"list_id": 1, "title": "Kettle"})
	r.call(t, secret, "add_item", map[string]any{"list_id": 1})
	var item ItemResult
	if err := json.Unmarshal(added.StructuredContent, &item); err != nil {
		t.Fatal(err)
	}
	r.call(t, secret, "change_item", map[string]any{"item_id": item.Item.ID, "title": "Pot"})
	r.call(t, secret, "remove_item", map[string]any{"item_id": item.Item.ID})
	r.call(t, secret, "remove_item", map[string]any{"item_id": item.Item.ID})

	id := formatID(item.Item.ID)
	want := []struct{ tool, subject, outcome string }{
		{"list_wishlists", "", outcomeOK},
		{"list_items", "1", outcomeOK},
		{"list_items", "2", outcomeRefused},
		{"add_item", id, outcomeOK},
		{"add_item", "", outcomeRefused},
		{"change_item", id, outcomeOK},
		{"remove_item", id, outcomeOK},
		{"remove_item", id, outcomeRefused},
	}
	rows := r.tokens.rows()
	if len(rows) != len(want) {
		t.Fatalf("audit rows = %d, want %d: %+v", len(rows), len(want), rows)
	}
	for i, w := range want {
		got := rows[i]
		if got.Tool != w.tool || got.Subject != w.subject || got.Outcome != w.outcome || got.TokenID != 1 {
			t.Errorf("row %d = %+v, want %+v on token 1", i, got, w)
		}
	}
}

func TestAChangeThatCannotBeRecordedDoesNotHappen(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	secret := r.mint(t, ownerA, "write")
	r.owner.wishes[1] = storeWish(1, 1, "Lamp", "")
	r.owner.nextWish = 1
	r.tokens.failAudit = true

	tests := []struct {
		name string
		tool string
		args map[string]any
	}{
		{name: "add", tool: "add_item", args: map[string]any{"list_id": 1, "title": "Kettle"}},
		{name: "change", tool: "change_item", args: map[string]any{"item_id": 1, "title": "Pot"}},
		{name: "remove", tool: "remove_item", args: map[string]any{"item_id": 1}},
		{name: "read", tool: "list_wishlists", args: nil},
	}
	for _, tt := range tests {
		got := r.call(t, secret, tt.tool, tt.args)
		if key := got.errorKey(t); key != keyFailed {
			t.Errorf("%s: error = %q, want %q", tt.name, key, keyFailed)
		}
	}
	if len(r.owner.wishes) != 1 || r.owner.wishes[1].Title != "Lamp" {
		t.Fatalf("a change went through without its audit row: %+v", r.owner.wishes)
	}
	if len(r.pics.deleted) != 0 {
		t.Fatalf("a picture was deleted for a change that did not happen: %v", r.pics.deleted)
	}
}

// A tool that fails for a reason of the server, not of the caller and not of
// the audit write, is answered with the stable key and recorded as failed.
func TestAToolThatFailsIsAuditedAsFailed(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		tool string
		args map[string]any
	}{
		{name: "read", tool: "list_wishlists"},
		{name: "write", tool: "add_item", args: map[string]any{"list_id": 1, "title": "Kettle"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			r := newRig(t)
			r.owner.err = errBoom
			got := r.call(t, r.mint(t, ownerA, "write"), tt.tool, tt.args)
			if key := got.errorKey(t); key != keyFailed {
				t.Fatalf("error = %q, want %q", key, keyFailed)
			}
			rows := r.tokens.rows()
			if len(rows) != 1 || rows[0].Tool != tt.tool || rows[0].Outcome != outcomeFailed || rows[0].TokenID != 1 {
				t.Fatalf("audit = %+v, want one failed row for %s on token 1", rows, tt.tool)
			}
			if len(r.owner.wishes) != 0 {
				t.Fatalf("a failed call stored data: %+v", r.owner.wishes)
			}
		})
	}
}

func TestACallSpendsFromTheTokensBudget(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	secret := r.mint(t, ownerA, "read")
	other := r.mint(t, ownerB, "read")
	ping := `{"jsonrpc":"2.0","id":1,"method":"ping"}`
	for i := range callBurst {
		if rec := r.post(secret, ping); rec.Code != http.StatusOK {
			t.Fatalf("call %d: status = %d", i, rec.Code)
		}
	}
	if rec := r.post(secret, ping); rec.Code != http.StatusTooManyRequests {
		t.Fatalf("call over the budget: status = %d, want 429", rec.Code)
	}
	if rec := r.post(other, ping); rec.Code != http.StatusOK {
		t.Fatalf("the budget of one token must not touch another: status = %d", rec.Code)
	}
	// The budget follows the injected clock, not the wall clock.
	r.clock = r.clock.Add(callPer)
	if rec := r.post(secret, ping); rec.Code != http.StatusOK {
		t.Fatalf("after a full period: status = %d, want 200", rec.Code)
	}
}

func TestFailedTokensSpendFromTheAddressBudget(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	good := r.mint(t, ownerA, "read")
	ping := `{"jsonrpc":"2.0","id":1,"method":"ping"}`
	bad := SecretPrefix + strings.Repeat("b", 43)
	var last int
	for range failedBurst + 1 {
		last = r.post(bad, ping).Code
	}
	if last != http.StatusTooManyRequests {
		t.Fatalf("status after %d failures = %d, want 429", failedBurst+1, last)
	}
	// govue 0.15 checks the budget before the token lookup, so an address with
	// an empty budget is refused whatever it sends, a valid token included.
	if rec := r.post(good, ping); rec.Code != http.StatusTooManyRequests {
		t.Fatalf("valid token from a blocked address: status = %d, want 429", rec.Code)
	}
	// Another address is not blocked.
	if rec := r.postFrom("192.0.2.77:4000", good, ping); rec.Code != http.StatusOK {
		t.Fatalf("valid token from another address: status = %d, want 200", rec.Code)
	}
	// The budget refills with the injected clock.
	r.clock = r.clock.Add(failedPer)
	if rec := r.post(good, ping); rec.Code != http.StatusOK {
		t.Fatalf("valid token after the budget refilled: status = %d, want 200", rec.Code)
	}
}

func TestNewRefusesMissingParts(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		cfg  Config
	}{
		{name: "no owner store", cfg: Config{Tokens: newFakeTokens()}},
		{name: "no token store", cfg: Config{Owner: newFakeOwner()}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if _, err := New(tt.cfg); err == nil {
				t.Fatal("New accepted an incomplete config")
			}
		})
	}
}
