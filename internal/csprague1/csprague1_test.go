package csprague1

import (
	"context"
	"flag"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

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
	schema := check.CheckWith(check.FileSet{name: check.Unit{Source: f, File: syntax.Parse(f, &bag)}}, &bag, check.Options{UniqueForeignKeys: true})
	if bag.HasErrors() {
		t.Fatalf("the fixture does not check:\n%s", diag.RenderAll(f, &bag))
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
	if len(units) != 3 || !strings.Contains(units[0].Source, "[Serializable]") {
		t.Errorf("another annotation is not copied:\n%v", units)
	}
}

// The annotation that is dropped still names the cache class.
func TestCacheNames(t *testing.T) {
	for text, want := range map[string]string{
		"": "TCache", "[cs: DataCache]": "TCache", `[cs: DataCache("Orders")]`: "Orders",
		"[cs: Prague.Core.DataCache(CacheClassName = nameof(A.B.Orders))]": "Orders",
		`[cs: DataCacheIgnoreEquality("x")]`:                               "TCache",
	} {
		units := Emit(schemaOf(t, "a.prague", "revision 1;\nnamespace A;\ntable T "+text+" {\n  key int64 id = 1;\n}\n"))
		if len(units) != 3 || units[2].TypeName != want || !strings.Contains(units[2].Source, "class "+want+" :") {
			t.Errorf("%s: wrote %v, want %s", text, units, want)
		}
	}
}

// A row nothing keys has no cache. A cache only the consumer fills has no
// public writes, and neither has any view's.
func TestWhichCachesAreWritten(t *testing.T) {
	units := Emit(schemaOf(t, "a.prague", `revision 1;
namespace A;
record R {
  int32 a = 1;
}
table Read [topic("read")] {
  key int64 id = 1;
}
table Written [topic("written")] {
  key int64 id = 1;
}
table Unlisted {
  key int64 id = 1;
}
view UnlistedRow of Unlisted {
  id;
}
client Reader {
  consume Read;
  consume, produce Written;
}
`))
	want := map[string]bool{"ReadCache": false, "WrittenCache": true, "UnlistedCache": true, "UnlistedRowCache": false}
	for _, u := range units {
		writes, isCache := want[u.TypeName]
		if strings.HasSuffix(u.TypeName, "Cache") != isCache {
			t.Errorf("%s was written", u.TypeName)
		}
		if isCache && strings.Contains(u.Source, "public void AddOrUpdate(") != writes {
			t.Errorf("%s has public writes: %v, want %v", u.TypeName, !writes, writes)
		}
		delete(want, u.TypeName)
	}
	if len(want) != 0 {
		t.Errorf("not written: %v", want)
	}
}

// A row a service writes, and every class it reaches, has an update class and
// is not sealed. The name steps aside for one the schema uses.
func TestWhichRowsHaveUpdates(t *testing.T) {
	units := Emit(schemaOf(t, "a.prague", `revision 1;
namespace A;
enum Kind : uint8 { NONE = 0; TEXT = 1; }
record Text { string body = 1; }
record Deep { string body = 1; }
record Item { Deep deep = 1; }
record Lonely { string body = 1; }
record WrittenUpdate { int32 a = 1; }
struct Point { int32 x = 1; }
union Body of Kind { NONE; TEXT Text; }
table Read [topic("read")] {
  key int64 id = 1;
  Lonely lonely = 2;
}
table Written [topic("written")] {
  key int64 id = 1;
  Point point = 2;
  Body body = 3;
  list<list<Item>> items = 4;
}
client Service {
  consume Read;
  consume, produce Written;
}
`))
	want := []string{"BodyUpdate", "DeepUpdate", "ItemUpdate", "TextUpdate", "WrittenUpdateModel"}
	var got []string
	for _, u := range units {
		if u.Decl == nil {
			continue
		}
		if u.TypeName != u.Decl.Name && strings.Contains(u.TypeName, "Update") {
			got = append(got, u.TypeName)
		}
		edited := slices.ContainsFunc(want, func(name string) bool { return strings.HasPrefix(name, u.TypeName+"Update") })
		if u.TypeName == u.Decl.Name && u.TypeName != "Kind" && u.TypeName != "Point" && strings.Contains(u.Source, "public sealed partial class "+u.TypeName+" ") == edited {
			t.Errorf("%s: sealed is %v", u.TypeName, edited)
		}
	}
	slices.Sort(got)
	if !slices.Equal(got, want) {
		t.Errorf("updates are %v, want %v", got, want)
	}
}

// What C# or the runtime cannot take is refused before anything is written.
func TestProblems(t *testing.T) {
	s := schemaOf(t, "a.prague", `revision 1;
namespace A;
enum Kind : uint8 { NONE = 0; RAW = 1; PAY = 2; }
enum Coin : uint16 { NONE = 0; }
record Line { string line = 1; }
record Hidden { int32 to_string = 1; int32 get_hash_code = 2; }
record Same { int32 a = 1; int32 id = 2 [keep_case]; int32 Id = 3 [keep_case]; }
union Pay of Kind { NONE; RAW int32; PAY string; }
enum Twin : uint8 { NONE = 0; ONE = 1; UNO = 1; }
union Both of Twin { NONE; ONE int32; UNO string; }
union Either of Twin { NONE; UNO string; }
record Tree { Tree child = 1; }
record Left { Right right = 1; }
struct Right { Left left = 1; }
struct Node { Node? next = 1; }
record Chain { Chain? next = 1; list<Chain> all = 2; }
table Shop [topic("shops")] {
  key int64 id = 1;
  int32 to_update = 2;
  string topic_name = 3;
  string region [header("r")];
  string region_header = 4;
  int32 rate = 5;
}
view ShopRow of Shop { id; rate; to_update as rate_derived [index]; }
record ShopCache { int32 a = 1; }
table ByCoin { key Coin coin = 1; }
table ByMaybe { key int64? id = 1; }
table ByLine { key Line line = 1; }
table ByList { key list<int32> id = 1; }
table ByBytes { key bytes id = 1; }
table ByParts { key key = 1 (id, tags); int32 id = 2; list<string> tags = 3; }
record ShopCacheDerivedQueryExtensions { int32 a = 1; }
record ReaderClient { int32 a = 1; }
client Reader { consume, produce Shop; }
// Each may hold another, and none has to.
struct Trunk { Branch? branch = 1; }
struct Branch { Leaf leaf = 1; }
record Leaf { Trunk trunk = 1; }
`)
	var got []string
	for _, p := range Problems(s) {
		got = append(got, p.Text)
	}
	want := []string{ // where, and what the reason says
		"Both.UNO: `ONE` has its number", "ByBytes.id: `bytes`", "ByCoin.coin: is an enum", "ByLine.line: is a record", "ByList.id: `list`", "ByMaybe.id: is optional", "ByParts.tags: a part of the key is `list`",
		"Hidden.get_hash_code: `GetHashCode`", "Hidden.to_string: `ToString`",
		"Left: without end", "Line.line: the type's own name", "Node: in place", "Pay.PAY: the type's own name", "Pay.RAW: the union's own member",
		"ReaderClient: the client `Reader`", "Right: without end", "Same.Id: the field of `id`",
		"Shop: the declaration `ShopCache`", "Shop: the declaration `ShopCacheDerivedQueryExtensions`", "Shop: `TopicName`", "Shop.region: `RegionHeader`", "Shop.to_update: `ToUpdate`",
		"ShopRow.RateDerived: an index of `Rate`", "Tree: without end",
	}
	for _, w := range want {
		at, reason, _ := strings.Cut(w, ": ")
		i := slices.IndexFunc(got, func(g string) bool { return strings.HasPrefix(g, at+": ") && strings.Contains(g, reason) })
		if i < 0 {
			t.Errorf("no problem %q", w)
			continue
		}
		got = slices.Delete(got, i, i+1)
	}
	for _, g := range got {
		t.Errorf("a problem too many: %s", g)
	}
	for _, fixture := range []string{shopFixture, filepath.Join("runtime", "pair.prague"), filepath.Join("runtime", "odd.prague")} {
		text := strings.Replace(readFixture(t, fixture), "NAMESPACE", "A", 1)
		for _, p := range Problems(schemaOf(t, fixture, text)) {
			t.Errorf("%s: %s", fixture, p.Text)
		}
	}
}

// A client's registration keeps clear of a member named like its nested class,
// and is not written for a client that only produces.
func TestClients(t *testing.T) {
	s := schemaOf(t, "a.prague", `revision 1;
namespace A;
table Caches [topic("c")] {
  key int64 id = 1;
}
table T [topic("t")] [cs: DataCache("Ts")] {
  key id = 1 (a, b);
  int64 a = 2;
  uuid b = 3;
}
client Reader {
  consume T;
  consume Caches;
}
client Writer {
  produce T;
}
`)
	var clients []Unit
	for _, u := range Emit(s) {
		if u.Client != nil {
			clients = append(clients, u)
		}
	}
	if len(clients) != 1 || clients[0].TypeName != "ReaderClient" || clients[0].Decl != nil {
		t.Fatalf("wrote %v, want ReaderClient", clients)
	}
	for _, want := range []string{
		"AddPragueReaderCaches(", "public sealed class ClientCaches", "Action<ClientCaches>? caches = null)",
		"T = builder.AddCache<global::A.Ts, (long, global::System.Guid), global::A.T>();",
	} {
		if !strings.Contains(clients[0].Source, want) {
			t.Errorf("missing %q in:\n%s", want, clients[0].Source)
		}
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
// Prague.Primitives, and is skipped elsewhere, CI included: no published
// package has it yet. The checkout is copied, never built in.
//
// The Legacy half is --lang cs with what it cannot write added: derived
// indexes, [DataCacheUnique], and the one-to-one joins of a [unique] key.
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
	views := schemaOf(t, "views.prague", strings.Replace(pair, "NAMESPACE", "Views", 1)+readFixture(t, filepath.Join("runtime", "views.prague")))
	write := func(namespace, typeName, text string) {
		path := filepath.Join(root, "runtime", namespace+"."+typeName+".cs")
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for _, u := range csharp.Emit(in("Legacy")) {
		if u.Decl == nil {
			continue // the client's registration, which is not part of this comparison
		}
		// The indexes cs-prague1's caches always have: Prague.Codegen registers
		// them from the calls it sees. --lang cs does not write [unique].
		patch := func(old, new string) {
			t.Helper()
			if !strings.Contains(u.Source, old) {
				t.Fatalf("%s: --lang cs no longer writes %q", u.TypeName, old)
			}
			u.Source = strings.Replace(u.Source, old, new, 1)
		}
		if isCache(u.Decl) {
			patch("[DataCache]", "[DataCache(DeriveIndexes = true)]")
		}
		if u.TypeName == "Item" {
			patch("public string Code ", "[DataCacheUnique] public string Code ")
		}
		write(u.Namespace, u.TypeName, u.Source)
	}
	// One text, compiled against both families: the methods have the same
	// names, take the same arguments and keep the same rows.
	for _, name := range []string{"Filters", "Joins", "Produce"} {
		text := readFixture(t, filepath.Join("runtime", name+".template"))
		for _, namespace := range []string{"Legacy", "Fresh"} {
			write(namespace, name, strings.NewReplacer("NAMESPACE", namespace, "EDITED", map[string]string{"Fresh": "Update"}[namespace]).Replace(text))
		}
	}
	odd := schemaOf(t, "odd.prague", readFixture(t, filepath.Join("runtime", "odd.prague")))
	for _, u := range append(Emit(views), Emit(odd)...) {
		write(u.Namespace, u.TypeName, u.Source)
	}
	for _, u := range append(Emit(in("Fresh")), Emit(schemaOf(t, shopFixture, readFixture(t, shopFixture)))...) {
		write(u.Namespace, u.TypeName, u.Source)
	}

	// Stopped before the test binary is, which would leave dotnet running.
	ctx := t.Context()
	if deadline, ok := t.Deadline(); ok {
		var stop context.CancelFunc
		ctx, stop = context.WithDeadline(ctx, deadline.Add(-10*time.Second))
		defer stop()
	}
	cmd := exec.CommandContext(ctx, "dotnet", "run", "--project", filepath.Join(root, "runtime"))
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

// Two keys onto one table need names that tell them apart, a view is joined
// in its table's place, and a relation no client joins writes nothing. The
// relation reads the same from both sides.
func TestJoinNames(t *testing.T) {
	schema := schemaOf(t, "a.prague", `revision 1;
namespace A;
table Show {
  key int64 id = 1;
}
table Venue {
  key int64 id = 1;
}
table Ticket {
  key int64 id = 1;
  int64 show_id = 2 [references(Show)];
  int64 swap_id = 3 [references(Show)];
  int64 venue_id = 4 [references(Venue)];
}
view ShowRow of Show {
  id;
}
table Live {
  key int64 show_id = 1 [references(Show)];
}
table Playlist {
  key int64 id = 1;
  list<int64> shows = 2 [references(Show)];
}
table Badge {
  key int64 id = 1;
  int64 show_id = 2 [references(Show)] [unique];
}
table Pass {
  key int64 id = 1;
  int64 show_id = 2 [references(Show)] [unique];
}
view PassRow of Pass {
  id;
  show_id [index(many)];
}
table Node {
  key int64 id = 1;
  int64 parent_id = 2 [references(Node)];
}
table Party {
  key int64 id = 1;
  int64 peer_id = 2 [references(Trade)];
}
table Trade {
  key int64 id = 1;
  int64 buyer = 2 [references(Party)];
  int64 buyer_id = 3 [references(Party)];
  int64 links_id = 4 [references(Party)];
  int64 classId = 5 [references(Party)] [keep_case];
  int64 peer_id = 6 [references(Party)];
}
client Box {
  consume Node;
  consume Party;
  consume Trade;
  consume Badge;
  consume PassRow;
  consume ShowRow;
  consume Ticket;
  consume Live;
  consume Playlist;
}
`)
	names := func(row string) []string {
		var out []string
		for _, d := range schema.Files[0].Decls {
			if d.Name == row {
				for _, j := range joinsOf(schema, d) {
					text := j.name + " " + j.relation()
					if _, link, ok := strings.Cut(j.link, "::A."); ok {
						text += " " + link
					}
					out = append(out, text)
				}
			}
		}
		return out
	}
	for row, want := range map[string][]string{
		"Ticket":   {"ShowRowByShowId ManyToOne TicketCache.Links.Show", "ShowRowBySwapId ManyToOne TicketCache.Links.Swap"},
		"ShowRow":  {"TicketByShowId ManyToOne, Reverse = true TicketCache.ReverseLinks.Show", "TicketBySwapId ManyToOne, Reverse = true TicketCache.ReverseLinks.Swap", "Live OneToOne, Reverse = true", "Playlist ManyToMany, Reverse = true", "Badge OneToOne, Reverse = true", "PassRow ManyToOne, Reverse = true"},
		"Badge":    {"ShowRow OneToOne"},
		"PassRow":  {"ShowRow ManyToOne"},
		"Live":     {"ShowRow OneToOne"},
		"Playlist": {"ShowRow ManyToMany"},
		"Show":     nil,
		"Venue":    nil,
		// Its own table; two keys with one stem, and one named like the class around it.
		"Node":  {"Node ManyToOne NodeCache.Links.Parent"},
		"Trade": {"PartyByBuyer ManyToOne TradeCache.Links.Buyer", "PartyByBuyerId ManyToOne TradeCache.Links.BuyerId", "PartyByLinksId ManyToOne TradeCache.Links.LinksId", "PartyByclassId ManyToOne TradeCache.Links.@class", "PartyByPeerId ManyToOne TradeCache.Links.Peer", "PartyByPartyPeerId ManyToOne, Reverse = true PartyCache.ReverseLinks.Peer"},
	} {
		if got := names(row); !slices.Equal(got, want) {
			t.Errorf("%s joins %v, want %v", row, got, want)
		}
	}
}
