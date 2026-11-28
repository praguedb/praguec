package check

import (
	"strings"
	"testing"

	"github.com/praguedb/praguec/internal/diag"
)

func TestDocsAttachToWhatTheySitAbove(t *testing.T) {
	s := checkClean(t, map[string]string{"a.prague": `revision 1;
namespace A;
/// The status.
enum Status {
  /// Nothing yet.
  NONE = 0;
  LIVE = 1;
}
/// A show.
///
/// Second paragraph.
table Show {
  /// The id.
  key int64 id = 1;
  // a plain comment is not a doc
  string name = 2;
  Status status = 3;
}
view SlimShow of Show {
  id;
  /// The view's own words.
  status;
}
`})
	f := s.Files[0]
	show, status, slim := f.Decl("Show"), f.Decl("Status"), f.Decl("SlimShow")
	for _, tc := range []struct{ got, want string }{
		{status.Doc, "The status."},
		{status.EnumMembers[0].Doc, "Nothing yet."},
		{status.EnumMembers[1].Doc, ""},
		{show.Doc, "A show.\n\nSecond paragraph."},
		{show.Member("id").Doc, "The id."},
		{show.Member("name").Doc, ""},
		{show.Member("status").Doc, ""},
		{slim.Doc, ""},
		{slim.Member("id").Doc, "The id."},
		{slim.Member("status").Doc, "The view's own words."},
	} {
		if tc.got != tc.want {
			t.Errorf("doc %q, want %q", tc.got, tc.want)
		}
	}
}

// C#'s rule for the space after `///`: one whitespace character goes when
// every line has one. `/** */` is C#'s other doc form, its `*` margin dropped.
func TestDocTextFollowsCSharpsRules(t *testing.T) {
	s := checkClean(t, map[string]string{"a.prague": `revision 1;
namespace A;
table Show {
  /// <summary>
  ///   indented
  /// </summary>
  int64 a = 1;
  ///tight
  /// loose
  int64 b = 2;
  /**
   * <summary>Delimited.</summary>
   */
  int64 c = 3;
  /** One line. */
  int64 d = 4;
}
`})
	show := s.Files[0].Decl("Show")
	for name, want := range map[string]string{
		"a": "<summary>\n  indented\n</summary>",
		"b": "tight\n loose",
		"c": "<summary>Delimited.</summary>",
		"d": "One line.",
	} {
		if got := show.Member(name).Doc; got != want {
			t.Errorf("%s: doc %q, want %q", name, got, want)
		}
	}
}

// A doc comment that does not parse as XML, or that documents nothing, warns
// and the schema still checks: C#'s own compiler does the same.
func TestDocCommentWarnings(t *testing.T) {
	set, _, bag := checkSet(t, map[string]string{"a.prague": `revision 1;
/// above the namespace
namespace A;
table Show {
  /// <summary>a & b</summary>
  int64 a = 1;
  /// detached by the blank line

  int64 b = 2;
  /// above the brace
}
/// at the end
`})
	assertCodes(t, set, bag, diag.MalformedDocComment, diag.OrphanDocComment, diag.OrphanDocComment, diag.OrphanDocComment, diag.OrphanDocComment)
	if bag.HasErrors() {
		t.Error("a doc comment warning stopped the schema")
	}
}

// A doc a view member inherits is moved into the view: the source's own name
// becomes the view's, a member the view leaves out becomes code text, and
// another type gets its namespace, so the C# still resolves every cref in a
// consumer's namespace (CS1574 otherwise).
func TestAnInheritedDocsCrefsNameWhatTheViewHas(t *testing.T) {
	s := checkClean(t, map[string]string{
		"contracts.prague": `revision 1;
namespace Contracts;
enum Currency : uint16 { UNKNOWN = 0; }
table Rate {
  key int64 id = 1;
  /// Against <see cref="Base"/>, in <see cref="Currency"/>, on <see cref="Rate"/>.
  /// See <see cref="Id">the key</see> and <see cref="T:Other"/>.
  /// <seealso cref="Base"/>
  Currency quote = 2;
  Currency base = 3;
}
`,
		"bo.prague": `revision 1;
namespace Bo;
import "contracts.prague";
view Rate of Contracts.Rate { id; quote; }
`,
	})
	got := s.File("bo.prague").Decl("Rate").Member("quote").Doc
	want := "Against <c>Base</c>, in <see cref=\"Contracts.Currency\"/>, on <see cref=\"Rate\"/>.\n" +
		"See <see cref=\"Id\">the key</see> and <see cref=\"T:Other\"/>."
	if got != want {
		t.Errorf("doc =\n%q\nwant\n%q", got, want)
	}
	if src := s.File("contracts.prague").Decl("Rate").Member("quote").Doc; !strings.Contains(src, `cref="Base"`) {
		t.Errorf("the source's own doc changed: %q", src)
	}
}
