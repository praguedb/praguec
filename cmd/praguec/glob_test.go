package main

import (
	"bytes"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestGlobMatchesSegmentsAndDoubleStar(t *testing.T) {
	root := t.TempDir()
	for _, f := range []string{"a.prague", "b.txt", "x/c.prague", "x/y/d.prague", "z/e.prague"} {
		writeSchema(t, root, f, "")
	}
	t.Chdir(root)
	for pattern, want := range map[string][]string{
		"*.prague":      {"a.prague"},
		"**/*.prague":   {"a.prague", "x/c.prague", "x/y/d.prague", "z/e.prague"},
		"x/**/*.prague": {"x/c.prague", "x/y/d.prague"},
		"x/*/*.prague":  {"x/y/d.prague"},
		"[xz]/*.prague": {"x/c.prague", "z/e.prague"},
		"none/**/*":     nil,
	} {
		got, err := glob(pattern)
		if err != nil {
			t.Fatalf("%s: %v", pattern, err)
		}
		for i := range got {
			got[i] = filepath.ToSlash(got[i])
		}
		if !slices.Equal(got, want) {
			t.Errorf("%s matched %v, want %v", pattern, got, want)
		}
	}
	if _, err := glob("[x.prague"); err == nil {
		t.Error("an unclosed [ is not an error")
	}
}

// A pattern the shell did not expand -- quoted, here -- reaches praguec, which
// expands it; a file a directory and a pattern both reach is loaded once.
func TestCheckTakesAGlob(t *testing.T) {
	root := t.TempDir()
	writeSchema(t, root, "schemas/shop/show.prague", showV1)
	t.Chdir(root)
	var out, errb bytes.Buffer
	if code := run([]string{"check", "-I", "schemas", "schemas/**/*.prague", "schemas"}, &out, &errb); code != exitOK {
		t.Errorf("exit %d, stderr:\n%s", code, errb.String())
	}
	errb.Reset()
	if code := run([]string{"check", "nothing/**/*.prague"}, &out, &errb); code != exitUsage || !strings.Contains(errb.String(), "no .prague files") {
		t.Errorf("a pattern matching nothing: exit %d, stderr:\n%s", code, errb.String())
	}
}

// breaking matches a pattern again in the baseline, so a file the baseline
// has and the current tree does not is still compared -- and its removal
// still found.
func TestBreakingMatchesAGlobInTheBaseline(t *testing.T) {
	root := t.TempDir()
	base, cur := filepath.Join(root, "base"), filepath.Join(root, "cur")
	writeSchema(t, base, "schemas/show.prague", showV1)
	writeSchema(t, base, "schemas/old/venue.prague", "revision 1;\nnamespace Shop;\nrecord Venue { int64 id = 1; }\n")
	writeSchema(t, cur, "schemas/show.prague", showV1)
	t.Chdir(cur)
	stderr, code := runBreaking(t, "--against-dir", base, "-I", "schemas", "schemas/**/*.prague")
	if code != exitDiags || !strings.Contains(stderr, "PRAGUEC1000") || !strings.Contains(stderr, "Venue") {
		t.Errorf("exit %d, stderr:\n%s", code, stderr)
	}
}
