package syntax

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// The editor grammars under editors/ keep their own copies of the closed word
// sets this package owns. A copy is the edit that gets forgotten, so these tests
// read the copies back and fail the day they drift from the parser.

var (
	textMateGrammar = filepath.Join("..", "..", "editors", "vscode", "syntaxes", "prague.tmLanguage.json")
	vimSyntax       = filepath.Join("..", "..", "editors", "vim", "syntax", "prague.vim")
)

// alternation returns the words of the first `(a|b|c)` group in the grammar
// that follows marker.
func alternation(t *testing.T, grammar, marker string) []string {
	t.Helper()
	i := strings.Index(grammar, marker)
	if i < 0 {
		t.Fatalf("grammar has no %q", marker)
	}
	m := regexp.MustCompile(`\(([a-z0-9_|]+)\)`).FindStringSubmatch(grammar[i:])
	if m == nil {
		t.Fatalf("no alternation after %q", marker)
	}
	words := strings.Split(m[1], "|")
	slices.Sort(words)
	return words
}

func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	return keys
}

func TestTextMateGrammarMatchesParser(t *testing.T) {
	b, err := os.ReadFile(textMateGrammar)
	if err != nil {
		t.Fatal(err)
	}
	g := string(b)

	cases := []struct {
		what, marker string
		want         []string
	}{
		{"scalar types", `"builtin-type"`, sortedKeys(scalarTypes)},
		{"collections", `"generic"`, sortedKeys(collectionTypes)},
		{"Prague annotations", `\\G\\s*(references`, sortedKeys(protopAnnotations)},
		{"backends", `"name": "meta.annotation.passthrough`, sortedKeys(backends)},
	}
	for _, c := range cases {
		if got := alternation(t, g, c.marker); !slices.Equal(got, c.want) {
			t.Errorf("%s: grammar has %v, parser has %v", c.what, got, c.want)
		}
	}
}

func TestVimSyntaxNamesEveryWord(t *testing.T) {
	b, err := os.ReadFile(vimSyntax)
	if err != nil {
		t.Fatal(err)
	}
	vim := string(b)
	// Vim spells the integer ladder as one pattern, so check the rest by name.
	for _, set := range [][]string{sortedKeys(protopAnnotations), sortedKeys(collectionTypes), sortedKeys(backends)} {
		for _, w := range set {
			if !strings.Contains(vim, w) {
				t.Errorf("editors/vim/syntax/prague.vim does not name %q", w)
			}
		}
	}
	for name := range scalarTypes {
		if !integerScalarTypes[name] && !strings.Contains(vim, name) {
			t.Errorf("editors/vim/syntax/prague.vim does not name scalar %q", name)
		}
	}
	if !strings.Contains(vim, `u\=int\(8\|16\|32\|64\)`) {
		t.Error("editors/vim/syntax/prague.vim lost the integer ladder pattern")
	}
}
