// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

package mcp

import (
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// allowedImports are the module's own packages the MCP package may import.
// The guest side, the session and the account code are not on it: a tool has
// no way to reach a reservation or act as a signed in browser.
var allowedImports = map[string]bool{
	"github.com/ostendorf-cloud/wishlist/internal/store":            true,
	"github.com/ostendorf-cloud/wishlist/internal/webapp/owner":     true,
	"github.com/ostendorf-cloud/wishlist/internal/webapp/owner/dto": true,
}

// The SDK is not on the list: it is not a package of this module, and sdk.go is
// the only file that may name it (TestOnlySDKGoNamesTheSDK).
const modulePrefix = "github.com/ostendorf-cloud/wishlist/"

// importViolations returns every import of the module that is not allowed.
func importViolations(path, src string) []string {
	file, err := parser.ParseFile(token.NewFileSet(), path, src, parser.ImportsOnly)
	if err != nil {
		return []string{path + ": " + err.Error()}
	}
	var out []string
	for _, imp := range file.Imports {
		p, err := strconv.Unquote(imp.Path.Value)
		if err != nil {
			out = append(out, path+": bad import "+imp.Path.Value)
			continue
		}
		if strings.HasPrefix(p, modulePrefix) && !allowedImports[p] {
			out = append(out, path+" imports "+p)
		}
	}
	return out
}

func TestThePackageImportsOnlyTheOwnerSide(t *testing.T) {
	t.Parallel()
	files, err := filepath.Glob("*.go")
	if err != nil || len(files) == 0 {
		t.Fatalf("no source files found: %v", err)
	}
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		src, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for _, v := range importViolations(f, string(src)) {
			t.Error(v)
		}
	}
}

func TestOnlySDKGoNamesTheSDK(t *testing.T) {
	t.Parallel()
	files, err := filepath.Glob("*.go")
	if err != nil || len(files) == 0 {
		t.Fatalf("no source files found: %v", err)
	}
	var seen bool
	for _, f := range files {
		file, err := parser.ParseFile(token.NewFileSet(), f, nil, parser.ImportsOnly)
		if err != nil {
			t.Fatal(err)
		}
		for _, imp := range file.Imports {
			if !strings.HasPrefix(imp.Path.Value, `"github.com/modelcontextprotocol/`) {
				continue
			}
			if f != "sdk.go" {
				t.Errorf("%s imports the SDK, only sdk.go may (the seam)", f)
			}
			seen = true
		}
	}
	if !seen {
		t.Error("sdk.go no longer imports the SDK: the seam moved, update this test")
	}
}

func TestTheImportRulesCatchEachBreach(t *testing.T) {
	t.Parallel()
	const head = "package mcp\n\nimport "
	tests := []struct {
		name string
		src  string
		want int
	}{
		{"clean", head + `"github.com/ostendorf-cloud/wishlist/internal/store"` + "\n", 0},
		{"owner package", head + `"github.com/ostendorf-cloud/wishlist/internal/webapp/owner"` + "\n", 0},
		{"guest package", head + `"github.com/ostendorf-cloud/wishlist/internal/webapp/guest"` + "\n", 1},
		{"auth package", head + `"github.com/ostendorf-cloud/wishlist/internal/auth"` + "\n", 1},
		{"owner dto", head + `"github.com/ostendorf-cloud/wishlist/internal/webapp/owner/dto"` + "\n", 0},
		{"account package", head + `"github.com/ostendorf-cloud/wishlist/internal/webapp/account"` + "\n", 1},
		{"third party", head + `"github.com/ostendorf-cloud/govue/mcpauth"` + "\n", 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := len(importViolations("x.go", tt.src)); got != tt.want {
				t.Errorf("violations = %d, want %d", got, tt.want)
			}
		})
	}
}
