// Checks `--lang cs-prague1` against Prague's runtime. TestAgainstTheRuntime
// builds it: Legacy.* is pair.prague by --lang cs with Prague.Codegen's output,
// Fresh.* the same schema by --lang cs-prague1, Shop.* is shop.prague by it.

using System.Reflection;
using System.Runtime.InteropServices;
using System.Text;
using MessagePack;
using Prague.Core;
using Prague.Kafka;
using Prague.Kafka.SerDe;

var failures = 0;
void Check(bool ok, string what) {
	if (ok) return;
	failures++;
	Console.WriteLine("FAIL " + what);
}
byte[] Write<T>(T value) => MessagePackSerializer.Serialize(value, PragueMessagePack.Options);
T Read<T>(byte[] bytes) => MessagePackSerializer.Deserialize<T>(bytes, PragueMessagePack.Options)!;

// --- the same bytes and the same verdicts as Prague.Codegen's ---------------

var mutations = new (string Name, Action<Legacy.Order> Apply)[] {
	("nothing", _ => { }),
	("Id", o => o.Id = 2),
	("Name", o => o.Name = "other"),
	("Name empty", o => o.Name = ""),
	("Note null", o => o.Note = null),
	("Note empty", o => o.Note = ""),
	("Currency", o => o.Currency = "USD"),
	("Priority", o => o.Priority = -7),
	("Status", o => o.Status = Legacy.Status.Closed),
	("Previous null", o => o.Previous = null),
	("Previous", o => o.Previous = Legacy.Status.Closed),
	("Weight", o => o.Weight = 2.5),
	("Weight NaN", o => o.Weight = double.NaN),
	("Discount null", o => o.Discount = null),
	("Discount NaN", o => o.Discount = double.NaN),
	("Reference", o => o.Reference = Guid.Parse("00000000-0000-0000-0000-000000000009")),
	("Placed", o => o.Placed = o.Placed.AddTicks(1)),
	("Due", o => o.Due = o.Due.AddDays(1)),
	("Signature", o => o.Signature = [1, 2, 4]),
	("Signature empty", o => o.Signature = []),
	("Thumbnail null", o => o.Thumbnail = null),
	("Thumbnail empty", o => o.Thumbnail = []),
	("Lines shorter", o => o.Lines.RemoveAt(1)),
	("Lines empty", o => o.Lines = []),
	("Lines[1].Count", o => o.Lines[1].Count++),
	("Lines[1].Tags", o => o.Lines[1].Tags[0] = "z"),
	("Lines[1] null", o => o.Lines[1] = null!),
	("Returned null", o => o.Returned = null),
	("Returned empty", o => o.Returned = []),
	("Codes", o => o.Codes[2] = 9),
	("History", o => o.History[0] = Legacy.Status.Closed),
	("Groups inner", o => o.Groups[1][0].Sku = "z"),
	("Groups regrouped", o => { o.Groups[0].AddRange(o.Groups[1]); o.Groups.RemoveAt(1); }),
	("Parts", o => o.Parts[1][0] = 77),
	("Gift", o => o.Gift.Sku = "z"),
	("Extra null", o => o.Extra = null),
	("Extra", o => o.Extra!.Tags.Add("z")),
	("Total", o => o.Total = new Legacy.Money { Amount = 9.99m, Currency = "EUR" }),
	("Tip null", o => o.Tip = null),
	("Weights", o => o.Weights[0] = 9),
	("Weights NaN", o => o.Weights[0] = double.NaN),
	("Small", o => o.Small[0] = 200),
	("Ignored", o => o.Ignored = "different"),
	("RegionCode", o => o.RegionCode = Legacy.Status.Closed),
};

var legacyBase = Write(Sample());
var rows = new List<(string Name, Legacy.Order Legacy, Legacy.Order LegacyAgain, Fresh.Order Fresh, Fresh.Order FreshAgain)>();
foreach (var (name, apply) in mutations) {
	var changed = Sample();
	apply(changed);
	var bytes = Write(changed);
	var fresh = Read<Fresh.Order>(bytes);
	Check(Write(fresh).AsSpan().SequenceEqual(bytes), $"{name}: the bytes differ\n  {Convert.ToHexString(bytes)}\n  {Convert.ToHexString(Write(fresh))}");

	rows.Add((name, Read<Legacy.Order>(bytes), Read<Legacy.Order>(bytes), fresh, Read<Fresh.Order>(bytes)));
}
// Every pair, and each row against a second read of itself: null and empty
// differ from each other, not only from the base row.
foreach (var a in rows)
	foreach (var b in rows)
		foreach (var deep in new[] { false, true }) {
			var want = a.Legacy.CacheEquals(b.LegacyAgain, deep);
			Check(a.Fresh.CacheEquals(b.FreshAgain, deep) == want, $"{a.Name} / {b.Name}: CacheEquals(forceDeep: {deep}) is {!want}, Prague.Codegen's {want}");
			Check(!want || a.Fresh.CacheGetHashCode() == b.FreshAgain.CacheGetHashCode(), $"{a.Name} / {b.Name}: equal rows, different hashes");
			Check(!ReferenceEquals(a.Fresh, b.Fresh) || a.Fresh.CacheEquals(a.Fresh, deep) == a.Legacy.CacheEquals(a.Legacy, deep), $"{a.Name}: a row against itself, forceDeep: {deep}");
		}
Check(!Read<Fresh.Order>(legacyBase).CacheEquals(null), "a row equals null");

var stock = Write(new Legacy.Stock { Shop = 3, Sku = "a", Left = 4 });
Check(Write(Read<Fresh.Stock>(stock)).AsSpan().SequenceEqual(stock), "a composite key's bytes differ");
Check(Read<Fresh.Stock>(stock).Key == (3, "a"), "a composite key's value");

// --- a row's own formatter: the same bytes, and a default per missing slot ---

var tuned = Write(new Legacy.Tuned {
	Shop = 3, Sku = "a", Count = 0, Big = 1L << 40, Small = 1, Active = false, Rate = 0, Price = 0, Status = Legacy.Status.Unknown,
	Currency = "USD", Rank = null, Note = null, Stage = null, Lines = [Line("a")], Gift = Line("g"), Extra = Line("e"),
	Signature = [1, 2], Placed = new DateTime(2026, 12, 23, 0, 0, 0, DateTimeKind.Utc), Tier = 0, Plain = 70000,
});
foreach (var whole in new[] { tuned, Write(new Legacy.Tuned()) }) {
	Check(Write(Read<Fresh.Tuned>(whole)).AsSpan().SequenceEqual(whole), "a formatter's bytes differ");
	var slots = Slots(whole);
	for (var n = 0; n <= slots.Count; n++) {
		// The first n slots: what a producer wrote before the rest were added.
		byte[] old = [0xDC, 0, (byte)n, .. slots.Take(n).SelectMany(x => x)];
		var want = Convert.ToHexString(Write(Read<Legacy.Tuned>(old)));
		Check(Convert.ToHexString(Write(Read<Fresh.Tuned>(old))) == want, $"{n} slots: a default differs from the setter row's");
		var row = Read<Fresh.TunedRow>(old);
		Check(Read<Legacy.TunedRow>(old) is var legacy && row.Rate == legacy.Rate && row.Level == legacy.Level && row.Key == legacy.Key, $"{n} slots: a view's default");
	}
	byte[] longer = [0xDC, 0, (byte)(slots.Count + 2), .. slots.SelectMany(x => x), 0x01, 0x91, 0x02];
	Check(Read<Fresh.Tuned>(longer).CacheEquals(Read<Fresh.Tuned>(whole)), "a newer message's extra slots are not skipped");
}
Check(Read<Fresh.Tuned>([0x90]) is { Count: 5, Big: 7000000000, Small: 200, Active: true, Rate: 1.5, Price: 2.25m, Status: Fresh.Status.Closed,
	Currency: "EUR", Rank: 9, Note: "none", Stage: Fresh.Status.Open, Tier: 3, Plain: null, Gift.Sku: "" }, "the schema's defaults");
Check(Read<Fresh.Tuned>([0x90]).CacheEquals(new Fresh.Tuned()), "an empty message differs from a new row");
Check(Read<Fresh.Tuned>([0xC0]) is null, "nil is not a null row");

static List<byte[]> Slots(byte[] array) {
	var reader = new Native.Slots(array);
	return reader.All();
}

// --- nil and missing slots read as the schema's defaults ---------------------

void Defaults(byte[] bytes, string what) {
	var o = Read<Shop.Order>(bytes);
	Check(o is { Name: "", Currency: "EUR", Note: null, Token: "", Thumbnail: null, Returned: null, Extra: null, Refund: null }, $"{what}: strings and optionals");
	Check(o.Gift is { Sku: "", Count: 0 } && o.Payment is { Kind: Shop.PaymentKind.None } && o.Place is not null, $"{what}: classes");
	Check(o.Lines.Count + o.Codes.Count + o.Groups.Count + o.Parts.Count + o.Signature.Length + o.Weights.Length == 0, $"{what}: collections");
	Check(o.CacheEquals(new Shop.Order()), $"{what}: differs from a new row");
}
Defaults([0x90], "an empty array");
// nil in every slot that can hold one; a value type's slot holds its zero
var blank = MessagePackSerializer.Deserialize<object?[]>(Write(new Shop.Order()), PragueMessagePack.Options)!;
foreach (var i in new[] { 1, 2, 3, 6, 8, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 22, 24, 25, 26, 28, 29, 30 })
	blank[i] = null;
Defaults(MessagePackSerializer.Serialize(blank, PragueMessagePack.Options), "nil slots");

// --- unions: [kind, payload], an integer at its full width -------------------

var payments = new (Shop.Payment Value, string Bytes)[] {
	(new() { Kind = Shop.PaymentKind.None }, "9200C0"),
	(new() { Kind = Shop.PaymentKind.Card, Card = new() { Last4 = "1234" } }, "920191A431323334"),
	(new() { Kind = Shop.PaymentKind.Cents, Cents = 42 }, "9202D3000000000000002A"),
	(new() { Kind = Shop.PaymentKind.Blob, Blob = new byte[] { 0x92, 1, 2 } }, "9203920102"),
	(new() { Kind = Shop.PaymentKind.Blob }, "9203C0"),
	(new() { Kind = Shop.PaymentKind.Note, Note = "hi" }, "9204A26869"),
	(new() { Kind = Shop.PaymentKind.Tags, Tags = ["a", "b"] }, "920592A161A162"),
	(new() { Kind = Shop.PaymentKind.Maybe, Maybe = 7 }, "9206D200000007"),
	(new() { Kind = Shop.PaymentKind.Maybe }, "9206C0"),
	(new() { Kind = (Shop.PaymentKind)9, Raw = new byte[] { 0xA1, 0x61 } }, "9209A161"),
};
for (var i = 0; i < payments.Length; i++) {
	var (value, hex) = payments[i];
	Check(Convert.ToHexString(Write(value)) == hex, $"union {hex}: wrote {Convert.ToHexString(Write(value))}");
	var back = Read<Shop.Payment>(Convert.FromHexString(hex));
	Check(Convert.ToHexString(Write(back)) == hex, $"union {hex}: does not round-trip");
	// An empty raw payload reads back as the nil it was written as.
	if (hex != "9203C0")
		Check(value.CacheEquals(back) && value.CacheGetHashCode() == back.CacheGetHashCode(), $"union {hex}: read back unequal");
	for (var j = 0; j < payments.Length; j++)
		Check(i == j || !value.CacheEquals(payments[j].Value), $"unions {i} and {j} are equal");
}
Check(Read<Shop.Payment>(Convert.FromHexString("93020703")) is { Kind: Shop.PaymentKind.Cents, Cents: 7 }, "a union's third element is not skipped");

// --- what only --lang cs-prague1 writes --------------------------------------

var full = Full();
var fullBytes = Write(full);
var again = Read<Shop.Order>(fullBytes);
Check(full.CacheEquals(again) && full.CacheEquals(again, true) && full.CacheGetHashCode() == again.CacheGetHashCode(), "a full row read back differs");
Check(Write(again).AsSpan().SequenceEqual(fullBytes), "a full row's bytes are not stable");
Check(!full.CacheEquals(Full(size: 3)), "a struct's list is not compared");
Check(!full.CacheEquals(Full(sku: "z")), "a row in a struct's list is not compared");
Check(!ReferenceEquals(again.Token, Read<Shop.Order>(fullBytes).Token) && ReferenceEquals(again.Name, Read<Shop.Order>(fullBytes).Name),
	"[intern(false)] does not opt out, or interning is off");
Check(fullBytes.AsSpan().IndexOf((byte[])[0xC4, 16, .. full.RawId.ToByteArray()]) > 0, "[bin] is not the uuid's 16 bytes");

foreach (var type in new[] { typeof(Shop.Order), typeof(Shop.Line), typeof(Shop.Payment), typeof(Shop.Stock), typeof(Shop.OrderRow) })
	foreach (var p in type.GetProperties()) {
		var set = p.SetMethod;
		Check(set is null || set.ReturnParameter.GetRequiredCustomModifiers().Contains(typeof(System.Runtime.CompilerServices.IsExternalInit)), $"{type.Name}.{p.Name} has a setter");
		Check(!p.PropertyType.IsArray && !(p.PropertyType.IsGenericType && p.PropertyType.GetGenericTypeDefinition() == typeof(List<>)), $"{type.Name}.{p.Name} is a mutable collection");
	}

var cache = new InMemoryDataCache<long, Shop.Order>();
cache.AddOrUpdate(full.Id, full);
Check(cache.TryGet(full.Id, out var held) && ReferenceEquals(held, full), "the engine does not hold the row");

full.CacheEquals(again, true);
full.CacheGetHashCode();
var before = GC.GetAllocatedBytesForCurrentThread();
for (var i = 0; i < 100; i++) {
	full.CacheEquals(again, true);
	full.CacheGetHashCode();
}
var allocated = GC.GetAllocatedBytesForCurrentThread() - before;
Check(allocated == 0, $"100 comparisons and hashes allocate {allocated} B");

// --- enrichment: the same headers through both enrichers ---------------------

var guid = Guid.Parse("0f8fad5b-d9cb-469f-a165-70867728950e");
var canonical = new (string, byte[])[] {
	("unrelated", [1]),
	("x-region-code", HeadersSerDe.SerializeMessagePack(Legacy.Status.Closed)),
	("x-region", Encoding.UTF8.GetBytes("north")),
	("Tenant", Encoding.UTF8.GetBytes("acme")),
	("x-tier", HeadersSerDe.SerializeMessagePack(3)),
	("x-rank", HeadersSerDe.SerializeMessagePack(70000)),
	("x-trace", HeadersSerDe.SerializeMessagePack(1L << 40)),
	("x-request", HeadersSerDe.SerializeGuid(guid)),
	("x-batch", HeadersSerDe.SerializeGuid(guid)),
	("x-stage", HeadersSerDe.SerializeMessagePack(Legacy.Status.Open)),
	("x-urgent", HeadersSerDe.SerializeMessagePack(true)),
};
Enrich("canonical headers", canonical, out var enriched);
Check(enriched is { Region: "north", Tenant: "acme", Tier: 3, Rank: 70000, Trace: 1L << 40, Stage: Fresh.Status.Open, Urgent: true, WrittenAt: 1700000000123 }
	&& enriched.Request == guid && enriched.Batch == guid && enriched.RegionCode == Fresh.Status.Closed, "canonical headers: a member is not filled");
Enrich("raw integers", [("x-tier", HeadersSerDe.SerializeInt(3)), ("x-rank", HeadersSerDe.SerializeInt(-1)), ("x-trace", HeadersSerDe.SerializeLong(9))], out _);
Enrich("malformed values", [("x-tier", [0xC1]), ("x-trace", [1, 2, 3]), ("x-request", [1]), ("x-region", []), ("x-stage", [0xA1, 0x61])], out _);
Enrich("a repeated header", [("x-tier", HeadersSerDe.SerializeMessagePack(1)), ("x-tier", HeadersSerDe.SerializeMessagePack(2))], out _);
Enrich("no headers", [], out _);

void Enrich(string what, (string Name, byte[] Value)[] headers, out Fresh.Order fresh) {
	var legacy = Read<Legacy.Order>(legacyBase);
	fresh = Read<Fresh.Order>(legacyBase);
	var raw = Native.Headers(headers);
	var stamp = new Nanov.Kafka.Timestamp(1700000000123, Nanov.Kafka.TimestampType.CreateTime);
	Legacy.Order.GetEnricher().Enrich(legacy, raw, stamp);
	Fresh.Order.GetEnricher().Enrich(fresh, raw, stamp);
	foreach (var name in new[] { "RegionCode", "Region", "Tenant", "Tier", "Rank", "Trace", "Request", "Batch", "Stage", "Urgent", "WrittenAt" }) {
		var want = typeof(Legacy.Order).GetProperty(name)!.GetValue(legacy)?.ToString();
		var got = typeof(Fresh.Order).GetProperty(name)!.GetValue(fresh)?.ToString();
		Check(want == got, $"{what}: {name} is {got ?? "null"}, Prague.Codegen's {want ?? "null"}");
	}

	Nanov.Kafka.Headers a = new(), b = new();
	Legacy.Order.Derich(legacy, a);
	Fresh.Order.Derich(fresh, b);
	string Text(Nanov.Kafka.Headers hs) => string.Join(",", Enumerable.Range(0, hs.Count).Select(i => hs[i].Key + "=" + Convert.ToHexString(hs[i].GetValueBytes())));
	Check(Text(a) == Text(b), $"{what}: Derich writes\n  {Text(b)}, Prague.Codegen's\n  {Text(a)}");
}

IPragueMetadataSettable settable = Read<Shop.Order>(fullBytes);
settable.SetPragueMetadata(5, 6, 7);
Check(settable.__PragueMetadata__ is { Timestamp: 5, Offset: 6, Partition: 7 }, "the metadata is not kept");

Console.WriteLine(failures == 0 ? "ok" : $"{failures} failed");
return failures == 0 ? 0 : 1;

static Legacy.Order Sample() => new() {
	Id = 1, Name = "first", Note = "n", Priority = 5, Status = Legacy.Status.Open, Previous = Legacy.Status.Open,
	Weight = 1.5, Discount = 0.5, Reference = Guid.Parse("00000000-0000-0000-0000-000000000001"),
	Placed = new DateTime(2026, 12, 23, 10, 0, 0, DateTimeKind.Utc), Due = new DateOnly(2027, 1, 1),
	Signature = [1, 2, 3], Thumbnail = [9], Lines = [Line("a"), Line("b")], Returned = [Line("r")],
	Codes = [1, 2, 300], History = [Legacy.Status.Open, Legacy.Status.Closed],
	Groups = [[Line("g1")], [Line("g2"), Line("g3")]], Parts = [[1], [2, 3]], Gift = Line("gift"), Extra = Line("extra"),
	Total = new() { Amount = 10.25m, Currency = "EUR" }, Tip = new() { Amount = 1m, Currency = "EUR" },
	Weights = [1, 2], Small = [1, 200, 3], Ignored = "x", RegionCode = Legacy.Status.Open,
};

static Legacy.Line Line(string sku) => new() { Sku = sku, Count = 1, Tags = ["t"] };

static Shop.Order Full(int size = 2, string sku = "s") => new() {
	Id = 1, Name = "a name", Token = "a token", Lines = [new() { Sku = "a", Tags = ["t"] }],
	Codes = [1, 2], History = [global::Shop.Status.Open], Groups = [[new() { Sku = "g" }], []], Parts = [PragueArray.Create<byte>([1, 2])],
	Box = new() { Id = 1, Sizes = [1, size], Lines = [new() { Sku = sku }] },
	Payment = new() { Kind = global::Shop.PaymentKind.Card, Card = new() { Last4 = "1234" } },
	Refund = new() { Kind = global::Shop.PaymentKind.Cents, Cents = 5 },
	RawId = Guid.Parse("0f8fad5b-d9cb-469f-a165-70867728950e"), Place = new() { Name = "here" }, Signature = [1, 2], Weights = [0.5],
};

/// <summary>Builds RawHeaders as a consumed message holds them: librdkafka's own header list.</summary>
static class Native {
	[DllImport("librdkafka")] private static extern IntPtr rd_kafka_headers_new(UIntPtr count);
	[DllImport("librdkafka")] private static extern int rd_kafka_header_add(IntPtr headers, byte[] name, IntPtr nameSize, byte[] value, IntPtr size);

	[System.Runtime.CompilerServices.UnsafeAccessor(System.Runtime.CompilerServices.UnsafeAccessorKind.Constructor)]
	private static extern Nanov.Kafka.RawHeaders New(IntPtr headers);

	/// <summary>Splits a MessagePack array into its elements' bytes; it knows the forms the test's rows hold.</summary>
	public ref struct Slots(byte[] bytes) {
		private int _at;

		public List<byte[]> All() {
			var count = bytes[_at] == 0xDC ? bytes[_at + 1] << 8 | bytes[_at + 2] : bytes[_at] & 0x0F;
			_at += bytes[_at] == 0xDC ? 3 : 1;
			var all = new List<byte[]>();
			for (var i = 0; i < count; i++) {
				var from = _at;
				Skip();
				all.Add(bytes[from.._at]);
			}
			return all;
		}

		private void Skip() {
			var code = bytes[_at++];
			switch (code) {
				case <= 0x7F or >= 0xE0 or 0xC0 or 0xC2 or 0xC3: break;
				case >= 0xA0 and <= 0xBF: _at += code & 0x1F; break;
				case >= 0x90 and <= 0x9F: for (var i = code & 0x0F; i > 0; i--) Skip(); break;
				case 0xC4 or 0xD9: _at += 1 + bytes[_at]; break;
				case 0xCC or 0xD0: _at += 1; break;
				case 0xCD or 0xD1: _at += 2; break;
				case 0xCA or 0xCE or 0xD2: _at += 4; break;
				case 0xCB or 0xCF or 0xD3: _at += 8; break;
				default: throw new InvalidOperationException($"the test cannot skip {code:X2}");
			}
		}
	}

	public static Nanov.Kafka.RawHeaders Headers((string Name, byte[] Value)[] headers) {
		var list = rd_kafka_headers_new((UIntPtr)headers.Length);
		foreach (var (name, value) in headers) {
			var utf8 = Encoding.UTF8.GetBytes(name);
			if (rd_kafka_header_add(list, utf8, utf8.Length, value, value.Length) != 0)
				throw new InvalidOperationException("rd_kafka_header_add");
		}
		return New(list);
	}
}

namespace Shop {
	/// <summary>The schema's extern: written by hand, with an equality of its own.</summary>
	[MessagePackObject]
	public sealed record Geo {
		[Key(0)] public string Name { get; init; } = "";
	}
}
