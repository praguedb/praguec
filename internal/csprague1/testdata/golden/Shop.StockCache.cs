#nullable enable

using Prague.Core;
using System;
using System.Collections.Generic;
using System.Diagnostics.CodeAnalysis;
using System.Runtime.CompilerServices;

namespace Shop;

/// <summary>The cache of <see cref="Stock">Stock</see> rows.</summary>
public sealed partial class StockCache :
    IDataCache<(int, string), global::Shop.Stock>,
    IDataCache<StockCache, (int, string), global::Shop.Stock>,
    ICacheRegisterable<StockCache>
{
    /// <summary>The topic the rows are read from, unless a registration names another.</summary>
    public const string TopicNameTemplate = "Cache.Stock";

    private readonly DataCacheStatistics _statistics;

    /// <summary>Creates an empty cache that reports to <paramref name="statisticsCollector"/>, if it is given one.</summary>
    public StockCache(DataCacheStatisticsCollector? statisticsCollector = null)
    {
        Cache = statisticsCollector is null
            ? new InMemoryDataCache<(int, string), global::Shop.Stock>()
            : new InMemoryDataCache<(int, string), global::Shop.Stock>(statisticsCollector);
        _statistics = DataCacheStatistics.Create(Cache);
        QueryParser = new RowQueryParser(this);
        DerivedIndexes<StockCache>.Apply(this);
        Cache.AddDerivedIndexStatistics(_statistics);
    }

    /// <summary>Creates an empty cache that counts its writes when <paramref name="collectStatistics"/> is true.</summary>
    public StockCache(bool collectStatistics)
        : this(collectStatistics ? new DataCacheCountersStatisticsCollector() : null) { }

    /// <summary>The store the rows are in.</summary>
    public InMemoryDataCache<(int, string), global::Shop.Stock> Cache { get; }

    /// <inheritdoc/>
    public DataCacheStatistics Statistics => _statistics;

    /// <inheritdoc/>
    public string TopicTemplate => TopicNameTemplate;

    /// <inheritdoc/>
    public static bool IsKeyParsable => false;

    /// <inheritdoc/>
    public IQueryParser<global::Shop.Stock> QueryParser { get; }

    /// <summary>Stores a row under its key, as of now.</summary>
    public void AddOrUpdate(global::Shop.Stock document)
        => Cache.AddOrUpdate(document.Key, document, Now());

    /// <summary>Stores a row under its key, as of <paramref name="timestamp"/> in Unix milliseconds.</summary>
    public void AddOrUpdate(global::Shop.Stock document, long timestamp)
        => Cache.AddOrUpdate(document.Key, document, timestamp);

    /// <summary>
    /// Stores a row under its key, as of now, and gives the row it replaced. Returns false, and stores nothing, when
    /// the cache holds an equal row.
    /// </summary>
    public bool AddOrUpdate(global::Shop.Stock document, out global::Shop.Stock? oldDocument)
        => Cache.AddOrUpdate(document.Key, document, Now(), out oldDocument);

    /// <summary>
    /// Stores a row under its key, as of <paramref name="timestamp"/> in Unix milliseconds, and gives the row it
    /// replaced. Returns false, and stores nothing, when the cache holds an equal row.
    /// </summary>
    public bool AddOrUpdate(global::Shop.Stock document, long timestamp, out global::Shop.Stock? oldDocument)
        => Cache.AddOrUpdate(document.Key, document, timestamp, out oldDocument);

    /// <summary>Removes the row under <paramref name="key"/>, as of now.</summary>
    public void Remove((int, string) key) => Cache.Remove(key, Now());

    /// <summary>Removes the row under <paramref name="key"/>, as of <paramref name="timestamp"/> in Unix milliseconds.</summary>
    public void Remove((int, string) key, long timestamp) => Cache.Remove(key, timestamp);

    /// <summary>Removes the row under <paramref name="key"/>, as of now, and gives it. Returns false when there is none.</summary>
    public bool Remove((int, string) key, [MaybeNullWhen(false)] out global::Shop.Stock value) => Cache.Remove(key, Now(), out value);

    /// <summary>
    /// Removes the row under <paramref name="key"/>, as of <paramref name="timestamp"/> in Unix milliseconds, and gives
    /// it. Returns false when there is none.
    /// </summary>
    public bool Remove((int, string) key, long timestamp, [MaybeNullWhen(false)] out global::Shop.Stock value) => Cache.Remove(key, timestamp, out value);

    /// <summary>Gives the row under <paramref name="key"/>. Returns false when there is none.</summary>
    public bool TryGet((int, string) key, [MaybeNullWhen(false)] out global::Shop.Stock document) => Cache.TryGet(key, out document);

    /// <summary>Starts a query that runs once.</summary>
    [MethodImpl(MethodImplOptions.AggressiveInlining)]
    public CacheQueryBuilderCombined<
        global::Prague.Core.TypeSystem.ExecutableQuery<StockCache>,
        CacheQueryBuilderCoreCombined<(int, string), global::Shop.Stock>,
        (int, string), global::Shop.Stock, Resolvers<BaseResolver<(int, string), global::Shop.Stock>>, global::Shop.Stock> Query()
        => new(new(this), new(Cache), new(new()), 0);

    /// <summary>Starts a query that is built once and executed many times, with every value bound when it is built.</summary>
    [MethodImpl(MethodImplOptions.AggressiveInlining)]
    public CacheQueryBuilderCombined<
        global::Prague.Core.TypeSystem.PreparedQueryDiscriminator<StockCache>,
        PreparedNarrowers<(int, string), global::Shop.Stock, NoArgs, EmptyNarrowers<(int, string), global::Shop.Stock, NoArgs>>,
        (int, string), global::Shop.Stock, Resolvers<BaseResolver<(int, string), global::Shop.Stock>>, global::Shop.Stock> Prepare()
        => Cache.Prepare<StockCache, (int, string), global::Shop.Stock, NoArgs>(this);

    /// <summary>Starts a query that is built once and takes a <typeparamref name="TArgs"/> on every execution.</summary>
    [MethodImpl(MethodImplOptions.AggressiveInlining)]
    public CacheQueryBuilderCombined<
        global::Prague.Core.TypeSystem.PreparedQueryDiscriminator<StockCache>,
        PreparedNarrowers<(int, string), global::Shop.Stock, TArgs, EmptyNarrowers<(int, string), global::Shop.Stock, TArgs>>,
        (int, string), global::Shop.Stock, Resolvers<BaseResolver<(int, string), global::Shop.Stock>>, global::Shop.Stock> Prepare<TArgs>()
        where TArgs : struct
        => Cache.Prepare<StockCache, (int, string), global::Shop.Stock, TArgs>(this);

    static void ICacheRegisterable<StockCache>.Register(DataCacheRegistryBuildContext context)
    {
        if (context.IsRegistered<StockCache>())
            return;
        var cache = new StockCache(context.CollectStatistics);
        context.AddCache<StockCache, (int, string), global::Shop.Stock>(cache, new CacheInfo(
            "StockCache",
            typeof(StockCache),
            cache.QueryParser.QueryableFields,
            query => cache.QueryParser.StringQueryPooled(query),
            static row => ((global::Shop.Stock)row).Key));
    }

    private static long Now() => global::System.DateTimeOffset.UtcNow.ToUnixTimeMilliseconds();

    private sealed class RowQueryParser(StockCache cache) : IQueryParser<global::Shop.Stock>
    {
        private static readonly QueryableFieldInfo[] Fields =
        [
            new("Key", typeof((int, string)), "(int Shop, string Sku)", false, QueryOperations.Equals),
            new("Shop", typeof(int), "int", false, QueryOperations.Equals | QueryOperations.Range),
            new("Sku", typeof(string), "string", false, QueryOperations.Equals | QueryOperations.Range),
            new("Left", typeof(int), "int", false, QueryOperations.Equals | QueryOperations.Range),
        ];

        public IReadOnlyList<QueryableFieldInfo> QueryableFields => Fields;

        public QueryResults<global::Shop.Stock> StringQuery(string queryString) => Run(queryString, pooled: false);

        public QueryResults<global::Shop.Stock> StringQueryPooled(string queryString) => Run(queryString, pooled: true);

        private QueryResults<global::Shop.Stock> Run(string queryString, bool pooled)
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
        private static Predicate<global::Shop.Stock>? Filter(in QueryParam param)
        {
            if (Named(param, "shop"))
                return Compare<int>(param, static row => row.Shop);
            if (Named(param, "sku"))
                return Text(param, static row => row.Sku);
            if (Named(param, "left"))
                return Compare<int>(param, static row => row.Left);
            return null;
        }

        private static bool Named(in QueryParam param, string name)
            => param.Field.Equals(name, global::System.StringComparison.OrdinalIgnoreCase);

        private static Predicate<global::Shop.Stock>? Compare<T>(in QueryParam param, Func<global::Shop.Stock, T?> member)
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

        private static Predicate<global::Shop.Stock> Text(in QueryParam param, Func<global::Shop.Stock, string?> member)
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
