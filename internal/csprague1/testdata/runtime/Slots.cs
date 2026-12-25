// Prague.Codegen names what a join adds after the row it holds, or after the
// foreign key where several lead to one table.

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

		// Two keys to one table, joined in either order.
		registry.GetCache<ShowCache>().AddOrUpdate(new Show { Id = 2 });
		var tickets = registry.GetCache<TicketCache>();
		tickets.AddOrUpdate(new Ticket { ShowId = 1, Seat = 3, SwapId = 2 });
		var there = tickets.Query().JoinWithShowByShowId().JoinWithShowBySwapId().Execute().Single();
		var back = tickets.Query().JoinWithShowBySwapId().JoinWithShowByShowId().Execute().Single();
		check(there.Ticket.Seat == 3 && there.Show!.Id == 1 && there.Swap!.Id == 2, "the keys' names give other rows");
		check(back.Show!.Id == 1 && back.Swap!.Id == 2, "the keys' names depend on the order of the joins");
		var one = tickets.Prepare().InnerJoinWithShowBySwapId().Build().Execute().Single();
		check(one.Swap!.Id == 2, "a prepared join by one of two keys");

		var show = registry.GetCache<ShowCache>().Query().WithKey(1L).JoinWithVenue().JoinWithTicketByShowId().CountJoinWithTicketBySwapId().Execute().Single();
		check(show.Venue!.Size == 7 && show.TicketsByShow.Single().Seat == 3 && show.TicketCountBySwap.Value == 0, "the names of the joins back");

		var nodes = new DataCacheRegistryBuilder().Register<NodeCache>().Build().GetCache<NodeCache>();
		nodes.AddOrUpdate(new Node { Id = 1 });
		nodes.AddOrUpdate(new Node { Id = 2, Parent = 1 });
		check(nodes.Query().InnerJoinWithNode().Execute().Single() is { Node.Id: 2, Parent.Id: 1 }, "a row's own table");

		// A joined row with two joins of its own.
		var venue = registry.GetCache<VenueCache>().Query().JoinWithShow(static s => s.JoinWithTicketByShowId().JoinWithBadge()).Execute().Single();
		var nested = venue.Shows.Single();
		check(nested.Show.Id == 1 && nested.TicketsByShow.Count == 1 && nested.Badge!.Id == 8, "two joins in a nested one");
	}
}
