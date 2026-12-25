// What the types of odd.prague do. Compiling them is most of the test.

using MessagePack;
using Prague.Core;
using Prague.Kafka;

namespace Odd;

static class Check {
	private static T Again<T>(T value) => MessagePackSerializer.Deserialize<T>(MessagePackSerializer.Serialize(value, PragueMessagePack.Options), PragueMessagePack.Options)!;

	private static Leaf Leaf(string tag) => new() { Text = "l", Tags = [tag] };

	private static LeafUpdate Open(string tag) {
		var leaf = new LeafUpdate { Text = "l" };
		leaf.Tags.Add(tag);
		return leaf;
	}

	public static void Run(Action<bool, string> check) {
		// Equality of lists that may be missing inside a list.
		Odd_ Deep(params PragueList<Leaf>?[] lists) => new() { Deep = [.. lists] };
		check(!Deep([Leaf("a")]).CacheEquals(Deep([Leaf("b")])), "two inner lists that differ are equal");
		check(Deep([Leaf("a")], null).CacheEquals(Deep([Leaf("a")], null)), "two equal inner lists differ");
		check(!Deep([]).CacheEquals(Deep([(PragueList<Leaf>?)null])), "an empty inner list equals a missing one");
		PragueArray<byte> one = [1];
		check(!new Odd_ { Blobs = [one] }.CacheEquals(new Odd_ { Blobs = [null] }), "bytes equal missing bytes");

		// Members named like the locals of equality and hash.
		Words words = new() { hash = "h", forceDeep = true, @event = "e", @class = 5, value = [new() { hash = "v" }], left = [["l"]], rows = [1] };
		check(words.CacheEquals(Again(words)) && words.CacheGetHashCode() == Again(words).CacheGetHashCode(), "odd names do not survive the wire");
		check(!words.CacheEquals(new Words { hash = "h", @event = "e", @class = 5, value = words.value, left = words.left, rows = words.rows }), "a member named forceDeep is not compared");
		var spot = Again(new Spot(7, "c", double.NaN));
		check(spot.eventId == 7 && spot.@class == "c", "a constructor assigns its own parameter");
		check(spot.Equals(new Spot(7, "c", double.NaN)) && new Box { Weight = double.NaN, Leaves = [] }.Equals(new Box { Weight = double.NaN }), "a struct with NaN is not itself");
		check(new Odd_ { Shop = 3, Coin = Coin.Euro }.Pk == (3, Coin.Euro), "an alias of a composite key");

		var named = new Named { al = 5, val = "v" };
		check(named.field == 5 && named.value == "v" && named.key == (5, "v") && named is { al: 5, val: "v" }, "an alias of a member named field or value");
		var renamed = named.ToUpdate();
		(renamed.al, renamed.val) = (6, "w");
		check(renamed.field == 6 && renamed.value == "w" && named.field == 5, "the same in an update");

		// Only the arm a union selects counts.
		Any left = new() { Kind = Word.none, @event = Leaf("left over") };
		check(left.CacheEquals(Again(left)) && left.CacheGetHashCode() == Again(left).CacheGetHashCode(), "a union with an arm left over is not its own message");
		Any arm = new() { Kind = Word.@event, @event = Leaf("a") };
		check(arm.CacheEquals(Again(arm)) && !arm.CacheEquals(new() { Kind = Word.@event, @event = Leaf("b") }) && !arm.CacheEquals(left), "two arms that differ are equal");
		check(!new Any { Kind = (Word)9, Raw = new byte[] { 1 } }.CacheEquals(new() { Kind = (Word)9, Raw = new byte[] { 2 } }), "two unknown payloads that differ are equal");

		// Open edits in a row that is no update, at every place one can be.
		var maybe = new Box { Kids = [new() { Leaves = [Open("kid")] }], One = Open("one") };
		var cache = new Odd_Cache();
		cache.AddOrUpdate(new Odd_ {
			Leaf = Open("leaf"), Extra = Open("extra"), Leaves = [Open("leaves")], Deep = [null, [Open("deep")]], Arr = PragueCollectionsMarshal.AsPragueArray(new Leaf[] { Open("arr") }),
			Box = maybe, Maybe = maybe, Any = new() { Kind = Word.@event, @event = Open("arm") },
			Shell = new() { Inner = new() { Leaf = Open("inner"), Leaves = [Open("inners")] } }
		});
		var row = cache.Query().Execute().Single();
		var tags = new[] { row.Leaf, row.Extra!, row.Leaves[0], row.Deep[1]!.Value[0], row.Arr!.Value[0], row.Box.Kids[0].Leaves[0], row.Box.One!, row.Maybe!.Value.Kids[0].Leaves[0], row.Any.@event!, row.Shell.Inner.Leaf, row.Shell.Inner.Leaves[0] }
			.Select(l => l.Tags.Count == 1 ? l.Tags[0] : "lost");
		check(string.Join(" ", tags) == "leaf extra leaves deep arr kid one kid arm inner inners", "open edits: " + string.Join(" ", tags));

		// A list belongs to its update until the row is stored.
		var late = Open("late");
		var held = late.Tags;
		cache.AddOrUpdate(new Odd_ { Shop = 9, Leaf = late });
		try {
			held.Add("lost");
			check(false, "a list still takes edits after its row was stored");
		} catch (InvalidOperationException) { }

		// A member that was never set gives an empty row, and an update its own.
		var empty = new Odd_();
		check(empty.Leaf.Text == "" && ReferenceEquals(empty.Leaf, new Odd_().Leaf) && empty.Any.Kind == Word.none, "an unset row");
		var update = empty.ToUpdate();
		update.Leaf.Text = "set";
		update.Any.Kind = Word.@event;
		check(empty.Leaf.Text == "" && empty.Any.Kind == Word.none && new Odd_().Leaf.Text == "", "an edit reached the empty row that all share");
		check(new Odd_().CacheEquals(Again(new Odd_())) && new Odd_ { Leaf = null! }.CacheGetHashCode() == new Odd_ { Leaf = new() }.CacheGetHashCode(), "unset, null and empty rows differ");

		Joins(check);
	}

	private static void Joins(Action<bool, string> check) {
		var registry = new DataCacheRegistryBuilder().Register<AlphaCache>().Register<PurseCache>().Register<TradeCache>().Build();
		AlphaCache alphas = registry.GetCache<AlphaCache>();
		PurseCache purses = registry.GetCache<PurseCache>();
		SeatCache seats = registry.GetCache<SeatCache>();
		RateCache rates = registry.GetCache<RateCache>();
		alphas.AddOrUpdate(new Alpha { Id = 1, BetaId = 20 });
		alphas.AddOrUpdate(new Alpha { Id = 2, BetaId = 10 });
		registry.GetCache<BetaCache>().AddOrUpdate(new Beta { Id = 10, AlphaId = 1 });
		registry.GetCache<BetaCache>().AddOrUpdate(new Beta { Id = 20, AlphaId = 1 });
		seats.AddOrUpdate(new Seat { AlphaId = 2 });
		rates.AddOrUpdate(new Rate { Number = 1, rank = 7 });
		rates.AddOrUpdate(new Rate { Number = 2, rank = 8 });
		purses.AddOrUpdate(new Purse { Id = 5, Coins = [Coin.None, Coin.Euro], First = Coin.Euro });
		purses.AddOrUpdate(new Purse { Id = 6 });

		var trades = registry.GetCache<TradeCache>();
		var parties = registry.GetCache<PartyCache>();
		parties.AddOrUpdate(new Party { Id = 1, PeerId = 7 });
		parties.AddOrUpdate(new Party { Id = 2 });
		trades.AddOrUpdate(new Trade { Id = 7, BuyerId = 1, Buyer = 2, BuyerIdKey = 1, Links = 2, LinksId = 1, PeerId = 2 });
		var trade = trades.Query().JoinWithPartyByBuyerId().JoinWithPartyByBuyer().JoinWithPartyByBuyerIdKey().JoinWithPartyByLinks().JoinWithPartyByLinksId().Execute().Single();
		check((trade.BuyerId!.Id, trade.Buyer!.Id, trade.BuyerIdKey!.Id, trade.Links_!.Id, trade.LinksId!.Id) == (1, 2, 1, 2, 1), "keys with one stem");
		var peers = trades.Query().JoinWithPartyByPeerId().JoinWithPartyByPartyPeerId().Execute().Single();
		check(peers.Peer!.Id == 2 && peers.PartiesByPeer.Single().Id == 1, "one key name in two tables");

		var both = alphas.Query().WithKey(1L).JoinWithBeta().JoinWithBetaByAlphaId().Execute().Single();
		check(both.Beta!.Id == 20 && both.BetasByAlpha.Count == 2, "their names");
		check(both.Previous.Right!.Id == 20 && both.Slot.Select(b => b.Id).Order().SequenceEqual([10L, 20L]), "two tables that name each other");
		check(seats.Query().JoinWithAlpha().Execute().Single().Right!.BetaId == 10, "a foreign key that is a key of one part");
		check(alphas.Query().JoinWithSeat().Execute().Count(r => r.Right is not null) == 1, "and its join back");
		check(purses.Query().JoinWithRate().Execute().Single(r => r.Left.Id == 5).Right.Single().Number == 1, "a list of an enum over the target's key");
		check(rates.Query().WithKey((ushort)1).JoinWithPurse().Execute().Single().Right.Single().Id == 5, "and its join back");
		check(rates.Query().Withrank(7).Execute().Single().Number == 1, "a filter by a lower-case name");
		check(purses.Query().WithFirst(Coin.Euro).Execute().Single().Id == 5, "a unique enum");
	}
}
