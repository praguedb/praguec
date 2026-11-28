package main

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// schema is the least the frontend accepts, plus the imports under test.
func schema(name string, imports ...string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "revision 1;\nnamespace %s;\n", name)
	for _, im := range imports {
		fmt.Fprintf(&b, "import %q;\n", im)
	}
	fmt.Fprintf(&b, "struct %s {\n  int64 id = 1;\n}\n", name)
	return b.String()
}

// graph plants a diamond and a bystander under one root:
//
//	app -> orders -> money
//	app -> users  -> money
//	report -> users
//	tags (imports nothing, imported by nothing)
func graph(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	for name, text := range map[string]string{
		"money.prague":      schema("Money"),
		"orders.prague":     schema("Orders", "money.prague"),
		"users.prague":      schema("Users", "money.prague"),
		"app.prague":        schema("App", "orders.prague", "users.prague"),
		"report/rep.prague": schema("Report", "users.prague"),
		"tags.prague":       schema("Tags"),
	} {
		p := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func runAffected(t *testing.T, stdin string, args ...string) (string, int) {
	t.Helper()
	var out, errb bytes.Buffer
	code := affected(args, strings.NewReader(stdin), &out, &errb)
	if code != exitOK {
		t.Logf("stderr: %s", errb.String())
	}
	return out.String(), code
}

// want is the affected list as paths under dir, one per line.
func want(dir string, names ...string) string {
	var b strings.Builder
	for _, n := range names {
		b.WriteString(filepath.ToSlash(filepath.Join(dir, n)) + "\n")
	}
	return b.String()
}

func TestAChangeReachesEveryImporterTransitively(t *testing.T) {
	dir := graph(t)
	for _, tc := range []struct {
		changed string
		want    []string
	}{
		{"money.prague", []string{"app.prague", "money.prague", "orders.prague", "report/rep.prague", "users.prague"}},
		{"users.prague", []string{"app.prague", "report/rep.prague", "users.prague"}},
		{"app.prague", []string{"app.prague"}},
		{"tags.prague", []string{"tags.prague"}},
		{"README.md", nil}, // not a schema, imported by nothing
	} {
		got, code := runAffected(t, "", "-I", dir, "--changed", filepath.Join(dir, tc.changed), dir)
		if code != exitOK || got != want(dir, tc.want...) {
			t.Errorf("changed %s: exit %d\n got:\n%s want:\n%s", tc.changed, code, got, want(dir, tc.want...))
		}
	}
}

// A deleted schema cannot be loaded, but its importers name it, and they are
// the files a release has to look at.
func TestADeletedFileStillReachesItsImporters(t *testing.T) {
	dir := graph(t)
	gone := filepath.Join(dir, "users.prague")
	if err := os.Remove(gone); err != nil {
		t.Fatal(err)
	}
	got, code := runAffected(t, "", "-I", dir, "--changed", gone, dir)
	if code != exitOK || got != want(dir, "app.prague", "report/rep.prague") {
		t.Errorf("exit %d, got:\n%s", code, got)
	}
}

func TestChangedPathsComeFromStdinAndPrintAsJSON(t *testing.T) {
	dir := graph(t)
	stdin := filepath.Join(dir, "orders.prague") + "\n\n" + filepath.Join(dir, "tags.prague") + "\n"
	got, code := runAffected(t, stdin, "-I", dir, "--changed", "-", "--format", "json", dir)
	wantJSON := fmt.Sprintf("{\n  \"version\": 1,\n  \"affected\": [\n    %q,\n    %q,\n    %q\n  ]\n}\n",
		filepath.ToSlash(filepath.Join(dir, "app.prague")),
		filepath.ToSlash(filepath.Join(dir, "orders.prague")),
		filepath.ToSlash(filepath.Join(dir, "tags.prague")))
	if code != exitOK || got != wantJSON {
		t.Errorf("exit %d, got:\n%s\nwant:\n%s", code, got, wantJSON)
	}
}

// A schema that does not parse may be hiding an import, and an under-reported
// set is the one wrong answer, so affected refuses rather than guesses.
func TestAParseErrorRefusesToAnswer(t *testing.T) {
	dir := graph(t)
	if err := os.WriteFile(filepath.Join(dir, "tags.prague"), []byte("revision 1;\nstruct {"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, code := runAffected(t, "", "-I", dir, "--changed", filepath.Join(dir, "money.prague"), dir); code != exitDiags {
		t.Errorf("exit %d, want %d", code, exitDiags)
	}
}

func TestAffectedNeedsToBeToldWhatChanged(t *testing.T) {
	if _, code := runAffected(t, "", graph(t)); code != exitUsage {
		t.Errorf("exit %d, want %d", code, exitUsage)
	}
}

// --since reads git: a committed edit, an untracked new file, and the diff is
// against the working tree.
func TestSinceReadsTheGitDiffAndUntrackedFiles(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("no git")
	}
	dir := graph(t)
	git := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-C", dir, "-c", "user.name=t", "-c", "user.email=t@t", "-c", "commit.gpgsign=false"}, args...)...)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	git("init", "-q")
	git("add", ".")
	git("commit", "-q", "-m", "base")
	git("tag", "base")

	if err := os.WriteFile(filepath.Join(dir, "orders.prague"), []byte(schema("Orders", "money.prague")+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "fresh.prague"), []byte(schema("Fresh")), 0o644); err != nil {
		t.Fatal(err)
	}

	t.Chdir(dir)
	// git reports real paths; on macOS t.TempDir is under a symlink, so this
	// also holds the two spellings of one file together.
	got, code := runAffected(t, "", "-I", dir, "--since", "base", dir)
	if code != exitOK || got != want(dir, "app.prague", "fresh.prague", "orders.prague") {
		t.Errorf("exit %d, got:\n%s", code, got)
	}
}
