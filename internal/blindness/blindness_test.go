// SPDX-License-Identifier: Apache-2.0

package blindness_test

import (
	"encoding/json"
	"io/fs"
	"maps"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/ostendorf-cloud/wishlist/internal/api/gen"
	"github.com/ostendorf-cloud/wishlist/internal/blindness"
	"github.com/ostendorf-cloud/wishlist/internal/mcp"
)

// root is the repository.
var root = os.DirFS("../..")

func report(t *testing.T, vs []blindness.Violation) {
	t.Helper()
	for _, v := range vs {
		t.Errorf("%s", v)
	}
}

// Guard 1: only the guest queries name the table of what guests took and the column of the key of a guest.
func TestOnlyTheGuestQueriesNameTheTable(t *testing.T) {
	t.Parallel()

	vs, err := blindness.QueryFiles(root, "internal/db/queries", blindness.GuestQueryFile)
	if err != nil {
		t.Fatal(err)
	}
	report(t, vs)

	// The Go files that talk to the database: the owner, the sign-in, the MCP endpoint and the database package. The
	// generated code of the guest queries is the one place that carries the table in a string.
	for _, dir := range []string{"internal/owner", "internal/auth", "internal/db", "internal/picture", "internal/objectstore", "internal/mcp"} {
		vs, err := blindness.GoStrings(root, dir, "sqlcgen/guest.sql.go")
		if err != nil {
			t.Fatal(err)
		}
		report(t, vs)
	}

	// The guard still looks: the guest queries do name the table and the column.
	vs, err = blindness.QueryFiles(root, "internal/db/queries")
	if err != nil {
		t.Fatal(err)
	}
	var table, column int
	for _, v := range vs {
		if !strings.HasSuffix(v.File, "/guest.sql") {
			t.Errorf("without the exemption the guard found %s, want guest.sql alone", v)
		}
		switch {
		case strings.Contains(v.Message, "table"):
			table++
		case strings.Contains(v.Message, "key of a guest"):
			column++
		}
	}
	if table == 0 || column == 0 {
		t.Errorf("the guard found %d lines with the table and %d with the column in the guest queries, want both", table, column)
	}
	vs, err = blindness.GoStrings(root, "internal/db")
	if err != nil {
		t.Fatal(err)
	}
	table, column = 0, 0
	for _, v := range vs {
		if !strings.HasSuffix(v.File, "/sqlcgen/guest.sql.go") {
			t.Errorf("without the exemption the guard found %s, want the generated guest queries alone", v)
		}
		switch {
		case strings.Contains(v.Message, "table"):
			table++
		case strings.Contains(v.Message, "key of a guest"):
			column++
		}
	}
	if table == 0 || column == 0 {
		t.Errorf("the guard found %d strings with the table and %d with the column in the generated guest queries, want both", table, column)
	}
}

// Guard 3: the owner side neither imports package guest nor calls a guest query.
func TestTheOwnerSideDoesNotReachTheGuestSide(t *testing.T) {
	t.Parallel()
	names, err := blindness.GuestNames(root, "internal/db/sqlcgen")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"UpsertReservation", "DeleteReservation", "ListSharedWishes", "Reservation", "UpsertPledge", "DeletePledge", "Pledge", "CreateComment", "ListMyComments", "GuestKeyHash"} {
		if !names[want] {
			t.Errorf("the guest names miss %s: %v", want, names)
		}
	}
	for _, dir := range []string{"internal/owner", "internal/auth", "internal/picture", "internal/objectstore", "internal/mcp"} {
		vs, err := blindness.Imports(root, dir, names)
		if err != nil {
			t.Fatal(err)
		}
		report(t, vs)
	}
}

// Guard 2: no response of an owner operation can reach a reservation. An owner operation is every
// operation that is not tagged guest, so a new operation is guarded until it says it is a guest one.
func TestNoOwnerResponseReachesAReservation(t *testing.T) {
	t.Parallel()
	owner := ownerOperations(t)
	if len(owner) < 10 {
		t.Fatalf("only %d owner operations: %v", len(owner), owner)
	}
	vs, err := blindness.ResponseTypes(root, "internal/api/gen/api.gen.go", owner)
	if err != nil {
		t.Fatal(err)
	}
	report(t, vs)

	// The guard still looks: the guest operations do reach a reservation.
	vs, err = blindness.ResponseTypes(root, "internal/api/gen/api.gen.go", []string{"GetSharedList", "ReserveWish", "ReleaseWish"})
	if err != nil {
		t.Fatal(err)
	}
	if len(vs) < 3 {
		t.Errorf("the guard found %d reachable names in the guest responses, want at least 3: %v", len(vs), vs)
	}
}

// Guard 4: no tool of the MCP endpoint has a property that names what guests took. The schemas are
// the ones a client reads from tools/list, so a result type that grew such a field fails here.
func TestNoMCPToolSchemaNamesWhatGuestsTook(t *testing.T) {
	t.Parallel()
	schemas, err := mcp.ToolSchemas()
	if err != nil {
		t.Fatal(err)
	}
	if len(schemas) != 7 {
		t.Errorf("the endpoint has %d tools, want 7: %v", len(schemas), slices.Sorted(maps.Keys(schemas)))
	}
	report(t, blindness.ToolSchemas(schemas))
}

// ownerOperations lists the operations of the contract that are not guest operations. Every
// operation of the server interface must be in the contract with exactly one of the tags auth, owner
// and guest, so none escapes the guard by having no tag.
func ownerOperations(t *testing.T) []string {
	t.Helper()
	spec, err := gen.GetSpec()
	if err != nil {
		t.Fatalf("GetSwagger: %v", err)
	}
	tags := map[string]string{}
	for _, item := range spec.Paths.Map() {
		for _, op := range item.Operations() {
			if len(op.Tags) != 1 || !slices.Contains([]string{"auth", "owner", "guest"}, op.Tags[0]) {
				t.Errorf("operation %s has the tags %v, want exactly one of auth, owner, guest", op.OperationID, op.Tags)
				continue
			}
			tags[blindness.UpperFirst(op.OperationID)] = op.Tags[0]
		}
	}
	iface := reflect.TypeFor[gen.StrictServerInterface]()
	var owner []string
	for i := range iface.NumMethod() {
		name := iface.Method(i).Name
		tag, ok := tags[name]
		if !ok {
			t.Errorf("the server interface has %s, which the contract does not know", name)
			continue
		}
		if tag != "guest" {
			owner = append(owner, name)
		}
	}
	return owner
}

// The guards must fail on deliberately broken code. Each fixture breaks exactly one rule.
func TestEveryGuardFailsOnABrokenFixture(t *testing.T) {
	t.Parallel()
	fixtures := os.DirFS("testdata")

	t.Run("a query file of the owner names a table", func(t *testing.T) {
		t.Parallel()
		vs, err := blindness.QueryFiles(fixtures, "queries_bad", blindness.GuestQueryFile)
		if err != nil {
			t.Fatal(err)
		}
		if len(vs) != 2 {
			t.Fatalf("violations = %v, want one for each table in lists.sql and none in guest.sql", vs)
		}
		for _, v := range vs {
			if !strings.HasSuffix(v.File, "lists.sql") {
				t.Errorf("violation %s, want lists.sql only", v)
			}
		}
	})

	t.Run("a query file of the owner names the key of a guest", func(t *testing.T) {
		t.Parallel()
		vs, err := blindness.QueryFiles(fixtures, "key_queries_bad", blindness.GuestQueryFile)
		if err != nil {
			t.Fatal(err)
		}
		if len(vs) != 1 || !strings.HasSuffix(vs[0].File, "comments.sql") || !strings.Contains(vs[0].Message, "key of a guest") {
			t.Errorf("violations = %v, want one in comments.sql and none in guest.sql", vs)
		}
	})

	t.Run("a Go string of the owner names a table", func(t *testing.T) {
		t.Parallel()
		vs, err := blindness.GoStrings(fixtures, "go_bad")
		if err != nil {
			t.Fatal(err)
		}
		if len(vs) != 2 {
			t.Errorf("violations = %v, want exactly the two strings, one for each table, not the comment", vs)
		}
	})

	t.Run("a Go string of the owner names the key of a guest", func(t *testing.T) {
		t.Parallel()
		vs, err := blindness.GoStrings(fixtures, "key_go_bad")
		if err != nil {
			t.Fatal(err)
		}
		if len(vs) != 1 || !strings.Contains(vs[0].Message, "key of a guest") {
			t.Errorf("violations = %v, want exactly the one string, not the comment", vs)
		}
	})

	t.Run("the owner imports package guest and calls a guest query", func(t *testing.T) {
		t.Parallel()
		names, err := blindness.GuestNames(fixtures, "imports_bad/sqlcgen")
		if err != nil {
			t.Fatal(err)
		}
		if names["privateHelper"] {
			t.Error("an unexported name counts as a guest query")
		}
		vs, err := blindness.Imports(fixtures, "imports_bad", names)
		if err != nil {
			t.Fatal(err)
		}
		var imports, calls, pledgeCalls, keys int
		for _, v := range vs {
			switch {
			case strings.Contains(v.Message, "GuestKeyHash"):
				keys++
			case strings.Contains(v.Message, "imports package guest"):
				imports++
			case strings.Contains(v.Message, "UpsertReservation"):
				calls++
			case strings.Contains(v.Message, "UpsertPledge"):
				pledgeCalls++
			}
		}
		if imports != 1 || calls == 0 || pledgeCalls == 0 || keys == 0 {
			t.Errorf("violations = %v, want the import, both calls and the read of the key of a guest", vs)
		}
	})

	t.Run("a tool of the MCP endpoint has a property of the guest side", func(t *testing.T) {
		t.Parallel()
		data, err := fs.ReadFile(fixtures, "mcp_bad/tools.json")
		if err != nil {
			t.Fatal(err)
		}
		var raw map[string]json.RawMessage
		if err := json.Unmarshal(data, &raw); err != nil {
			t.Fatal(err)
		}
		schemas := map[string][]byte{}
		for name, doc := range raw {
			schemas[name] = doc
		}
		vs := blindness.ToolSchemas(schemas)
		if len(vs) != 2 {
			t.Fatalf("violations = %v, want exactly the two properties", vs)
		}
		if vs[0].File != "list_things" || !strings.Contains(vs[0].Message, `"available"`) ||
			vs[1].File != "read_thing" || !strings.Contains(vs[1].Message, `"pledged_cents"`) {
			t.Errorf("violations = %v, want available in list_things and pledged_cents in read_thing", vs)
		}
		// The guard also fails when it is given no tool.
		if vs := blindness.ToolSchemas(nil); len(vs) != 1 {
			t.Errorf("violations for no tools = %v, want one", vs)
		}
	})

	t.Run("a response of an owner operation reaches a reservation", func(t *testing.T) {
		t.Parallel()
		vs, err := blindness.ResponseTypes(fixtures, "gen_bad/api.gen.go", []string{"ListThings", "ReadThing"})
		if err != nil {
			t.Fatal(err)
		}
		if len(vs) == 0 || !strings.Contains(vs[0].Message, "available") {
			t.Errorf("violations = %v, want the field two types deep", vs)
		}
		vs, err = blindness.ResponseTypes(fixtures, "gen_key_bad/api.gen.go", []string{"ListCommentsThings"})
		if len(vs) != 1 || !strings.Contains(vs[0].Message, "guest") {
			t.Errorf("violations = %v, err = %v, want the JSON key guest_name", vs, err)
		}
		// The guard also fails for an operation it cannot find, instead of passing on nothing.
		vs, err = blindness.ResponseTypes(fixtures, "gen_ok/api.gen.go", []string{"ListThings", "Missing"})
		if err != nil {
			t.Fatal(err)
		}
		if len(vs) != 1 || !strings.Contains(vs[0].Message, "Missing") {
			t.Errorf("violations = %v, want only the operation that has no response", vs)
		}
	})
}
