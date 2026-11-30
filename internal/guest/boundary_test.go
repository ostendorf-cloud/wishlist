// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

package guest

// The guest API is reachable by token only and knows no owner except through
// the resolver it is given, which refuses the list's own owner. These tests
// read names and imports, like the boundary tests of the owner API, so they
// guard against an accident and not against a determined contributor.

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// sources parses every non test file of the package.
func sources(t *testing.T) map[string]*ast.File {
	t.Helper()
	fset := token.NewFileSet()
	out := map[string]*ast.File{}
	err := filepath.WalkDir(".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && path != "." {
			return filepath.SkipDir
		}
		if d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		src, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		f, err := parser.ParseFile(fset, path, src, parser.SkipObjectResolution)
		if err != nil {
			return err
		}
		out[path] = f
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(out) == 0 {
		t.Fatal("no source files")
	}
	return out
}

// forbiddenImports are what would give a guest route an owner: the sign in,
// govue's session and account packages, and the owner API.
var forbiddenImports = []string{
	"github.com/ostendorf-cloud/wishlist/internal/auth",
	"github.com/ostendorf-cloud/wishlist/internal/accounts",
	"github.com/ostendorf-cloud/wishlist/internal/webapp",
	"github.com/ostendorf-cloud/govue/session",
	"github.com/ostendorf-cloud/govue/account",
	"github.com/ostendorf-cloud/govue/csrf",
}

func TestTheGuestAPIImportsNothingThatKnowsAnOwner(t *testing.T) {
	for path, f := range sources(t) {
		for _, imp := range f.Imports {
			p, _ := strconv.Unquote(imp.Path.Value)
			for _, bad := range forbiddenImports {
				if p == bad || strings.HasPrefix(p, bad+"/") {
					t.Errorf("%s imports %s", path, p)
				}
			}
		}
	}
}

// ownerSide are the names of the store that belong to the owner or to the
// accounts. The guest API takes the guest side only.
var ownerSide = map[string]bool{
	"OwnerStore": true, "Owners": true, "Core": true, "AccountStore": true, "Accounts": true,
	"Account": true, "ListInput": true, "WishInput": true,
}

func TestTheGuestAPINamesNoOwnerSideOfTheStore(t *testing.T) {
	for path, f := range sources(t) {
		ast.Inspect(f, func(n ast.Node) bool {
			sel, ok := n.(*ast.SelectorExpr)
			if !ok {
				return true
			}
			if id, ok := sel.X.(*ast.Ident); ok && id.Name == "store" && ownerSide[sel.Sel.Name] {
				t.Errorf("%s names store.%s", path, sel.Sel.Name)
			}
			return true
		})
	}
}

// TestNoGuestCodeWritesAroundTheAdapter keeps the answers in one place: a
// handler returns an error or calls api.Write, and nothing else writes a body.
func TestNoGuestCodeWritesAroundTheAdapter(t *testing.T) {
	banned := map[string]bool{"Fprint": true, "Fprintf": true, "Fprintln": true, "Copy": true, "ServeContent": true, "ServeFile": true}
	for path, f := range sources(t) {
		ast.Inspect(f, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			if sel, ok := call.Fun.(*ast.SelectorExpr); ok {
				if banned[sel.Sel.Name] || (sel.Sel.Name == "Write" && !isAPI(sel.X)) {
					t.Errorf("%s calls %s", path, sel.Sel.Name)
				}
			}
			return true
		})
	}
}

func isAPI(e ast.Expr) bool {
	id, ok := e.(*ast.Ident)
	return ok && id.Name == "api"
}

// TestAPictureViewLeavesNoGuestKey is the no trace rule of the picture route
// in names: the file holds no call that reads, makes, hashes or sets a guest
// key, so a view of a picture can neither mark the guest nor reach a store
// call that writes. The handler tests prove it on the wire.
func TestAPictureViewLeavesNoGuestKey(t *testing.T) {
	identity := map[string]bool{
		"recognise": true, "remember": true, "newKey": true, "keyHash": true, "validKey": true,
		"cookieName": true, "SetCookie": true, "GuestWishes": true,
	}
	f, ok := sources(t)["picture.go"]
	if !ok {
		t.Fatal("picture.go is missing")
	}
	ast.Inspect(f, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.Ident:
			if identity[x.Name] {
				t.Errorf("picture.go names %s", x.Name)
			}
		case *ast.SelectorExpr:
			if identity[x.Sel.Name] {
				t.Errorf("picture.go names %s", x.Sel.Name)
			}
		}
		return true
	})
}

// TestEveryGuestRouteHasAMethodAndATokenPath pins the routes, so a new one is
// a decision in review and not an accident. Every path carries the share token,
// and no route names a guest or a reservation of somebody else: a write names
// the wish or the comment, and the cookie says whose it is.
func TestEveryGuestRouteHasAMethodAndATokenPath(t *testing.T) {
	want := map[string]string{
		PatternList:      "GET /api/v1/guest/lists/{token}",
		PatternReserve:   "PUT /api/v1/guest/lists/{token}/wishes/{id}/reservation",
		PatternRelease:   "DELETE /api/v1/guest/lists/{token}/wishes/{id}/reservation",
		PatternPledge:    "PUT /api/v1/guest/lists/{token}/wishes/{id}/pledge",
		PatternWithdraw:  "DELETE /api/v1/guest/lists/{token}/wishes/{id}/pledge",
		PatternComment:   "POST /api/v1/guest/lists/{token}/wishes/{id}/comments",
		PatternUncomment: "DELETE /api/v1/guest/lists/{token}/comments/{id}",
	}
	for got, pattern := range want {
		if got != pattern {
			t.Errorf("pattern = %q, want %q", got, pattern)
		}
		if !strings.Contains(got, "/lists/{token}") {
			t.Errorf("%q has no share token in its path", got)
		}
	}
	const wantPicture = "GET /api/v1/guest/lists/{token}/wishes/{id}/picture"
	if PicturePattern != wantPicture {
		t.Errorf("PicturePattern = %q, want %q", PicturePattern, wantPicture)
	}
	for path, f := range sources(t) {
		ast.Inspect(f, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			if sel, ok := call.Fun.(*ast.SelectorExpr); ok && (sel.Sel.Name == "Handle" || sel.Sel.Name == "HandleFunc") {
				if id, ok := sel.X.(*ast.Ident); ok && id.Name == "mux" && path != "guest.go" {
					t.Errorf("%s registers a route", path)
				}
			}
			return true
		})
	}
}
