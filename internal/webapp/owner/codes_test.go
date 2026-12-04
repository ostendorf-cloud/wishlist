// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

package owner

import (
	"encoding/json"
	"go/ast"
	"go/build"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/ostendorf-cloud/wishlist/internal/preview"
)

// codesFile is the list of every code the API can send. The SPA words each of
// them in web/src/i18n, and a test there fails when a catalogue lacks one. This
// test keeps the file equal to the Go side, so a code added here cannot slip
// past that check by missing from the file.
const codesFile = "../../../web/src/api/codes.json"

type codeList struct {
	Errors   []string `json:"errors"`
	Fields   []string `json:"fields"`
	Previews []string `json:"previews"`
	// Conflicts are the reasons a guest write is refused with a 409.
	Conflicts []string `json:"conflicts"`
	// Tokens are the reasons a mint is refused with a 409.
	Tokens []string `json:"tokens"`
}

func readCodeList(t *testing.T) codeList {
	t.Helper()
	raw, err := os.ReadFile(codesFile)
	if err != nil {
		t.Fatalf("read codes: %v", err)
	}
	var list codeList
	if err := json.Unmarshal(raw, &list); err != nil {
		t.Fatalf("parse codes: %v", err)
	}
	return list
}

// stringConstants returns the values of the string constants whose name starts
// with prefix, read from the .go files of dir that are not tests.
func stringConstants(t *testing.T, dir, prefix string) []string {
	t.Helper()
	files, err := filepath.Glob(filepath.Join(dir, "*.go"))
	if err != nil {
		t.Fatalf("glob %s: %v", dir, err)
	}
	var values []string
	fset := token.NewFileSet()
	for _, name := range files {
		if strings.HasSuffix(name, "_test.go") {
			continue
		}
		file, err := parser.ParseFile(fset, name, nil, 0)
		if err != nil {
			t.Fatalf("parse %s: %v", name, err)
		}
		for _, decl := range file.Decls {
			gen, ok := decl.(*ast.GenDecl)
			if !ok || gen.Tok != token.CONST {
				continue
			}
			for _, spec := range gen.Specs {
				value, ok := spec.(*ast.ValueSpec)
				if !ok {
					continue
				}
				for i, ident := range value.Names {
					if !strings.HasPrefix(ident.Name, prefix) || i >= len(value.Values) {
						continue
					}
					lit, ok := value.Values[i].(*ast.BasicLit)
					if !ok || lit.Kind != token.STRING {
						continue
					}
					text, err := strconv.Unquote(lit.Value)
					if err != nil {
						t.Fatalf("unquote %s: %v", ident.Name, err)
					}
					values = append(values, text)
				}
			}
		}
	}
	slices.Sort(values)
	return values
}

func sorted(values []string) []string {
	out := slices.Clone(values)
	slices.Sort(out)
	return out
}

func TestTheCodeListHoldsEveryErrorCodeOfGovue(t *testing.T) {
	pkg, err := build.Import("github.com/ostendorf-cloud/govue/api", ".", build.FindOnly)
	if err != nil {
		t.Fatalf("find govue api: %v", err)
	}
	got := stringConstants(t, pkg.Dir, "Code")
	if len(got) == 0 {
		t.Fatalf("no Code constant found in %s", pkg.Dir)
	}
	if want := readCodeList(t).Errors; !slices.Equal(sorted(want), got) {
		t.Errorf("web/src/api/codes.json errors = %v, govue api codes = %v", want, got)
	}
}

func TestTheCodeListHoldsEveryFieldErrorCode(t *testing.T) {
	var known []string
	for code := range knownCodes {
		known = append(known, code)
	}
	if want := readCodeList(t).Fields; !slices.Equal(sorted(want), sorted(known)) {
		t.Errorf("web/src/api/codes.json fields = %v, knownCodes = %v", want, sorted(known))
	}
	if got := stringConstants(t, ".", "code"); !slices.Equal(got, sorted(known)) {
		t.Errorf("code constants = %v, knownCodes = %v: a new field code needs knownCodes", got, sorted(known))
	}
}

func TestTheCodeListHoldsEveryImportReason(t *testing.T) {
	got := stringConstants(t, "../../preview", "Reason")
	if want := readCodeList(t).Previews; !slices.Equal(sorted(want), got) {
		t.Errorf("web/src/api/codes.json previews = %v, preview reasons = %v", want, got)
	}
}

func TestTheCodeListHoldsEveryConflictReasonOfTheGuestAPI(t *testing.T) {
	got := stringConstants(t, "../../guest", "reason")
	if len(got) == 0 {
		t.Fatal("no reason constant found in internal/guest")
	}
	if want := readCodeList(t).Conflicts; !slices.Equal(sorted(want), got) {
		t.Errorf("web/src/api/codes.json conflicts = %v, guest reasons = %v", want, got)
	}
}

func TestTheCodeListHoldsEveryTokenRefusalReason(t *testing.T) {
	got := stringConstants(t, ".", "reason")
	if len(got) == 0 {
		t.Fatal("no reason constant found in internal/webapp/owner")
	}
	if want := readCodeList(t).Tokens; !slices.Equal(sorted(want), got) {
		t.Errorf("web/src/api/codes.json tokens = %v, owner reasons = %v", want, got)
	}
}

func TestEveryReasonOfAnErrorIsInTheCodeList(t *testing.T) {
	list := readCodeList(t).Previews
	for _, err := range []error{
		preview.ErrBlocked, preview.ErrInvalidURL, preview.ErrRedirect, preview.ErrStatus,
		preview.ErrContentType, os.ErrDeadlineExceeded, os.ErrNotExist,
	} {
		if reason := preview.ReasonOf(err); !slices.Contains(list, reason) {
			t.Errorf("ReasonOf(%v) = %q, which is not in web/src/api/codes.json", err, reason)
		}
	}
}
