// SPDX-License-Identifier: Apache-2.0

package picture

import (
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// The package serves raw bytes. It stays safe because it cannot reach the database: it may import
// the standard library and the object store client only.
var allowedModuleImports = map[string]bool{
	"github.com/ostendorf-cloud/wishlist/internal/objectstore": true,
}

func TestThePackageImportsNothingThatReachesTheDatabase(t *testing.T) {
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	checked := 0
	for _, name := range files {
		if strings.HasSuffix(name, "_test.go") {
			continue
		}
		checked++
		src, err := os.ReadFile(name) //nolint:gosec // A file of this package from the glob above.
		if err != nil {
			t.Fatal(err)
		}
		file, err := parser.ParseFile(token.NewFileSet(), name, src, parser.ImportsOnly)
		if err != nil {
			t.Fatal(err)
		}
		for _, spec := range file.Imports {
			path, err := strconv.Unquote(spec.Path.Value)
			if err != nil {
				t.Fatal(err)
			}
			first, _, _ := strings.Cut(path, "/")
			standard := !strings.Contains(first, ".")
			if !standard && !allowedModuleImports[path] {
				t.Errorf("%s imports %q: only the standard library and the object store client are allowed", name, path)
			}
		}
	}
	if checked == 0 {
		t.Fatal("no source file found, the test is stale")
	}
}
