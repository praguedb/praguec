package doc

import (
	"slices"
	"testing"
)

func TestCSharp(t *testing.T) {
	for _, tc := range []struct {
		doc  string
		want []string
	}{
		{"", nil},
		{"A show.", []string{"<summary>A show.</summary>"}},
		{"Seats < 10 & more.", []string{"<summary>Seats &lt; 10 &amp; more.</summary>"}},
		{"A show.\n\nCached by id.", []string{"<summary>", "A show.", "", "Cached by id.", "</summary>"}},
		{"<summary>A show.</summary>\n<remarks>See <see cref=\"Venue\"/>.</remarks>",
			[]string{"<summary>A show.</summary>", "<remarks>See <see cref=\"Venue\"/>.</remarks>"}},
	} {
		if got := CSharp(tc.doc); !slices.Equal(got, tc.want) {
			t.Errorf("CSharp(%q) = %q, want %q", tc.doc, got, tc.want)
		}
	}
}

func TestPlain(t *testing.T) {
	for _, tc := range []struct {
		doc  string
		want []string
	}{
		{"", nil},
		{"A show.\n\n\nCached by id.", []string{"A show.", "", "Cached by id."}},
		{"Seats < 10 &amp; more.", []string{"Seats < 10 &amp; more."}}, // not XML: as written
		{"<summary>\nA show at a <see cref=\"T:Shop.Venue\"/>, never <see langword=\"null\"/>.\n</summary>\n<remarks>Keyed by <c>id</c>;<para>see <see href=\"https://x.y\">the docs</see>.</para></remarks>",
			[]string{"A show at a Venue, never null.", "", "Keyed by id;", "", "see the docs."}},
		{"<summary>a &lt; b &amp;&amp; c</summary>", []string{"a < b && c"}},
		{"<summary>One<br/>Two</summary>", []string{"One", "Two"}},
	} {
		if got := Plain(tc.doc); !slices.Equal(got, tc.want) {
			t.Errorf("Plain(%q) =\n%q\nwant\n%q", tc.doc, got, tc.want)
		}
	}
}
