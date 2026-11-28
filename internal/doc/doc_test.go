package doc

import (
	"slices"
	"strings"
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

const full = `<remarks>Keyed by <c>id</c>; <paramref name="seats"/> &lt; 10 is low.<para>See <see href="https://x.y">the docs</see>, <see cref="T:Shop.Venue"/>, <see cref="List{T}"/> and <see langword="null"/>.</para></remarks>
<summary>A show on sale.</summary>
<example>
<code>
var s = new Show();
  s.Id = 1;
</code>
</example>
<list type="bullet"><item><term>live</term><description>on sale</description></item><item><description>plain</description></item></list>
<list type="number"><item><description>one</description></item><item><description>two</description></item></list>`

// The summary leads in both, wherever it was written: rustdoc and godoc take
// the first line or sentence as the synopsis.
func TestMarkdown(t *testing.T) {
	want := []string{
		"A show on sale.",
		"",
		"Keyed by `id`; `seats` &lt; 10 is low.",
		"",
		"See [the docs](https://x.y), [`Venue`], [`List`] and `null`.",
		"",
		"# Examples",
		"",
		"```text",
		"var s = new Show();",
		"  s.Id = 1;",
		"```",
		"",
		"- **live** — on sale",
		"- plain",
		"",
		"1. one",
		"2. two",
	}
	if got := Markdown(full); !slices.Equal(got, want) {
		t.Errorf("Markdown =\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

func TestPlain(t *testing.T) {
	want := []string{
		"A show on sale.",
		"",
		"Keyed by id; seats < 10 is low.",
		"",
		"See the docs, Venue, List and null.",
		"",
		"# Examples",
		"",
		"\tvar s = new Show();",
		"\t  s.Id = 1;",
		"",
		"  - live — on sale",
		"  - plain",
		"",
		"  1. one",
		"  2. two",
	}
	if got := Plain(full); !slices.Equal(got, want) {
		t.Errorf("Plain =\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	for doc, want := range map[string][]string{
		"A show.\n\n\nCached by id.":               {"A show.", "", "Cached by id."},
		"Seats < 10 &amp; more.":                   {"Seats < 10 &amp; more."}, // not XML: as written
		"<summary>a &lt; b &amp;&amp; c</summary>": {"a < b && c"},
		"<summary>One<br/>Two</summary>":           {"One", "Two"},
	} {
		if got := Plain(doc); !slices.Equal(got, want) {
			t.Errorf("Plain(%q) = %q, want %q", doc, got, want)
		}
	}
}

func TestWellFormed(t *testing.T) {
	for doc, ok := range map[string]bool{
		"plain & text < too":            true,
		"<summary>fine</summary>":       true,
		"<summary>unclosed":             false,
		"<summary>a & b</summary>":      false,
		"<see cref=\"List<T>\"/>":       false,
		"<see cref=\"List{T}\"/> works": true,
	} {
		if got := WellFormed(doc) == nil; got != ok {
			t.Errorf("WellFormed(%q) = %v, want %v", doc, got, ok)
		}
	}
}
