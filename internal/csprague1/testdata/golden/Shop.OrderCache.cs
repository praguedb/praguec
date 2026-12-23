#nullable enable

using Prague.Core;
using System;
using System.Collections.Generic;
using System.Diagnostics.CodeAnalysis;
using System.Runtime.CompilerServices;

namespace Shop;

/// <summary>The cache of <see cref="Order">Order</see> rows.</summary>
public sealed partial class OrderCache :
    IDataCache<long, global::Shop.Order>,
    IDataCache<OrderCache, long, global::Shop.Order>,
    ICacheRegisterable<OrderCache>
{
    /// <summary>The topic the rows are read from, unless a registration names another.</summary>
    public const string TopicNameTemplate = "shop.orders";

    private readonly DataCacheStatistics _statistics;

    /// <summary>Creates an empty cache that reports to <paramref name="statisticsCollector"/>, if it is given one.</summary>
    public OrderCache(DataCacheStatisticsCollector? statisticsCollector = null)
    {
        Cache = statisticsCollector is null
            ? new InMemoryDataCache<long, global::Shop.Order>()
            : new InMemoryDataCache<long, global::Shop.Order>(statisticsCollector);
        _statistics = DataCacheStatistics.Create(Cache);
        QueryParser = new RowQueryParser(this);
        DerivedIndexes<OrderCache>.Apply(this);
        Cache.AddDerivedIndexStatistics(_statistics);
    }

    /// <summary>Creates an empty cache that counts its writes when <paramref name="collectStatistics"/> is true.</summary>
    public OrderCache(bool collectStatistics)
        : this(collectStatistics ? new DataCacheCountersStatisticsCollector() : null) { }

    /// <summary>The store the rows are in.</summary>
    public InMemoryDataCache<long, global::Shop.Order> Cache { get; }

    /// <inheritdoc/>
    public DataCacheStatistics Statistics => _statistics;

    /// <inheritdoc/>
    public string TopicTemplate => TopicNameTemplate;

    /// <inheritdoc/>
    public static bool IsKeyParsable => true;

    /// <inheritdoc/>
    public IQueryParser<global::Shop.Order> QueryParser { get; }

    /// <summary>Stores a row under its key, as of now.</summary>
    public void AddOrUpdate(global::Shop.Order document)
        => Cache.AddOrUpdate(document.Id, document, Now());

    /// <summary>Stores a row under its key, as of <paramref name="timestamp"/> in Unix milliseconds.</summary>
    public void AddOrUpdate(global::Shop.Order document, long timestamp)
        => Cache.AddOrUpdate(document.Id, document, timestamp);

    /// <summary>
    /// Stores a row under its key, as of now, and gives the row it replaced. Returns false, and stores nothing, when
    /// the cache holds an equal row.
    /// </summary>
    public bool AddOrUpdate(global::Shop.Order document, out global::Shop.Order? oldDocument)
        => Cache.AddOrUpdate(document.Id, document, Now(), out oldDocument);

    /// <summary>
    /// Stores a row under its key, as of <paramref name="timestamp"/> in Unix milliseconds, and gives the row it
    /// replaced. Returns false, and stores nothing, when the cache holds an equal row.
    /// </summary>
    public bool AddOrUpdate(global::Shop.Order document, long timestamp, out global::Shop.Order? oldDocument)
        => Cache.AddOrUpdate(document.Id, document, timestamp, out oldDocument);

    /// <summary>Removes the row under <paramref name="key"/>, as of now.</summary>
    public void Remove(long key) => Cache.Remove(key, Now());

    /// <summary>Removes the row under <paramref name="key"/>, as of <paramref name="timestamp"/> in Unix milliseconds.</summary>
    public void Remove(long key, long timestamp) => Cache.Remove(key, timestamp);

    /// <summary>Removes the row under <paramref name="key"/>, as of now, and gives it. Returns false when there is none.</summary>
    public bool Remove(long key, [MaybeNullWhen(false)] out global::Shop.Order value) => Cache.Remove(key, Now(), out value);

    /// <summary>
    /// Removes the row under <paramref name="key"/>, as of <paramref name="timestamp"/> in Unix milliseconds, and gives
    /// it. Returns false when there is none.
    /// </summary>
    public bool Remove(long key, long timestamp, [MaybeNullWhen(false)] out global::Shop.Order value) => Cache.Remove(key, timestamp, out value);

    /// <summary>Gives the row under <paramref name="key"/>. Returns false when there is none.</summary>
    public bool TryGet(long key, [MaybeNullWhen(false)] out global::Shop.Order document) => Cache.TryGet(key, out document);

    /// <summary>Starts a query that runs once.</summary>
    [MethodImpl(MethodImplOptions.AggressiveInlining)]
    public CacheQueryBuilderCombined<
        global::Prague.Core.TypeSystem.ExecutableQuery<OrderCache>,
        CacheQueryBuilderCoreCombined<long, global::Shop.Order>,
        long, global::Shop.Order, Resolvers<BaseResolver<long, global::Shop.Order>>, global::Shop.Order> Query()
        => new(new(this), new(Cache), new(new()), 0);

    /// <summary>Starts a query that is built once and executed many times, with every value bound when it is built.</summary>
    [MethodImpl(MethodImplOptions.AggressiveInlining)]
    public CacheQueryBuilderCombined<
        global::Prague.Core.TypeSystem.PreparedQueryDiscriminator<OrderCache>,
        PreparedNarrowers<long, global::Shop.Order, NoArgs, EmptyNarrowers<long, global::Shop.Order, NoArgs>>,
        long, global::Shop.Order, Resolvers<BaseResolver<long, global::Shop.Order>>, global::Shop.Order> Prepare()
        => Cache.Prepare<OrderCache, long, global::Shop.Order, NoArgs>(this);

    /// <summary>Starts a query that is built once and takes a <typeparamref name="TArgs"/> on every execution.</summary>
    [MethodImpl(MethodImplOptions.AggressiveInlining)]
    public CacheQueryBuilderCombined<
        global::Prague.Core.TypeSystem.PreparedQueryDiscriminator<OrderCache>,
        PreparedNarrowers<long, global::Shop.Order, TArgs, EmptyNarrowers<long, global::Shop.Order, TArgs>>,
        long, global::Shop.Order, Resolvers<BaseResolver<long, global::Shop.Order>>, global::Shop.Order> Prepare<TArgs>()
        where TArgs : struct
        => Cache.Prepare<OrderCache, long, global::Shop.Order, TArgs>(this);

    static void ICacheRegisterable<OrderCache>.Register(DataCacheRegistryBuildContext context)
    {
        if (context.IsRegistered<OrderCache>())
            return;
        var cache = new OrderCache(context.CollectStatistics);
        context.AddCache<OrderCache, long, global::Shop.Order>(cache, new CacheInfo(
            "OrderCache",
            typeof(OrderCache),
            cache.QueryParser.QueryableFields,
            query => cache.QueryParser.StringQueryPooled(query),
            static row => ((global::Shop.Order)row).Id));
    }

    private static long Now() => global::System.DateTimeOffset.UtcNow.ToUnixTimeMilliseconds();

    private sealed class RowQueryParser(OrderCache cache) : IQueryParser<global::Shop.Order>
    {
        private static readonly QueryableFieldInfo[] Fields =
        [
            new("Id", typeof(long), "long", false, QueryOperations.Equals | QueryOperations.Range),
            new("Name", typeof(string), "string", false, QueryOperations.Equals | QueryOperations.Range),
            new("Note", typeof(string), "string", false, QueryOperations.Equals),
            new("Currency", typeof(string), "string", false, QueryOperations.Equals | QueryOperations.Range),
            new("Priority", typeof(int), "int", false, QueryOperations.Equals | QueryOperations.Range),
            new("Status", typeof(Status), "Status", false, QueryOperations.Equals),
            new("Previous", typeof(Status?), "Status?", false, QueryOperations.Equals),
            new("Weight", typeof(double), "double", false, QueryOperations.Equals | QueryOperations.Range),
            new("Discount", typeof(double?), "double?", false, QueryOperations.Equals),
            new("Reference", typeof(Guid), "Guid", false, QueryOperations.Equals | QueryOperations.Range),
            new("Placed", typeof(DateTime), "DateTime", false, QueryOperations.Equals | QueryOperations.Range),
            new("Signature", typeof(PragueArray<byte>), "PragueArray<byte>", false, QueryOperations.Equals),
            new("Thumbnail", typeof(PragueArray<byte>?), "PragueArray<byte>?", false, QueryOperations.Equals),
            new("Lines", typeof(PragueList<Line>), "PragueList<Line>", false, QueryOperations.Equals),
            new("Returned", typeof(PragueList<Line>?), "PragueList<Line>?", false, QueryOperations.Equals),
            new("Codes", typeof(PragueList<int>), "PragueList<int>", false, QueryOperations.Equals),
            new("History", typeof(PragueList<Status>), "PragueList<Status>", false, QueryOperations.Equals),
            new("Groups", typeof(PragueList<PragueList<Line>>), "PragueList<PragueList<Line>>", false, QueryOperations.Equals),
            new("Parts", typeof(PragueList<PragueArray<byte>>), "PragueList<PragueArray<byte>>", false, QueryOperations.Equals),
            new("Gift", typeof(Line), "Line", false, QueryOperations.Equals),
            new("Extra", typeof(Line), "Line", false, QueryOperations.Equals),
            new("Total", typeof(Money), "Money", false, QueryOperations.Equals),
            new("Tip", typeof(Money?), "Money?", false, QueryOperations.Equals),
            new("Box", typeof(Box), "Box", false, QueryOperations.Equals),
            new("Payment", typeof(Payment), "Payment", false, QueryOperations.Equals),
            new("Refund", typeof(Payment), "Payment", false, QueryOperations.Equals),
            new("Weights", typeof(PragueArray<double>), "PragueArray<double>", false, QueryOperations.Equals),
            new("RawId", typeof(Guid), "Guid", false, QueryOperations.Equals | QueryOperations.Range),
            new("Token", typeof(string), "string", false, QueryOperations.Equals | QueryOperations.Range),
            new("Ignored", typeof(string), "string", false, QueryOperations.Equals | QueryOperations.Range),
            new("Place", typeof(Geo), "Geo", false, QueryOperations.Equals),
            new("RegionCode", typeof(Region), "Region", false, QueryOperations.Equals),
            new("Region", typeof(string), "string", false, QueryOperations.Equals | QueryOperations.Range),
            new("Tenant", typeof(string), "string", false, QueryOperations.Equals),
            new("Tier", typeof(int), "int", false, QueryOperations.Equals | QueryOperations.Range),
            new("Trace", typeof(long?), "long?", false, QueryOperations.Equals),
            new("Request", typeof(Guid?), "Guid?", false, QueryOperations.Equals),
            new("Stage", typeof(Status?), "Status?", false, QueryOperations.Equals),
            new("WrittenAt", typeof(long), "long", false, QueryOperations.Equals | QueryOperations.Range),
            new("OrderId", typeof(long), "long", false, QueryOperations.Equals | QueryOperations.Range),
        ];

        public IReadOnlyList<QueryableFieldInfo> QueryableFields => Fields;

        public QueryResults<global::Shop.Order> StringQuery(string queryString) => Run(queryString, pooled: false);

        public QueryResults<global::Shop.Order> StringQueryPooled(string queryString) => Run(queryString, pooled: true);

        private QueryResults<global::Shop.Order> Run(string queryString, bool pooled)
        {
            var parser = new QueryStringParser(queryString);
            var builder = cache.Query();
            var from = 0;
            var size = 100;
            while (parser.TryGetNext(out var param))
            {
                if (Named(param, "size"))
                    size = int.TryParse(param.Value, out var s) ? s : size;
                else if (Named(param, "from"))
                    from = int.TryParse(param.Value, out var f) ? f : from;
                else if (Filter(param) is { } filter)
                    builder = builder.Where(filter);
            }
            var results = pooled ? builder.ExecutePooled() : builder.Execute();
            if (size > 0 && from + size < results.Count)
                return results.Slice(from, size);
            return from > 0 && from < results.Count ? results.Slice(from, results.Count - from) : results;
        }

        /// <summary>The filter a parameter asks for: null for a field the row has not, or a value that does not parse.</summary>
        private static Predicate<global::Shop.Order>? Filter(in QueryParam param)
        {
            if (Named(param, "id"))
                return Compare<long>(param, static row => row.Id);
            if (Named(param, "name"))
                return Text(param, static row => row.Name);
            if (Named(param, "note"))
                return Text(param, static row => row.Note);
            if (Named(param, "currency"))
                return Text(param, static row => row.Currency);
            if (Named(param, "priority"))
                return Compare<int>(param, static row => row.Priority);
            if (Named(param, "status"))
                return Arm<global::Shop.Status>(param, static row => row.Status);
            if (Named(param, "previous"))
                return Arm<global::Shop.Status>(param, static row => row.Previous);
            if (Named(param, "weight"))
                return Compare<double>(param, static row => row.Weight);
            if (Named(param, "discount"))
                return Compare<double>(param, static row => row.Discount);
            if (Named(param, "reference"))
                return Compare<Guid>(param, static row => row.Reference);
            if (Named(param, "placed"))
                return Compare<DateTime>(param, static row => row.Placed);
            if (Named(param, "rawid"))
                return Compare<Guid>(param, static row => row.RawId);
            if (Named(param, "token"))
                return Text(param, static row => row.Token);
            if (Named(param, "ignored"))
                return Text(param, static row => row.Ignored);
            if (Named(param, "regioncode"))
                return Arm<global::Shop.Region>(param, static row => row.RegionCode);
            if (Named(param, "region"))
                return Text(param, static row => row.Region);
            if (Named(param, "tenant"))
                return Text(param, static row => row.Tenant);
            if (Named(param, "tier"))
                return Compare<int>(param, static row => row.Tier);
            if (Named(param, "trace"))
                return Compare<long>(param, static row => row.Trace);
            if (Named(param, "request"))
                return Compare<Guid>(param, static row => row.Request);
            if (Named(param, "stage"))
                return Arm<global::Shop.Status>(param, static row => row.Stage);
            if (Named(param, "writtenat"))
                return Compare<long>(param, static row => row.WrittenAt);
            if (Named(param, "orderid"))
                return Compare<long>(param, static row => row.OrderId);
            return null;
        }

        private static bool Named(in QueryParam param, string name)
            => param.Field.Equals(name, global::System.StringComparison.OrdinalIgnoreCase);

        private static Predicate<global::Shop.Order>? Compare<T>(in QueryParam param, Func<global::Shop.Order, T?> member)
            where T : struct, global::System.ISpanParsable<T>, global::System.IComparable<T>
        {
            if (!T.TryParse(param.Value, null, out var value))
                return null;
            if (param.IsRange)
            {
                if (!T.TryParse(param.RangeEnd, null, out var end))
                    return null;
                var (above, below) = (param.RangeStartInclusive ? 0 : 1, param.RangeEndInclusive ? 0 : -1);
                return row => member(row) is { } held && held.CompareTo(value) >= above && held.CompareTo(end) <= below;
            }
            return param.Op switch
            {
                QueryComparisonOp.Gt => row => member(row) is { } held && held.CompareTo(value) > 0,
                QueryComparisonOp.Gte => row => member(row) is { } held && held.CompareTo(value) >= 0,
                QueryComparisonOp.Lt => row => member(row) is { } held && held.CompareTo(value) < 0,
                QueryComparisonOp.Lte => row => member(row) is { } held && held.CompareTo(value) <= 0,
                _ => row => member(row) is { } held && held.CompareTo(value) == 0,
            };
        }

        private static Predicate<global::Shop.Order> Text(in QueryParam param, Func<global::Shop.Order, string?> member)
        {
            if (!param.IsArray && !param.Value.Contains(','))
            {
                var value = param.Value.ToString();
                return row => member(row) == value;
            }
            var values = new HashSet<string>();
            foreach (var value in new ArrayValueEnumerator(param.Value))
                values.Add(value.ToString());
            return row => member(row) is { } held && values.Contains(held);
        }

        private static Predicate<global::Shop.Order>? Arm<T>(in QueryParam param, Func<global::Shop.Order, T?> member)
            where T : struct, global::System.Enum
        {
            if (!global::System.Enum.TryParse<T>(param.Value, ignoreCase: true, out var value))
                return null;
            return row => member(row) is { } held && EqualityComparer<T>.Default.Equals(held, value);
        }
    }
}
