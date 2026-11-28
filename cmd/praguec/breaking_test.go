package main

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

const showV1 = `revision 1;
namespace Shop;
table Show {
  key int64 id = 1;
  string name = 2;
  int32 seats = 3;
}
`

func writeSchema(t *testing.T, dir, name, text string) {
	t.Helper()
	p := filepath.Join(dir, name)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

func runBreaking(t *testing.T, args ...string) (string, int) {
	t.Helper()
	var out, errb bytes.Buffer
	code := breakingCmd(args, &out, &errb)
	return errb.String(), code
}

func TestBreakingAgainstADirectory(t *testing.T) {
	root := t.TempDir()
	base, cur := filepath.Join(root, "base"), filepath.Join(root, "cur")
	writeSchema(t, base, "show.prague", showV1)
	writeSchema(t, cur, "show.prague", strings.Replace(showV1, "int32 seats", "string seats", 1))
	t.Chdir(cur)

	stderr, code := runBreaking(t, "--against-dir", base, "show.prague")
	if code != exitDiags || !strings.Contains(stderr, "PRAGUEC1003") || !strings.Contains(stderr, "tag 3 of `Show` held int32 and holds string") {
		t.Errorf("exit %d, stderr:\n%s", code, stderr)
	}

	writeSchema(t, cur, "show.prague", strings.Replace(showV1, "int32 seats = 3;", "int32 seats = 3;\n  int64 extra = 4;", 1))
	if stderr, code := runBreaking(t, "--against-dir", base, "show.prague"); code != exitOK {
		t.Errorf("an addition: exit %d, stderr:\n%s", code, stderr)
	}
}

// A rename breaks only consumers' compiles, so --level wire passes it.
func TestBreakingWireLevelPassesARename(t *testing.T) {
	root := t.TempDir()
	base, cur := filepath.Join(root, "base"), filepath.Join(root, "cur")
	writeSchema(t, base, "show.prague", showV1)
	writeSchema(t, cur, "show.prague", strings.Replace(showV1, "string name", "string title", 1))
	t.Chdir(cur)
	if _, code := runBreaking(t, "--against-dir", base, "show.prague"); code != exitDiags {
		t.Errorf("source level: exit %d", code)
	}
	if stderr, code := runBreaking(t, "--against-dir", base, "--level", "wire", "show.prague"); code != exitOK {
		t.Errorf("wire level: exit %d, stderr:\n%s", code, stderr)
	}
}

// --against reads the baseline out of git without touching the working tree;
// a removal is reported at the file as it was, named path@rev.
func TestBreakingAgainstAGitRevision(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("no git")
	}
	dir := t.TempDir()
	git := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-C", dir, "-c", "user.name=t", "-c", "user.email=t@t", "-c", "commit.gpgsign=false"}, args...)...)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	writeSchema(t, dir, "schemas/show.prague", showV1)
	git("init", "-q")
	git("add", ".")
	git("commit", "-q", "-m", "v1")
	git("tag", "v1")
	writeSchema(t, dir, "schemas/show.prague", strings.Replace(showV1, "  int32 seats = 3;\n", "", 1))
	t.Chdir(dir)

	stderr, code := runBreaking(t, "--against", "v1", "schemas")
	if code != exitDiags || !strings.Contains(stderr, "schemas/show.prague@v1:6:3") || !strings.Contains(stderr, "reserve it with `reserved 3;`") {
		t.Errorf("exit %d, stderr:\n%s", code, stderr)
	}
	if b, _ := os.ReadFile(filepath.Join(dir, "schemas/show.prague")); strings.Contains(string(b), "seats") {
		t.Error("the working tree was rewritten")
	}
}

func TestBreakingReportsAsJSON(t *testing.T) {
	root := t.TempDir()
	base, cur := filepath.Join(root, "base"), filepath.Join(root, "cur")
	writeSchema(t, base, "show.prague", showV1)
	writeSchema(t, cur, "show.prague", strings.Replace(strings.Replace(showV1, "int32 seats", "string seats", 1), "string name", "string title", 1))
	t.Chdir(cur)

	var out, errb bytes.Buffer
	code := breakingCmd([]string{"--against-dir", base, "--format", "json", "show.prague"}, &out, &errb)
	want := `{
  "version": 1,
  "against": ` + jsonString(t, base) + `,
  "wire": true,
  "breaks": [
    {
      "code": "PRAGUEC1005",
      "level": "source",
      "file": "show.prague",
      "line": 5,
      "column": 3,
      "message": "tag 2 of ` + "`Show`" + ` was ` + "`name`" + ` and is ` + "`title`" + `; the wire is unchanged, but consumers compile against the name"
    },
    {
      "code": "PRAGUEC1003",
      "level": "wire",
      "file": "show.prague",
      "line": 6,
      "column": 3,
      "message": "tag 3 of ` + "`Show`" + ` held int32 and holds string; a reader decodes the old bytes as the new type"
    }
  ]
}
`
	if code != exitDiags || out.String() != want || errb.Len() != 0 {
		t.Errorf("exit %d, stderr %q, got:\n%s", code, errb.String(), out.String())
	}

	writeSchema(t, cur, "show.prague", showV1)
	out.Reset()
	if code := breakingCmd([]string{"--against-dir", base, "--format", "json", "show.prague"}, &out, &errb); code != exitOK || !strings.Contains(out.String(), `"breaks": []`) {
		t.Errorf("no breaks: exit %d, got:\n%s", code, out.String())
	}
}

func TestBreakingNeedsExactlyOneBaseline(t *testing.T) {
	if _, code := runBreaking(t, "show.prague"); code != exitUsage {
		t.Errorf("none: exit %d", code)
	}
	if _, code := runBreaking(t, "--against", "HEAD", "--against-dir", ".", "show.prague"); code != exitUsage {
		t.Errorf("both: exit %d", code)
	}
}

func jsonString(t *testing.T, s string) string {
	t.Helper()
	b, err := json.Marshal(s)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}
