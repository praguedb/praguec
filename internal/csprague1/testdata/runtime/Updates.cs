// The update types, against edits of the Legacy family's rows, which have
// setters: one edit made on both must write the same message, and must not
// reach the row it started from.

using MessagePack;
using Prague.Core;
using Prague.Kafka;

static class Updates {
	private static byte[] Write<T>(T value) => MessagePackSerializer.Serialize(value, PragueMessagePack.Options);
	private static T Read<T>(byte[] bytes) => MessagePackSerializer.Deserialize<T>(bytes, PragueMessagePack.Options)!;

	private static Fresh.LineUpdate New(string sku) => new() { Sku = sku, Count = 1, Tags = ["t"] };
	private static Legacy.Line Old(string sku) => new() { Sku = sku, Count = 1, Tags = ["t"] };

	private static readonly (string Name, Action<Legacy.Order> Old, Action<Fresh.OrderUpdate> New)[] Edits = [
		("nothing", _ => { }, _ => { }),
		("a look at everything", _ => { }, u => _ = (u.Lines.Count, u.Returned?.Count, u.Codes.Count, u.Groups.Count, u.Parts.Count, u.Gift.Tags.Count, u.Extra?.Sku, u.Signature, u.Thumbnail, u.Weights, u.Small.Count, u.Lines[0].Tags.Count)),
		("scalars", o => { o.Name = "x"; o.Priority = 9; o.Weight = 7; o.Discount = null; o.Previous = null; o.Note = null; }, u => { u.Name = "x"; u.Priority = 9; u.Weight = 7; u.Discount = null; u.Previous = null; u.Note = null; }),
		("null strings", o => { o.Name = ""; o.Currency = "EUR"; }, u => { u.Name = null!; u.Currency = null!; }),
		("a struct", o => o.Total = new() { Amount = 3, Currency = "X" }, u => u.Total = new() { Amount = 3, Currency = "X" }),
		("an alias", o => o.OrderId = 1, u => u.OrderId = 1),
		("a line", o => o.Lines[1].Sku = "z", u => u.Lines[1].Sku = "z"),
		("a line's list", o => o.Lines[1].Tags.Add("z"), u => u.Lines[1].Tags.Add("z")),
		("a new line", o => o.Lines.Add(Old("n")), u => u.Lines.Add(New("n"))),
		("a removed line", o => o.Lines.RemoveAt(0), u => u.Lines.RemoveAt(0)),
		("no lines", o => o.Lines = [], u => u.Lines = []),
		("null lines", o => o.Lines = [], u => u.Lines = null!),
		("other lines", o => o.Lines = [Old("n"), Old("m")], u => u.Lines = [New("n"), New("m")]),
		("an optional list", o => o.Returned!.Add(Old("n")), u => u.Returned!.Add(New("n"))),
		("an optional list gone", o => o.Returned = null, u => u.Returned = null),
		("an optional list gone after a look", o => o.Returned = null, u => { u.Returned!.Clear(); u.Returned = null; }),
		("an optional list back", o => o.Returned = [Old("n")], u => { u.Returned = null; u.Returned = [New("n")]; }),
		("an optional list emptied", o => o.Returned = [], u => u.Returned = []),
		("numbers", o => { o.Codes[0] = 99; o.Codes.Add(5); }, u => { u.Codes[0] = 99; u.Codes.Add(5); }),
		("small numbers", o => o.Small.Insert(1, 77), u => u.Small.Insert(1, 77)),
		("arms", o => o.History.Reverse(), u => (u.History[0], u.History[1]) = (u.History[1], u.History[0])),
		("a list of lists", o => o.Groups[0] = [Old("n")], u => u.Groups[0] = [New("n")]),
		("a list of bytes", o => o.Parts[1] = [8], u => u.Parts[1] = [8]),
		("a nested row", o => { o.Gift.Sku = "z"; o.Gift.Tags[0] = "y"; }, u => { u.Gift.Sku = "z"; u.Gift.Tags[0] = "y"; }),
		("another nested row", o => o.Gift = Old("n"), u => u.Gift = New("n")),
		("a null nested row", o => o.Gift = new(), u => u.Gift = null!),
		("an optional row", o => o.Extra!.Count = 5, u => u.Extra!.Count = 5),
		("an optional row gone", o => o.Extra = null, u => { u.Extra!.Count = 5; u.Extra = null; }),
		("bytes", o => o.Signature[1] = 99, u => u.Signature[1] = 99),
		("other bytes", o => { o.Signature = [4]; o.Thumbnail = [5]; }, u => { u.Signature = [4]; u.Thumbnail = [5]; }),
		("optional bytes", o => o.Thumbnail![0] = 1, u => u.Thumbnail![0] = 1),
		("optional bytes gone", o => o.Thumbnail = null, u => { u.Thumbnail![0] = 1; u.Thumbnail = null; }),
		("an array", o => o.Weights[1] = 5, u => u.Weights[1] = 5),
	];

	public static void Run(byte[] sample, Action<bool, string> check) {
		foreach (var (name, old, edit) in Edits) {
			var want = Read<Legacy.Order>(sample);
			old(want);
			var cache = new Fresh.OrderCache();
			var first = Read<Fresh.Order>(sample);
			((IPragueMetadataSettable)first).SetPragueMetadata(3, 4, 2);
			cache.AddOrUpdate(first);
			var update = first.ToUpdate();
			edit(update);
			check(Write(first).AsSpan().SequenceEqual(sample), $"{name}: the edit reached the row it started from");
			var changes = !Write(want).AsSpan().SequenceEqual(sample);
			check(cache.AddOrUpdate(update, out _) == changes, $"{name}: written is {!changes}");
			check(cache.TryGet(1, out var held) && Write(held).AsSpan().SequenceEqual(Write(want)), $"{name}: wrote\n    {MessagePackSerializer.ConvertToJson(Write(held))}\n  want\n    {MessagePackSerializer.ConvertToJson(Write(want))}");
			check(!changes || ReferenceEquals(held, update), $"{name}: the cache holds another object");
			check(update.__PragueMetadata__.Partition == 2, $"{name}: the partition is lost");

			// The cached row is an update by now. An edit of it, or of one line of it, starts from a copy.
			var before = Write(held!);
			foreach (var (_, _, other) in Edits.Where(e => e.Name is "scalars" or "a line" or "a nested row" or "bytes" or "numbers")) {
				var next = held!.ToUpdate();
				if (next.Lines.Count > 1 || other != Edits.Single(e => e.Name == "a line").New)
					try { other(next); } catch (Exception e) when (e is IndexOutOfRangeException or ArgumentOutOfRangeException) { }
				next.ToUpdate();
			}
			check(Write(held!).AsSpan().SequenceEqual(before), $"{name}: a second edit reached the cached row");
		}

		// After a write, what the update opens again is a copy too.
		{
			var cache = new Fresh.OrderCache();
			var update = Read<Fresh.Order>(sample).ToUpdate();
			update.Lines[0].Sku = "w";
			update.Signature[0] = 42;
			cache.AddOrUpdate(update);
			cache.TryGet(1, out var held);
			var before = Write(held!);
			update.Lines[0].Sku = "late";
			update.Lines.Add(New("late"));
			update.Codes[0] = -1;
			update.Signature[0] = 43; // bytes are visible at once, and so are nested rows
			check(held!.Lines.Count == 2 && held.Lines[0].Sku == "w" && held.Codes[0] == 1, "an edit after the write reached the cached lists");
		}

		// Every way to store a row takes the open edits.
		foreach (var (name, store) in new (string, Action<Fresh.OrderCache, Fresh.Order>)[] {
			("AddOrUpdate", (c, o) => c.AddOrUpdate(o)),
			("AddOrUpdate at a time", (c, o) => c.AddOrUpdate(o, 5)),
			("AddOrUpdate that gives the old row", (c, o) => c.AddOrUpdate(o, out _)),
			("AddOrUpdate at a time that gives the old row", (c, o) => c.AddOrUpdate(o, 5, out _)),
			("the interface's AddOrUpdate", (c, o) => ((IDataCache<long, Fresh.Order>)c).AddOrUpdate(o, 5)),
		}) {
			var cache = new Fresh.OrderCache();
			var update = Read<Fresh.Order>(sample).ToUpdate();
			update.Codes.Add(12);
			store(cache, update);
			check(cache.TryGet(1, out var held) && held.Codes.Contains(12), $"{name} loses an open list");
		}

		// ToUpdate of an update that is not written yet has its open edits.
		{
			var update = Read<Fresh.Order>(sample).ToUpdate();
			update.Lines[0].Sku = "w";
			update.Lines[0].Tags.Add("u");
			var second = update.ToUpdate();
			check(second.Lines[0].Sku == "w" && second.Lines[0].Tags.Count == 2, "a copy of an update lacks its edits");
			second.Lines[0].Sku = "v";
			second.Lines[0].Tags[0] = "v";
			check(update.Lines[0].Sku == "w" && update.Lines[0].Tags[0] == "t", "two updates share a line");
		}

		Versions(sample, check);
		Unions(check);
	}

	private static void Versions(byte[] sample, Action<bool, string> check) {
		var (olds, news) = (new Legacy.OrderCache(), new Fresh.OrderCache());
		void Same(string what, object? old, object? @new) {
			check(Equals(old, @new), $"{what}: {@new}, Prague.Codegen's {old}");
			var rows = (olds.TryGet(1, out var o) ? Write(o) : [], news.TryGet(1, out var n) ? Write(n) : []);
			check(rows.Item1.AsSpan().SequenceEqual(rows.Item2), $"{what}: holds\n    {MessagePackSerializer.ConvertToJson(rows.Item2)}\n  Prague.Codegen's\n    {MessagePackSerializer.ConvertToJson(rows.Item1)}");
		}
		Fresh.OrderUpdate Next(string name) { var next = Read<Fresh.Order>(sample).ToUpdate(); next.Name = name; return next; }
		Legacy.Order Prev(string name) { var next = Read<Legacy.Order>(sample); next.Name = name; return next; }
		string Threw(Action write) { try { write(); return "nothing"; } catch (Exception e) { return e.GetType().Name; } }

		Same("an add", olds.AddOrUpdate(Prev("a"), (n, c) => n.Priority = (c?.Priority ?? 100) + 1), news.AddOrUpdate(Next("a"), (n, c) => n.Priority = (c?.Priority ?? 100) + 1));
		Same("an update", olds.AddOrUpdate(Prev("b"), (n, c) => n.Priority = c!.Priority + 1), news.AddOrUpdate(Next("b"), (n, c) => n.Priority = c!.Priority + 1));
		var calls = 0;
		var (oldHeld, newHeld) = (Write(olds.Query().Execute().Single()), Write(news.Query().Execute().Single()));
		Same("an equal row", olds.AddOrUpdate(Read<Legacy.Order>(oldHeld), (_, _) => calls++), news.AddOrUpdate(Read<Fresh.Order>(newHeld).ToUpdate(), (_, _) => calls++));
		check(calls == 0, "the callback of an equal row ran");
		Same("a list", olds.AddOrUpdate(Prev("c"), (n, _) => { n.Lines.Add(Old("n")); n.Lines[0].Tags.Add("n"); n.Gift.Count++; n.Signature[0] = 9; }),
			news.AddOrUpdate(Next("c"), (n, _) => { n.Lines.Add(New("n")); n.Lines[0].Tags.Add("n"); n.Gift.Count++; n.Signature[0] = 9; }));
		var opened = Next("d");
		opened.Codes.Add(1);
		var openedOld = Prev("d");
		openedOld.Codes.Add(1);
		Same("a list opened before and in the callback", olds.AddOrUpdate(openedOld, (n, _) => n.Codes.Add(2)), news.AddOrUpdate(opened, (n, _) => n.Codes.Add(2)));
		Same("a state", olds.AddOrUpdate(Prev("e"), 5, static (n, c, add) => n.Priority = c!.Priority + add), news.AddOrUpdate(Next("e"), 5, static (n, c, add) => n.Priority = c!.Priority + add));
		Same("a timestamp", (olds.AddOrUpdate(Prev("f"), 77, static (n, c) => n.Note = c!.Name, out var o1), o1?.Name), (news.AddOrUpdate(Next("f"), 77, static (n, c) => n.Note = c!.Name, out var n1), n1?.Name));
		Same("a timestamp and a state", (olds.AddOrUpdate(Prev("g"), 78, "s", static (n, c, s) => n.Note = c!.Name + s, out var o2), o2?.Name), (news.AddOrUpdate(Next("g"), 78, "s", static (n, c, s) => n.Note = c!.Name + s, out var n2), n2?.Name));
		Same("another key", Threw(() => olds.AddOrUpdate(Prev("h"), (n, _) => n.Id = 2)), Threw(() => news.AddOrUpdate(Next("h"), (n, _) => n.Id = 2)));
		Same("an exception", Threw(() => olds.AddOrUpdate(Prev("h"), (_, _) => throw new FormatException())), Threw(() => news.AddOrUpdate(Next("h"), (_, _) => throw new FormatException())));
		Same("no callback", Threw(() => olds.AddOrUpdate(Prev("h"), null!)), Threw(() => news.AddOrUpdate(Next("h"), null!)));
	}

	private static void Unions(Action<bool, string> check) {
		var order = new Shop.Order { Id = 1, Payment = new() { Kind = Shop.PaymentKind.Card, Card = new() { Last4 = "1234" } }, Place = new() { Name = "here" } };
		var before = Write(order);
		var update = order.ToUpdate();
		update.Payment.Card!.Last4 = "9999";
		var cache = new Shop.OrderCache();
		cache.AddOrUpdate(update);
		cache.TryGet(1, out var held);
		check(held!.Payment.Card!.Last4 == "9999" && Write(order).AsSpan().SequenceEqual(before), "an arm's row is not edited, or its original is");
		var boxed = held.ToUpdate();
		var line = new Shop.LineUpdate { Sku = "b" };
		line.Tags.Add("in a struct");
		boxed.Box = boxed.Box with { Lines = [line] };
		cache.AddOrUpdate(boxed);
		check(cache.TryGet(1, out held) && held.Box.Lines[0].Tags[0] == "in a struct", "a row in a struct loses its edits");
		var other = held!.ToUpdate();
		other.Payment = new() { Kind = Shop.PaymentKind.Cents, Cents = 5 };
		cache.AddOrUpdate(other);
		cache.TryGet(1, out held);
		var read = Read<Shop.Order>(Write(held!));
		check(read.Payment.Kind == Shop.PaymentKind.Cents && read.Payment.Cents == 5 && read.CacheEquals(held), "another arm is not written");
	}
}
