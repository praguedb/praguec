// Prague.Codegen names what a join adds after the row it holds.

using Prague.Core;

namespace Fresh;

static class Slots {
	public static void Run(Action<bool, string> check) {
		var registry = new DataCacheRegistryBuilder().Register<ShowCache>().Build();
		registry.GetCache<VenueCache>().AddOrUpdate(new Venue { Code = "v", Size = 7 });
		registry.GetCache<BadgeCache>().AddOrUpdate(new Badge { Id = 8, ShowId = 1 });
		registry.GetCache<ShowCache>().AddOrUpdate(new Show { Id = 1, Venue = "v" });
		var row = registry.GetCache<ShowCache>().Query().JoinWithVenue().JoinWithBadge().Execute().Single();
		check(row.Show.Id == 1 && row.Venue!.Size == 7 && row.Badge!.Id == 8, "the slots' names give other rows");
	}
}
