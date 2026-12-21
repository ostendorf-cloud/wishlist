// SPDX-License-Identifier: Apache-2.0

package app_test

import (
	"encoding/json"
	"net/http"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/ostendorf-cloud/wishlist/internal/api/gen"
)

func (f sharedFixture) commentsPath(w gen.Wish) string {
	return "/shared/" + f.token + "/wishes/" + w.Id.String() + "/comments"
}

// comment writes a comment as a guest and returns the wish as the guest sees it.
func (f sharedFixture) comment(t *testing.T, c *client, w gen.Wish, body, name string) gen.SharedWish {
	t.Helper()
	in := map[string]any{"body": body}
	if name != "" {
		in["name"] = name
	}
	res := c.post(f.commentsPath(w), in)
	if res.Status != http.StatusCreated {
		t.Fatalf("comment = %d %s", res.Status, res.Body)
	}
	var out gen.SharedWish
	res.decode(t, &out)
	return out
}

func (f sharedFixture) listComments(t *testing.T) []gen.Comment {
	t.Helper()
	res := f.owner.get("/lists/" + f.list.Id.String() + "/comments")
	if res.Status != http.StatusOK {
		t.Fatalf("list comments = %d %s", res.Status, res.Body)
	}
	var page gen.CommentPage
	res.decode(t, &page)
	if page.Truncated {
		t.Fatal("the list is truncated")
	}
	return page.Items
}

func (f sharedFixture) answer(t *testing.T, id gen.Comment, body string) gen.Answer {
	t.Helper()
	res := f.owner.post("/comments/"+id.Id.String()+"/answers", map[string]any{"body": body})
	if res.Status != http.StatusCreated {
		t.Fatalf("answer = %d %s", res.Status, res.Body)
	}
	var a gen.Answer
	res.decode(t, &a)
	return a
}

func TestGuestCommentsAndDeletes(t *testing.T) {
	t.Parallel()
	f := newShared(t)
	g := f.env.client()

	w := f.comment(t, g, f.single, "  Does it come in blue?  ", " Grandma ")
	if len(w.Comments) != 1 || w.Comments[0].Body != "Does it come in blue?" || w.Comments[0].Name != "Grandma" || len(w.Comments[0].Answers) != 0 {
		t.Fatalf("after the comment = %+v", w.Comments)
	}
	if _, ok := g.cookies["wishlist_guest"]; !ok {
		t.Error("the first comment did not mint the guest key")
	}
	// The comment is on its wish in the shared list, and only there.
	l := f.view(t, g)
	if got := find(t, l, f.single).Comments; len(got) != 1 || got[0].Id != w.Comments[0].Id {
		t.Errorf("the shared list shows %+v", got)
	}
	if got := find(t, l, f.triple).Comments; got == nil || len(got) != 0 {
		t.Errorf("the other wish shows %#v, want an empty list", got)
	}

	// A second comment keeps the order, and a name is optional.
	w = f.comment(t, g, f.single, "And in red?", "")
	if len(w.Comments) != 2 || w.Comments[1].Name != "" {
		t.Errorf("after the second comment = %+v", w.Comments)
	}

	res := g.delete(f.commentsPath(f.single) + "/" + w.Comments[0].Id.String())
	if res.Status != http.StatusOK {
		t.Fatalf("delete = %d %s", res.Status, res.Body)
	}
	res.decode(t, &w)
	if len(w.Comments) != 1 || w.Comments[0].Body != "And in red?" {
		t.Errorf("after the delete = %+v", w.Comments)
	}
	if res := g.delete(f.commentsPath(f.single) + "/" + w.Comments[0].Id.String()); res.Status != http.StatusOK {
		t.Fatalf("delete of the last = %d %s", res.Status, res.Body)
	}
	if got := find(t, f.view(t, g), f.single).Comments; len(got) != 0 {
		t.Errorf("a deleted comment is still there: %+v", got)
	}
}

func TestCommentsAreAPrivateThread(t *testing.T) {
	t.Parallel()
	f := newShared(t)
	a, b := f.env.client(), f.env.client()
	f.view(t, b)

	mine := f.comment(t, a, f.single, "A asks", "A").Comments[0]
	cs := f.listComments(t)
	if len(cs) != 1 {
		t.Fatalf("owner sees %d comments", len(cs))
	}
	f.answer(t, cs[0], "The owner answers A")

	seen := find(t, f.view(t, a), f.single).Comments
	if len(seen) != 1 || len(seen[0].Answers) != 1 || seen[0].Answers[0].Body != "The owner answers A" {
		t.Fatalf("A sees %+v", seen)
	}
	if got := find(t, f.view(t, b), f.single).Comments; len(got) != 0 {
		t.Errorf("B sees %+v", got)
	}

	// B cannot delete the comment of A, and it stays.
	res := b.delete(f.commentsPath(f.single) + "/" + mine.Id.String())
	if res.Status != http.StatusNotFound || res.code(t) != gen.NotFound {
		t.Errorf("B deletes the comment of A = %d %s, want 404", res.Status, res.Body)
	}
	if got := find(t, f.view(t, a), f.single).Comments; len(got) != 1 {
		t.Errorf("the comment of A changed: %+v", got)
	}

	// The comment of A is not found on another wish of the same list.
	if res := a.delete(f.commentsPath(f.triple) + "/" + mine.Id.String()); res.Status != http.StatusNotFound {
		t.Errorf("delete through another wish = %d, want 404", res.Status)
	}
}

func TestCommentsWithoutAKey(t *testing.T) {
	t.Parallel()
	f := newShared(t)
	a := f.env.client()
	c := f.comment(t, a, f.single, "Hello", "").Comments[0]

	visitor := f.env.client()
	if got := find(t, f.view(t, visitor), f.single).Comments; len(got) != 0 {
		t.Errorf("a visitor sees %+v", got)
	}
	// A visitor without a cookie cannot delete.
	fresh := f.env.client()
	if res := fresh.delete(f.commentsPath(f.single) + "/" + c.Id.String()); res.Status != http.StatusNotFound {
		t.Errorf("delete without a key = %d %s, want 404", res.Status, res.Body)
	}
	if _, ok := fresh.cookies["wishlist_guest"]; ok {
		t.Error("a delete minted a key")
	}
}

func TestOwnerReadsAnswersAndDeletesComments(t *testing.T) {
	t.Parallel()
	f := newShared(t)
	a, b := f.env.client(), f.env.client()
	f.comment(t, a, f.single, "First of A", "Ottilie")
	f.comment(t, b, f.triple, "First of B", "")
	f.comment(t, a, f.single, "Second of A", "Ottilie")

	cs := f.listComments(t)
	if len(cs) != 3 {
		t.Fatalf("owner sees %d comments, want 3: %+v", len(cs), cs)
	}
	perWish := map[string][]string{}
	for _, c := range cs {
		perWish[c.WishId.String()] = append(perWish[c.WishId.String()], c.Name+":"+c.Body)
		if c.Answers == nil {
			t.Errorf("comment %v has no answer list", c.Id)
		}
	}
	if got := perWish[f.single.Id.String()]; len(got) != 2 || got[0] != "Ottilie:First of A" || got[1] != "Ottilie:Second of A" {
		t.Errorf("wish 1 comments = %v", got)
	}
	if got := perWish[f.triple.Id.String()]; len(got) != 1 || got[0] != ":First of B" {
		t.Errorf("wish 2 comments = %v", got)
	}

	first := cs[0]
	one := f.answer(t, first, "  One  ")
	two := f.answer(t, first, "Two")
	if one.Body != "One" || one.Id == two.Id {
		t.Errorf("answers = %+v %+v", one, two)
	}
	cs = f.listComments(t)
	if len(cs[0].Answers) != 2 || cs[0].Answers[0].Body != "One" || cs[0].Answers[1].Body != "Two" || len(cs[1].Answers) != 0 {
		t.Errorf("answers in the list = %+v", cs)
	}
	if got := find(t, f.view(t, a), f.single).Comments; len(got[0].Answers) != 2 {
		t.Errorf("A sees %+v", got)
	}

	if res := f.owner.delete("/comments/" + first.Id.String()); res.Status != http.StatusNoContent {
		t.Fatalf("delete = %d %s", res.Status, res.Body)
	}
	if got := f.listComments(t); len(got) != 2 {
		t.Errorf("owner sees %d comments after the delete, want 2", len(got))
	}
	if got := find(t, f.view(t, a), f.single).Comments; len(got) != 1 || got[0].Body != "Second of A" {
		t.Errorf("A sees %+v after the delete", got)
	}
	if res := f.owner.delete("/comments/" + first.Id.String()); res.Status != http.StatusNotFound {
		t.Errorf("a second delete = %d, want 404", res.Status)
	}
}

func TestCommentOwnerIsolation(t *testing.T) {
	t.Parallel()
	f := newShared(t)
	a := f.env.client()
	c := f.comment(t, a, f.single, "Hello", "A").Comments[0]
	f.answer(t, f.listComments(t)[0], "Hi")

	other := f.env.client()
	other.signup("b@example.com")
	list, id := "/lists/"+f.list.Id.String()+"/comments", c.Id.String()
	if res := other.get(list); res.Status != http.StatusNotFound || res.code(t) != gen.NotFound {
		t.Errorf("list comments of another owner = %d %s, want 404", res.Status, res.Body)
	}
	if res := other.post("/comments/"+id+"/answers", map[string]any{"body": "planted"}); res.Status != http.StatusNotFound {
		t.Errorf("answer of another owner = %d %s, want 404", res.Status, res.Body)
	}
	if res := other.delete("/comments/" + id); res.Status != http.StatusNotFound {
		t.Errorf("delete of another owner = %d %s, want 404", res.Status, res.Body)
	}
	if got := f.listComments(t); len(got) != 1 || len(got[0].Answers) != 1 {
		t.Errorf("the comments changed: %+v", got)
	}

	// Without a session, and without the CSRF token.
	anon := f.env.client()
	for name, res := range map[string]response{
		"list":   anon.get(list),
		"answer": anon.post("/comments/"+id+"/answers", map[string]any{"body": "x"}),
		"delete": anon.delete("/comments/" + id),
	} {
		if res.Status != http.StatusUnauthorized {
			t.Errorf("%s without a session = %d, want 401", name, res.Status)
		}
	}
	f.owner.noCSRF = true
	for name, res := range map[string]response{
		"answer": f.owner.post("/comments/"+id+"/answers", map[string]any{"body": "x"}),
		"delete": f.owner.delete("/comments/" + id),
	} {
		if res.Status != http.StatusForbidden {
			t.Errorf("%s without the CSRF token = %d, want 403", name, res.Status)
		}
	}
	f.owner.noCSRF = false
	if res := f.owner.get("/lists/00000000-0000-0000-0000-000000000000/comments"); res.Status != http.StatusNotFound {
		t.Errorf("an unknown list = %d, want 404", res.Status)
	}
}

func TestCommentValidationAndLimits(t *testing.T) {
	t.Parallel()
	f := newShared(t)
	g := f.env.client()
	runes := func(n int) string { return strings.Repeat("ä", n) }

	for name, tt := range map[string]struct {
		body   map[string]any
		field  string
		status int
		code   gen.FieldErrorCode
	}{
		"empty":         {map[string]any{"body": ""}, "body", 400, gen.Required},
		"white space":   {map[string]any{"body": " \n\t "}, "body", 400, gen.Required},
		"too long":      {map[string]any{"body": runes(1001)}, "body", 400, gen.TooLong},
		"a long name":   {map[string]any{"body": "x", "name": runes(61)}, "name", 400, gen.TooLong},
		"no body":       {map[string]any{"name": "x"}, "body", 400, gen.Required},
		"limit of 1000": {map[string]any{"body": runes(1000), "name": runes(60)}, "", 201, ""},
	} {
		res := g.post(f.commentsPath(f.single), tt.body)
		if res.Status != tt.status {
			t.Errorf("%s = %d %s, want %d", name, res.Status, res.Body, tt.status)
			continue
		}
		if tt.field == "" {
			continue
		}
		var p gen.Problem
		res.decode(t, &p)
		if p.Code != gen.ValidationFailed || p.Errors == nil || len(*p.Errors) != 1 || (*p.Errors)[0].Field != tt.field || (*p.Errors)[0].Code != tt.code {
			t.Errorf("%s = %s, want %s %s", name, res.Body, tt.field, tt.code)
		}
	}

	// Answers: the same rules.
	g2 := f.env.client()
	c := f.comment(t, g2, f.single, "Q", "").Comments[0]
	cs := f.listComments(t)
	var target gen.Comment
	for _, x := range cs {
		if x.Id == c.Id {
			target = x
		}
	}
	for name, tt := range map[string]struct {
		body  string
		code  gen.FieldErrorCode
		field string
	}{"empty": {"", gen.Required, "body"}, "white space": {"  ", gen.Required, "body"}, "too long": {runes(1001), gen.TooLong, "body"}} {
		res := f.owner.post("/comments/"+target.Id.String()+"/answers", map[string]any{"body": tt.body})
		var p gen.Problem
		res.decode(t, &p)
		if res.Status != http.StatusBadRequest || p.Errors == nil || len(*p.Errors) != 1 || (*p.Errors)[0].Code != tt.code {
			t.Errorf("answer %s = %d %s", name, res.Status, res.Body)
		}
	}
	if res := f.owner.post("/comments/"+target.Id.String()+"/answers", map[string]any{"body": runes(1000)}); res.Status != http.StatusCreated {
		t.Errorf("an answer of 1000 runes = %d %s", res.Status, res.Body)
	}
	if res := f.owner.post("/comments/00000000-0000-0000-0000-000000000000/answers", map[string]any{"body": "x"}); res.Status != http.StatusNotFound {
		t.Errorf("an answer to an unknown comment = %d, want 404", res.Status)
	}
}

func TestCommentUnknownTargets(t *testing.T) {
	t.Parallel()
	f := newShared(t)
	g := f.env.client()
	body := map[string]any{"body": "Hello"}

	if res := g.post("/shared/"+f.token+"/wishes/00000000-0000-0000-0000-000000000000/comments", body); res.Status != http.StatusNotFound {
		t.Errorf("an unknown wish = %d, want 404", res.Status)
	}
	if res := g.post("/shared/wrong-token-1234/wishes/"+f.single.Id.String()+"/comments", body); res.Status != http.StatusNotFound {
		t.Errorf("a wrong token = %d, want 404", res.Status)
	}
	// A list without a share token.
	other := f.owner.createList("Private")
	hidden := f.owner.createWish(other, map[string]any{"title": "Hidden"})
	if res := g.post("/shared/"+f.token+"/wishes/"+hidden.Id.String()+"/comments", body); res.Status != http.StatusNotFound {
		t.Errorf("a wish of a list without a link = %d, want 404", res.Status)
	}
	// An archived wish.
	if res := f.owner.patch("/wishes/"+f.triple.Id.String(), map[string]any{"archived": true}); res.Status != http.StatusOK {
		t.Fatalf("archive = %d", res.Status)
	}
	if res := g.post(f.commentsPath(f.triple), body); res.Status != http.StatusNotFound {
		t.Errorf("an archived wish = %d, want 404", res.Status)
	}
	// An archived list.
	if res := f.owner.patch("/lists/"+f.list.Id.String(), map[string]any{"archived": true}); res.Status != http.StatusOK {
		t.Fatalf("archive list = %d", res.Status)
	}
	if res := g.post(f.commentsPath(f.single), body); res.Status != http.StatusNotFound {
		t.Errorf("an archived list = %d, want 404", res.Status)
	}
}

func TestClosedListStillTakesComments(t *testing.T) {
	t.Parallel()
	f := newShared(t)
	if res := f.owner.patch("/lists/"+f.list.Id.String(), map[string]any{"reserve_open": false}); res.Status != http.StatusOK {
		t.Fatalf("close = %d", res.Status)
	}
	g := f.env.client()
	if w := f.comment(t, g, f.single, "Still here", ""); len(w.Comments) != 1 {
		t.Errorf("comments = %+v", w.Comments)
	}
}

func TestCommentCaps(t *testing.T) {
	t.Parallel()
	f := newShared(t)
	g := f.env.client()
	for i := range 50 {
		if res := g.post(f.commentsPath(f.single), map[string]any{"body": "c"}); res.Status != http.StatusCreated {
			t.Fatalf("comment %d = %d %s", i+1, res.Status, res.Body)
		}
	}
	res := g.post(f.commentsPath(f.single), map[string]any{"body": "one too many"})
	if res.Status != http.StatusConflict || res.code(t) != gen.CommentLimit {
		t.Errorf("the 51st comment = %d %s, want 409 comment_limit", res.Status, res.Body)
	}
	// The cap is per guest and wish.
	if res := g.post(f.commentsPath(f.triple), map[string]any{"body": "c"}); res.Status != http.StatusCreated {
		t.Errorf("a comment on another wish = %d", res.Status)
	}
	if res := f.env.client().post(f.commentsPath(f.single), map[string]any{"body": "c"}); res.Status != http.StatusCreated {
		t.Errorf("a comment of another guest = %d", res.Status)
	}

	cs := f.listComments(t)
	target := cs[0]
	for i := range 50 {
		if res := f.owner.post("/comments/"+target.Id.String()+"/answers", map[string]any{"body": "a"}); res.Status != http.StatusCreated {
			t.Fatalf("answer %d = %d %s", i+1, res.Status, res.Body)
		}
	}
	res = f.owner.post("/comments/"+target.Id.String()+"/answers", map[string]any{"body": "one too many"})
	if res.Status != http.StatusConflict || res.code(t) != gen.AnswerLimit {
		t.Errorf("the 51st answer = %d %s, want 409 answer_limit", res.Status, res.Body)
	}
	if got := find(t, f.view(t, g), f.single).Comments; len(got) != 50 || len(got[0].Answers) != 50 {
		t.Errorf("the guest sees %d comments, %d answers on the first", len(got), len(got[0].Answers))
	}
}

func TestDeletingAWishOrAListRemovesItsComments(t *testing.T) {
	t.Parallel()
	f := newShared(t)
	g := f.env.client()
	f.comment(t, g, f.single, "On the first", "")
	f.comment(t, g, f.triple, "On the second", "")
	for _, c := range f.listComments(t) {
		f.answer(t, c, "Answer")
	}
	count := func(table string) int {
		t.Helper()
		conn, err := pgx.Connect(t.Context(), f.env.dbURL)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = conn.Close(t.Context()) }()
		var n int
		if err := conn.QueryRow(t.Context(), "SELECT count(*) FROM "+table).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	if count("comments") != 2 || count("comment_answers") != 2 {
		t.Fatalf("rows = %d comments, %d answers, want 2 and 2", count("comments"), count("comment_answers"))
	}
	if res := f.owner.delete("/wishes/" + f.single.Id.String()); res.Status != http.StatusNoContent {
		t.Fatalf("delete wish = %d", res.Status)
	}
	if count("comments") != 1 || count("comment_answers") != 1 {
		t.Errorf("after the wish: %d comments, %d answers, want 1 and 1", count("comments"), count("comment_answers"))
	}
	if res := f.owner.delete("/lists/" + f.list.Id.String()); res.Status != http.StatusNoContent {
		t.Fatalf("delete list = %d", res.Status)
	}
	if count("comments") != 0 || count("comment_answers") != 0 {
		t.Errorf("after the list: %d comments, %d answers, want none", count("comments"), count("comment_answers"))
	}
}

// TestTheOwnerNeverSeesWhoReserved reads the comments of a guest who reserved and of one who did not.
func TestTheOwnerNeverSeesWhoReserved(t *testing.T) {
	t.Parallel()
	f := newShared(t)
	g1, g2 := f.env.client(), f.env.client()
	f.view(t, g1)
	if res := g1.put(f.path(f.triple), map[string]any{"quantity": 2, "name": "Zebediah"}); res.Status != http.StatusOK {
		t.Fatalf("reserve = %d %s", res.Status, res.Body)
	}
	f.comment(t, g1, f.single, "The first question", "Ottilie")
	f.comment(t, g2, f.single, "The second question", "Cornelius")

	list := "/lists/" + f.list.Id.String() + "/comments"
	res := f.owner.get(list)
	if res.Status != http.StatusOK {
		t.Fatalf("%s = %d", list, res.Status)
	}
	var page gen.CommentPage
	res.decode(t, &page)
	answer := f.owner.post("/comments/"+page.Items[0].Id.String()+"/answers", map[string]any{"body": "The answer"})
	if answer.Status != http.StatusCreated {
		t.Fatalf("answer = %d %s", answer.Status, answer.Body)
	}
	res = f.owner.get(list) // The list again, now with an answer.

	for name, body := range map[string][]byte{"the comments": res.Body, "the answer": answer.Body} {
		if contains(body, "Zebediah", "reservation", "taken", "available", "bought", "mine", "guest") {
			t.Errorf("%s show a trace of a reservation: %s", name, body)
		}
	}
	if !contains(res.Body, "Ottilie") || !contains(res.Body, "Cornelius") {
		t.Errorf("the owner does not see the names of the comments: %s", res.Body)
	}
	for _, path := range []string{"/lists", "/lists/" + f.list.Id.String(), "/wishes/" + f.single.Id.String(), "/me"} {
		if body := f.owner.get(path).Body; contains(body, "Zebediah", "reservation", "taken", "available", "bought", "mine", "guest") {
			t.Errorf("%s shows a trace of a reservation: %s", path, body)
		}
	}

	// The comments of both guests have the same keys, so nothing tells which guest reserved.
	var raw struct {
		Items []map[string]json.RawMessage `json:"items"`
	}
	if err := json.Unmarshal(res.Body, &raw); err != nil || len(raw.Items) != 2 {
		t.Fatalf("decode %s: %v", res.Body, err)
	}
	keys := func(m map[string]json.RawMessage) string {
		out := make([]string, 0, len(m))
		for k := range m {
			out = append(out, k)
		}
		sort.Strings(out)
		return strings.Join(out, ",")
	}
	if keys(raw.Items[0]) != keys(raw.Items[1]) {
		t.Errorf("the comments have different keys: %s and %s", keys(raw.Items[0]), keys(raw.Items[1]))
	}
}

// seedComments inserts n comments on a wish through the pool, which skips the caps of the API. Every
// comment has its own guest key hash. The comments are created from start on, one second apart.
func (f sharedFixture) seedComments(t *testing.T, w gen.Wish, n int, start time.Time) {
	t.Helper()
	_, err := f.env.pool.Exec(t.Context(), `
INSERT INTO comments (id, wish_id, guest_key_hash, name, body, created_at, updated_at)
SELECT gen_random_uuid(), $1, sha256((gen_random_uuid())::text::bytea), '', 'seed ' || i,
       $2::timestamptz + i * interval '1 second', $2::timestamptz + i * interval '1 second'
FROM generate_series(1, $3::int) AS i`, w.Id, start, n)
	if err != nil {
		t.Fatalf("seed comments: %v", err)
	}
}

func TestCommentCapPerWish(t *testing.T) {
	t.Parallel()
	f := newShared(t)
	f.seedComments(t, f.single, 199, time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC))

	first := f.env.client()
	last := f.comment(t, first, f.single, "the 200th", "")
	if len(last.Comments) != 1 {
		t.Fatalf("the guest sees %d comments, want their own", len(last.Comments))
	}

	second := f.env.client()
	res := second.post(f.commentsPath(f.single), map[string]any{"body": "the 201st"})
	if res.Status != http.StatusConflict || res.code(t) != gen.CommentLimit {
		t.Fatalf("201st comment = %d %s, want 409 comment_limit", res.Status, res.Body)
	}

	// Another wish has its own count.
	f.comment(t, second, f.triple, "on the other wish", "")

	// A delete frees a slot for a third guest.
	if res := first.delete(f.commentsPath(f.single) + "/" + last.Comments[0].Id.String()); res.Status != http.StatusOK {
		t.Fatalf("delete = %d %s", res.Status, res.Body)
	}
	f.comment(t, f.env.client(), f.single, "after the delete", "")
}

func TestListCommentsTruncated(t *testing.T) {
	t.Parallel()
	f := newShared(t)
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	f.seedComments(t, f.single, 500, start)
	f.seedComments(t, f.triple, 500, start)

	list := func() gen.CommentPage {
		res := f.owner.get("/lists/" + f.list.Id.String() + "/comments")
		if res.Status != http.StatusOK {
			t.Fatalf("list comments = %d %s", res.Status, res.Body)
		}
		var page gen.CommentPage
		res.decode(t, &page)
		return page
	}
	if page := list(); len(page.Items) != 1000 || page.Truncated {
		t.Fatalf("at the limit: %d items, truncated %v, want 1000 and false", len(page.Items), page.Truncated)
	}

	// The newest comment is the one that drops out. It is seeded, since the API caps one wish at 200.
	f.seedComments(t, f.single, 1, time.Date(2028, 1, 1, 0, 0, 0, 0, time.UTC))
	page := list()
	if len(page.Items) != 1000 || !page.Truncated {
		t.Fatalf("over the limit: %d items, truncated %v, want 1000 and true", len(page.Items), page.Truncated)
	}
	for _, c := range page.Items {
		if c.Body == "seed 1" && c.CreatedAt.Year() == 2028 {
			t.Fatal("the newest comment is among the items")
		}
	}
}
