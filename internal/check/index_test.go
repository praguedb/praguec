package check

import (
	"strings"
	"testing"

	"github.com/praguedb/praguec/internal/diag"
)

// indexSchema is a table with one unique field and a view over it; body is the
// view's body.
func indexSchema(table, body string) map[string]string {
	return map[string]string{"a.prague": `revision 1;
namespace A;
enum Status { NONE = 0; LIVE = 1; }
table Show {
  key int64 id = 1;
  string code = 2 [unique];
  Status status = 3;
  int64 starts = 4;
  bool live = 5;
` + table + `
}
view ShowCache of Show {
` + body + `
}
`}
}

func viewMember(t *testing.T, s *Schema, name string) *Member {
	t.Helper()
	for _, f := range s.Files {
		for _, d := range f.Decls {
			if d.Name != "ShowCache" {
				continue
			}
			for _, m := range d.Members {
				if m.Name == name {
					return m
				}
			}
		}
	}
	t.Fatalf("ShowCache has no %s", name)
	return nil
}

// Uniqueness is the producer's and the index the consumer's: a bare [index]
// on a member the table calls [unique] is a unique index, and a many one on
// any other.
func TestABareIndexIsUniqueExactlyWhenTheSourceIs(t *testing.T) {
	s := checkClean(t, indexSchema("", `  id;
  code [index];
  status [index];
  starts [index(range)];
  live;`))
	for name, want := range map[string]IndexKind{
		"id": IndexNone, "code": IndexUnique, "status": IndexMany, "starts": IndexRange, "live": IndexNone,
	} {
		if got := viewMember(t, s, name).Index; got != want {
			t.Errorf("%s: index %d, want %d", name, got, want)
		}
	}
	if !viewMember(t, s, "code").Unique {
		t.Error("code: the view member does not inherit [unique]")
	}
}

func TestAViewMayIndexAUniqueMemberAsMany(t *testing.T) {
	s := checkClean(t, indexSchema("", "  code [index(many)];"))
	if got := viewMember(t, s, "code").Index; got != IndexMany {
		t.Errorf("index %d, want many", got)
	}
}

func TestIndexRules(t *testing.T) {
	for _, tc := range []struct {
		name, table, body string
		want              diag.Code
		says              string
	}{
		{"a view cannot promise uniqueness", "", "  code [index(unique)];", diag.MalformedIndex, "mark the field `[unique]` in `Show`"},
		{"unknown kind", "", "  code [index(fast)];", diag.MalformedIndex, "is not a kind"},
		{"range needs an order", "", "  live [index(range)];", diag.IndexTypeUnsupported, "no order"},
		{"one index per member", "", "  status [index] [index];", diag.DuplicateIndex, "already indexed"},
		{"unique belongs to the source", "", "  id [unique];", diag.UniqueOutsideSource, "producer's fact"},
		{"index belongs to the view", "  int64 other = 6 [index];", "  id;", diag.IndexOutsideView, "consumer's view"},
		{"a list has no one value to be unique", "  list<int64> others = 6 [unique];", "  id;", diag.IndexTypeUnsupported, "is a list"},
		{"nor has an optional list", "  list<int64>? others = 6 [unique];", "  id;", diag.IndexTypeUnsupported, "is a list"},
		{"unique takes no argument", "  int64 other = 6 [unique(yes)];", "  id;", diag.MalformedIndex, "takes no arguments"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			set, _, bag := checkSet(t, indexSchema(tc.table, tc.body))
			assertCodes(t, set, bag, tc.want)
			if msg := bag.All()[0].Message; !strings.Contains(msg, tc.says) {
				t.Errorf("message %q does not say %q", msg, tc.says)
			}
		})
	}
}

func TestIndexOnADeclarationIsRejected(t *testing.T) {
	set, _, bag := checkSet(t, map[string]string{"a.prague": `revision 1;
namespace A;
table Show [index] {
  key int64 id = 1;
}
`})
	assertCodes(t, set, bag, diag.IndexOutsideView)
}
