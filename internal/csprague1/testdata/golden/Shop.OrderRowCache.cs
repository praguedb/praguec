#nullable enable

using Prague.Core;
using System;
using System.Collections.Generic;
using System.Diagnostics.CodeAnalysis;
using System.Runtime.CompilerServices;

namespace Shop;

/// <summary>The cache of <see cref="OrderRow">OrderRow</see> rows.</summary>
public sealed partial class OrderRowCache :
    IDataCache<long, global::Shop.OrderRow>,
    IDataCache<OrderRowCache, long, global::Shop.OrderRow>,
    ICacheRegisterable<OrderRowCache>
{
    /// <summary>The topic the rows are read from, unless a registration names another.</summary>
    public const string TopicNameTemplate = "shop.orders";

    private readonly DataCacheStatistics _statistics;

    /// <summary>Creates an empty cache that reports to <paramref name="statisticsCollector"/>, if it is given one.</summary>
    public OrderRowCache(DataCacheStatisticsCollector? statisticsCollector = null)
    {
        Cache = statisticsCollector is null
            ? new InMemoryDataCache<long, global::Shop.OrderRow>()
            : new InMemoryDataCache<long, global::Shop.OrderRow>(statisticsCollector);
        _statistics = DataCacheStatistics.Create(Cache);
        QueryParser = new RowQueryParser(this);
        DerivedIndexes<OrderRowCache>.Apply(this);
        Cache.AddDerivedIndexStatistics(_statistics);
    }

    /// <summary>Creates an empty cache that counts its writes when <paramref name="collectStatistics"/> is true.</summary>
    public OrderRowCache(bool collectStatistics)
        : this(collectStatistics ? new DataCacheCountersStatisticsCollector() : null) { }

    /// <summary>The store the rows are in.</summary>
    public InMemoryDataCache<long, global::Shop.OrderRow> Cache { get; }

    /// <inheritdoc/>
    public DataCacheStatistics Statistics => _statistics;

    /// <inheritdoc/>
    public string TopicTemplate => TopicNameTemplate;

    /// <inheritdoc/>
    public static bool IsKeyParsable => true;

    /// <inheritdoc/>
    public IQueryParser<global::Shop.OrderRow> QueryParser { get; }

    // No client produces this row, so only the consumer writes it, through the interface.
    void IDataCache<long, global::Shop.OrderRow>.AddOrUpdate(global::Shop.OrderRow document)
        => Cache.AddOrUpdate(document.Id, document, Now());

    void IDataCache<long, global::Shop.OrderRow>.AddOrUpdate(global::Shop.OrderRow document, long timestamp)
        => Cache.AddOrUpdate(document.Id, document, timestamp);

    bool IDataCache<long, global::Shop.OrderRow>.AddOrUpdate(global::Shop.OrderRow document, out global::Shop.OrderRow? oldDocument)
        => Cache.AddOrUpdate(document.Id, document, Now(), out oldDocument);

    bool IDataCache<long, global::Shop.OrderRow>.AddOrUpdate(global::Shop.OrderRow document, long timestamp, out global::Shop.OrderRow? oldDocument)
        => Cache.AddOrUpdate(document.Id, document, timestamp, out oldDocument);

    void IDataCache<long, global::Shop.OrderRow>.Remove(long key, long timestamp) => Cache.Remove(key, timestamp);

    bool IDataCache<long, global::Shop.OrderRow>.Remove(long key, long timestamp, [MaybeNullWhen(false)] out global::Shop.OrderRow value)
        => Cache.Remove(key, timestamp, out value);

    /// <summary>Gives the row under <paramref name="key"/>. Returns false when there is none.</summary>
    public bool TryGet(long key, [MaybeNullWhen(false)] out global::Shop.OrderRow document) => Cache.TryGet(key, out document);

    /// <summary>Starts a query that runs once.</summary>
    [MethodImpl(MethodImplOptions.AggressiveInlining)]
    public CacheQueryBuilderCombined<
        global::Prague.Core.TypeSystem.ExecutableQuery<OrderRowCache>,
        CacheQueryBuilderCoreCombined<long, global::Shop.OrderRow>,
        long, global::Shop.OrderRow, Resolvers<BaseResolver<long, global::Shop.OrderRow>>, global::Shop.OrderRow> Query()
        => new(new(this), new(Cache), new(new()), 0);

    /// <summary>Starts a query that is built once and executed many times, with every value bound when it is built.</summary>
    [MethodImpl(MethodImplOptions.AggressiveInlining)]
    public CacheQueryBuilderCombined<
        global::Prague.Core.TypeSystem.PreparedQueryDiscriminator<OrderRowCache>,
        PreparedNarrowers<long, global::Shop.OrderRow, NoArgs, EmptyNarrowers<long, global::Shop.OrderRow, NoArgs>>,
        long, global::Shop.OrderRow, Resolvers<BaseResolver<long, global::Shop.OrderRow>>, global::Shop.OrderRow> Prepare()
        => Cache.Prepare<OrderRowCache, long, global::Shop.OrderRow, NoArgs>(this);

    /// <summary>Starts a query that is built once and takes a <typeparamref name="TArgs"/> on every execution.</summary>
    [MethodImpl(MethodImplOptions.AggressiveInlining)]
    public CacheQueryBuilderCombined<
        global::Prague.Core.TypeSystem.PreparedQueryDiscriminator<OrderRowCache>,
        PreparedNarrowers<long, global::Shop.OrderRow, TArgs, EmptyNarrowers<long, global::Shop.OrderRow, TArgs>>,
        long, global::Shop.OrderRow, Resolvers<BaseResolver<long, global::Shop.OrderRow>>, global::Shop.OrderRow> Prepare<TArgs>()
        where TArgs : struct
        => Cache.Prepare<OrderRowCache, long, global::Shop.OrderRow, TArgs>(this);

    static void ICacheRegisterable<OrderRowCache>.Register(DataCacheRegistryBuildContext context)
    {
        if (context.IsRegistered<OrderRowCache>())
            return;
        var cache = new OrderRowCache(context.CollectStatistics);
        context.AddCache<OrderRowCache, long, global::Shop.OrderRow>(cache, new CacheInfo(
            "OrderRowCache",
            typeof(OrderRowCache),
            cache.QueryParser.QueryableFields,
            query => cache.QueryParser.StringQueryPooled(query),
            static row => ((global::Shop.OrderRow)row).Id));
    }

    private static long Now() => global::System.DateTimeOffset.UtcNow.ToUnixTimeMilliseconds();

    private sealed class RowQueryParser(OrderRowCache cache) : IQueryParser<global::Shop.OrderRow>
    {
        private static readonly QueryableFieldInfo[] Fields =
        [
            new("Id", typeof(long), "long", false, QueryOperations.Equals | QueryOperations.Range),
            new("Name", typeof(string), "string", false, QueryOperations.Equals | QueryOperations.Range),
            new("Lines", typeof(PragueList<Line>), "PragueList<Line>", false, QueryOperations.Equals),
            new("Region", typeof(string), "string", false, QueryOperations.Equals | QueryOperations.Range),
            new("StampedAt", typeof(long), "long", false, QueryOperations.Equals | QueryOperations.Range),
        ];

        public IReadOnlyList<QueryableFieldInfo> QueryableFields => Fields;

        public QueryResults<global::Shop.OrderRow> StringQuery(string queryString) => Run(queryString, pooled: false);

        public QueryResults<global::Shop.OrderRow> StringQueryPooled(string queryString) => Run(queryString, pooled: true);

        private QueryResults<global::Shop.OrderRow> Run(string queryString, bool pooled)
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
        private static Predicate<global::Shop.OrderRow>? Filter(in QueryParam param)
        {
            if (Named(param, "id"))
                return Compare<long>(param, static row => row.Id);
            if (Named(param, "name"))
                return Text(param, static row => row.Name);
            if (Named(param, "region"))
                return Text(param, static row => row.Region);
            if (Named(param, "stampedat"))
                return Compare<long>(param, static row => row.StampedAt);
            return null;
        }

        private static bool Named(in QueryParam param, string name)
            => param.Field.Equals(name, global::System.StringComparison.OrdinalIgnoreCase);

        private static Predicate<global::Shop.OrderRow>? Compare<T>(in QueryParam param, Func<global::Shop.OrderRow, T?> member)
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

        private static Predicate<global::Shop.OrderRow> Text(in QueryParam param, Func<global::Shop.OrderRow, string?> member)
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
    }
}
