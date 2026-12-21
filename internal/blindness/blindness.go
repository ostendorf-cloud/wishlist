// SPDX-License-Identifier: Apache-2.0

// Package blindness holds the guards of the rule that the owner of a list never learns what guests
// took (ADR 0001 of the old repository). Each guard reads source files and returns the places that
// break the rule. Tests run them on this repository, which must show none, and on deliberately
// broken fixtures in testdata, which must show some, so a guard that stopped looking would fail too.
//
// Nothing in the server imports this package.
package blindness

import (
	"encoding/json"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"unicode"
)

// Words are the names of the tables of what guests took and pledged. Only the guest queries may
// use them.
var Words = []string{"reservations", "pledges"}

// GuestKeyColumn is the name of the column that holds the hash of a guest key, on reservations and on
// comments. Only the guest queries may use it: the owner never learns which guest wrote what.
const GuestKeyColumn = "guest_key_hash"

// GuestQueryFile is the one query file that may name the table.
const GuestQueryFile = "guest.sql"

// ForbiddenWords are the words that no response of an owner operation may contain in the name of
// a type, a field or a JSON key: they name what a guest took or what is left for guests.
var ForbiddenWords = []string{"reservation", "reserved", "bought", "taken", "available", "guest", "mine", "pledge", "shared"}

// Violation is one place that breaks the rule.
type Violation struct {
	File    string
	Line    int
	Message string
}

func (v Violation) String() string {
	if v.Line > 0 {
		return fmt.Sprintf("%s:%d: %s", v.File, v.Line, v.Message)
	}
	return fmt.Sprintf("%s: %s", v.File, v.Message)
}

// QueryFiles fails for every .sql file in dir, except the allowed ones, that names one of the tables or
// the column of the key of a guest.
func QueryFiles(fsys fs.FS, dir string, allowed ...string) ([]Violation, error) {
	entries, err := fs.ReadDir(fsys, dir)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", dir, err)
	}
	var out []Violation
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".sql") || contains(allowed, e.Name()) {
			continue
		}
		data, err := fs.ReadFile(fsys, path.Join(dir, e.Name()))
		if err != nil {
			return nil, fmt.Errorf("read %s: %w", e.Name(), err)
		}
		for i, line := range strings.Split(string(data), "\n") {
			lower := strings.ToLower(line)
			if namesTable(line) {
				out = append(out, Violation{path.Join(dir, e.Name()), i + 1, "the query file names the table of what guests took"})
			}
			if strings.Contains(lower, GuestKeyColumn) {
				out = append(out, Violation{path.Join(dir, e.Name()), i + 1, "the query file names the key of a guest"})
			}
		}
	}
	return out, nil
}

// GoStrings fails for every string literal of a Go file below dir, except in the allowed files
// (paths relative to dir), that names one of the tables or the column of the key of a guest. A SQL
// string is a string literal.
func GoStrings(fsys fs.FS, dir string, allowed ...string) ([]Violation, error) {
	var out []Violation
	err := walkGo(fsys, dir, func(file string, fset *token.FileSet, f *ast.File) {
		rel := strings.TrimPrefix(strings.TrimPrefix(file, dir), "/")
		if contains(allowed, rel) {
			return
		}
		ast.Inspect(f, func(n ast.Node) bool {
			lit, ok := n.(*ast.BasicLit)
			if !ok || lit.Kind != token.STRING {
				return true
			}
			value, err := strconv.Unquote(lit.Value)
			if err != nil {
				return true
			}
			lower := strings.ToLower(value)
			if namesTable(value) {
				out = append(out, Violation{file, fset.Position(lit.Pos()).Line, "a string names the table of what guests took"})
			}
			if strings.Contains(lower, GuestKeyColumn) {
				out = append(out, Violation{file, fset.Position(lit.Pos()).Line, "a string names the key of a guest"})
			}
			return true
		})
	})
	return out, err
}

func namesTable(text string) bool {
	lower := strings.ToLower(text)
	for _, w := range Words {
		if strings.Contains(lower, w) {
			return true
		}
	}
	return false
}

// GuestNames returns the exported names that the guest queries of sqlcgen declare: their methods and
// their parameter and row types, the model types of the tables and the field that holds the key of a guest.
func GuestNames(fsys fs.FS, sqlcgenDir string) (map[string]bool, error) {
	names := map[string]bool{}
	fset := token.NewFileSet()
	data, err := fs.ReadFile(fsys, path.Join(sqlcgenDir, "guest.sql.go"))
	if err != nil {
		return nil, fmt.Errorf("read the guest queries: %w", err)
	}
	f, err := parser.ParseFile(fset, "guest.sql.go", data, 0)
	if err != nil {
		return nil, fmt.Errorf("parse the guest queries: %w", err)
	}
	for _, decl := range f.Decls {
		switch d := decl.(type) {
		case *ast.FuncDecl:
			if d.Name.IsExported() {
				names[d.Name.Name] = true
			}
		case *ast.GenDecl:
			for _, spec := range d.Specs {
				if ts, ok := spec.(*ast.TypeSpec); ok && ts.Name.IsExported() {
					names[ts.Name.Name] = true
				}
			}
		}
	}
	names["Reservation"] = true
	names["Pledge"] = true
	names["GuestKeyHash"] = true
	return names, nil
}

// Imports fails when a Go file below dir imports package guest or uses a name that only the guest
// queries declare.
func Imports(fsys fs.FS, dir string, guestNames map[string]bool) ([]Violation, error) {
	var out []Violation
	err := walkGo(fsys, dir, func(file string, fset *token.FileSet, f *ast.File) {
		for _, imp := range f.Imports {
			if p, err := strconv.Unquote(imp.Path.Value); err == nil && (strings.HasSuffix(p, "/internal/guest") || strings.Contains(p, "/internal/guest/")) {
				out = append(out, Violation{file, fset.Position(imp.Pos()).Line, "imports package guest"})
			}
		}
		ast.Inspect(f, func(n ast.Node) bool {
			sel, ok := n.(*ast.SelectorExpr)
			if ok && guestNames[sel.Sel.Name] {
				out = append(out, Violation{file, fset.Position(sel.Pos()).Line, "uses " + sel.Sel.Name + ", which only the guest queries declare"})
			}
			return true
		})
	})
	return out, err
}

var responseName = regexp.MustCompile(`^(\d{3}|default)`)

// ResponseTypes walks every response type of the given operations in the generated Go file and
// fails for each type, field or JSON key that can be reached and carries a forbidden word. The
// walk follows struct fields, pointers, slices, maps and the types of the same file. The operations
// are given by operation ID with the first letter in upper case, as the generator names them.
func ResponseTypes(fsys fs.FS, genFile string, operations []string) ([]Violation, error) {
	data, err := fs.ReadFile(fsys, genFile)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", genFile, err)
	}
	f, err := parser.ParseFile(token.NewFileSet(), genFile, data, 0)
	if err != nil {
		return nil, fmt.Errorf("parse %s: %w", genFile, err)
	}
	types := map[string]ast.Expr{}
	for _, decl := range f.Decls {
		if gd, ok := decl.(*ast.GenDecl); ok {
			for _, spec := range gd.Specs {
				if ts, ok := spec.(*ast.TypeSpec); ok {
					types[ts.Name.Name] = ts.Type
				}
			}
		}
	}
	var out []Violation
	seen := map[string]bool{}
	var walk func(owner, name string, expr ast.Expr)
	check := func(owner, what string) {
		lower := strings.ToLower(what)
		for _, w := range ForbiddenWords {
			if strings.Contains(lower, w) {
				out = append(out, Violation{genFile, 0, fmt.Sprintf("the response %s can reach %q, which holds %q", owner, what, w)})
				return
			}
		}
	}
	walk = func(owner, name string, expr ast.Expr) {
		switch e := expr.(type) {
		case *ast.Ident:
			if target, ok := types[e.Name]; ok && !seen[owner+"/"+e.Name] {
				seen[owner+"/"+e.Name] = true
				check(owner, e.Name)
				walk(owner, e.Name, target)
			}
		case *ast.StarExpr:
			walk(owner, name, e.X)
		case *ast.ArrayType:
			walk(owner, name, e.Elt)
		case *ast.MapType:
			walk(owner, name, e.Value)
		case *ast.StructType:
			for _, field := range e.Fields.List {
				for _, n := range field.Names {
					check(owner, n.Name)
				}
				if field.Tag != nil {
					if tag, err := strconv.Unquote(field.Tag.Value); err == nil {
						check(owner, jsonKey(tag))
					}
				}
				walk(owner, name, field.Type)
			}
		}
	}
	for _, op := range operations {
		found := false
		for name := range types {
			if rest, ok := strings.CutPrefix(name, op); ok && responseName.MatchString(rest) && strings.Contains(rest, "Response") {
				found = true
				walk(name, name, types[name])
				check(name, name)
			}
		}
		if !found {
			out = append(out, Violation{genFile, 0, "the operation " + op + " has no response type"})
		}
	}
	return out, nil
}

// ToolSchemas fails for every property name in the input and output schemas of the MCP tools that
// holds a forbidden word. schemas maps the name of a tool to its definition as JSON, with the keys
// inputSchema and outputSchema as a client reads them. The walk covers every level of a schema, so a
// property in a nested object, an array item or a definition counts. A map without a tool fails
// too, so a guard that is given nothing does not pass.
func ToolSchemas(schemas map[string][]byte) []Violation {
	if len(schemas) == 0 {
		return []Violation{{File: "mcp tools", Message: "there is no tool to check"}}
	}
	names := make([]string, 0, len(schemas))
	for name := range schemas {
		names = append(names, name)
	}
	sort.Strings(names)

	var out []Violation
	for _, name := range names {
		var doc any
		if err := json.Unmarshal(schemas[name], &doc); err != nil {
			out = append(out, Violation{File: name, Message: "the schemas are not JSON: " + err.Error()})
			continue
		}
		seen := map[string]bool{}
		var walk func(v any)
		walk = func(v any) {
			switch x := v.(type) {
			case map[string]any:
				if props, ok := x["properties"].(map[string]any); ok {
					for prop := range props {
						if w := forbiddenWord(prop); w != "" && !seen[prop] {
							seen[prop] = true
							out = append(out, Violation{File: name, Message: fmt.Sprintf("the tool schemas have the property %q, which holds %q", prop, w)})
						}
					}
				}
				for _, child := range x {
					walk(child)
				}
			case []any:
				for _, child := range x {
					walk(child)
				}
			}
		}
		walk(doc)
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].File+out[i].Message < out[j].File+out[j].Message })
	return out
}

func forbiddenWord(name string) string {
	lower := strings.ToLower(name)
	for _, w := range ForbiddenWords {
		if strings.Contains(lower, w) {
			return w
		}
	}
	return ""
}

func jsonKey(tag string) string {
	const prefix = `json:"`
	i := strings.Index(tag, prefix)
	if i < 0 {
		return ""
	}
	rest := tag[i+len(prefix):]
	if j := strings.IndexAny(rest, `,"`); j >= 0 {
		rest = rest[:j]
	}
	return rest
}

// UpperFirst makes an operation ID the name the generator gives its types.
func UpperFirst(s string) string {
	if s == "" {
		return s
	}
	r := []rune(s)
	r[0] = unicode.ToUpper(r[0])
	return string(r)
}

func walkGo(fsys fs.FS, dir string, visit func(file string, fset *token.FileSet, f *ast.File)) error {
	return fs.WalkDir(fsys, dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || !strings.HasSuffix(p, ".go") {
			return nil
		}
		data, err := fs.ReadFile(fsys, p)
		if err != nil {
			return fmt.Errorf("read %s: %w", p, err)
		}
		fset := token.NewFileSet()
		f, err := parser.ParseFile(fset, p, data, parser.SkipObjectResolution)
		if err != nil {
			return fmt.Errorf("parse %s: %w", p, err)
		}
		visit(p, fset, f)
		return nil
	})
}

func contains(list []string, s string) bool {
	for _, v := range list {
		if v == s {
			return true
		}
	}
	return false
}
