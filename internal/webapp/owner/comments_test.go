// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

package owner

import (
	"net/http"
	"strconv"
	"strings"
	"testing"

	"github.com/ostendorf-cloud/wishlist/internal/store"
	"github.com/ostendorf-cloud/wishlist/internal/webapp/owner/dto"
)

func commentsPath(wishID int64) string {
	return "/wishes/" + strconv.FormatInt(wishID, 10) + "/comments"
}

func replyPath(commentID int64) string {
	return "/comments/" + strconv.FormatInt(commentID, 10) + "/reply"
}

func TestTheOwnerReadsAndAnswersTheCommentsOnAWish(t *testing.T) {
	w := newWorld(t)
	w.fake.SeedComment(w.aliceWish1, "", "Among guests only", store.VisibleToGuests)

	rec := w.do(t, call{method: "GET", path: commentsPath(w.aliceWish1), owner: alice})
	if rec.Code != http.StatusOK {
		t.Fatalf("read = %d %s", rec.Code, rec.Body)
	}
	got := decodeBody[dto.CommentList](t, rec).Comments
	if len(got) != 1 || got[0].ID != w.aliceComment || got[0].Author != "Aunt Emma" ||
		got[0].Body != "Is it the blue one?" || got[0].FromOwner || got[0].ReplyTo != 0 {
		t.Fatalf("comments = %+v, want the one written for the owner and none among guests", got)
	}

	rec = w.do(t, call{method: "POST", path: replyPath(w.aliceComment), owner: alice, body: `{"body":"  Yes, the blue one. "}`})
	if rec.Code != http.StatusCreated {
		t.Fatalf("reply = %d %s", rec.Code, rec.Body)
	}
	reply := decodeBody[dto.Comment](t, rec)
	if !reply.FromOwner || reply.Body != "Yes, the blue one." || reply.ReplyTo != w.aliceComment {
		t.Errorf("reply = %+v, want an owner reply to the comment, trimmed", reply)
	}

	rec = w.do(t, call{method: "GET", path: commentsPath(w.aliceWish1), owner: alice})
	if got := decodeBody[dto.CommentList](t, rec).Comments; len(got) != 2 || got[1].ID != reply.ID {
		t.Errorf("after the reply: %+v, want the comment and the reply", got)
	}

	rec = w.do(t, call{method: "GET", path: commentsPath(w.aliceWish2), owner: alice})
	if body := rec.Body.String(); !strings.Contains(body, `"comments":[]`) {
		t.Errorf("a wish without comments = %s, want an empty list, not null", body)
	}
}

func TestTheOwnerCannotReachAForeignComment(t *testing.T) {
	w := newWorld(t)

	// Mallory's comment and wish are not alice's, whatever she sends.
	read := w.do(t, call{method: "GET", path: commentsPath(w.malloryWish), owner: alice})
	missing := w.do(t, call{method: "GET", path: commentsPath(9999), owner: alice})
	if read.Code != http.StatusNotFound || read.Body.String() != missing.Body.String() {
		t.Errorf("foreign read = %d %q, missing = %d %q, want the same refusal",
			read.Code, read.Body, missing.Code, missing.Body)
	}
	reply := w.do(t, call{method: "POST", path: replyPath(w.malloryComment), owner: alice, body: `{"body":"hi"}`})
	absent := w.do(t, call{method: "POST", path: replyPath(9999), owner: alice, body: `{"body":"hi"}`})
	if reply.Code != http.StatusNotFound || reply.Body.String() != absent.Body.String() {
		t.Errorf("foreign reply = %d %q, missing = %d %q, want the same refusal",
			reply.Code, reply.Body, absent.Code, absent.Body)
	}
	if got, _ := w.fake.OwnerComments(t.Context(), mallory, w.malloryWish); len(got) != 1 {
		t.Errorf("mallory has %d comments, want the one: a refused reply wrote nothing", len(got))
	}
}

func TestAReplyIsRefusedBeforeItReachesTheStore(t *testing.T) {
	w := newWorld(t)
	among := w.fake.SeedComment(w.aliceWish1, "Bob", "Among guests only", store.VisibleToGuests)
	cases := []struct {
		name string
		call call
		want int
		code string
	}{
		{"wrong content type", call{path: replyPath(w.aliceComment), body: `{"body":"x"}`, contentType: "text/plain"}, 415, "unsupported_media_type"},
		{"bad json", call{path: replyPath(w.aliceComment), body: `{"body":`}, 400, "invalid_argument"},
		{"unknown field", call{path: replyPath(w.aliceComment), body: `{"body":"x","author":"me"}`}, 400, "invalid_argument"},
		{"wrong type", call{path: replyPath(w.aliceComment), body: `{"body":5}`}, 400, "invalid_argument"},
		{"body missing", call{path: replyPath(w.aliceComment), body: `{}`}, 400, "invalid_argument"},
		{"body blank", call{path: replyPath(w.aliceComment), body: `{"body":"   "}`}, 400, "invalid_argument"},
		{"body too long", call{path: replyPath(w.aliceComment), body: `{"body":"` + strings.Repeat("ä", maxReply+1) + `"}`}, 400, "invalid_argument"},
		{"body at the limit counts runes", call{path: replyPath(w.aliceComment), body: `{"body":"` + strings.Repeat("ä", maxReply) + `"}`}, 201, ""},
		{"malformed id", call{path: "/comments/abc/reply", body: `{"body":"x"}`}, 404, "not_found"},
		{"a comment among guests", call{path: replyPath(among), body: `{"body":"x"}`}, 404, "not_found"},
		{"no such comment", call{path: replyPath(9999), body: `{"body":"x"}`}, 404, "not_found"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c := tc.call
			c.method, c.owner = "POST", alice
			rec := w.do(t, c)
			if rec.Code != tc.want {
				t.Fatalf("= %d %s, want %d", rec.Code, rec.Body, tc.want)
			}
			if tc.code != "" {
				if code, _ := errorCode(t, rec); code != tc.code {
					t.Errorf("code = %s, want %s", code, tc.code)
				}
			}
		})
	}

	// The field codes are keys under body, never text.
	rec := w.do(t, call{method: "POST", path: replyPath(w.aliceComment), owner: alice, body: `{"body":""}`})
	if _, details := errorCode(t, rec); len(details) != 1 || details["body"] != "required" {
		t.Errorf("details = %v, want exactly body: required", details)
	}
	rec = w.do(t, call{
		method: "POST", path: replyPath(w.aliceComment), owner: alice,
		body: `{"body":"` + strings.Repeat("a", maxReply+1) + `"}`,
	})
	if _, details := errorCode(t, rec); len(details) != 1 || details["body"] != "too_long" {
		t.Errorf("details = %v, want exactly body: too_long", details)
	}

	// Answering an answer is refused as well.
	first := w.do(t, call{method: "POST", path: replyPath(w.aliceComment), owner: alice, body: `{"body":"one"}`})
	again := w.do(t, call{method: "POST", path: replyPath(decodeBody[dto.Comment](t, first).ID), owner: alice, body: `{"body":"two"}`})
	if again.Code != http.StatusNotFound {
		t.Errorf("a reply to a reply = %d, want 404", again.Code)
	}
}
