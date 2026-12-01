package mod

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// The prague.mod editor grammars copy the parser's closed word sets: its
// directives and a require's generate= modes. These tests read the copies
// back and fail when they drift.

// words is the first `(a|b|c)` alternation after marker in a grammar.
func words(t *testing.T, path, marker string) []string {
	t.Helper()
	text, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	s := string(text)
	i := strings.Index(s, marker)
	if i < 0 {
		t.Fatalf("%s has no %q", path, marker)
	}
	m := regexp.MustCompile(`\(([a-z|\\]+)\)`).FindStringSubmatch(s[i:])
	if m == nil {
		t.Fatalf("%s: no alternation after %q", path, marker)
	}
	// Vim writes the alternation `\(a\|b\)`; the backslashes are syntax.
	w := strings.Split(strings.ReplaceAll(m[1], `\`, ""), "|")
	slices.Sort(w)
	return w
}

func sorted(s []string) []string {
	s = slices.Clone(s)
	slices.Sort(s)
	return s
}

func TestPragueModGrammarsMatchTheParser(t *testing.T) {
	editors := filepath.Join("..", "..", "editors")
	tm := filepath.Join(editors, "vscode", "syntaxes", "praguemod.tmLanguage.json")
	vim := filepath.Join(editors, "vim", "syntax", "praguemod.vim")
	for _, c := range []struct {
		path, marker string
		want         []string
	}{
		{tm, `"match": "^\\s*(`, Directives},
		{tm, `(=)(`, GenerateModes},
		{vim, "praguemodDirective", Directives},
		{vim, "praguemodMode", GenerateModes},
	} {
		if got := words(t, c.path, c.marker); !slices.Equal(got, sorted(c.want)) {
			t.Errorf("%s after %q has %v, the parser has %v", filepath.Base(c.path), c.marker, got, sorted(c.want))
		}
	}
}

// Directives is the parser's set: each one parses, and a word outside it is
// an unknown directive.
func TestDirectivesAreWhatTheParserReads(t *testing.T) {
	lines := map[string]string{
		"module":  "module github.com/acme/bo",
		"prague":  "prague 1",
		"publish": "publish schemas",
		"replace": "replace github.com/acme/x => ../x",
		"require": "require github.com/acme/x v1.0.0",
	}
	if got := slices.Sorted(func(yield func(string) bool) {
		for k := range lines {
			if !yield(k) {
				return
			}
		}
	}); !slices.Equal(got, sorted(Directives)) {
		t.Fatalf("this test covers %v, Directives is %v", got, sorted(Directives))
	}
	for _, d := range Directives {
		text := "module github.com/acme/bo\nprague 1\n"
		if d != "module" && d != "prague" {
			text += lines[d] + "\n"
		}
		if _, err := Parse("prague.mod", []byte(text)); err != nil {
			t.Errorf("%s: %v", d, err)
		}
	}
	if _, err := Parse("prague.mod", []byte("module github.com/acme/bo\nexclude x\n")); err == nil || !strings.Contains(err.Error(), "unknown directive") {
		t.Errorf("an unknown directive parsed: %v", err)
	}
}

// The sample in editors/testdata is a valid prague.mod.
func TestThePragueModSampleParses(t *testing.T) {
	text, err := os.ReadFile(filepath.Join("..", "..", "editors", "testdata", "prague.mod"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Parse("prague.mod", text); err != nil {
		t.Error(err)
	}
}
