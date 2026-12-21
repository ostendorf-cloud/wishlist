// SPDX-License-Identifier: Apache-2.0

package app_test

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/ostendorf-cloud/wishlist/internal/api/gen"
	"github.com/ostendorf-cloud/wishlist/internal/config"
)

// createToken makes a token over the REST API and returns it with its secret.
func (c *client) createToken(name, scope string) gen.ApiTokenCreated {
	c.env.t.Helper()
	res := c.post("/tokens", map[string]any{"name": name, "scope": scope})
	if res.Status != http.StatusCreated {
		c.env.t.Fatalf("create token = %d %s", res.Status, res.Body)
	}
	var tok gen.ApiTokenCreated
	res.decode(c.env.t, &tok)
	return tok
}

func (c *client) refusals() []gen.McpRefusal {
	c.env.t.Helper()
	res := c.get("/mcp/refusals")
	if res.Status != http.StatusOK {
		c.env.t.Fatalf("refusals = %d %s", res.Status, res.Body)
	}
	var page gen.McpRefusalPage
	res.decode(c.env.t, &page)
	return page.Items
}

// rpc posts one JSON-RPC request to the MCP endpoint, as an MCP client does: with a bearer token and
// without an Origin header.
func (e *env) rpc(secret, method string, params any, mutate ...func(*http.Request)) response {
	e.t.Helper()
	raw, err := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": 1, "method": method, "params": params})
	if err != nil {
		e.t.Fatalf("marshal: %v", err)
	}
	req, err := http.NewRequestWithContext(context.Background(), http.MethodPost, e.server.URL+"/api/mcp", bytes.NewReader(raw))
	if err != nil {
		e.t.Fatalf("request: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/event-stream")
	if secret != "" {
		req.Header.Set("Authorization", "Bearer "+secret)
	}
	for _, m := range mutate {
		m(req)
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		e.t.Fatalf("rpc: %v", err)
	}
	defer func() { _ = res.Body.Close() }()
	body, err := io.ReadAll(res.Body)
	if err != nil {
		e.t.Fatalf("read: %v", err)
	}
	return response{Status: res.StatusCode, Header: res.Header, Body: body}
}

// toolResult is the answer of tools/call.
type toolResult struct {
	Result struct {
		IsError           bool `json:"isError"`
		StructuredContent json.RawMessage
		Content           []struct {
			Text string `json:"text"`
		} `json:"content"`
	} `json:"result"`
	Error *struct {
		Message string `json:"message"`
	} `json:"error"`
	raw []byte
}

func (r toolResult) text() string {
	if len(r.Result.Content) == 0 {
		return ""
	}
	return r.Result.Content[0].Text
}

func (e *env) call(secret, tool string, args map[string]any) toolResult {
	e.t.Helper()
	res := e.rpc(secret, "tools/call", map[string]any{"name": tool, "arguments": args})
	if res.Status != http.StatusOK {
		e.t.Fatalf("tools/call %s = %d %s", tool, res.Status, res.Body)
	}
	var out toolResult
	res.decode(e.t, &out)
	out.raw = res.Body
	return out
}

// structured decodes what a tool returned.
func (r toolResult) structured(t *testing.T, v any) {
	t.Helper()
	if r.Result.IsError || r.Error != nil {
		t.Fatalf("the call failed: %s", r.raw)
	}
	var wrapper struct {
		Result struct {
			StructuredContent json.RawMessage `json:"structuredContent"`
		} `json:"result"`
	}
	if err := json.Unmarshal(r.raw, &wrapper); err != nil {
		t.Fatalf("decode %s: %v", r.raw, err)
	}
	if err := json.Unmarshal(wrapper.Result.StructuredContent, v); err != nil {
		t.Fatalf("decode %s: %v", wrapper.Result.StructuredContent, err)
	}
}

type listOut struct {
	ID        string `json:"id"`
	Title     string `json:"title"`
	WishCount int    `json:"wish_count"`
}

type wishOut struct {
	ID    string `json:"id"`
	Title string `json:"title"`
}

func TestTokensAreCreatedListedAndRevoked(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	owner := e.client()
	owner.signup("ada@example.com")

	if res := e.client().post("/tokens", map[string]any{"name": "x", "scope": "read"}); res.Status != http.StatusUnauthorized {
		t.Errorf("create without a session = %d, want 401", res.Status)
	}
	if res := owner.post("/tokens", map[string]any{"name": "  ", "scope": "read"}); res.Status != http.StatusBadRequest {
		t.Errorf("create with an empty name = %d, want 400", res.Status)
	}
	if res := owner.post("/tokens", map[string]any{"name": "x", "scope": "admin"}); res.Status != http.StatusBadRequest {
		t.Errorf("create with an unknown scope = %d, want 400", res.Status)
	}
	if res := owner.post("/tokens", map[string]any{"name": strings.Repeat("n", 61), "scope": "read"}); res.Status != http.StatusBadRequest {
		t.Errorf("create with a long name = %d, want 400", res.Status)
	}
	noCSRF := e.client()
	noCSRF.signup("noo@example.com")
	noCSRF.noCSRF = true
	if res := noCSRF.post("/tokens", map[string]any{"name": "x", "scope": "read"}); res.Status != http.StatusForbidden {
		t.Errorf("create without the CSRF token = %d, want 403", res.Status)
	}

	tok := owner.createToken(" Notes agent ", "write")
	if !strings.HasPrefix(tok.Token, "wl_") || len(tok.Token) != len("wl_")+43 {
		t.Errorf("token = %q, want wl_ and 43 characters", tok.Token)
	}
	if tok.Name != "Notes agent" || tok.Scope != gen.ApiTokenScope("write") {
		t.Errorf("created = %+v", tok)
	}

	// The secret is in the create answer and nowhere else.
	res := owner.get("/tokens")
	if res.Status != http.StatusOK || bytes.Contains(res.Body, []byte(tok.Token)) || contains(res.Body, "secret", "token_hash", `"token"`) {
		t.Errorf("the list = %d %s, want no secret", res.Status, res.Body)
	}
	var page gen.ApiTokenPage
	res.decode(t, &page)
	if len(page.Items) != 1 || page.Items[0].Id != tok.Id || page.Items[0].LastUsedAt != nil {
		t.Errorf("list = %+v", page.Items)
	}

	// The database keeps the SHA-256 of the token, not the token.
	var stored []byte
	if err := e.pool.QueryRow(t.Context(), "SELECT token_hash FROM api_tokens WHERE id = $1", tok.Id).Scan(&stored); err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256([]byte(tok.Token))
	if !bytes.Equal(stored, sum[:]) || bytes.Contains(stored, []byte(tok.Token)) {
		t.Error("the stored value is not the hash of the token")
	}

	if res := owner.delete("/tokens/" + tok.Id.String()); res.Status != http.StatusNoContent {
		t.Fatalf("revoke = %d %s", res.Status, res.Body)
	}
	if res := owner.delete("/tokens/" + tok.Id.String()); res.Status != http.StatusNotFound {
		t.Errorf("revoke twice = %d, want 404", res.Status)
	}
	res = owner.get("/tokens")
	res.decode(t, &page)
	if len(page.Items) != 0 {
		t.Errorf("list after revoke = %+v", page.Items)
	}
}

func TestOneOwnerCannotRevokeTheTokenOfAnother(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	a, b := e.client(), e.client()
	a.signup("a@example.com")
	b.signup("b@example.com")
	tok := a.createToken("mine", "read")

	if res := b.delete("/tokens/" + tok.Id.String()); res.Status != http.StatusNotFound {
		t.Errorf("revoke by another owner = %d, want 404", res.Status)
	}
	var page gen.ApiTokenPage
	b.get("/tokens").decode(t, &page)
	if len(page.Items) != 0 {
		t.Errorf("owner B sees %+v", page.Items)
	}
	if res := e.call(tok.Token, "list_lists", nil); res.Result.IsError || res.Error != nil {
		t.Errorf("the token of A stopped working: %s", res.raw)
	}
}

func TestAnOwnerHasAtMostTwentyActiveTokens(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	owner := e.client()
	owner.signup("ada@example.com")
	var first gen.ApiTokenCreated
	for i := range 20 {
		tok := owner.createToken("t", "read")
		if i == 0 {
			first = tok
		}
	}
	wantCode(t, owner.post("/tokens", map[string]any{"name": "one too many", "scope": "read"}), http.StatusConflict, gen.Conflict)

	// Another owner has a budget of their own, and revoking frees a place.
	other := e.client()
	other.signup("other@example.com")
	other.createToken("t", "read")
	if res := owner.delete("/tokens/" + first.Id.String()); res.Status != http.StatusNoContent {
		t.Fatal(res.Status)
	}
	owner.createToken("again", "read")
}

func TestMCPNeedsAValidToken(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	owner := e.client()
	owner.signup("ada@example.com")
	revoked := owner.createToken("old", "write")
	owner.delete("/tokens/" + revoked.Id.String())

	for name, secret := range map[string]string{
		"missing":   "",
		"malformed": "not-a-token",
		"unknown":   "wl_" + strings.Repeat("A", 43),
		"revoked":   revoked.Token,
	} {
		res := e.rpc(secret, "tools/list", nil)
		if res.Status != http.StatusUnauthorized || res.Header.Get("WWW-Authenticate") != "Bearer" || res.code(t) != gen.Unauthenticated {
			t.Errorf("%s: %d %s %v, want 401 unauthenticated with WWW-Authenticate: Bearer", name, res.Status, res.Body, res.Header)
		}
	}
	if got := e.counter("wishlist_mcp_auth_failures_total"); got != 4 {
		t.Errorf("auth failures counter = %v, want 4", got)
	}
	// They have no owner to show them to.
	if n := len(owner.refusals()); n != 0 {
		t.Errorf("%d refusals for calls without a valid token", n)
	}
}

func TestMCPSessionCookieOpensNothing(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	owner := e.client()
	owner.signup("ada@example.com")
	res := e.rpc("", "tools/list", nil, func(r *http.Request) {
		for _, ck := range owner.cookies {
			r.AddCookie(&http.Cookie{Name: ck.Name, Value: ck.Value}) //nolint:gosec // A test sends the cookie it got.
		}
		r.Header.Set("X-CSRF-Token", owner.cookies["wishlist_csrf"].Value)
		r.Header.Set("Origin", origin)
	})
	if res.Status != http.StatusUnauthorized {
		t.Errorf("the cookie session on /api/mcp = %d %s, want 401", res.Status, res.Body)
	}
}

func TestMCPFailedTokensAreRateLimited(t *testing.T) {
	t.Parallel()
	e := newEnv(t, func(c *config.Config) { c.AuthAttempts = 3 })
	var last response
	for range 6 {
		last = e.rpc("wl_"+strings.Repeat("B", 43), "tools/list", nil)
	}
	if last.Status != http.StatusTooManyRequests || last.Header.Get("Retry-After") == "" {
		t.Errorf("after many failures = %d %v, want 429 with Retry-After", last.Status, last.Header)
	}
}

func TestMCPReadTokenReadsAndIsRefusedWrites(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	owner := e.client()
	owner.signup("ada@example.com")
	list := owner.createList("Birthday")
	wish := owner.createWish(list, map[string]any{"title": "Book"})
	tok := owner.createToken("Reader", "read")

	var tools struct {
		Result struct {
			Tools []struct {
				Name string `json:"name"`
			} `json:"tools"`
		} `json:"result"`
	}
	res := e.rpc(tok.Token, "tools/list", nil)
	res.decode(t, &tools)
	var names []string
	for _, tl := range tools.Result.Tools {
		names = append(names, tl.Name)
	}
	if strings.Join(names, ",") != "get_list,list_lists" && strings.Join(names, ",") != "list_lists,get_list" {
		t.Errorf("a read token sees the tools %v, want list_lists and get_list", names)
	}

	var lists struct {
		Lists []listOut `json:"lists"`
	}
	e.call(tok.Token, "list_lists", nil).structured(t, &lists)
	if len(lists.Lists) != 1 || lists.Lists[0].ID != list.Id.String() || lists.Lists[0].WishCount != 1 {
		t.Errorf("list_lists = %+v", lists)
	}
	var detail struct {
		List   listOut   `json:"list"`
		Wishes []wishOut `json:"wishes"`
	}
	e.call(tok.Token, "get_list", map[string]any{"list_id": list.Id.String()}).structured(t, &detail)
	if detail.List.Title != "Birthday" || len(detail.Wishes) != 1 || detail.Wishes[0].ID != wish.Id.String() {
		t.Errorf("get_list = %+v", detail)
	}

	// A write tool is refused and audited, and nothing changed.
	res2 := e.call(tok.Token, "create_wish", map[string]any{"list_id": list.Id.String(), "title": "Sneaky", "description": "private text"})
	if !res2.Result.IsError || !strings.Contains(res2.text(), "scope read") {
		t.Errorf("create_wish with a read token = %s", res2.raw)
	}
	if got := owner.get("/lists/" + list.Id.String()); contains(got.Body, "Sneaky") {
		t.Errorf("the refused call changed the list: %s", got.Body)
	}
	refusals := owner.refusals()
	if len(refusals) != 1 || refusals[0].Reason != "scope" || refusals[0].Tool != "create_wish" ||
		refusals[0].TokenName != "Reader" || refusals[0].TokenId == nil || *refusals[0].TokenId != tok.Id {
		t.Fatalf("refusals = %+v, want one with the reason scope", refusals)
	}
	if got := e.counter("wishlist_mcp_refusals_total"); got != 1 {
		t.Errorf("refusals counter = %v", got)
	}
	raw, _ := json.Marshal(refusals)
	if contains(raw, "Sneaky", "private text") {
		t.Errorf("the audit holds the arguments: %s", raw)
	}
}

func TestMCPWriteTokenChangesWishes(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	owner := e.client()
	owner.signup("ada@example.com")
	list := owner.createList("Birthday")
	tok := owner.createToken("Writer", "write")

	var tools struct {
		Result struct {
			Tools []struct{ Name string } `json:"tools"`
		} `json:"result"`
	}
	e.rpc(tok.Token, "tools/list", nil).decode(t, &tools)
	if len(tools.Result.Tools) != 7 {
		t.Errorf("a write token sees %d tools, want 7", len(tools.Result.Tools))
	}

	var created wishOut
	e.call(tok.Token, "create_wish", map[string]any{
		"list_id": list.Id.String(), "title": "Headphones", "price_cents": 19900, "priority": 2,
	}).structured(t, &created)
	if created.Title != "Headphones" {
		t.Fatalf("created = %+v", created)
	}
	var detail gen.ListDetail
	owner.get("/lists/"+list.Id.String()).decode(t, &detail)
	if len(detail.Wishes) != 1 || detail.Wishes[0].Title != "Headphones" || detail.Wishes[0].Priority != 2 || *detail.Wishes[0].PriceCents != 19900 {
		t.Fatalf("after create = %+v", detail.Wishes)
	}

	e.call(tok.Token, "update_wish", map[string]any{"wish_id": created.ID, "title": "Better headphones", "clear_price": true}).structured(t, &created)
	owner.get("/lists/"+list.Id.String()).decode(t, &detail)
	if detail.Wishes[0].Title != "Better headphones" || detail.Wishes[0].PriceCents != nil {
		t.Errorf("after update = %+v", detail.Wishes[0])
	}

	var newList listOut
	e.call(tok.Token, "create_list", map[string]any{"title": "Christmas", "event_date": "2027-12-24"}).structured(t, &newList)
	e.call(tok.Token, "update_list", map[string]any{"list_id": newList.ID, "occasion": "Family"}).structured(t, &newList)
	var lists gen.ListPage
	owner.get("/lists").decode(t, &lists)
	if len(lists.Items) != 2 || lists.Items[0].Title != "Christmas" || lists.Items[0].Occasion != "Family" || lists.Items[0].EventDate == nil {
		t.Errorf("lists = %+v", lists.Items)
	}
	if lists.Items[0].ShareToken != nil {
		t.Error("a list made over MCP is shared")
	}

	e.call(tok.Token, "delete_wish", map[string]any{"wish_id": created.ID}).structured(t, &struct{}{})
	owner.get("/lists/"+list.Id.String()).decode(t, &detail)
	if len(detail.Wishes) != 0 {
		t.Errorf("after delete = %+v", detail.Wishes)
	}
	if n := len(owner.refusals()); n != 0 {
		t.Errorf("%d refusals for calls that were allowed", n)
	}

	// The token was used: last_used_at shows, at the precision of a minute.
	var page gen.ApiTokenPage
	owner.get("/tokens").decode(t, &page)
	if page.Items[0].LastUsedAt == nil {
		t.Error("last_used_at is empty after the calls")
	}
}

func TestMCPRefusalsAreAuditedWithoutContent(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	owner, other := e.client(), e.client()
	owner.signup("ada@example.com")
	other.signup("bob@example.com")
	foreign := other.createList("Bob's list")
	foreignWish := other.createWish(foreign, map[string]any{"title": "Bob's wish"})
	tok := owner.createToken("Writer", "write")
	mine := owner.createList("Mine")

	// Another owner's list and wish look like nothing.
	for tool, args := range map[string]map[string]any{
		"get_list":    {"list_id": foreign.Id.String()},
		"update_wish": {"wish_id": foreignWish.Id.String(), "title": "Stolen secret"},
		"delete_wish": {"wish_id": foreignWish.Id.String()},
	} {
		res := e.call(tok.Token, tool, args)
		if !res.Result.IsError || contains(res.raw, "Bob's", "Stolen secret") {
			t.Errorf("%s on a foreign object = %s", tool, res.raw)
		}
	}
	// An argument that fails validation.
	res := e.call(tok.Token, "create_wish", map[string]any{"list_id": mine.Id.String(), "title": " ", "description": "very private text"})
	if !res.Result.IsError || !strings.Contains(res.text(), "title: required") {
		t.Errorf("create_wish with an empty title = %s", res.raw)
	}
	res = e.call(tok.Token, "get_list", map[string]any{"list_id": "not-a-uuid"})
	if !res.Result.IsError {
		t.Errorf("get_list with a bad id = %s", res.raw)
	}

	refusals := owner.refusals()
	got := map[string]int{}
	for _, r := range refusals {
		got[r.Tool+"/"+r.Reason]++
	}
	want := map[string]int{
		"get_list/not_found": 1, "update_wish/not_found": 1, "delete_wish/not_found": 1,
		"create_wish/invalid_input": 1, "get_list/invalid_input": 1,
	}
	for k, n := range want {
		if got[k] != n {
			t.Errorf("refusals %s = %d, want %d (all: %v)", k, got[k], n, got)
		}
	}
	raw, _ := json.Marshal(refusals)
	if contains(raw, "very private text", "Stolen secret", "Bob's") {
		t.Errorf("the audit holds content: %s", raw)
	}
	// Bob sees nothing of it.
	if n := len(other.refusals()); n != 0 {
		t.Errorf("another owner sees %d refusals", n)
	}
	if res := other.get("/lists/" + foreign.Id.String()); !contains(res.Body, "Bob's wish") {
		t.Errorf("the foreign wish changed: %s", res.Body)
	}
}

func TestMCPNeverShowsWhatGuestsTook(t *testing.T) {
	t.Parallel()
	f := newShared(t)
	tok := f.owner.createToken("Reader", "read")
	priced := f.owner.createWish(f.list, map[string]any{"title": "Bike", "price_cents": 1000})

	g := f.env.client()
	f.view(t, g)
	if res := g.put(f.path(f.triple), map[string]any{"quantity": 2, "name": "Zebediah"}); res.Status != http.StatusOK {
		t.Fatalf("reserve = %d %s", res.Status, res.Body)
	}
	pledge := "/shared/" + f.token + "/wishes/" + priced.Id.String() + "/pledge"
	if res := g.put(pledge, map[string]any{"amount_cents": 400, "name": "Yolanda"}); res.Status != http.StatusOK {
		t.Fatalf("pledge = %d %s", res.Status, res.Body)
	}

	res := f.env.call(tok.Token, "get_list", map[string]any{"list_id": f.list.Id.String()})
	var detail struct {
		Wishes []wishOut `json:"wishes"`
	}
	res.structured(t, &detail)
	if len(detail.Wishes) != 3 {
		t.Fatalf("wishes = %+v", detail.Wishes)
	}
	// The raw JSON, as a client reads it, holds none of the names of the guest side.
	var generic map[string]any
	res.structured(t, &generic)
	keys := map[string]bool{}
	var walk func(v any)
	walk = func(v any) {
		switch x := v.(type) {
		case map[string]any:
			for k, child := range x {
				keys[k] = true
				walk(child)
			}
		case []any:
			for _, child := range x {
				walk(child)
			}
		}
	}
	walk(generic)
	for _, forbidden := range []string{"available", "mine", "pledges", "pledged_cents"} {
		if keys[forbidden] {
			t.Errorf("get_list has the key %q", forbidden)
		}
	}
	if contains(res.raw, "Zebediah", "Yolanda", "available", "pledge", "reserv") {
		t.Errorf("get_list shows a trace of what guests took: %s", res.raw)
	}
	// Nor does it show the link of the list.
	if contains(res.raw, f.token) {
		t.Errorf("get_list shows the share token: %s", res.raw)
	}
	all := f.env.call(tok.Token, "list_lists", nil)
	if contains(all.raw, f.token, "reserv", "pledge") {
		t.Errorf("list_lists shows a trace: %s", all.raw)
	}
}

func TestMCPChecksTheOrigin(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	owner := e.client()
	owner.signup("ada@example.com")
	tok := owner.createToken("Reader", "read")

	foreign := e.rpc(tok.Token, "tools/list", nil, func(r *http.Request) { r.Header.Set("Origin", "https://evil.example") })
	if foreign.Status != http.StatusForbidden || foreign.code(t) != gen.OriginNotAllowed {
		t.Errorf("a foreign Origin = %d %s, want 403 origin_not_allowed", foreign.Status, foreign.Body)
	}
	if res := e.rpc(tok.Token, "tools/list", nil); res.Status != http.StatusOK {
		t.Errorf("no Origin = %d %s, want 200", res.Status, res.Body)
	}
	allowed := e.rpc(tok.Token, "tools/list", nil, func(r *http.Request) { r.Header.Set("Origin", origin) })
	if allowed.Status != http.StatusOK {
		t.Errorf("an allowed Origin = %d %s, want 200", allowed.Status, allowed.Body)
	}
	// The exception is for /api/mcp alone: a writing request elsewhere still needs an Origin.
	req, err := http.NewRequestWithContext(t.Context(), http.MethodPost, e.server.URL+"/api/auth/login", strings.NewReader("{}"))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	_ = res.Body.Close()
	if res.StatusCode != http.StatusForbidden {
		t.Errorf("login without Origin = %d, want 403", res.StatusCode)
	}
}

func TestAnAPITokenOpensNothingElse(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	owner := e.client()
	owner.signup("ada@example.com")
	tok := owner.createToken("Writer", "write")

	for _, path := range []string{"/lists", "/tokens", "/me"} {
		req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, e.server.URL+"/api"+path, nil)
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Authorization", "Bearer "+tok.Token)
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		_ = res.Body.Close()
		if res.StatusCode != http.StatusUnauthorized {
			t.Errorf("GET %s with a token = %d, want 401", path, res.StatusCode)
		}
	}
}

func TestOldRefusalsAreDeleted(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	owner := e.client()
	owner.signup("ada@example.com")
	tok := owner.createToken("Reader", "read")
	e.call(tok.Token, "create_wish", map[string]any{"list_id": "11111111-1111-7111-8111-111111111111", "title": "x"})
	if n := len(owner.refusals()); n != 1 {
		t.Fatalf("refusals = %d, want 1", n)
	}
	e.clock.Advance(91 * 24 * time.Hour)
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan struct{})
	go func() {
		defer close(done)
		e.app.Auth.RunCleanup(ctx, 10*time.Millisecond)
	}()
	count := func() int {
		var n int
		if err := e.pool.QueryRow(t.Context(), "SELECT count(*) FROM mcp_refusals").Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	deadline := time.Now().Add(5 * time.Second)
	for count() > 0 && time.Now().Before(deadline) {
		time.Sleep(20 * time.Millisecond)
	}
	cancel()
	<-done
	if n := count(); n != 0 {
		t.Errorf("refusals after the clean-up = %d, want 0", n)
	}
}
