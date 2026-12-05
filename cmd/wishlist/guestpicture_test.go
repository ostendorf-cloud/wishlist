// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

package main

// The picture of a wish through the real public handler: the owner uploads it
// over the owner API, a guest reads it by share token, and that read leaves
// nothing the owner could read.

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/ostendorf-cloud/wishlist/internal/accounts"
	"github.com/ostendorf-cloud/wishlist/internal/auth"
	"github.com/ostendorf-cloud/wishlist/internal/config"
	"github.com/ostendorf-cloud/wishlist/internal/guest"
	"github.com/ostendorf-cloud/wishlist/internal/picture/picturetest"
	"github.com/ostendorf-cloud/wishlist/internal/webapp/owner"
	"github.com/ostendorf-cloud/wishlist/internal/webapp/owner/ownertest"
)

// putPicture uploads raw bytes, which browser.do cannot send: it always
// encodes a JSON body.
func (b *browser) putPicture(path string, data []byte, token string) *httptest.ResponseRecorder {
	b.t.Helper()
	req := httptest.NewRequestWithContext(b.t.Context(), http.MethodPut, path, bytes.NewReader(data))
	req.RemoteAddr = b.addr
	req.Header.Set("X-CSRF-Token", token)
	for name, value := range b.cookies {
		req.AddCookie(&http.Cookie{Name: name, Value: value})
	}
	rec := httptest.NewRecorder()
	b.h.ServeHTTP(rec, req)
	return rec
}

func TestAGuestSeesThePictureAndTheViewLeavesNoTraceInTheLog(t *testing.T) {
	t.Parallel()
	c := &clock{t: time.Date(2026, 11, 19, 12, 0, 0, 0, time.UTC)}
	fake := ownertest.New()
	objects := &picturetest.Memory{}
	var logs bytes.Buffer
	h, err := buildHandler(slog.New(slog.NewJSONHandler(&logs, &slog.HandlerOptions{Level: slog.LevelDebug})), handlerDeps{
		owners:   fake,
		guests:   &sharedLists{owners: fake},
		pictures: objects,
		accounts: accounts.New(newFakeBackend()),
		cfg:      config.Config{RegistrationOpen: true, AllowPlainHTTP: true, Operator: testOperator},
		tune: func(cfg *auth.Config) {
			cfg.Now = c.Now
			cfg.ClientBurst, cfg.LoginBurst, cfg.CeilingBurst = 1000, 1000, 1000
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	r := rig{h: h, clock: c, owner: fake}
	o := newBrowser(t, h)
	r.register(t, o, testLogin)
	csrf := o.token()

	if rec := o.do(http.MethodPost, owner.Prefix+"/lists", map[string]any{"title": "Birthday"}, csrf); rec.Code != http.StatusCreated {
		t.Fatalf("create list = %d %s", rec.Code, rec.Body)
	}
	rec := o.do(http.MethodPost, owner.Prefix+"/lists/1/wishes", map[string]any{"title": "Book"}, csrf)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create wish = %d %s", rec.Code, rec.Body)
	}
	var wish struct {
		ID int64 `json:"id"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &wish); err != nil {
		t.Fatal(err)
	}
	data := picturetest.PNG(3, 3)
	if rec := o.putPicture(owner.Prefix+"/wishes/"+strconv.FormatInt(wish.ID, 10)+"/picture", data, csrf); rec.Code != http.StatusOK {
		t.Fatalf("upload = %d %s", rec.Code, rec.Body)
	}
	rec = o.do(http.MethodPut, owner.Prefix+"/lists/1/share", nil, csrf)
	var shared struct {
		ShareToken string `json:"share_token"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &shared); err != nil || shared.ShareToken == "" {
		t.Fatalf("share = %d %s (%v)", rec.Code, rec.Body, err)
	}
	listPath := guest.Prefix + "/lists/" + shared.ShareToken
	picturePath := listPath + "/wishes/" + strconv.FormatInt(wish.ID, 10) + "/picture"

	visitor := newBrowser(t, h)
	rec = visitor.do(http.MethodGet, picturePath, nil, "")
	if rec.Code != http.StatusOK || !bytes.Equal(rec.Body.Bytes(), data) {
		t.Fatalf("guest picture = %d, bytes equal %v", rec.Code, bytes.Equal(rec.Body.Bytes(), data))
	}
	// The route sits inside the chain, like the owner's: the policy headers
	// are on it and the browser may not sniff the bytes into something else.
	if got := rec.Header().Get("X-Content-Type-Options"); got != "nosniff" {
		t.Errorf("X-Content-Type-Options = %q, want nosniff", got)
	}
	if got := rec.Header().Get("Content-Type"); got != "image/png" {
		t.Errorf("Content-Type = %q, want image/png", got)
	}
	if got := rec.Header().Get("Cache-Control"); got != "private, no-cache" {
		t.Errorf("Cache-Control = %q", got)
	}
	// A view marks nobody: no cookie is set, and the next list read still sees
	// a stranger.
	if len(visitor.cookies) != 0 || rec.Header().Get("Set-Cookie") != "" {
		t.Errorf("a picture view set a cookie: %v %v", visitor.cookies, rec.Header()["Set-Cookie"])
	}
	rec = visitor.do(http.MethodGet, listPath, nil, "")
	if !strings.Contains(rec.Body.String(), `"returning":false`) || !strings.Contains(rec.Body.String(), `"has_picture":true`) {
		t.Errorf("list after the view = %s, want a first visit and a picture", rec.Body)
	}
	// A revalidation is a 304 and reads no object.
	etag := visitor.do(http.MethodGet, picturePath, nil, "").Header().Get("ETag")
	before := objects.Gets()
	rec = visitor.do(http.MethodGet, picturePath, nil, "", "If-None-Match", etag)
	if rec.Code != http.StatusNotModified || objects.Gets() != before {
		t.Errorf("revalidation = %d, object reads %d, want a 304 and no read", rec.Code, objects.Gets()-before)
	}

	// The owner is refused on the own link, picture included.
	if rec := o.do(http.MethodGet, picturePath, nil, ""); rec.Code != http.StatusNotFound {
		t.Errorf("owner on the own picture link = %d, want 404", rec.Code)
	}

	// The access log names the route pattern and never the token.
	if strings.Contains(logs.String(), shared.ShareToken) {
		t.Errorf("the log holds the share token: %s", logs.String())
	}
	if !strings.Contains(logs.String(), "/wishes/{id}/picture") {
		t.Errorf("the log does not name the route pattern: %s", logs.String())
	}
}

func TestWithoutAnObjectStoreAGuestGetsNoPictureRoute(t *testing.T) {
	t.Parallel()
	r := guestRig(t)
	rec := newBrowser(t, r.h).do(http.MethodGet, guest.Prefix+"/lists/"+strings.Repeat("a", 32)+"/wishes/1/picture", nil, "")
	if rec.Code != http.StatusNotFound {
		t.Errorf("= %d %s, want 404", rec.Code, rec.Body)
	}
}
