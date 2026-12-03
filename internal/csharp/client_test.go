package csharp

import (
	"strings"
	"testing"
)

const clientShop = `revision 1;
namespace Shop.Contracts;

enum Region { EU = 0; }

table Product [topic("products")] {
  key int64 id = 1;
  string name = 2;
}

table Offer [cs: DataCache(CacheClassName = nameof(Shop.Contracts.OfferStore))] {
  key key = 1 (product_id, seller_id);
  int64 product_id = 2;
  int64 seller_id = 3;
}

table Zone {
  key Region region = 1;
}
`

const clientReader = `revision 1;
namespace Shop.Reader;

import "shop.prague";

view SlimProduct of Product {
  id;
  name;
}

client Storefront {
  consume SlimProduct;
  consume, produce Offer;
  consume Zone;
}

client Writer {
  produce Product;
}
`

func clientUnits(t *testing.T) map[string]Unit {
	t.Helper()
	units := emitSource(t, map[string]string{"shop.prague": clientShop, "reader.prague": clientReader})
	by := map[string]Unit{}
	for _, u := range units {
		by[u.TypeName] = u
	}
	return by
}

// A client that only produces emits nothing: producing has no emission yet,
// and a registration with no caches would start a consumer that reads nothing.
func TestAProduceOnlyClientEmitsNothing(t *testing.T) {
	if u, ok := clientUnits(t)["WriterClient"]; ok {
		t.Errorf("WriterClient emitted:\n%s", u.Source)
	}
}

func TestClientEmitsOneRegistrationPerMember(t *testing.T) {
	u, ok := clientUnits(t)["StorefrontClient"]
	if !ok {
		t.Fatal("no StorefrontClient unit")
	}
	if u.Client == nil || u.Decl != nil || u.Namespace != "Shop.Reader" {
		t.Fatalf("unit: %+v", u)
	}
	for _, want := range []string{
		"namespace Shop.Reader;",
		"public static class StorefrontClient",
		"AddPragueStorefrontCaches(",
		"string cluster = global::Prague.Kafka.KafkaDataCachesDependencyInjection.DefaultConfigsSectionName,",
		"global::System.Action<Caches>? caches = null)",
		"global::Prague.Kafka.KafkaDataCachesDependencyInjection.AddKafkaCaches(services, cluster, configure ?? (static _ => { }), b =>",
		"var registered = new Caches(b);\n            caches?.Invoke(registered);",
		"SlimProduct = b.AddCache<global::Shop.Reader.SlimProductCache, long, global::Shop.Reader.SlimProduct>();",
		"Offer = b.AddCache<global::Shop.Contracts.OfferStore, (long, long), global::Shop.Contracts.Offer>();",
		"Zone = b.AddCache<global::Shop.Contracts.ZoneCache, global::Shop.Contracts.Region, global::Shop.Contracts.Zone>();",
		"public global::Prague.Kafka.KafkaCacheHandlerBuilder<global::Shop.Reader.SlimProductCache, long, global::Shop.Reader.SlimProduct> SlimProduct { get; }",
		"public global::Prague.Kafka.KafkaCacheHandlerBuilder<global::Shop.Contracts.OfferStore, (long, long), global::Shop.Contracts.Offer> Offer { get; }",
		"/// <summary>The registration of <see cref=\"Shop.Contracts.Offer\">Offer</see>.</summary>",
		"/// <summary>The registration of <see cref=\"Shop.Reader.SlimProduct\">SlimProduct</see>.</summary>",
	} {
		if !strings.Contains(u.Source, want) {
			t.Errorf("missing %q in:\n%s", want, u.Source)
		}
	}
}

// A listed declaration is a [DataCache] type, and one that already writes the
// attribute keeps its own rather than gaining a second.
func TestEveryKeyedTypeIsACache(t *testing.T) {
	units := clientUnits(t)
	for _, name := range []string{"SlimProduct", "Zone"} {
		if n := strings.Count(units[name].Source, "[DataCache]\n"); n != 1 {
			t.Errorf("%s: [DataCache] written %d times:\n%s", name, n, units[name].Source)
		}
		if !strings.Contains(units[name].Source, "using Prague.Core;") {
			t.Errorf("%s: no using for [DataCache]", name)
		}
	}
	offer := units["Offer"].Source
	if strings.Contains(offer, "[DataCache]\n") || strings.Count(offer, "[DataCache(") != 1 {
		t.Errorf("Offer: its own DataCache must be the only one:\n%s", offer)
	}
	// A keyed table is a cache whether or not a client lists it.
	if n := strings.Count(units["Product"].Source, "[DataCache]\n"); n != 1 {
		t.Errorf("Product: [DataCache] written %d times:\n%s", n, units["Product"].Source)
	}
}

func TestDataCacheAnnotationReading(t *testing.T) {
	cases := []struct {
		text  string
		is    bool
		cache string
	}{
		{"DataCache", true, ""},
		{"DataCache()", true, ""},
		{`DataCache("Orders")`, true, "Orders"},
		{`DataCache(CacheClassName = "Orders")`, true, "Orders"},
		{"DataCache(CacheClassName = nameof(Prague.Models.BPShowCache))", true, "BPShowCache"},
		{"global::Prague.Core.DataCacheAttribute(nameof(X))", true, "X"},
		{"Prague.Core.DataCache", true, ""},
		{`DataCacheTopic("x")`, false, ""},
		{"DataCacheKey", false, ""},
		{"DataCache<Foo>(nameof(Foo.Id))", false, ""},
	}
	for _, tc := range cases {
		if got := isDataCache(tc.text); got != tc.is {
			t.Errorf("isDataCache(%q) = %v, want %v", tc.text, got, tc.is)
		}
		if !tc.is {
			continue
		}
		if got := dataCacheName(tc.text); got != tc.cache {
			t.Errorf("dataCacheName(%q) = %q, want %q", tc.text, got, tc.cache)
		}
	}
}

// A table the run only embeds is a plain record: no [DataCache], no
// [DataCacheKey]. One the run also uses as a table -- a topic, a client, a
// relation's target, a view's source -- keeps them, embedded or not.
func TestATableOnlyEmbeddedIsAPlainRecord(t *testing.T) {
	const head = "revision 1;\nnamespace E;\n"
	cases := map[string]struct {
		schema string
		plain  bool
	}{
		"only embedded":     {"table A { key int64 id = 1; }\ntable T { key int64 id = 1; A a = 2; }\n", true},
		"in a list":         {"table A { key int64 id = 1; }\nrecord R { list<A> as = 1; }\n", true},
		"not embedded":      {"table A { key int64 id = 1; }\n", false},
		"on a topic":        {"table A [topic(\"a\")] { key int64 id = 1; }\ntable T { key int64 id = 1; A a = 2; }\n", false},
		"a relation target": {"table A { key int64 id = 1; }\ntable T { key int64 id = 1; A a = 2; int64 a_id = 3 [references(A)]; }\n", false},
		"a view's source":   {"table A { key int64 id = 1; string n = 2; }\nview V of A { id; }\ntable T { key int64 id = 1; A a = 2; }\n", false},
		"consumed":          {"table A { key int64 id = 1; }\ntable T { key int64 id = 1; A a = 2; }\nclient C { consume A; }\n", false},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			units := emitSource(t, map[string]string{"e.prague": head + tc.schema})
			for _, u := range units {
				if u.TypeName != "A" {
					continue
				}
				cache := strings.Contains(u.Source, "[DataCache]") || strings.Contains(u.Source, "[DataCacheKey]")
				if cache == tc.plain {
					t.Errorf("A plain = %v, want %v:\n%s", !cache, tc.plain, u.Source)
				}
				return
			}
			t.Fatal("no unit for A")
		})
	}
}

// A cache no service writes is [PragueReadOnly], so Prague writes it no Add
// or Remove methods: a consumed view, and a consumed table no client of the
// run produces. A table some client produces stays writable, and a type no
// client lists is not marked.
func TestReadOnlyCaches(t *testing.T) {
	units := clientUnits(t)
	for name, want := range map[string]bool{
		"SlimProduct": true,  // a consumed view
		"Zone":        true,  // a consumed table, produced by nobody
		"Offer":       false, // consume, produce
		"Product":     false, // only produced (by Writer): a writable cache
	} {
		if got := strings.Contains(units[name].Source, "[PragueReadOnly]\n"); got != want {
			t.Errorf("%s: read-only %v, want %v:\n%s", name, got, want, units[name].Source)
		}
	}
}

// A table one client consumes and another produces is written by the run's
// producer, so it is not read-only.
func TestATableAnotherClientProducesIsWritable(t *testing.T) {
	units := emitSource(t, map[string]string{
		"shop.prague": clientShop,
		"a.prague":    "revision 1;\nnamespace A;\nimport \"shop.prague\";\nclient Reader { consume Zone; }\n",
		"b.prague":    "revision 1;\nnamespace B;\nimport \"shop.prague\";\nclient Writer { produce Zone; }\n",
	})
	for _, u := range units {
		if u.TypeName == "Zone" && strings.Contains(u.Source, "[PragueReadOnly]") {
			t.Errorf("Zone is produced by Writer and must stay writable:\n%s", u.Source)
		}
	}
}

// `[intern(false)]` opts a string out of Prague's default interning: a
// partial property Prague implements, with no initializer. `[intern]` is the
// default, so C# writes nothing for it, and a view member takes its source's.
func TestInternInCSharp(t *testing.T) {
	units := emitSource(t, map[string]string{"a.prague": "revision 1;\nnamespace A;\ntable T { key int64 id = 1; string a = 2 [intern]; string? b = 3 [intern(false)]; }\nview V of T { id; b; }\n"})
	assertContains(t, units,
		"    [Key(1)]\n    public string A { get; set; } = \"\";",
		"    [Key(2)]\n    [DataCacheStringIntern(false)]\n    public partial string? B { get; set; }\n",
	)
	for _, u := range units {
		if u.TypeName == "V" && !strings.Contains(u.Source, "[DataCacheStringIntern(false)]\n    public partial string? B { get; set; }\n") {
			t.Errorf("the view's B lost its source's [intern(false)]:\n%s", u.Source)
		}
	}
}

// A client in one namespace over tables in another names them in its docs
// from their own namespace, or C# cannot resolve the cref (CS1574) -- both
// the generated summary and a `///` the client carries.
func TestAClientInAnotherNamespaceQualifiesItsCrefs(t *testing.T) {
	units := emitSource(t, map[string]string{
		"t.prague": "revision 1;\nnamespace B.Caches;\ntable OperatorInfo [topic(\"op\")] { key int64 id = 1; }\n",
		"c.prague": "revision 1;\nnamespace A.Legal;\nimport \"t.prague\";\n/// Reads <see cref=\"OperatorInfo\"/>.\nclient Legal { consume OperatorInfo; }\n",
	})
	for _, u := range units {
		if u.TypeName != "LegalClient" {
			continue
		}
		if !strings.Contains(u.Source, `<see cref="B.Caches.OperatorInfo">OperatorInfo</see>`) {
			t.Errorf("the summary's cref is not qualified:\n%s", u.Source)
		}
		if strings.Contains(u.Source, `cref="OperatorInfo"`) {
			t.Errorf("an unqualified cref is left:\n%s", u.Source)
		}
		return
	}
	t.Fatal("no LegalClient unit")
}

// A consumed member named Caches would clash with the class of that name,
// which C# forbids (CS0542): the class becomes ClientCaches.
func TestAMemberNamedCachesRenamesTheClass(t *testing.T) {
	units := emitSource(t, map[string]string{"c.prague": "revision 1;\nnamespace C;\ntable Caches { key int64 id = 1; }\nclient Reader { consume Caches; }\n"})
	for _, u := range units {
		if u.TypeName != "ReaderClient" {
			continue
		}
		for _, want := range []string{"public sealed class ClientCaches", "global::System.Action<ClientCaches>? caches = null)", " Caches { get; }"} {
			if !strings.Contains(u.Source, want) {
				t.Errorf("missing %q in:\n%s", want, u.Source)
			}
		}
		return
	}
	t.Fatal("no ReaderClient unit")
}
