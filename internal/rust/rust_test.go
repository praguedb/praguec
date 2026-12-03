package rust

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/praguedb/praguec/internal/check"
	"github.com/praguedb/praguec/internal/diag"
	"github.com/praguedb/praguec/internal/source"
	"github.com/praguedb/praguec/internal/syntax"
)

// The Rust backend's oracle is not here. Whether the emitted decoders compile
// and read what the C# backend's types write is held by
// github.com/praguedb/prague.rs, which decodes fixtures written by Prague
// (.NET)'s own serializer from one schema compiled both ways. These tests hold
// the shape: what lands at which index, and which annotations cross.

func schemaOf(t *testing.T, files map[string]string) *check.Schema {
	t.Helper()
	var bag diag.Bag
	set := make(check.FileSet, len(files))
	var any *source.File
	for path, src := range files {
		f := source.NewFile(path, src)
		any = f
		set[path] = check.Unit{Source: f, File: syntax.Parse(f, &bag)}
	}
	schema := check.Check(set, &bag)
	if bag.Len() != 0 {
		t.Fatalf("fixtures do not check cleanly:\n%s", diag.RenderAll(any, &bag))
	}
	return schema
}

func emitOne(t *testing.T, src string) string {
	t.Helper()
	units, err := Emit(schemaOf(t, map[string]string{"a.prague": src}), func(*check.File) bool { return true }, false, true)
	if err != nil {
		t.Fatal(err)
	}
	if len(units) != 1 || units[0].Name != "a.rs" {
		t.Fatalf("units: %+v", units)
	}
	return units[0].Source
}

func assertHas(t *testing.T, src string, wants ...string) {
	t.Helper()
	for _, w := range wants {
		if !strings.Contains(src, w) {
			t.Errorf("emission lacks %q\n---\n%s", w, src)
		}
	}
}

// section is the text from the first line containing start to the next line
// that is exactly "}".
func section(src, start string) string {
	s := src[strings.Index(src, start):]
	return s[:strings.Index(s, "\n}\n")]
}

const shop = `revision 1;
namespace Shop;

enum Status {
  UNKNOWN = 0;
  NOT_STARTED = 1;
}

record Price {
  decimal(4) amount = 1;
}

table Offer
  [cs: DataCacheTopic("x")] [rust: derive(serde::Serialize)]
{
  reserved 4;
  key key = 1 (product_id, offer_id);
  int64 product_id = 2 [rust: serde(rename = "productId")] [cs: DataCacheIndex];
  int64 id = 3;
  alias offer_id = id;
  Price? price = 5;
  list<Price?> history = 6;
  Status? status = 7;
  double? score = 8;
  string type = 9;
}

view SlimOffer of Offer {
  key;
  product_id;
  id;
}
`

func TestATagIsTheIndexPlusOne(t *testing.T) {
	src := emitOne(t, shop)
	assertHas(t, src,
		`1 => x.product_id = Decode::decode(r).map_err(|e| e.at("Offer", i))?,`,
		`4 => x.price = Decode::decode(r).map_err(|e| e.at("Offer", i))?,`,
		`_ => r.skip().map_err(|e| e.at("Offer", i))?,`,
	)
	// Slot 0 is the composite key's duplicated tuple and slot 3 is reserved:
	// neither is decoded into anything.
	decoder := section(src, "impl Decode for Offer {")
	for _, slot := range []string{"0 =>", "3 =>"} {
		if strings.Contains(decoder, slot) {
			t.Errorf("Offer decodes %s", slot)
		}
	}
}

func TestPresenceIsAnOptionAndAListIsAVec(t *testing.T) {
	src := emitOne(t, shop)
	assertHas(t, src,
		"pub price: Option<Price>,",
		"pub history: Vec<Option<Price>>,",
		"pub status: Option<Status>,",
		"pub amount: wire::Decimal,",
		"use praguedb::wire::{self, Decode, Reader};",
	)
}

func TestAKeywordIsARawIdentifier(t *testing.T) {
	assertHas(t, emitOne(t, shop), "pub r#type: wire::IStr,", "x.r#type = Decode::decode(r)")
}

// A double cannot be Eq or Hash; a type holding one anywhere derives
// PartialEq alone, and one that does not can key a cache or an index.
func TestEqAndHashFollowTheMembers(t *testing.T) {
	src := emitOne(t, shop)
	assertHas(t, src,
		"#[derive(Debug, Clone, PartialEq, Default, Eq, Hash)]\npub struct Price {",
		"#[derive(Debug, Clone, PartialEq, Default)]\npub struct Offer {",
		"#[derive(Debug, Clone, PartialEq, Default, Eq, Hash)]\npub struct SlimOffer {",
	)
}

func TestCompositeIdentityIsAHashableStructBuiltFromItsParts(t *testing.T) {
	src := emitOne(t, shop)
	assertHas(t, src,
		"#[derive(Debug, Clone, PartialEq, Eq, Hash, Default)]\npub struct OfferKey {\n    pub product_id: i64,\n    pub offer_id: i64,\n}",
		"impl Keyed for Offer {\n    type Key = OfferKey;\n    fn cache_key(&self) -> OfferKey {\n        OfferKey {\n            product_id: self.product_id.clone(),\n            offer_id: self.id.clone(),\n        }",
		"pub fn offer_id(&self) -> &i64 {\n        &self.id\n    }",
		`1 => k.offer_id = Decode::decode(r).map_err(|e| e.at("OfferKey", i))?,`,
	)
}

// Section 4 gives a view its source's identity, so it has no key type of its own.
func TestAViewKeysByItsSourcesKeyType(t *testing.T) {
	src := emitOne(t, shop)
	assertHas(t, src, "impl Keyed for SlimOffer {\n    type Key = OfferKey;")
	if strings.Contains(src, "SlimOfferKey") {
		t.Error("a view emitted a key type of its own")
	}
}

func TestOnlyRustAnnotationsCross(t *testing.T) {
	src := emitOne(t, shop)
	assertHas(t, src,
		"#[derive(serde::Serialize)]\n#[derive(Debug, Clone, PartialEq, Default)]\npub struct Offer {",
		"    #[serde(rename = \"productId\")]\n    pub product_id: i64,",
	)
	if strings.Contains(src, "DataCache") {
		t.Error("a cs: annotation reached the Rust emission")
	}
}

// An enum is open: a value the schema does not know is kept, not rejected.
func TestAnEnumIsAnOpenNewtype(t *testing.T) {
	assertHas(t, emitOne(t, shop),
		"pub struct Status(pub i32);",
		"pub const NOT_STARTED: Status = Status(1);",
		"i32::decode(r).map(Status)",
		`None => write!(f, "Status({})", self.0),`,
	)
}

func TestEnrichmentWritesFromTheMessageAndSaysWhatItReads(t *testing.T) {
	src := emitOne(t, `revision 1;
namespace Shop;

table Product {
  key int64 id = 1;
  string tenant_id = 2 [header];
  string? region = 3 [header("x-region")];
  int64 written_at = 4 [from_timestamp];
}

table Plain {
  key int64 id = 1;
}
`)
	assertHas(t, src,
		`const ENRICHMENT: wire::Enrichment = wire::Enrichment { headers: &["TenantId", "x-region"], timestamp: true };`,
		"fn enrich(&mut self, m: &dyn wire::Meta) {\n        wire::header(m, \"TenantId\", &mut self.tenant_id);\n        wire::header_opt(m, \"x-region\", &mut self.region);\n        self.written_at = m.timestamp();\n    }",
	)
	if strings.Contains(section(src, "impl Decode for Plain {"), "enrich") {
		t.Error("a type with nothing to enrich has an enrich")
	}
}

// A kind the reader has no arm for keeps its payload rather than failing, so a
// producer can add a kind ahead of its consumers.
func TestAUnionDecodesItsPairAndKeepsWhatItDoesNotKnow(t *testing.T) {
	src := emitOne(t, `revision 1;
namespace A;
enum Kind {
  NONE = 0;
  NUMBER = 1;
  BLOB = 2;
}
union Value of Kind {
  NONE;
  NUMBER int64;
  BLOB raw;
}
`)
	assertHas(t, src,
		"pub enum Value {\n    None,\n    Number(i64),\n    Blob(wire::Raw),",
		"    Unknown(Kind, wire::Raw),\n}",
		"let (kind, n) = wire::union_begin(r, \"Value\")?;",
		"Kind::NONE => {\n                r.skip()?;\n                Self::None\n            }",
		"Kind::NUMBER => Self::Number(Decode::decode(r)",
		"k => Self::Unknown(k, Decode::decode(r)?),",
		"wire::union_end(r, n)?;",
		"impl Default for Value {\n    fn default() -> Self {\n        Self::None\n    }",
	)
}

func TestAnArmNamedUnknownMovesTheFallback(t *testing.T) {
	src := emitOne(t, `revision 1;
namespace A;
enum Kind {
  UNKNOWN = 0;
  NUMBER = 1;
}
union Value of Kind {
  UNKNOWN;
  NUMBER int64;
}
`)
	assertHas(t, src, "    Unknown,\n", "UnknownArm(Kind, wire::Raw),")
}

// A timestamp and a date are wire integers, so they order and key a range index.
func TestTimestampAndDateAreWireIntegers(t *testing.T) {
	assertHas(t, emitOne(t, `revision 1;
namespace Clock;
table Tick {
  key int64 id = 1;
  timestamp  at  = 2;
  timestamp? end = 3;
  date       on  = 4;
}`),
		"pub at: wire::Timestamp,",
		"pub end: Option<wire::Timestamp>,",
		"pub on: wire::Date,",
	)
}

// Plain mode emits against praguedb's wire alone and gives every type an Encode; it
// emits none of the prague crate's machinery, because plain mode has no Kafka
// message and no cache to key.
func TestPlainModeEmitsEncodesAndNoMachinery(t *testing.T) {
	src := emitPlainOne(t, shop)
	assertHas(t, src,
		"use praguedb::wire::{self, Decode, Encode, Reader, Writer};",
		// The decoder is the same by index; the encoder writes every slot,
		// a reserved one as nil.
		`4 => x.price = Decode::decode(r).map_err(|e| e.at("Offer", i))?,`,
		"impl Encode for Offer {\n    fn encode(&self, w: &mut Writer) {\n        w.write_array_len(9);",
		"        w.write_nil(); // slot 4 is reserved\n        self.price.encode(w);",
		// Enums and unions encode too.
		"impl Encode for Status {\n    fn encode(&self, w: &mut Writer) {\n        i32::encode(&self.0, w)",
		"impl Encode for Price {\n    fn encode(&self, w: &mut Writer) {\n        w.write_array_len(1);\n        self.amount.encode(w);",
	)
	// A composite key is a message key a producer writes, so it encodes too:
	// the parts in order, as the C# tuple, each wide as Prague writes a
	// tuple's parts. The value carries the same tuple in the key's slot,
	// built from the fields, an alias's through to its field.
	assertHas(t, src,
		"impl Encode for OfferKey {\n    fn encode(&self, w: &mut Writer) {\n        w.write_array_len(2);\n        self.product_id.encode_wide(w);\n        self.offer_id.encode_wide(w);\n    }\n}",
		"        w.write_array_len(9);\n        w.write_array_len(2);\n        self.product_id.encode_wide(w);\n        self.id.encode_wide(w);\n        self.product_id.encode(w);",
	)
	for _, gone := range []string{"Keyed", "cache_key", "Enrichment", "fn enrich", "HeaderValue"} {
		if strings.Contains(src, gone) {
			t.Errorf("plain emission carries %q", gone)
		}
	}
	// Only the wire module: the rest of praguedb sits behind features a
	// plain build turns off.
	if strings.Contains(strings.ReplaceAll(src, "praguedb::wire", ""), "praguedb::") {
		t.Error("plain emission reaches past praguedb::wire")
	}
}

func TestPlainModeEncodesAUnionArmByArm(t *testing.T) {
	src := emitPlainOne(t, `revision 1;
namespace A;
enum Kind {
  NONE = 0;
  NUMBER = 1;
}
union Value of Kind {
  NONE;
  NUMBER int64;
}
`)
	assertHas(t, src,
		"wire::union_write(w, Kind::NONE.0);\n                w.write_nil();",
		"wire::union_write(w, Kind::NUMBER.0);\n                v.encode_wide(w);",
		"Self::Unknown(kind, payload) => {\n                wire::union_write(w, kind.0);\n                payload.encode(w);",
	)
}

// The prague mode is the plain mode's control: default emission is unchanged.
func TestDefaultModeStaysPrague(t *testing.T) {
	assertHas(t, emitOne(t, shop), "use praguedb::wire::{self, Decode, Reader};", "use praguedb::Keyed;")
	if strings.Contains(emitOne(t, shop), "Encode") {
		t.Error("default emission wrote an Encode")
	}
}

// Views follow the flag in either mode: on, a plain emission keeps them as a
// prague one does; off, only the tables are left.
func TestViewsFollowTheFlag(t *testing.T) {
	emitWith := func(t *testing.T, plain, views bool) []Unit {
		t.Helper()
		units, err := Emit(schemaOf(t, map[string]string{"a.prague": shop}), func(*check.File) bool { return true }, plain, views)
		if err != nil {
			t.Fatal(err)
		}
		return units
	}
	src := func(units []Unit) string { return units[0].Source }

	// Prage keeps the view and its key type by its source.
	if got := src(emitWith(t, false, true)); !strings.Contains(got, "pub struct SlimOffer {") {
		t.Error("prague emission dropped SlimOffer")
	}
	// Plain with views off drops it.
	if got := src(emitWith(t, true, false)); strings.Contains(got, "SlimOffer") {
		t.Error("plain emission kept SlimOffer")
	} else if !strings.Contains(got, "pub struct Offer {") {
		t.Error("plain emission dropped the table")
	}
	// Plain with views on keeps it.
	if got := src(emitWith(t, true, true)); !strings.Contains(got, "pub struct SlimOffer {") {
		t.Error("plain --views dropped SlimOffer")
	}
}

// A file holding only views vanishes from the emission, and the use lines
// that named it go too, or the output would import a module never written.
func TestAViewOnlyFileDropsWithItsImport(t *testing.T) {
	units, err := Emit(schemaOf(t, map[string]string{
		"tables.prague": "revision 1;\nnamespace V;\ntable Offer { key int64 id = 1; string name = 2; }\n",
		"views.prague":  "revision 1;\nnamespace V;\nimport \"tables.prague\";\nview Slim of Offer { id; }\n",
	}), func(*check.File) bool { return true }, true, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(units) != 1 || units[0].Name != "tables.rs" {
		t.Fatalf("want only tables.rs, got %+v", units)
	}
	if strings.Contains(units[0].Source, "use super::views::*") {
		t.Error("tables.rs names the dropped views module")
	}
	// With views on, both files emit and the import names the module.
	units, err = Emit(schemaOf(t, map[string]string{
		"tables.prague": "revision 1;\nnamespace V;\ntable Offer { key int64 id = 1; string name = 2; }\n",
		"views.prague":  "revision 1;\nnamespace V;\nimport \"tables.prague\";\nview Slim of Offer { id; }\n",
	}), func(*check.File) bool { return true }, true, true)
	if err != nil {
		t.Fatal(err)
	}
	if len(units) != 2 {
		t.Fatalf("want both modules, got %+v", units)
	}
}

func emitPlainOne(t *testing.T, src string) string {
	t.Helper()
	units, err := Emit(schemaOf(t, map[string]string{"a.prague": src}), func(*check.File) bool { return true }, true, true)
	if err != nil {
		t.Fatal(err)
	}
	if len(units) != 1 || units[0].Name != "a.rs" {
		t.Fatalf("units: %+v", units)
	}
	return units[0].Source
}

func TestAnImportIsASiblingModule(t *testing.T) {
	units, err := Emit(schemaOf(t, map[string]string{
		"base-types.prague": "revision 1;\nnamespace Base;\nrecord Money { int64 cents = 1; }\n",
		"shop.prague":       "revision 1;\nnamespace Shop;\nimport \"base-types.prague\";\ntable Item { key int64 id = 1; Money price = 2; }\n",
	}), func(*check.File) bool { return true }, false, true)
	if err != nil {
		t.Fatal(err)
	}
	names := map[string]string{}
	for _, u := range units {
		names[u.Name] = u.Source
	}
	if _, ok := names["base_types.rs"]; !ok {
		t.Fatalf("units: %v", names)
	}
	assertHas(t, names["shop.rs"], "use super::base_types::*;", "pub price: Money,")
}

// Every example the C# backend is held against must emit.
func TestTheExamplesEmit(t *testing.T) {
	dir := filepath.Join("..", "..", "examples", "prague")
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	files := map[string]string{}
	for _, e := range entries {
		b, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			t.Fatal(err)
		}
		files[e.Name()] = string(b)
	}
	units, err := Emit(schemaOf(t, files), func(*check.File) bool { return true }, false, true)
	if err != nil {
		t.Fatal(err)
	}
	if len(units) != len(files) {
		t.Fatalf("%d units for %d files", len(units), len(files))
	}
}

// #32's widening: the ladder spells Rust's widths, and an enum's backing is
// the newtype's inner type -- decode, encode and the header delegate follow
// it, and a union over a narrower enum converts its i32 kind with a checked
// cast.
func TestTheLadderAndAnEnumBackingEmit(t *testing.T) {
	src := emitOne(t, `revision 1;
namespace A;
enum C : uint16 {
  UNKNOWN = 0;
}
union V of C {
  UNKNOWN;
}
table T {
  key int64 id = 1;
  uint16 n = 2;
  int8 s = 3;
  uint64 w = 4;
}
`)
	assertHas(t, src,
		"pub struct C(pub u16);",
		"u16::decode(r).map(C)",
		"pub n: u16,",
		"pub s: i8,",
		"pub w: u64,",
		"let kind = match u16::try_from(kind) {",
		"V: arm {} does not fit u16",
	)
}

func TestPlainModeFollowsTheLadder(t *testing.T) {
	src := emitPlainOne(t, `revision 1;
namespace A;
enum C : uint16 {
  UNKNOWN = 0;
}
table T {
  key int64 id = 1;
  uint16 n = 2;
}
`)
	assertHas(t, src, "pub struct C(pub u16);", "u16::encode(&self.0, w)", "pub n: u16,")
}

// A view is read, never written, so plain mode with views on gives it a Decode
// and no Encode: encoding a subset would write nil into every slot it does not
// select. Its table keeps its Encode.
func TestPlainModeNeverEncodesAView(t *testing.T) {
	src := emitPlainOne(t, `revision 1;
namespace A;
table Show {
  key int64 id = 1;
  string name = 2;
}
view SlimShow of Show {
  id;
}`)
	assertHas(t, src, "impl Encode for Show {", "impl Decode for SlimShow {")
	if strings.Contains(src, "impl Encode for SlimShow") {
		t.Errorf("the view encodes:\n%s", src)
	}
}

// Rust gets a `///` block as plain text: the XML a schema may carry read out.
func TestDocsEmitAsPlainRustDocs(t *testing.T) {
	src := emitOne(t, `revision 1;
namespace A;
/// The state.
enum Status {
  /// Not yet.
  NONE = 0;
}
/// <summary>A show.</summary>
table Show {
  /// The id.
  key int64 id = 1;
}
`)
	assertHas(t, src,
		"/// The state.\n#[derive(",
		"    /// Not yet.\n    pub const NONE",
		"/// A show.\n#[derive(",
		"    /// The id.\n    pub id: i64,",
	)
}

// An extern is named, never emitted: by its `rust` spelling, or by its own
// name.
func TestExtern(t *testing.T) {
	src := emitOne(t, `revision 1;
namespace N;
extern struct Value { rust "crate::settings::Value"; }
extern record Blob;
table T { key string id = 1; Value v = 2; Blob? b = 3; }
`)
	assertHas(t, src, "pub v: crate::settings::Value,", "pub b: Option<Blob>,")
	if strings.Contains(src, "struct Value") || strings.Contains(src, "struct Blob") {
		t.Errorf("an extern was emitted\n%s", src)
	}
}

// A `[bin]` uuid is written as its 16 .NET-order bytes; the reader takes
// either form, so decoding is unchanged.
func TestBinEncode(t *testing.T) {
	src := emitPlainOne(t, "revision 1;\nnamespace N;\ntable T { key string id = 1; uuid g = 2 [bin]; uuid h = 3; }\n")
	assertHas(t, src, "        w.write_bin(&self.g.to_dotnet());\n", "        self.h.encode(w);\n")
}

// A view of an imported table whose members are enums of a third file names
// that file's module, not the import's: a glob use does not re-export what the
// imported module imports. And the view's source, which nothing is used from,
// is not named, since under generate=used its module is not written.
func TestAUseNamesTheModuleThatDeclaresTheType(t *testing.T) {
	units, err := Emit(schemaOf(t, map[string]string{
		"contracts.prague": "revision 1;\nnamespace C;\nenum Status { None = 0; Active = 1; }\n",
		"caches.prague":    "revision 1;\nnamespace K;\nimport \"contracts.prague\";\ntable Brand { key int64 id = 1; string name = 2; C.Status status = 3; }\n",
		"mine.prague":      "revision 1;\nnamespace M;\nimport \"caches.prague\";\nview Slim of K.Brand { id; status; }\n",
	}), func(f *check.File) bool { return f.Path != "caches.prague" }, false, true)
	if err != nil {
		t.Fatal(err)
	}
	names := map[string]string{}
	for _, u := range units {
		names[u.Name] = u.Source
	}
	assertHas(t, names["mine.rs"], "use super::contracts::*;", "pub status: Status,")
	if strings.Contains(names["mine.rs"], "use super::caches::*") {
		t.Errorf("mine.rs names caches, which it uses nothing from:\n%s", names["mine.rs"])
	}
	if !strings.Contains(names["mine.rs"], "non_upper_case_globals") {
		t.Error("enum constants keep the schema's case, so the lint is allowed")
	}
}

// A string is prague's wire::IStr, as Prague .NET interns every string, in
// the struct, the key and a view of it; `[intern(false)]` keeps String, and
// plain mode never interns.
func TestInternInRust(t *testing.T) {
	files := map[string]string{"a.prague": "revision 1;\nnamespace A;\ntable T { key string code = 1 [intern]; string? b = 2 [intern]; string c = 3; string d = 4 [intern(false)]; list<string> tags = 5; list<string> raw_tags = 6 [intern(false)]; list<string>? opt_tags = 7; }\nview V of T { code; b; }\n"}
	units, err := Emit(schemaOf(t, files), func(*check.File) bool { return true }, false, true)
	if err != nil {
		t.Fatal(err)
	}
	src := units[0].Source
	assertHas(t, src, "pub code: wire::IStr,", "pub b: Option<wire::IStr>,", "pub c: wire::IStr,", "pub d: String,", "type Key = wire::IStr;",
		"pub tags: wire::IList,", "pub raw_tags: Vec<String>,", "pub opt_tags: Option<wire::IList>,")
	plain, err := Emit(schemaOf(t, files), func(*check.File) bool { return true }, true, true)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(plain[0].Source, "IStr") {
		t.Errorf("plain mode interned:\n%s", plain[0].Source)
	}
}

const boxOffice = `revision 1;
namespace Box;

enum Genre { NONE = 0; ROCK = 1; }

table Act [topic("Cache.[v:brandId].Act")] {
  key int64 id = 1;
}

table GenreInfo [cs: DataCacheTopic("Cache.Genre")] {
  key int32 id = 1;
}

table Venue [topic("Cache.Venue")] {
  key string code = 1;
}

table Show [topic("Cache.[v:brandId].Show")] {
  key int64 id = 1;
  int64 headliner_id = 2 [references(Act)];
  string? venue_code = 3 [references(Venue)] [intern(false)];
  list<int64> guest_ids = 4 [references(Act)];
  Genre genre = 5 [references(GenreInfo)];
}

table Ticket [topic("Cache.[v:brandId].Ticket")] {
  key key = 1 (show_id, seat);
  int64 show_id = 2 [references(Show)];
  int32 seat = 3;
}

view SlimTicket of Ticket { key; show_id; seat; }

client BoxOffice {
  consume SlimTicket;
  consume Show;
  consume Act;
  consume GenreInfo;
  consume Venue;
}

client Writer {
  produce Show;
}
`

// A table's topic is its rows' Topic, and a view reads its table's. A schema
// transcribed from C# names it in [cs: DataCacheTopic("...")], which Rust
// reads when protop's [topic] is absent.
func TestATopicIsTheRowsTopic(t *testing.T) {
	src := emitOne(t, boxOffice)
	assertHas(t, src,
		"impl praguedb::Topic for Act {\n    const TOPIC: &'static str = \"Cache.[v:brandId].Act\";\n}",
		"impl praguedb::Topic for SlimTicket {\n    const TOPIC: &'static str = \"Cache.[v:brandId].Ticket\";\n}",
		"impl praguedb::Topic for GenreInfo {\n    const TOPIC: &'static str = \"Cache.Genre\";\n}",
	)
	if plain := emitPlain(t, boxOffice); strings.Contains(plain, "Topic") {
		t.Errorf("plain mode has no Kafka machinery:\n%s", plain)
	}
}

func emitPlain(t *testing.T, src string) string {
	t.Helper()
	units, err := Emit(schemaOf(t, map[string]string{"a.prague": src}), func(*check.File) bool { return true }, true, true)
	if err != nil {
		t.Fatal(err)
	}
	return units[0].Source
}

// A client is a struct of its caches, each registered on its row type's topic
// through Consumer::cache_of, so a cache two registrations share is one; its
// options are a struct of praguedb's Options, one per member.
func TestAClientRegistersACachePerMember(t *testing.T) {
	src := emitOne(t, boxOffice)
	assertHas(t, src,
		"pub struct BoxOfficeClient {",
		"    pub slim_ticket: ::std::sync::Arc<praguedb::Cache<TicketKey, SlimTicket>>,",
		"    pub genre_info: ::std::sync::Arc<praguedb::Cache<i32, GenreInfo>>,",
		"    pub venue: ::std::sync::Arc<praguedb::Cache<wire::IStr, Venue>>,",
		"#[derive(Default, Debug)]\npub struct BoxOfficeCaches {",
		"    pub slim_ticket: praguedb::kafka::Options<TicketKey, SlimTicket>,",
		"        let slim_ticket = consumer.cache_of::<SlimTicket>(caches.slim_ticket)?;",
	)
	if strings.Contains(src, "WriterClient") {
		t.Errorf("a client that only produces registers nothing:\n%s", src)
	}
	if strings.Contains(emitPlain(t, boxOffice), "BoxOfficeClient") {
		t.Error("plain mode emits no client")
	}
}

// A consumed member's foreign key to another cache of the client is a lookup
// on the client, and a many-to-one key also a reverse index, named after the
// key in its cache so every client sharing the cache shares the index. An
// enum key is its backing scalar; a string interned on one side converts.
func TestAClientJoinsItsCaches(t *testing.T) {
	src := emitOne(t, boxOffice)
	assertHas(t, src,
		"    pub slim_ticket_by_show_id: praguedb::ManyIndex<TicketKey, SlimTicket, i64>,",
		`        let slim_ticket_by_show_id = slim_ticket.many_index("show_id", |v: &SlimTicket| v.show_id.clone());`,
		`        let show_by_venue_code = show.many_index_opt("venue_code", |v: &Show| v.venue_code.as_ref().map(|k| wire::IStr::from(k.as_str())));`,
		`        let show_by_genre = show.many_index("genre", |v: &Show| v.genre.0);`,
		"    pub fn slim_ticket_show_id(&self, row: &SlimTicket) -> Option<::std::sync::Arc<Show>> {\n        self.show.get(&row.show_id)\n    }",
		"        row.venue_code.as_ref().and_then(|k| self.venue.get(&wire::IStr::from(k.as_str())))",
		"    pub fn show_guest_ids(&self, row: &Show) -> Vec<::std::sync::Arc<Act>> {\n        self.act.get_many(row.guest_ids.iter())\n    }",
		"        self.genre_info.get(&row.genre.0)",
	)
	if strings.Contains(src, "show_by_guest_ids") {
		t.Error("a list of keys has no reverse index: a Many index holds one value per row")
	}
}

// A relation whose target the client does not consume joins nothing there.
func TestAClientJoinsOnlyWhatItConsumes(t *testing.T) {
	src := emitOne(t, strings.Replace(boxOffice, "  consume Act;\n", "", 1))
	if strings.Contains(src, "show_headliner_id") || strings.Contains(src, "show_by_headliner_id") {
		t.Errorf("Act is not consumed, so headliner_id joins nothing:\n%s", section(src, "pub struct BoxOfficeClient"))
	}
}

// A client may live in a file of its own: the file is emitted for it alone,
// and imports its members' modules.
func TestAClientFileImportsItsMembers(t *testing.T) {
	head := boxOffice[:strings.Index(boxOffice, "client BoxOffice")]
	units, err := Emit(schemaOf(t, map[string]string{
		"box.prague":    head,
		"reader.prague": "revision 1;\nnamespace Box.Reader;\nimport \"box.prague\";\n\nclient Reader {\n  consume SlimTicket;\n}\n",
	}), func(*check.File) bool { return true }, false, true)
	if err != nil {
		t.Fatal(err)
	}
	var reader string
	for _, u := range units {
		if u.Name == "reader.rs" {
			reader = u.Source
		}
	}
	assertHas(t, reader, "use super::r#box::*;", "pub struct ReaderClient {")
}

// A consumed member with no topic, in either spelling, cannot register.
func TestAClientMemberNeedsATopic(t *testing.T) {
	src := strings.Replace(boxOffice, `[cs: DataCacheTopic("Cache.Genre")] `, "", 1)
	_, err := Emit(schemaOf(t, map[string]string{"a.prague": src}), func(*check.File) bool { return true }, false, true)
	if err == nil || !strings.Contains(err.Error(), "table `GenreInfo` has no topic") {
		t.Fatalf("err = %v", err)
	}
}

func TestSnakeCase(t *testing.T) {
	for in, want := range map[string]string{
		"Show": "show", "SlimTicket": "slim_ticket", "BPShowCacheItem": "bp_show_cache_item",
		"LiveObject2Item": "live_object2_item", "IOStats": "io_stats",
	} {
		if got := snake(in); got != want {
			t.Errorf("snake(%q) = %q, want %q", in, got, want)
		}
	}
}

// A C# tuple holds seven parts and nests the rest in its eighth slot, so a
// composite key past seven parts is an array of eight, the last an array of
// the rest: read that way in both modes, and written that way in plain.
const wideKey = `revision 1;
namespace A;
table T [cs: DataCacheTopic("t")] {
  key key = 1 (a, b, c, d, e, f, g, h);
  int64 a = 2;
  int64 b = 3;
  int64 c = 4;
  int64 d = 5;
  int64 e = 6;
  int64 f = 7;
  int64 g = 8;
  int64 h = 9;
}
`

func TestAKeyPastSevenPartsNestsItsRest(t *testing.T) {
	read := "                6 => k.g = Decode::decode(r).map_err(|e| e.at(\"TKey\", i))?,\n" +
		"                7 => {\n" +
		"                    let n = r.read_array_len()?;\n" +
		"                    for i in 0..n {\n" +
		"                        match i {\n" +
		"                            0 => k.h = Decode::decode(r).map_err(|e| e.at(\"TKey\", i))?,"
	assertHas(t, emitOne(t, wideKey), read)
	assertHas(t, emitPlainOne(t, wideKey), read,
		"        w.write_array_len(8);\n        self.a.encode_wide(w);",
		"        self.g.encode_wide(w);\n        w.write_array_len(1);\n        self.h.encode_wide(w);\n    }\n}",
	)
}
