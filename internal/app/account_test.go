// SPDX-License-Identifier: Apache-2.0

package app_test

import (
	"errors"
	"maps"
	"net/http"
	"reflect"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/ostendorf-cloud/wishlist/internal/api/gen"
	"github.com/ostendorf-cloud/wishlist/internal/config"
	"github.com/ostendorf-cloud/wishlist/internal/picture/picturetest"
)

// ownerTables are all tables that hold something of an owner.
var ownerTables = []string{
	"owners", "owner_identities", "owner_totp", "owner_recovery_codes", "sessions", "api_tokens", "mcp_refusals",
	"lists", "wishes", "wish_images", "comments", "comment_answers", "reservations", "pledges",
}

func (e *env) rows() map[string]int {
	e.t.Helper()
	out := map[string]int{}
	for _, table := range ownerTables {
		out[table] = e.count("SELECT count(*) FROM " + table)
	}
	return out
}

func (c *client) deleteAccount(body any) response {
	c.env.t.Helper()
	return c.post("/me/delete", body)
}

// copy is a second browser with the same cookies, which keeps them when the first one loses its own.
func (c *client) copy() *client { return &client{env: c.env, cookies: maps.Clone(c.cookies)} }

func withPassword() map[string]any { return map[string]any{"password": password} }

func requireDeleted(t *testing.T, res response) {
	t.Helper()
	if res.Status != http.StatusNoContent || len(res.Body) != 0 {
		t.Fatalf("delete account = %d %s, want 204 without a body", res.Status, res.Body)
	}
}

// filledAccount is an owner with a shared list, two pictures, comments and two guests who took
// something.
type filledAccount struct {
	owner *client
	token string
	wish  gen.Wish
}

func fillAccount(t *testing.T, e *env, email string) filledAccount {
	t.Helper()
	owner := e.client()
	owner.signup(email)
	list := owner.createList("Birthday")
	book := owner.createWish(list, map[string]any{"title": "Book"})
	bike := owner.createWish(list, map[string]any{"title": "Bike", "price_cents": 1000})
	for _, w := range []gen.Wish{book, bike} {
		if res := owner.putRaw("/wishes/"+w.Id.String()+"/picture", octet, picturetest.PNG(2, 2)); res.Status != http.StatusOK {
			t.Fatalf("upload = %d %s", res.Status, res.Body)
		}
	}
	f := sharedFixture{env: e, owner: owner, list: list, single: book, token: owner.share(list)}

	taker, pledger := e.client(), e.client()
	f.view(t, taker)
	f.view(t, pledger)
	if res := taker.put(f.path(book), map[string]any{"quantity": 1, "name": "Grace"}); res.Status != http.StatusOK {
		t.Fatalf("reserve = %d %s", res.Status, res.Body)
	}
	pledge := "/shared/" + f.token + "/wishes/" + bike.Id.String() + "/pledge"
	if res := pledger.put(pledge, map[string]any{"amount_cents": 400, "name": "Alan"}); res.Status != http.StatusOK {
		t.Fatalf("pledge = %d %s", res.Status, res.Body)
	}
	f.comment(t, taker, book, "Which edition?", "Grace")
	f.answer(t, f.listComments(t)[0], "Any")
	return filledAccount{owner: owner, token: f.token, wish: book}
}

func TestDeleteAccountRemovesEverything(t *testing.T) {
	t.Parallel()
	store := &picturetest.Memory{}
	e := newEnvFull(t, &fakePreviewer{result: shopResult()}, store)
	a := fillAccount(t, e, "ada@example.com")
	if res := a.owner.preview("https://shop.example/p/1"); res.Status != http.StatusOK {
		t.Fatalf("preview = %d %s", res.Status, res.Body)
	}
	token := a.owner.createToken("reader", "read")
	e.call(token.Token, "create_list", map[string]any{"title": "Refused"})
	second := e.client()
	if res := e.login(second, loginBody()); res.Status != http.StatusOK {
		t.Fatalf("second login = %d %s", res.Status, res.Body)
	}
	for table, n := range e.rows() {
		// The second factor and the provider have their own tests.
		if n == 0 && table != "owner_identities" && table != "owner_totp" && table != "owner_recovery_codes" {
			t.Fatalf("the fixture has no row in %s", table)
		}
	}

	first := a.owner.copy()
	requireDeleted(t, a.owner.deleteAccount(withPassword()))

	if len(a.owner.cookies) != 0 {
		t.Errorf("cookies left: %v", a.owner.cookies)
	}
	for name, c := range map[string]*client{"the first session": first, "the second session": second} {
		if res := c.get("/me"); res.Status != http.StatusUnauthorized {
			t.Errorf("%s = %d, want 401", name, res.Status)
		}
	}
	if res := e.rpc(token.Token, "tools/list", map[string]any{}); res.Status != http.StatusUnauthorized {
		t.Errorf("the API token = %d, want 401", res.Status)
	}
	if res := e.client().get("/shared/" + a.token); res.Status != http.StatusNotFound {
		t.Errorf("the guest link = %d, want 404", res.Status)
	}
	if keys := store.Keys(); len(keys) != 0 {
		t.Errorf("objects left in the store: %v", keys)
	}
	for table, n := range e.rows() {
		if n != 0 {
			t.Errorf("%s = %d rows, want 0", table, n)
		}
	}
	if res := e.login(e.client(), loginBody()); res.Status != http.StatusUnauthorized {
		t.Errorf("login = %d %s, want 401", res.Status, res.Body)
	}
	e.client().signup("ada@example.com")
}

func TestDeleteAccountKeepsOtherOwners(t *testing.T) {
	t.Parallel()
	store := &picturetest.Memory{}
	e := newEnvWithPictures(t, store)
	other := fillAccount(t, e, "bob@example.com")
	rows, keys := e.rows(), store.Keys()
	a := fillAccount(t, e, "ada@example.com")

	requireDeleted(t, a.owner.deleteAccount(withPassword()))

	if got := e.rows(); !reflect.DeepEqual(got, rows) {
		t.Errorf("rows = %v, want those of the other owner %v", got, rows)
	}
	if got := store.Keys(); !reflect.DeepEqual(got, keys) {
		t.Errorf("objects = %v, want %v", got, keys)
	}
	if res := other.owner.get("/wishes/" + other.wish.Id.String() + "/picture"); res.Status != http.StatusOK {
		t.Errorf("the picture of the other owner = %d", res.Status)
	}
	if res := e.client().get("/shared/" + other.token); res.Status != http.StatusOK {
		t.Errorf("the guest link of the other owner = %d", res.Status)
	}
}

func TestDeleteAccountRefusals(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	c := e.client()
	c.signup(totpEmail)

	noCSRF := c.copy()
	noCSRF.noCSRF = true
	if res := e.client().deleteAccount(withPassword()); res.Status != http.StatusUnauthorized {
		t.Errorf("without a session = %d %s", res.Status, res.Body)
	}
	if res := noCSRF.deleteAccount(withPassword()); res.Status != http.StatusForbidden {
		t.Errorf("without the CSRF token = %d %s", res.Status, res.Body)
	}
	if res := c.deleteAccount(nil); res.Status != http.StatusBadRequest {
		t.Errorf("without a body = %d %s", res.Status, res.Body)
	}
	for _, body := range []map[string]any{{}, {"password": ""}, {"email": totpEmail}} {
		code, field, fieldCode := fieldOf(t, c.deleteAccount(body))
		if code != gen.ValidationFailed || field != "password" || fieldCode != gen.Required {
			t.Errorf("%v = %s %s %s, want password required", body, code, field, fieldCode)
		}
	}
	wantCode(t, c.deleteAccount(map[string]any{"password": "not the password"}), http.StatusUnauthorized, gen.Unauthenticated)

	acc := c.enableTotp()
	wantCode(t, c.deleteAccount(withPassword()), http.StatusUnauthorized, gen.TotpRequired)
	both := map[string]any{"password": password, "code": acc.code(e), "recovery_code": acc.codes[0]}
	if code, field, _ := fieldOf(t, c.deleteAccount(both)); code != gen.ValidationFailed || field != "recovery_code" {
		t.Errorf("both codes = %s %s", code, field)
	}
	for range 5 {
		wantCode(t, c.deleteAccount(map[string]any{"password": password, "code": acc.wrongCode(e)}), http.StatusUnauthorized, gen.TotpInvalid)
	}
	wantCode(t, c.deleteAccount(map[string]any{"password": password, "code": acc.code(e)}), http.StatusTooManyRequests, gen.RateLimited)

	if res := c.get("/me"); res.Status != http.StatusOK {
		t.Errorf("me = %d, want the account kept", res.Status)
	}
}

func TestDeleteAccountWithTheSecondFactor(t *testing.T) {
	t.Parallel()
	for name, factor := range map[string]func(*env, totpAccount) (string, string){
		"a code":          func(e *env, a totpAccount) (string, string) { return "code", a.code(e) },
		"a recovery code": func(_ *env, a totpAccount) (string, string) { return "recovery_code", a.codes[0] },
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			e := newEnv(t)
			c := e.client()
			c.signup(totpEmail)
			field, value := factor(e, c.enableTotp())
			requireDeleted(t, c.deleteAccount(map[string]any{"password": password, field: value}))
			for table, n := range e.rows() {
				if n != 0 {
					t.Errorf("%s = %d rows, want 0", table, n)
				}
			}
		})
	}
}

// providerSignIn signs the account of the test provider in.
func providerSignIn(t *testing.T, p *fakeProvider, c *client, claims map[string]any) response {
	t.Helper()
	return signIn{sub: "sub-1", email: "Ada@Example.com", verified: true, claims: func(m map[string]any) {
		maps.Copy(m, claims)
	}}.run(t, p, c)
}

func TestDeleteAccountThroughTheProvider(t *testing.T) {
	t.Parallel()
	p := newFakeProvider(t)
	e := newEnv(t, withOIDC(p), withRequired("groups", "Family"))
	member := map[string]any{"groups": []any{"Family"}}
	c := e.client()
	requireLanding(t, providerSignIn(t, p, c, member), origin+"/en-US/")
	before := requireSignedIn(t, c)
	c.createList("Birthday")

	for _, tt := range []struct {
		body map[string]any
		want gen.FieldErrorCode
	}{
		{map[string]any{}, gen.Required},
		{map[string]any{"password": password}, gen.Required},
		{map[string]any{"email": "bob@example.com"}, gen.InvalidFormat},
	} {
		code, field, fieldCode := fieldOf(t, c.deleteAccount(tt.body))
		if code != gen.ValidationFailed || field != "email" || fieldCode != tt.want {
			t.Errorf("%v = %s %s %s, want email %s", tt.body, code, field, fieldCode, tt.want)
		}
	}
	requireDeleted(t, c.deleteAccount(map[string]any{"email": "  ADA@EXAMPLE.COM "}))

	again := e.client()
	requireLanding(t, providerSignIn(t, p, again, member), origin+"/en-US/")
	if after := requireSignedIn(t, again); after.Id == before.Id {
		t.Error("the new account has the id of the deleted one")
	}
	var page gen.ListPage
	again.get("/lists").decode(t, &page)
	if len(page.Items) != 0 {
		t.Errorf("lists = %+v, want none", page.Items)
	}

	requireDeleted(t, again.deleteAccount(map[string]any{"email": "ada@example.com"}))
	requireLanding(t, providerSignIn(t, p, e.client(), nil), failure)
	if n := e.count("SELECT count(*) FROM owners"); n != 0 {
		t.Errorf("owners = %d, want 0", n)
	}
}

func TestDeleteAccountIsLimited(t *testing.T) {
	t.Parallel()
	p := newFakeProvider(t)
	limit := func(c *config.Config) { c.AuthAttempts = 3 }
	for name, tt := range map[string]struct {
		signIn func(*testing.T, *client)
		wrong  map[string]any
		right  map[string]any
	}{
		"with a password": {
			func(_ *testing.T, c *client) { c.signup("ada@example.com") },
			map[string]any{"password": "not the password"},
			withPassword(),
		},
		"through the provider": {
			func(t *testing.T, c *client) { requireLanding(t, providerSignIn(t, p, c, nil), origin+"/en-US/") },
			map[string]any{"email": "bob@example.com"},
			map[string]any{"email": "ada@example.com"},
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			e := newEnv(t, withOIDC(p), limit)
			c := e.client()
			tt.signIn(t, c)
			limited := false
			for range 4 {
				if res := c.deleteAccount(tt.wrong); res.Status == http.StatusTooManyRequests {
					limited = true
					break
				}
			}
			if !limited {
				t.Fatal("no attempt was limited")
			}
			wantCode(t, c.deleteAccount(tt.right), http.StatusTooManyRequests, gen.RateLimited)
			requireSignedIn(t, c)
		})
	}
}

func TestDeleteAccountWithAFailingStore(t *testing.T) {
	t.Parallel()
	store := &picturetest.Memory{}
	e := newEnvWithPictures(t, store)
	a := fillAccount(t, e, "ada@example.com")
	store.DeleteErr = errors.New("gateway down")

	requireDeleted(t, a.owner.deleteAccount(withPassword()))
	if n := e.count("SELECT count(*) FROM owners"); n != 0 {
		t.Errorf("owners = %d, want 0", n)
	}
}

// An upload that is still open while the account is deleted must not leave its file behind. The test
// holds the change of the upload open in a transaction of its own until the deletion waits for it.
func TestDeleteAccountWaitsForAnOpenUpload(t *testing.T) {
	t.Parallel()
	for name, change := range map[string]struct {
		sql string
		// onWish says that the statement changes the wish, and not the list.
		onWish bool
	}{
		"the first picture of a wish": {`UPDATE wishes SET image_key = $1 WHERE id = $2`, true},
		"a new wish with a picture": {`INSERT INTO wishes (id, list_id, title, image_key, created_at, updated_at)
			VALUES (gen_random_uuid(), $2, 'Late', $1, now(), now())`, false},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			store := &picturetest.Memory{}
			e := newEnvWithPictures(t, store)
			c := e.client()
			c.signup("ada@example.com")
			list := c.createList("Birthday")
			wish := c.createWish(list, map[string]any{"title": "Book"})
			key := uuid.NewString()
			if err := store.Put(t.Context(), key, "image/png", picturetest.PNG(1, 1)); err != nil {
				t.Fatal(err)
			}

			tx, err := e.pool.Begin(t.Context())
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = tx.Rollback(t.Context()) }()
			target := list.Id
			if change.onWish {
				target = wish.Id
			}
			if _, err := tx.Exec(t.Context(), change.sql, key, target); err != nil {
				t.Fatal(err)
			}

			done := make(chan response, 1)
			go func() { done <- c.deleteAccount(withPassword()) }()
			deadline := time.Now().Add(10 * time.Second)
			for e.count(`SELECT count(*) FROM pg_stat_activity WHERE datname = current_database() AND wait_event_type = 'Lock'`) == 0 {
				if time.Now().After(deadline) {
					t.Fatal("the deletion never waited for the open transaction")
				}
				time.Sleep(10 * time.Millisecond)
			}
			if err := tx.Commit(t.Context()); err != nil {
				t.Fatal(err)
			}

			requireDeleted(t, <-done)
			if keys := store.Keys(); len(keys) != 0 {
				t.Errorf("objects left in the store: %v", keys)
			}
		})
	}
}

// The answer says nothing about what a guest did.
func TestDeleteAccountAnswersTheSameForATakenWish(t *testing.T) {
	t.Parallel()
	answer := func(take bool) response {
		f := newShared(t)
		guest := f.env.client()
		f.view(t, guest)
		if take {
			if res := guest.put(f.path(f.single), map[string]any{"quantity": 1, "name": "Grace"}); res.Status != http.StatusOK {
				t.Fatalf("reserve = %d %s", res.Status, res.Body)
			}
		}
		res := f.owner.deleteAccount(withPassword())
		requireDeleted(t, res)
		res.Header = normalize(res.Header)
		res.Header.Del("X-Request-Id")
		return res
	}
	if taken, free := answer(true), answer(false); !reflect.DeepEqual(taken, free) {
		t.Errorf("answers differ: %+v and %+v", taken, free)
	}
}
