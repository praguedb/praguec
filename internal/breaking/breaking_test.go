package breaking

import (
	"slices"
	"strings"
	"testing"

	"github.com/praguedb/praguec/internal/check"
	"github.com/praguedb/praguec/internal/diag"
	"github.com/praguedb/praguec/internal/source"
	"github.com/praguedb/praguec/internal/syntax"
)

func schema(t *testing.T, src string) *check.Schema {
	t.Helper()
	var bag diag.Bag
	f := source.NewFile("a.prague", src)
	set := check.FileSet{"a.prague": {Source: f, File: syntax.Parse(f, &bag)}}
	s := check.Check(set, &bag)
	if bag.Len() != 0 {
		t.Fatalf("fixture does not check:\n%s", diag.RenderAll(f, &bag))
	}
	return s
}

func codes(t *testing.T, base, cur string, level Level) []diag.Code {
	t.Helper()
	var bag diag.Bag
	Compare(schema(t, base), schema(t, cur), level, &bag)
	out := []diag.Code{}
	for _, d := range bag.All() {
		out = append(out, d.Code)
	}
	return out
}

const head = "revision 1;\nnamespace A;\n"

const show = head + `enum Status { NONE = 0; LIVE = 1; DONE = 2; }
table Show {
  key int64 id = 1;
  string name = 2;
  Status status = 3;
  int32 seats = 4 [header("x-seats")];
  reserved 9;
}
`

func TestBreakingChanges(t *testing.T) {
	for _, tc := range []struct {
		name string
		cur  string
		want []diag.Code
	}{
		{"nothing changed", show, nil},
		{"additions are not breaking", head + `enum Status { NONE = 0; LIVE = 1; DONE = 2; GONE = 3; }
table Show {
  key int64 id = 1;
  string name = 2;
  Status status = 3;
  int32 seats = 4 [header("x-seats")];
  int64 extra = 5;
  reserved 9, 10;
}
struct New { int64 a = 1; }
`, nil},
		{"a declaration removed", head + `table Show {
  key int64 id = 1;
  string name = 2;
  int32 status = 3;
  int32 seats = 4 [header("x-seats")];
  reserved 9;
}
`, []diag.Code{diag.FieldTypeChanged, diag.DeclarationRemoved}},
		{"a type changed at a tag", replace(show, "string name = 2;", "int64 name = 2;"), []diag.Code{diag.FieldTypeChanged}},
		{"presence widened", replace(show, "string name = 2;", "string? name = 2;"), []diag.Code{diag.FieldPresenceWidened}},
		{"renamed", replace(show, "string name = 2;", "string title = 2;"), []diag.Code{diag.FieldRenamed}},
		{"moved tag", replace(show, "string name = 2;", "string name = 6;"), []diag.Code{diag.FieldTagChanged}},
		{"removed and reserved", replace(show, "string name = 2;", "reserved 2;"), []diag.Code{diag.FieldRemoved}},
		{"reservation reused", replace(show, "reserved 9;", "int64 later = 9;"), []diag.Code{diag.ReservationRemoved}},
		{"key changed", replace(replace(show, "key int64 id = 1;", "int64 id = 1;"), "string name = 2;", "key string name = 2;"), []diag.Code{diag.KeyChanged}},
		{"enum arm removed", replace(show, "DONE = 2; ", ""), []diag.Code{diag.EnumMemberRemoved}},
		{"enum arm renumbered", replace(show, "DONE = 2;", "DONE = 7;"), []diag.Code{diag.EnumMemberRenumbered}},
		{"enum arm renamed", replace(show, "DONE = 2;", "FINISHED = 2;"), []diag.Code{diag.EnumMemberRenamed}},
		{"enum reservation reused", replace(replace(show, "DONE = 2; }", "DONE = 2; reserved 5; }"), "", ""), nil},
		{"enum backing changed", replace(show, "enum Status {", "enum Status : int64 {"), []diag.Code{diag.EnumBackingChanged}},
		{"header changed", replace(show, `[header("x-seats")]`, `[header("seats")]`), []diag.Code{diag.EnrichmentChanged}},
		{"kind changed", replace(replace(replace(show, "table Show {", "record Show {"), "key int64 id = 1;", "int64 id = 1;"), ` [header("x-seats")]`, ""), []diag.Code{diag.DeclarationKindChanged}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if tc.name == "enum reservation reused" {
				base := replace(show, "DONE = 2; }", "DONE = 2; reserved 5; }")
				if got := codes(t, base, replace(base, "reserved 5; }", "LATER = 5; }"), Source); !slices.Equal(got, []diag.Code{diag.ReservationRemoved}) {
					t.Errorf("codes %v, want ReservationRemoved", got)
				}
				return
			}
			if got := codes(t, show, tc.cur, Source); !slices.Equal(got, tc.want) && len(got)+len(tc.want) != 0 {
				t.Errorf("codes %v, want %v", got, tc.want)
			}
		})
	}
}

// Narrowing `T?` to `T` is fine: a reader that tolerated nil tolerates a value.
func TestNarrowingPresenceIsNotBreaking(t *testing.T) {
	base := replace(show, "string name = 2;", "string? name = 2;")
	if got := codes(t, base, show, Source); len(got) != 0 {
		t.Errorf("codes %v, want none", got)
	}
}

// --level wire keeps what a running reader feels and drops what only breaks a
// consumer's compile.
func TestWireLevelDropsSourceOnlyBreaks(t *testing.T) {
	cur := replace(replace(show, "string name = 2;", "string title = 2;"), "Status status = 3;", "int64 status = 3;")
	if got := codes(t, show, cur, Source); !slices.Equal(got, []diag.Code{diag.FieldRenamed, diag.FieldTypeChanged}) {
		t.Errorf("source: %v", got)
	}
	if got := codes(t, show, cur, Wire); !slices.Equal(got, []diag.Code{diag.FieldTypeChanged}) {
		t.Errorf("wire: %v", got)
	}
}

// A view is the consumer's own; changing or removing it breaks nobody else.
func TestViewsAreNotCompared(t *testing.T) {
	base := show + "view SlimShow of Show { id; name; }\n"
	cur := show + "view Other of Show { id; }\n"
	if got := codes(t, base, cur, Source); len(got) != 0 {
		t.Errorf("codes %v, want none", got)
	}
}

func TestUnionBreaks(t *testing.T) {
	base := head + `enum Kind { NONE = 0; A = 1; B = 2; }
struct Pa { int64 x = 1; }
union Payload of Kind { A Pa; B int64; }
`
	if got := codes(t, base, replace(base, " B int64;", ""), Source); !slices.Equal(got, []diag.Code{diag.UnionArmRemoved}) {
		t.Errorf("arm removed: %v", got)
	}
	if got := codes(t, base, replace(base, "B int64;", "B string;"), Source); !slices.Equal(got, []diag.Code{diag.UnionArmTypeChanged}) {
		t.Errorf("arm type: %v", got)
	}
}

func replace(s, old, new string) string { return strings.ReplaceAll(s, old, new) }

// `[bin]` changes a uuid's bytes, so adding or dropping it is a type change on
// the wire.
func TestBinIsTheWires(t *testing.T) {
	old := "revision 1;\nnamespace N;\ntable T { key string id = 1; uuid g = 2; }\n"
	cur := strings.Replace(old, "uuid g = 2;", "uuid g = 2 [bin];", 1)
	for _, pair := range [][2]string{{old, cur}, {cur, old}} {
		if got := codes(t, pair[0], pair[1], Wire); !slices.Equal(got, []diag.Code{diag.FieldTypeChanged}) {
			t.Errorf("%v", got)
		}
	}
	if got := codes(t, cur, cur, Wire); len(got) != 0 {
		t.Errorf("unchanged: %v", got)
	}
}
