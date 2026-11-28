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
  "schema": false,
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
  ],
  "changes": []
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

// The report tells the three bumps apart: breaks for a major, a schema change
// for a minor, and only doc changes or comments and layout for a patch.
func TestBreakingJSONTellsTheBumpApart(t *testing.T) {
	report := func(t *testing.T, cur string) breakingReport {
		t.Helper()
		root := t.TempDir()
		base, dir := filepath.Join(root, "base"), filepath.Join(root, "cur")
		writeSchema(t, base, "show.prague", showV1)
		writeSchema(t, dir, "show.prague", cur)
		t.Chdir(dir)
		var out, errb bytes.Buffer
		breakingCmd([]string{"--against-dir", base, "--format", "json", "show.prague"}, &out, &errb)
		var r breakingReport
		if err := json.Unmarshal(out.Bytes(), &r); err != nil {
			t.Fatalf("%v\n%s%s", err, out.String(), errb.String())
		}
		return r
	}
	kinds := func(r breakingReport) []string {
		var k []string
		for _, c := range r.Changes {
			k = append(k, c.Kind+"/"+c.Level)
		}
		return k
	}

	// Comments and layout: nothing at all.
	r := report(t, strings.Replace(showV1, "table Show {", "// a note\ntable   Show {\n", 1))
	if len(r.Breaks)+len(r.Changes) != 0 || r.Schema {
		t.Errorf("comments and layout: %+v", r)
	}
	// A doc alone: a doc change, not a schema one.
	r = report(t, strings.Replace(showV1, "  string name = 2;", "  /// The name.\n  string name = 2;", 1))
	if got := kinds(r); r.Schema || strings.Join(got, ",") != "doc-changed/doc" {
		t.Errorf("a doc: schema %v, changes %v", r.Schema, got)
	}
	// Additions: schema changes, no breaks.
	r = report(t, strings.Replace(showV1, "  int32 seats = 3;\n", "  int32 seats = 3 [unique];\n  int64 extra = 4;\n  reserved 9;\n}\nview SlimShow of Show { id; }\nstruct New { int64 a = 1;", 1))
	if got := kinds(r); !r.Schema || len(r.Breaks) != 0 || strings.Join(got, ",") != "annotations-changed/schema,field-added/schema,reservation-added/schema,declaration-added/schema,declaration-added/schema" {
		t.Errorf("additions: schema %v, breaks %d, changes %v", r.Schema, len(r.Breaks), got)
	}
}
