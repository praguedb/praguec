package csprague1

import (
	"flag"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/praguedb/praguec/internal/check"
	"github.com/praguedb/praguec/internal/csharp"
	"github.com/praguedb/praguec/internal/diag"
	"github.com/praguedb/praguec/internal/source"
	"github.com/praguedb/praguec/internal/syntax"
)

var update = flag.Bool("update", false, "rewrite the goldens in testdata/golden")

const shopFixture = "shop.prague"

func readFixture(t *testing.T, name string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("testdata", name))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func schemaOf(t *testing.T, name, src string) *check.Schema {
	t.Helper()
	var bag diag.Bag
	f := source.NewFile(name, src)
	schema := check.Check(check.FileSet{name: check.Unit{Source: f, File: syntax.Parse(f, &bag)}}, &bag)
	if bag.Len() != 0 {
		t.Fatalf("the fixture does not check cleanly:\n%s", diag.RenderAll(f, &bag))
	}
	return schema
}

// The whole text, one golden per declaration. What it means is held by
// TestAgainstTheRuntime, which needs a .NET SDK and Prague's source.
func TestGoldens(t *testing.T) {
	root := filepath.Join("testdata", "golden")
	units := Emit(schemaOf(t, shopFixture, readFixture(t, shopFixture)))
	if *update {
		if err := os.RemoveAll(root); err != nil {
			t.Fatal(err)
		}
		if err := os.MkdirAll(root, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	var want []string
	for _, u := range units {
		name := u.Namespace + "." + u.TypeName + ".cs"
		want = append(want, name)
		if *update {
			if err := os.WriteFile(filepath.Join(root, name), []byte(u.Source), 0o644); err != nil {
				t.Fatal(err)
			}
			continue
		}
		b, err := os.ReadFile(filepath.Join(root, name))
		if err != nil {
			t.Errorf("no golden for %s (run go test ./internal/csprague1 -update): %v", name, err)
		} else if string(b) != u.Source {
			t.Errorf("emission differs from %s\n--- got ---\n%s\n--- want ---\n%s", name, u.Source, b)
		}
	}
	entries, err := os.ReadDir(root)
	if err != nil {
		t.Fatal(err)
	}
	var have []string
	for _, e := range entries {
		have = append(have, e.Name())
	}
	slices.Sort(want)
	if !slices.Equal(have, want) {
		t.Errorf("testdata/golden holds %v, the schema emits %v", have, want)
	}
}

// No [DataCache] in any spelling, or Prague.Codegen writes a second cache.
func TestNoDataCache(t *testing.T) {
	units := Emit(schemaOf(t, "a.prague", `revision 1;
namespace A;
table T [cs: Prague.Core.DataCache("Orders")] [cs: Serializable] {
  key int64 id = 1;
}
`))
	for _, u := range units {
		if strings.Contains(u.Source, "DataCache(") || strings.Contains(u.Source, "[DataCache") {
			t.Errorf("%s carries a DataCache attribute:\n%s", u.TypeName, u.Source)
		}
	}
	if len(units) != 1 || !strings.Contains(units[0].Source, "[Serializable]") {
		t.Errorf("another annotation is not copied:\n%v", units)
	}
}

// A client's registration names cache classes this mode does not write.
func TestClientsAreSkipped(t *testing.T) {
	s := schemaOf(t, "a.prague", `revision 1;
namespace A;
table T [topic("t")] {
  key int64 id = 1;
}
client Reader {
  consume T;
}
`)
	if units := Emit(s); len(units) != 1 || units[0].TypeName != "T" {
		t.Errorf("a client was written: %v", units)
	}
	if got := SkippedClients(s); len(got) != 1 || got[0].Name != "Reader" {
		t.Errorf("SkippedClients = %v, want Reader", got)
	}
}

// Only a default that MessagePack's formatter would lose costs a formatter,
// and only a declaration that names a formatter of its own still loses one.
func TestAFormatterOnlyWhereADefaultNeedsIt(t *testing.T) {
	s := schemaOf(t, "a.prague", `revision 1;
namespace A;
record Plain {
  int32 count = 1;
  string name = 2 [default("x")];
}
record Needs {
  int32 count = 1 [default(5)];
}
record NeedsOptional {
  string? note = 1 [default("y")];
}
record Names {
  int32 count = 1 [default(5)];
  string raw = 2 [cs: MessagePackFormatter(typeof(X<,>))];
}
`)
	want := map[string]struct {
		formatter bool
		lost      int
	}{"Plain": {false, 0}, "Needs": {true, 0}, "NeedsOptional": {true, 0}, "Names": {false, 1}}
	for _, u := range Emit(s) {
		if got := strings.Contains(u.Source, "class "+u.TypeName+"Formatter<"); got != want[u.TypeName].formatter {
			t.Errorf("%s: a formatter written is %v:\n%s", u.TypeName, got, u.Source)
		}
		if got := len(LostDefaults(u.Decl)); got != want[u.TypeName].lost {
			t.Errorf("%s loses %d defaults, want %d", u.TypeName, got, want[u.TypeName].lost)
		}
	}
}

// TestAgainstTheRuntime compiles the emission with Prague's runtime and
// runs testdata/runtime/Program.cs, which holds it to what Prague.Codegen
// generates from the same schema: bytes, CacheEquals, enrichment.
//
// It runs where PRAGUE_NET names a prague.net checkout that has
// Prague.Primitives, and is skipped elsewhere: no published package has it
// yet. The checkout is copied, never built in.
func TestAgainstTheRuntime(t *testing.T) {
	checkout := os.Getenv("PRAGUE_NET")
	if checkout == "" {
		t.Skip("PRAGUE_NET does not name a prague.net checkout")
	}
	if _, err := os.Stat(filepath.Join(checkout, "src", "Prague.Primitives")); err != nil {
		t.Fatalf("PRAGUE_NET has no Prague.Primitives: %v", err)
	}
	// Resolved, because on macOS the temp directory is behind a link, and
	// NuGet loses a project's transitive references between the two paths.
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	copyTree(t, filepath.Join(checkout, "src"), filepath.Join(root, "src"))
	for _, name := range []string{"Directory.Build.props", "Directory.Build.targets"} {
		copyFile(t, filepath.Join(checkout, name), filepath.Join(root, name))
	}
	copyTree(t, filepath.Join("testdata", "runtime"), filepath.Join(root, "runtime"))

	pair := readFixture(t, filepath.Join("runtime", "pair.prague"))
	in := func(namespace string) *check.Schema {
		return schemaOf(t, "pair.prague", strings.Replace(pair, "NAMESPACE", namespace, 1))
	}
	write := func(namespace, typeName, text string) {
		path := filepath.Join(root, "runtime", namespace+"."+typeName+".cs")
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for _, u := range csharp.Emit(in("Legacy")) {
		write(u.Namespace, u.TypeName, u.Source)
	}
	for _, u := range append(Emit(in("Fresh")), Emit(schemaOf(t, shopFixture, readFixture(t, shopFixture)))...) {
		write(u.Namespace, u.TypeName, u.Source)
	}

	cmd := exec.Command("dotnet", "run", "--project", filepath.Join(root, "runtime"))
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
}

// copyTree copies a source tree without its build output.
func copyTree(t *testing.T, from, to string) {
	t.Helper()
	err := filepath.WalkDir(from, func(path string, e os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if e.IsDir() && (e.Name() == "bin" || e.Name() == "obj") {
			return filepath.SkipDir
		}
		if e.Type().IsRegular() {
			rel, err := filepath.Rel(from, path)
			if err != nil {
				return err
			}
			copyFile(t, path, filepath.Join(to, rel))
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func copyFile(t *testing.T, from, to string) {
	t.Helper()
	b, err := os.ReadFile(from)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(to), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(to, b, 0o644); err != nil {
		t.Fatal(err)
	}
}
