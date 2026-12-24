// What the caches do with Kafka, against the broker that librdkafka runs in
// this process for its own tests.

using System.Runtime.InteropServices;
using System.Text;
using Microsoft.Extensions.DependencyInjection;
using Microsoft.Extensions.Hosting;
using Microsoft.Extensions.Logging;
using Fresh;
using Nanov.Kafka;
using Prague.Core;
using Prague.Kafka;

sealed class Broker {
	private const int Partitions = 4;
	private readonly IntPtr _cluster;

	[DllImport("librdkafka")] private static extern IntPtr rd_kafka_new(int type, IntPtr conf, byte[] error, UIntPtr size);
	[DllImport("librdkafka")] private static extern IntPtr rd_kafka_mock_cluster_new(IntPtr client, int brokers);
	[DllImport("librdkafka")] private static extern IntPtr rd_kafka_mock_cluster_bootstraps(IntPtr cluster);
	[DllImport("librdkafka")] private static extern int rd_kafka_mock_topic_create(IntPtr cluster, byte[] topic, int partitions, int replicas);

	public string Address { get; }

	public Broker(IEnumerable<string> topics) {
		var client = rd_kafka_new(0, IntPtr.Zero, new byte[512], 512);
		if (client == IntPtr.Zero)
			throw new InvalidOperationException("librdkafka gave no client");
		_cluster = rd_kafka_mock_cluster_new(client, 1);
		if (_cluster == IntPtr.Zero)
			throw new InvalidOperationException("librdkafka gave no mock cluster");
		foreach (var topic in topics)
			if (rd_kafka_mock_topic_create(_cluster, Encoding.UTF8.GetBytes(topic + "\0"), Partitions, 1) != 0)
				throw new InvalidOperationException("cannot create " + topic);
		Address = Marshal.PtrToStringUTF8(rd_kafka_mock_cluster_bootstraps(_cluster))!;
	}

	/// <summary>Every record of a topic, a key's in the order they were produced, without the producer's own header.</summary>
	public List<string> Read(string topic) {
		using var consumer = new ConsumerBuilder<byte[], byte[]>(new ConsumerConfig {
			BootstrapServers = Address, GroupId = "reader", EnablePartitionEof = true, EnableAutoCommit = false,
		}).Build();
		consumer.Assign(Enumerable.Range(0, Partitions).Select(p => new TopicPartitionOffset(topic, p, Offset.Beginning)));
		var records = new List<(string Key, string Text)>();
		for (var ended = 0; ended < Partitions;) {
			var result = consumer.Consume(TimeSpan.FromSeconds(20)) ?? throw new TimeoutException($"{topic} did not end");
			if (result.IsPartitionEOF) {
				ended++;
				continue;
			}
			var headers = result.Message.Headers.Where(h => h.Key != "X-Producer-Id").Select(h => h.Key + "=" + Convert.ToHexString(h.GetValueBytes()));
			var key = Convert.ToHexString(result.Message.Key);
			records.Add((key, $"{result.Partition.Value} {key} {(result.Message.Value is { } value ? Convert.ToHexString(value) : "deleted")} {string.Join(",", headers)}"));
		}
		return records.OrderBy(r => r.Key, StringComparer.Ordinal).Select(r => r.Text).ToList();
	}

	public void Write<TKey, TRow>(string topic, TKey key, TRow row, params (string Name, string Value)[] headers) {
		using var producer = new ProducerBuilder<byte[], byte[]>(new ProducerConfig { BootstrapServers = Address }).Build();
		var message = new Message<byte[], byte[]> {
			Key = Prague.Kafka.Generated.CacheSerde<TKey>.Serialize(key),
			Value = Prague.Kafka.Generated.CacheSerde<TRow>.Serialize(row),
			Headers = [],
		};
		foreach (var (name, value) in headers)
			message.Headers.Add(name, Encoding.UTF8.GetBytes(value));
		producer.Produce(topic, message);
		if (producer.Flush(TimeSpan.FromSeconds(20)) is > 0 and var left)
			throw new TimeoutException($"{left} messages were not sent");
	}

	public static async Task Run(Action<bool, string> check) {
		string[] topics = ["shop.orders", "shop.shows", "shop.tickets", "shop.venues", "shop.live", "shop.playlists", "shop.rates", "shop.prices", "shop.nodes", "shop.badges", "shop.passes", "shop.quotes"];
		var broker = new Broker([.. topics, "legacy.shop.shows", "legacy.shop.tickets", "legacy.shop.orders", "other.items"]);
		broker.Write("shop.shows", 1L, new Fresh.Show { Id = 1, Name = "one", Venue = "v1" });
		broker.Write("shop.shows", 2L, new Fresh.Show { Id = 2, Name = "kept out" });
		broker.Write("shop.venues", "v1", new Fresh.Venue { Code = "v1" });
		broker.Write("shop.tickets", (1L, 5), new Fresh.Ticket { ShowId = 1, Seat = 5 });
		broker.Write("shop.orders", 9L, new Fresh.Order { Id = 9, Name = "nine" }, ("x-region", "eu"));

		using var host = new HostBuilder().ConfigureLogging(l => l.AddFilter(_ => false)).ConfigureServices(services => {
			void Broker(Prague.Kafka.Options.KafkaCachesOptions o) => o.BootstrapServers = broker.Address;
			// Two clients that share Show, and one of them twice: one cache, whose options stack.
			Fresh.BoxClient.AddPragueBoxCaches(services, Broker, caches: c => c.Show.WithKeyFilter(static id => id != 2));
			Fresh.BoxClient.AddPragueBoxCaches(services);
			Fresh.TillClient.AddPragueTillCaches(services);
			services.AddPragueCaches(caches => caches.AddKafka((KafkaCacheHandlersBuilder kafka) => {
				kafka.AddCache<Legacy.ShowCache, long, Legacy.Show>("legacy.shop.shows");
				kafka.AddCache<Legacy.TicketCache, (long, int), Legacy.Ticket>("legacy.shop.tickets");
				kafka.AddCache<Legacy.OrderCache, long, Legacy.Order>("legacy.shop.orders");
				kafka.AddCache<Fresh.ItemCache, long, Fresh.Item>("other.items");
				kafka.AddInternalCache<Legacy.VenueCache, string, Legacy.Venue>();
				kafka.AddInternalCache<Legacy.LiveCache, long, Legacy.Live>();
				kafka.AddInternalCache<Legacy.PlaylistCache, int, Legacy.Playlist>();
			}));
		}).Build();
		await host.DataCachesLoadCompletion().WaitAsync(TimeSpan.FromSeconds(60));
		await host.StartAsync().WaitAsync(TimeSpan.FromSeconds(60)); // a topic missing above would never load
		var registry = host.Services.GetRequiredService<IDataCacheRegistry>();
		var shows = registry.GetCache<Fresh.ShowCache>();

		check(shows.TryGet(1, out var one) && one.Name == "one", "a row is not read from its topic");
		check(!shows.TryGet(2, out _), "a client's key filter does not run");
		check(registry.GetCache<Fresh.OrderCache>().TryGet(9, out var nine) && nine.Region == "eu", "a second client's row, or its header, is not read");
		check(registry.GetCache<Fresh.ItemCache>().Topic == "other.items" && Fresh.ItemCache.TopicNameTemplate == "shop.items", "a registration's topic is not used");
		var joined = shows.Query().JoinWithVenue().JoinWithTicketByShowId().Execute();
		check(joined.Count == 1 && joined[0].ToString() is not null, "the consumed caches do not join");

		shows.Remove(1); // the Legacy cache never held it
		var (want, got) = (Legacy.Produces.Run(registry), Fresh.Produces.Run(registry));
		check(want.SequenceEqual(got), $"the calls gave\n    {string.Join("\n    ", got)}\n  and Prague.Codegen's\n    {string.Join("\n    ", want)}");
		check(got.Contains("a topic: shop.shows 4") && got.Contains("a new key: done"), "the calls ran:\n    " + string.Join("\n    ", got));

		// Without a store: only in the new family is this a method of the cache.
		var all = shows.Query().Execute().Count;
		shows.Produce(new Fresh.Show { Id = 140, Name = "a" });
		shows.Produce(2, new Fresh.Show { Id = 141, Name = "a" });
		shows.ProduceDelete(110);
		shows.ProduceDelete(1, 111);
		check(shows.Query().Execute().Count == all, "a Produce changes the cache");
		var olds = registry.GetCache<Legacy.ShowCache>();
		Legacy.CacheMarshall.Produce(olds, 140, new Legacy.Show { Id = 140, Name = "a" });
		Legacy.CacheMarshall.Produce(olds, 2, 141, new Legacy.Show { Id = 141, Name = "a" });
		Legacy.CacheMarshall.Delete(olds, 110);
		Legacy.CacheMarshall.Delete(olds, 1, 111);

		await host.StopAsync();
		host.Dispose(); // flushes the producer
		foreach (var topic in new[] { "shop.shows", "shop.tickets", "shop.orders" }) {
			var (theirs, ours) = (broker.Read("legacy." + topic), broker.Read(topic));
			var left = ours.ToList();
			var held = theirs.All(left.Remove); // each as often as it is there
			var fed = topic == "shop.shows" ? 2 : 1; // the records written above
			check(theirs.Count > 0 && held && left.Count == fed, $"{topic} holds\n    {string.Join("\n    ", ours)}\n  and Prague.Codegen's\n    {string.Join("\n    ", theirs)}");
		}

		var directory = Directory.CreateTempSubdirectory().FullName;
		check(Legacy.Produces.Dump(directory).AsSpan().SequenceEqual(Fresh.Produces.Dump(directory)), "the dumps differ");
		Directory.Delete(directory, true);

		var unfed = new DataCacheRegistryBuilder().Register<Fresh.ShowCache>().Build().GetCache<Fresh.ShowCache>();
		try {
			unfed.AddOrUpdateAndProduce(new Fresh.Show { Id = 1 });
			check(false, "a cache without a producer produces");
		} catch (InvalidOperationException) { }
	}
}
