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
// A partly qualified cref means what it meant in the source's namespace, and
// the view gets it fully qualified (CS1574 otherwise).
func TestADottedCrefIsQualifiedFromTheSourcesNamespace(t *testing.T) {
	s := checkClean(t, map[string]string{
		"enums.prague": `revision 1;
namespace B2Tech.CurrencyManager.Contracts;
enum Currency : uint16 { UNKNOWN = 0; USD = 1; }
`,
		"info.prague": `revision 1;
namespace B2Tech.CurrencyManager;
import "enums.prague";
table CurrencyInfo {
  /// The <see cref="Contracts.Currency"/>, e.g. <see cref="Contracts.Currency.USD"/>; see <see cref="CurrencyInfo.Name"/>
  /// and <see cref="CurrencyInfo.Rank"/>, not <see cref="System.String"/>.
  key uint16 number = 1;
  string name = 2;
  int32 rank = 3;
}
`,
		"bo.prague": `revision 1;
namespace Bo.Funds.Caches;
import "info.prague";
view CurrencyInfo of B2Tech.CurrencyManager.CurrencyInfo { number; name; }
`,
	})
	got := s.File("bo.prague").Decl("CurrencyInfo").Member("number").Doc
	want := `The <see cref="B2Tech.CurrencyManager.Contracts.Currency"/>, e.g. <see cref="B2Tech.CurrencyManager.Contracts.Currency.USD"/>; see <see cref="Name"/>` + "\n" +
		`and <c>Rank</c>, not <see cref="System.String"/>.`
	if got != want {
		t.Errorf("doc =\n%s\nwant\n%s", got, want)
	}
}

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

// A cref to a declaration the view's file has one view of names that view,
// as the foreign key does; with two it names the declaration, fully
// qualified, as PRAGUEC0336 declines to pick.
func TestAnInheritedCrefNamesTheFilesViewOfItsTarget(t *testing.T) {
	producer := `revision 1;
namespace B2Tech.CurrencyManager.Caches;
table CurrencyInfo { key uint16 number = 1; string name = 2; string symbol = 3; }
table ExchangeRate {
  key int64 id = 1;
  /// Of <see cref="CurrencyInfo"/>, named <see cref="B2Tech.CurrencyManager.Caches.CurrencyInfo.Name"/>, shown as <see cref="CurrencyInfo.Symbol"/>.
  uint16 quote = 2 [references(CurrencyInfo)];
}
`
	for _, tc := range []struct{ views, want string }{
		{"view CurrencyInfo of B2Tech.CurrencyManager.Caches.CurrencyInfo { number; name; }\n",
			`Of <see cref="Bo.Funds.Caches.CurrencyInfo"/>, named <see cref="Bo.Funds.Caches.CurrencyInfo.Name"/>, shown as <see cref="B2Tech.CurrencyManager.Caches.CurrencyInfo.Symbol"/>.`},
		{"view A of B2Tech.CurrencyManager.Caches.CurrencyInfo { number; }\nview B of B2Tech.CurrencyManager.Caches.CurrencyInfo { number; }\n",
			`Of <see cref="B2Tech.CurrencyManager.Caches.CurrencyInfo"/>, named <see cref="B2Tech.CurrencyManager.Caches.CurrencyInfo.Name"/>, shown as <see cref="B2Tech.CurrencyManager.Caches.CurrencyInfo.Symbol"/>.`},
	} {
		set, s, bag := checkSet(t, map[string]string{
			"producer.prague": producer,
			"bo.prague": "revision 1;\nnamespace Bo.Funds.Caches;\nimport \"producer.prague\";\n" +
				"view ExchangeRate of B2Tech.CurrencyManager.Caches.ExchangeRate { id; quote; }\n" + tc.views,
		})
		if bag.HasErrors() {
			t.Fatal(renderAll(set, bag))
		}
		if got := s.File("bo.prague").Decl("ExchangeRate").Member("quote").Doc; got != tc.want {
			t.Errorf("doc =\n%s\nwant\n%s", got, tc.want)
		}
	}
}
