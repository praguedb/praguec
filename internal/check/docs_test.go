package check

import "testing"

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
  /// Detached by the blank line.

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
