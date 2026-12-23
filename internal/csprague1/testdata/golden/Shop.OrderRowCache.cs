#nullable enable

using Prague.Core;
using System;
using System.Collections.Generic;
using System.Diagnostics.CodeAnalysis;
using System.Runtime.CompilerServices;

namespace Shop;

/// <summary>The cache of <see cref="OrderRow">OrderRow</see> rows.</summary>
[PragueCache(Producible = false)]
public sealed partial class OrderRowCache :
    IDataCache<long, global::Shop.OrderRow>,
    IDataCache<OrderRowCache, long, global::Shop.OrderRow>,
    ICacheRegisterable<OrderRowCache>,
    global::Prague.Kafka.IKafkaCache,
    global::Prague.Kafka.IKafkaConfigurable<OrderRowCache>,
    global::Prague.Kafka.IKafkaProducerConfigurable<OrderRowCache>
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
        NameIndex = Cache.CacheRangeIndex(static (_, row) => row.@Name);
        DataCacheStatisticsMarshall.AddIndex(_statistics, "NameIndex", DataCacheIndexType.Range, NameIndex);
        RegionIndex = Cache.CacheKeyValueListIndex(static (_, row) => row.@Region);
        DataCacheStatisticsMarshall.AddIndex(_statistics, "RegionIndex", DataCacheIndexType.Many, RegionIndex);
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

    /// <summary>The rows by their Name.</summary>
    public CacheRangeIndex<long, global::Shop.OrderRow, string> NameIndex { get; }

    /// <summary>The rows by their Region.</summary>
    public CacheKeyValueListIndex<long, global::Shop.OrderRow, string> RegionIndex { get; }

    /// <summary>The index WithStampedAt and WithoutStampedAt use, which the executable registers.</summary>
    [global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)]
    public CacheKeyValueListIndex<long, global::Shop.OrderRow, long> StampedAtDerivedIndex
        => field ??= Cache.GetDerivedIndex<CacheKeyValueListIndex<long, global::Shop.OrderRow, long>>("StampedAt", DerivedIndexUse.Equality, "OrderRowCache");

    /// <summary>The index WithStampedAt and WithoutStampedAt use, which the executable registers.</summary>
    [global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)]
    public CacheRangeIndex<long, global::Shop.OrderRow, long> StampedAtDerivedRangeIndex
        => field ??= Cache.GetDerivedIndex<CacheRangeIndex<long, global::Shop.OrderRow, long>>("StampedAt", DerivedIndexUse.Range, "OrderRowCache");

    /// <summary>The index WithStampedAt uses for the bounds <paramref name="bounds"/> gives.</summary>
    [global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)]
    public DerivedRangeIndex<long, global::Shop.OrderRow, long> StampedAtDerivedRangeIndexFor<TBounds>(Func<RangeQueryBuilder<long>, TBounds> bounds)
        where TBounds : struct, IRangeQueryBuilder<long>
        => Cache.FindDerivedWindow("StampedAt", bounds) is { } window
            ? new(window, Cache.HasDerivedIndex("StampedAt", DerivedIndexUse.Range) ? StampedAtDerivedRangeIndex : null)
            : new(null, StampedAtDerivedRangeIndex);

    /// <summary>The index WithoutStampedAt uses for <paramref name="value"/>.</summary>
    [global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)]
    public CacheKeySetIndex<long, global::Shop.OrderRow> StampedAtDerivedNotEqualIndexFor(long value)
        => Cache.GetDerivedNotEqual("StampedAt", value, "OrderRowCache");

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

    private string? _topic;
    private int _partitionCount;

    /// <summary>The topic the rows are read from: the one its registration resolved, else <see cref="TopicNameTemplate"/>.</summary>
    public string Topic => _topic ?? TopicNameTemplate;

    /// <summary>How many partitions the topic has, read when the consumer starts. 0 until then, or when it is not known.</summary>
    public int PartitionCount => _partitionCount;

    static void global::Prague.Kafka.IKafkaConfigurable<OrderRowCache>.ConfigureTopic(OrderRowCache cache, string topicName)
        => cache._topic = topicName;

    static void global::Prague.Kafka.IKafkaConfigurable<OrderRowCache>.ConfigurePartitionCount(OrderRowCache cache, int partitionCount)
        => cache._partitionCount = partitionCount;

    /// <summary>Writes every row to the file at <paramref name="path"/>, as the Kafka records they would be.</summary>
    public void CreateDump(string path)
    {
        using var rows = Cache.Query().ExecutePooled();
        var records = new List<global::Prague.Kafka.Dump.PragueConsumeResult>(rows.Count);
        for (var i = 0; i < rows.Count; i++)
        {
            var row = rows[i];
            var headers = new global::Nanov.Kafka.Headers();
            global::Shop.OrderRow.Derich(row, headers);
            var written = new List<global::Prague.Kafka.Dump.PragueHeader>(headers.Count);
            for (var h = 0; h < headers.Count; h++)
                written.Add(new global::Prague.Kafka.Dump.PragueHeader { Key = headers[h].Key, Value = headers[h].GetValueBytes() });
            var origin = row.__PragueMetadata__;
            records.Add(new global::Prague.Kafka.Dump.PragueConsumeResult
            {
                Topic = Topic,
                Partition = origin.Partition,
                Offset = origin.Offset,
                TimestampMs = origin.Timestamp,
                Key = global::Prague.Kafka.Generated.CacheSerde<long>.Serialize(row.Id),
                Value = global::Prague.Kafka.Generated.CacheSerde<global::Shop.OrderRow>.Serialize(row),
                Headers = written,
            });
        }
        var bytes = global::MessagePack.MessagePackSerializer.Serialize(records, global::Prague.Kafka.PragueMessagePack.Options);
        if (global::System.IO.Path.GetDirectoryName(path) is { Length: > 0 } directory)
            global::System.IO.Directory.CreateDirectory(directory);
        global::System.IO.File.WriteAllBytes(path, bytes);
    }

    static void global::Prague.Kafka.IKafkaProducerConfigurable<OrderRowCache>.ConfigureProducer(OrderRowCache cache, global::Prague.Kafka.IO.KafkaCacheProducer producer) { }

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
            new("Name", typeof(string), "string", true, QueryOperations.Equals | QueryOperations.Range),
            new("Lines", typeof(PragueList<Line>), "PragueList<Line>", false, QueryOperations.Equals),
            new("Region", typeof(string), "string", true, QueryOperations.Equals | QueryOperations.Range),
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

/// <summary>The filters of a OrderRowCache query, over its key and its own indexes, and its joins.</summary>
public static class OrderRowCacheQueryExtensions
{
    extension<TDiscriminator, TExecutor, TResolverChain, TResult>(
        in CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.OrderRow, TResolverChain, TResult> builder)
        where TDiscriminator : struct, global::Prague.Core.TypeSystem.IIndexNarrower, global::Prague.Core.TypeSystem.ICacheCarrier<OrderRowCache>
        where TExecutor : struct, ICandidatesExecutor<long, global::Shop.OrderRow>, ICandidatesFilterer<long, global::Shop.OrderRow>
        where TResolverChain : struct, IResolvers
    {
        /// <summary>Keeps the rows whose Key is <paramref name="value"/>; null keeps every row.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.OrderRow, TResolverChain, TResult> WithKey(long? value)
            => value is { } some ? Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder).Cache.KeyIndex, some) : builder;

        /// <summary>Keeps the rows whose Key is one of <paramref name="values"/>; none keeps every row.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.OrderRow, TResolverChain, TResult> WithKey(ReadOnlySpan<long> values)
            => values.Length > 0 ? Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder).Cache.KeyIndex, values) : builder;

        /// <summary>Keeps the rows whose Key is one of <paramref name="values"/>; null or none keeps every row.</summary>
        [OverloadResolutionPriority(-1)]
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.OrderRow, TResolverChain, TResult> WithKey(List<long>? values)
            => values?.Count > 0 ? Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder).Cache.KeyIndex, global::System.Runtime.InteropServices.CollectionsMarshal.AsSpan(values)) : builder;

        /// <summary>Keeps the rows whose Key is one of <paramref name="values"/>, read once, now; null or none keeps every row.</summary>
        [OverloadResolutionPriority(-2)]
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.OrderRow, TResolverChain, TResult> WithKey(IReadOnlyCollection<long>? values)
            => values?.Count > 0 ? Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder).Cache.KeyIndex, values) : builder;

        /// <summary>Keeps the rows whose Id is <paramref name="value"/>; null keeps every row.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.OrderRow, TResolverChain, TResult> WithId(long? value)
            => value is { } some ? Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder).Cache.KeyIndex, some) : builder;

        /// <summary>Keeps the rows whose Id is one of <paramref name="values"/>; none keeps every row.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.OrderRow, TResolverChain, TResult> WithId(ReadOnlySpan<long> values)
            => values.Length > 0 ? Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder).Cache.KeyIndex, values) : builder;

        /// <summary>Keeps the rows whose Id is one of <paramref name="values"/>; null or none keeps every row.</summary>
        [OverloadResolutionPriority(-1)]
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.OrderRow, TResolverChain, TResult> WithId(List<long>? values)
            => values?.Count > 0 ? Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder).Cache.KeyIndex, global::System.Runtime.InteropServices.CollectionsMarshal.AsSpan(values)) : builder;

        /// <summary>Keeps the rows whose Id is one of <paramref name="values"/>, read once, now; null or none keeps every row.</summary>
        [OverloadResolutionPriority(-2)]
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.OrderRow, TResolverChain, TResult> WithId(IReadOnlyCollection<long>? values)
            => values?.Count > 0 ? Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder).Cache.KeyIndex, values) : builder;

        /// <summary>Keeps the rows whose Name is within <paramref name="bounds"/>, <c>bounds =&gt; bounds.Gte(from).Lt(to)</c>.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.OrderRow, TResolverChain, TResult> WithName<TBounds>(Func<RangeQueryBuilder<string>, TBounds> bounds)
            where TBounds : struct, IRangeQueryBuilder<string>
            => Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder).NameIndex, bounds);

        /// <summary>Keeps the rows whose Name is within the bounds <paramref name="bounds"/> makes from <paramref name="args"/>.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.OrderRow, TResolverChain, TResult> WithName<TBounds, TArgs>(Func<RangeQueryBuilder<string>, TArgs, TBounds> bounds, TArgs args)
            where TBounds : struct, IRangeQueryBuilder<string>
            => Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder).NameIndex, bounds, args);

        /// <summary>Keeps the rows whose Region is <paramref name="value"/>; null keeps every row.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.OrderRow, TResolverChain, TResult> WithRegion(string? value)
            => value is { } some ? Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder).RegionIndex, some) : builder;

        /// <summary>Keeps the rows whose Region is one of <paramref name="values"/>; none keeps every row.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.OrderRow, TResolverChain, TResult> WithRegion(ReadOnlySpan<string> values)
            => values.Length > 0 ? Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder).RegionIndex, values) : builder;

        /// <summary>Keeps the rows whose Region is one of <paramref name="values"/>; null or none keeps every row.</summary>
        [OverloadResolutionPriority(-1)]
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.OrderRow, TResolverChain, TResult> WithRegion(List<string>? values)
            => values?.Count > 0 ? Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder).RegionIndex, global::System.Runtime.InteropServices.CollectionsMarshal.AsSpan(values)) : builder;

        /// <summary>Keeps the rows whose Region is one of <paramref name="values"/>, read once, now; null or none keeps every row.</summary>
        [OverloadResolutionPriority(-2)]
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.OrderRow, TResolverChain, TResult> WithRegion(IReadOnlyCollection<string>? values)
            => values?.Count > 0 ? Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder).RegionIndex, values) : builder;
    }

    [MethodImpl(MethodImplOptions.AggressiveInlining)]
    private static OrderRowCache CacheOf<TDiscriminator, TExecutor, TResolverChain, TResult>(
        in CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.OrderRow, TResolverChain, TResult> builder)
        where TDiscriminator : struct, global::Prague.Core.TypeSystem.ICacheCarrier<OrderRowCache>
        where TExecutor : struct, ICandidatesExecutor<long, global::Shop.OrderRow>
        where TResolverChain : struct, IResolvers
        => CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.OrderRow, TResolverChain, TResult>
            .GetDiscriminator(ref Unsafe.AsRef(in builder)).Cache;
}

/// <summary>The filters of a prepared OrderRowCache query, over its key and its own indexes.</summary>
public static class OrderRowCachePreparedQueryExtensions
{
    extension<TDiscriminator, TArgs, TChain, TResolverChain, TResult>(
        in CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.OrderRow, TArgs, TChain>, long, global::Shop.OrderRow, TResolverChain, TResult> builder)
        where TDiscriminator : struct, global::Prague.Core.TypeSystem.IIndexNarrower, global::Prague.Core.TypeSystem.ICacheCarrier<OrderRowCache>
        where TChain : struct, INarrowerChain<long, global::Shop.OrderRow, TArgs>
        where TResolverChain : struct, IResolvers
        where TArgs : struct
    {
        /// <summary>Keeps the rows whose Key is <paramref name="value"/>.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.OrderRow, TArgs, NarrowerLink<TChain, UniqueIndexEq<long, global::Shop.OrderRow, long, TArgs>, long, global::Shop.OrderRow, TArgs>>, long, global::Shop.OrderRow, TResolverChain, TResult> WithKey(long value)
            => builder.UseIndex(CacheOf(in builder).Cache.KeyIndex, value);

        /// <summary>Keeps the rows whose Key is the value <paramref name="selector"/> takes from the arguments of an execution.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.OrderRow, TArgs, NarrowerLink<TChain, UniqueIndexEqArg<long, global::Shop.OrderRow, long, TArgs>, long, global::Shop.OrderRow, TArgs>>, long, global::Shop.OrderRow, TResolverChain, TResult> WithKey(Func<TArgs, long> selector)
            => builder.UseIndex(CacheOf(in builder).Cache.KeyIndex, selector);

        /// <summary>Keeps the rows whose Key is one of <paramref name="values"/>; an empty set keeps no row.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.OrderRow, TArgs, NarrowerLink<TChain, UniqueIndexIn<long, global::Shop.OrderRow, long, TArgs>, long, global::Shop.OrderRow, TArgs>>, long, global::Shop.OrderRow, TResolverChain, TResult> WithKey(ReadOnlyMemory<long> values)
            => builder.UseIndex(CacheOf(in builder).Cache.KeyIndex, values);

        /// <summary>Keeps the rows whose Key is one of <paramref name="values"/>; an empty array keeps no row.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.OrderRow, TArgs, NarrowerLink<TChain, UniqueIndexIn<long, global::Shop.OrderRow, long, TArgs>, long, global::Shop.OrderRow, TArgs>>, long, global::Shop.OrderRow, TResolverChain, TResult> WithKey(long[] values)
            => builder.UseIndex(CacheOf(in builder).Cache.KeyIndex, values);

        /// <summary>Keeps the rows whose Key is one of the values <paramref name="selector"/> takes from the arguments of an execution.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.OrderRow, TArgs, NarrowerLink<TChain, UniqueIndexInArg<long, global::Shop.OrderRow, long, TArgs>, long, global::Shop.OrderRow, TArgs>>, long, global::Shop.OrderRow, TResolverChain, TResult> WithKey(Func<TArgs, ReadOnlyMemory<long>> selector)
            => builder.UseIndex(CacheOf(in builder).Cache.KeyIndex, selector);

        /// <summary>Keeps the rows whose Key is one of <paramref name="values"/>, copied now; an empty collection keeps no row.</summary>
        [OverloadResolutionPriority(-2)]
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.OrderRow, TArgs, NarrowerLink<TChain, UniqueIndexIn<long, global::Shop.OrderRow, long, TArgs>, long, global::Shop.OrderRow, TArgs>>, long, global::Shop.OrderRow, TResolverChain, TResult> WithKey(IReadOnlyCollection<long> values)
            => builder.UseIndex(CacheOf(in builder).Cache.KeyIndex, values);

        /// <summary>Keeps the rows whose Id is <paramref name="value"/>.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.OrderRow, TArgs, NarrowerLink<TChain, UniqueIndexEq<long, global::Shop.OrderRow, long, TArgs>, long, global::Shop.OrderRow, TArgs>>, long, global::Shop.OrderRow, TResolverChain, TResult> WithId(long value)
            => builder.UseIndex(CacheOf(in builder).Cache.KeyIndex, value);

        /// <summary>Keeps the rows whose Id is the value <paramref name="selector"/> takes from the arguments of an execution.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.OrderRow, TArgs, NarrowerLink<TChain, UniqueIndexEqArg<long, global::Shop.OrderRow, long, TArgs>, long, global::Shop.OrderRow, TArgs>>, long, global::Shop.OrderRow, TResolverChain, TResult> WithId(Func<TArgs, long> selector)
            => builder.UseIndex(CacheOf(in builder).Cache.KeyIndex, selector);

        /// <summary>Keeps the rows whose Id is one of <paramref name="values"/>; an empty set keeps no row.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.OrderRow, TArgs, NarrowerLink<TChain, UniqueIndexIn<long, global::Shop.OrderRow, long, TArgs>, long, global::Shop.OrderRow, TArgs>>, long, global::Shop.OrderRow, TResolverChain, TResult> WithId(ReadOnlyMemory<long> values)
            => builder.UseIndex(CacheOf(in builder).Cache.KeyIndex, values);

        /// <summary>Keeps the rows whose Id is one of <paramref name="values"/>; an empty array keeps no row.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.OrderRow, TArgs, NarrowerLink<TChain, UniqueIndexIn<long, global::Shop.OrderRow, long, TArgs>, long, global::Shop.OrderRow, TArgs>>, long, global::Shop.OrderRow, TResolverChain, TResult> WithId(long[] values)
            => builder.UseIndex(CacheOf(in builder).Cache.KeyIndex, values);

        /// <summary>Keeps the rows whose Id is one of the values <paramref name="selector"/> takes from the arguments of an execution.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.OrderRow, TArgs, NarrowerLink<TChain, UniqueIndexInArg<long, global::Shop.OrderRow, long, TArgs>, long, global::Shop.OrderRow, TArgs>>, long, global::Shop.OrderRow, TResolverChain, TResult> WithId(Func<TArgs, ReadOnlyMemory<long>> selector)
            => builder.UseIndex(CacheOf(in builder).Cache.KeyIndex, selector);

        /// <summary>Keeps the rows whose Id is one of <paramref name="values"/>, copied now; an empty collection keeps no row.</summary>
        [OverloadResolutionPriority(-2)]
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.OrderRow, TArgs, NarrowerLink<TChain, UniqueIndexIn<long, global::Shop.OrderRow, long, TArgs>, long, global::Shop.OrderRow, TArgs>>, long, global::Shop.OrderRow, TResolverChain, TResult> WithId(IReadOnlyCollection<long> values)
            => builder.UseIndex(CacheOf(in builder).Cache.KeyIndex, values);

        /// <summary>Keeps the rows whose Name is within <paramref name="bounds"/>, <c>bounds =&gt; bounds.Gte(from).Lt(to)</c>.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.OrderRow, TArgs, NarrowerLink<TChain, RangeNarrower<long, global::Shop.OrderRow, string, TBounds, TArgs>, long, global::Shop.OrderRow, TArgs>>, long, global::Shop.OrderRow, TResolverChain, TResult> WithName<TBounds>(Func<RangeQueryBuilder<string>, TBounds> bounds)
            where TBounds : struct, IRangeQueryBuilder<string>
            => builder.UseIndex(CacheOf(in builder).NameIndex, bounds);

        /// <summary>Keeps the rows whose Name is within the bounds <paramref name="bounds"/> makes from the arguments of an execution.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.OrderRow, TArgs, NarrowerLink<TChain, RangeArgNarrower<long, global::Shop.OrderRow, string, TBounds, TArgs>, long, global::Shop.OrderRow, TArgs>>, long, global::Shop.OrderRow, TResolverChain, TResult> WithName<TBounds>(Func<RangeQueryBuilder<string>, TArgs, TBounds> bounds)
            where TBounds : struct, IRangeQueryBuilder<string>
            => builder.UseIndex(CacheOf(in builder).NameIndex, bounds);

        /// <summary>Keeps the rows whose Name is within two bounds taken from the arguments of an execution. A null bound is open; two keep every row.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.OrderRow, TArgs, NarrowerLink<TChain, RangeOptionalRefArgNarrower<long, global::Shop.OrderRow, string, TArgs>, long, global::Shop.OrderRow, TArgs>>, long, global::Shop.OrderRow, TResolverChain, TResult> WithName(Func<TArgs, string?> from, Func<TArgs, string?> to, bool fromInclusive = true, bool toInclusive = true)
            => builder.UseIndex(CacheOf(in builder).NameIndex, from, to, fromInclusive, toInclusive);

        /// <summary>Keeps the rows whose Name is within two bounds. A null bound is open; two keep every row.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.OrderRow, TArgs, NarrowerLink<TChain, RangeOptionalNarrower<long, global::Shop.OrderRow, string, TArgs>, long, global::Shop.OrderRow, TArgs>>, long, global::Shop.OrderRow, TResolverChain, TResult> WithName(string? from, string? to, bool fromInclusive = true, bool toInclusive = true)
            => builder.UseIndex(CacheOf(in builder).NameIndex, from, to, fromInclusive, toInclusive);

        /// <summary>Keeps the rows whose Region is <paramref name="value"/>.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.OrderRow, TArgs, NarrowerLink<TChain, ListIndexEq<long, global::Shop.OrderRow, string, TArgs>, long, global::Shop.OrderRow, TArgs>>, long, global::Shop.OrderRow, TResolverChain, TResult> WithRegion(string value)
            => builder.UseIndex(CacheOf(in builder).RegionIndex, value);

        /// <summary>Keeps the rows whose Region is the value <paramref name="selector"/> takes from the arguments of an execution.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.OrderRow, TArgs, NarrowerLink<TChain, ListIndexEqArg<long, global::Shop.OrderRow, string, TArgs>, long, global::Shop.OrderRow, TArgs>>, long, global::Shop.OrderRow, TResolverChain, TResult> WithRegion(Func<TArgs, string> selector)
            => builder.UseIndex(CacheOf(in builder).RegionIndex, selector);

        /// <summary>Keeps the rows whose Region is one of <paramref name="values"/>; an empty set keeps no row.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.OrderRow, TArgs, NarrowerLink<TChain, ListIndexIn<long, global::Shop.OrderRow, string, TArgs>, long, global::Shop.OrderRow, TArgs>>, long, global::Shop.OrderRow, TResolverChain, TResult> WithRegion(ReadOnlyMemory<string> values)
            => builder.UseIndex(CacheOf(in builder).RegionIndex, values);

        /// <summary>Keeps the rows whose Region is one of <paramref name="values"/>; an empty array keeps no row.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.OrderRow, TArgs, NarrowerLink<TChain, ListIndexIn<long, global::Shop.OrderRow, string, TArgs>, long, global::Shop.OrderRow, TArgs>>, long, global::Shop.OrderRow, TResolverChain, TResult> WithRegion(string[] values)
            => builder.UseIndex(CacheOf(in builder).RegionIndex, values);

        /// <summary>Keeps the rows whose Region is one of the values <paramref name="selector"/> takes from the arguments of an execution.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.OrderRow, TArgs, NarrowerLink<TChain, ListIndexInArg<long, global::Shop.OrderRow, string, TArgs>, long, global::Shop.OrderRow, TArgs>>, long, global::Shop.OrderRow, TResolverChain, TResult> WithRegion(Func<TArgs, ReadOnlyMemory<string>> selector)
            => builder.UseIndex(CacheOf(in builder).RegionIndex, selector);

        /// <summary>Keeps the rows whose Region is one of <paramref name="values"/>, copied now; an empty collection keeps every row.</summary>
        [OverloadResolutionPriority(-2)]
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.OrderRow, TArgs, NarrowerLink<TChain, ListIndexIn<long, global::Shop.OrderRow, string, TArgs>, long, global::Shop.OrderRow, TArgs>>, long, global::Shop.OrderRow, TResolverChain, TResult> WithRegion(IReadOnlyCollection<string> values)
            => builder.UseIndex(CacheOf(in builder).RegionIndex, values);
    }

    [MethodImpl(MethodImplOptions.AggressiveInlining)]
    private static OrderRowCache CacheOf<TDiscriminator, TExecutor, TResolverChain, TResult>(
        in CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.OrderRow, TResolverChain, TResult> builder)
        where TDiscriminator : struct, global::Prague.Core.TypeSystem.ICacheCarrier<OrderRowCache>
        where TExecutor : struct, ICandidatesExecutor<long, global::Shop.OrderRow>
        where TResolverChain : struct, IResolvers
        => CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.OrderRow, TResolverChain, TResult>
            .GetDiscriminator(ref Unsafe.AsRef(in builder)).Cache;
}

/// <summary>The filters of a OrderRowCache query over the indexes the executable registers.</summary>
public static class OrderRowCacheDerivedQueryExtensions
{
    extension<TDiscriminator, TExecutor, TResolverChain, TResult>(
        in CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.OrderRow, TResolverChain, TResult> builder)
        where TDiscriminator : struct, global::Prague.Core.TypeSystem.IIndexNarrower, global::Prague.Core.TypeSystem.ICacheCarrier<OrderRowCache>
        where TExecutor : struct, ICandidatesExecutor<long, global::Shop.OrderRow>, ICandidatesFilterer<long, global::Shop.OrderRow>
        where TResolverChain : struct, IResolvers
    {
        /// <summary>Keeps the rows whose StampedAt is <paramref name="value"/>; null keeps every row.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.OrderRow, TResolverChain, TResult> WithStampedAt(long? value)
            => value is { } some ? Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder).StampedAtDerivedIndex, some) : builder;

        /// <summary>Keeps the rows whose StampedAt is one of <paramref name="values"/>; none keeps every row.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.OrderRow, TResolverChain, TResult> WithStampedAt(ReadOnlySpan<long> values)
            => values.Length > 0 ? Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder).StampedAtDerivedIndex, values) : builder;

        /// <summary>Keeps the rows whose StampedAt is one of <paramref name="values"/>; null or none keeps every row.</summary>
        [OverloadResolutionPriority(-1)]
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.OrderRow, TResolverChain, TResult> WithStampedAt(List<long>? values)
            => values?.Count > 0 ? Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder).StampedAtDerivedIndex, global::System.Runtime.InteropServices.CollectionsMarshal.AsSpan(values)) : builder;

        /// <summary>Keeps the rows whose StampedAt is one of <paramref name="values"/>, read once, now; null or none keeps every row.</summary>
        [OverloadResolutionPriority(-2)]
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.OrderRow, TResolverChain, TResult> WithStampedAt(IReadOnlyCollection<long>? values)
            => values?.Count > 0 ? Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder).StampedAtDerivedIndex, values) : builder;

        /// <summary>Keeps the rows whose StampedAt is within <paramref name="bounds"/>, <c>bounds =&gt; bounds.Gte(from).Lt(to)</c>.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.OrderRow, TResolverChain, TResult> WithStampedAt<TBounds>(Func<RangeQueryBuilder<long>, TBounds> bounds)
            where TBounds : struct, IRangeQueryBuilder<long>
        {
            var index = CacheOf(in builder).StampedAtDerivedRangeIndexFor(bounds);
            return index.Window is { } window ? Unsafe.AsRef(in builder).UseIndex(window) : Unsafe.AsRef(in builder).UseIndex(index.Range!, bounds);
        }

        /// <summary>Keeps the rows whose StampedAt is within the bounds <paramref name="bounds"/> makes from <paramref name="args"/>.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.OrderRow, TResolverChain, TResult> WithStampedAt<TBounds, TArgs>(Func<RangeQueryBuilder<long>, TArgs, TBounds> bounds, TArgs args)
            where TBounds : struct, IRangeQueryBuilder<long>
            => Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder).StampedAtDerivedRangeIndex, bounds, args);

        /// <summary>Keeps the rows whose StampedAt is not <paramref name="value"/>, which must be a constant.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.OrderRow, TResolverChain, TResult> WithoutStampedAt(long value)
            => Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder).StampedAtDerivedNotEqualIndexFor(value));
    }

    [MethodImpl(MethodImplOptions.AggressiveInlining)]
    private static OrderRowCache CacheOf<TDiscriminator, TExecutor, TResolverChain, TResult>(
        in CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.OrderRow, TResolverChain, TResult> builder)
        where TDiscriminator : struct, global::Prague.Core.TypeSystem.ICacheCarrier<OrderRowCache>
        where TExecutor : struct, ICandidatesExecutor<long, global::Shop.OrderRow>
        where TResolverChain : struct, IResolvers
        => CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.OrderRow, TResolverChain, TResult>
            .GetDiscriminator(ref Unsafe.AsRef(in builder)).Cache;
}

/// <summary>The filters of a prepared OrderRowCache query over the indexes the executable registers.</summary>
public static class OrderRowCacheDerivedPreparedQueryExtensions
{
    extension<TDiscriminator, TArgs, TChain, TResolverChain, TResult>(
        in CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.OrderRow, TArgs, TChain>, long, global::Shop.OrderRow, TResolverChain, TResult> builder)
        where TDiscriminator : struct, global::Prague.Core.TypeSystem.IIndexNarrower, global::Prague.Core.TypeSystem.ICacheCarrier<OrderRowCache>
        where TChain : struct, INarrowerChain<long, global::Shop.OrderRow, TArgs>
        where TResolverChain : struct, IResolvers
        where TArgs : struct
    {
        /// <summary>Keeps the rows whose StampedAt is <paramref name="value"/>.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.OrderRow, TArgs, NarrowerLink<TChain, ListIndexEq<long, global::Shop.OrderRow, long, TArgs>, long, global::Shop.OrderRow, TArgs>>, long, global::Shop.OrderRow, TResolverChain, TResult> WithStampedAt(long value)
            => builder.UseIndex(CacheOf(in builder).StampedAtDerivedIndex, value);

        /// <summary>Keeps the rows whose StampedAt is the value <paramref name="selector"/> takes from the arguments of an execution.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.OrderRow, TArgs, NarrowerLink<TChain, ListIndexEqArg<long, global::Shop.OrderRow, long, TArgs>, long, global::Shop.OrderRow, TArgs>>, long, global::Shop.OrderRow, TResolverChain, TResult> WithStampedAt(Func<TArgs, long> selector)
            => builder.UseIndex(CacheOf(in builder).StampedAtDerivedIndex, selector);

        /// <summary>Keeps the rows whose StampedAt is one of <paramref name="values"/>; an empty set keeps no row.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.OrderRow, TArgs, NarrowerLink<TChain, ListIndexIn<long, global::Shop.OrderRow, long, TArgs>, long, global::Shop.OrderRow, TArgs>>, long, global::Shop.OrderRow, TResolverChain, TResult> WithStampedAt(ReadOnlyMemory<long> values)
            => builder.UseIndex(CacheOf(in builder).StampedAtDerivedIndex, values);

        /// <summary>Keeps the rows whose StampedAt is one of <paramref name="values"/>; an empty array keeps no row.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.OrderRow, TArgs, NarrowerLink<TChain, ListIndexIn<long, global::Shop.OrderRow, long, TArgs>, long, global::Shop.OrderRow, TArgs>>, long, global::Shop.OrderRow, TResolverChain, TResult> WithStampedAt(long[] values)
            => builder.UseIndex(CacheOf(in builder).StampedAtDerivedIndex, values);

        /// <summary>Keeps the rows whose StampedAt is one of the values <paramref name="selector"/> takes from the arguments of an execution.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.OrderRow, TArgs, NarrowerLink<TChain, ListIndexInArg<long, global::Shop.OrderRow, long, TArgs>, long, global::Shop.OrderRow, TArgs>>, long, global::Shop.OrderRow, TResolverChain, TResult> WithStampedAt(Func<TArgs, ReadOnlyMemory<long>> selector)
            => builder.UseIndex(CacheOf(in builder).StampedAtDerivedIndex, selector);

        /// <summary>Keeps the rows whose StampedAt is one of <paramref name="values"/>, copied now; an empty collection keeps every row.</summary>
        [OverloadResolutionPriority(-2)]
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.OrderRow, TArgs, NarrowerLink<TChain, ListIndexIn<long, global::Shop.OrderRow, long, TArgs>, long, global::Shop.OrderRow, TArgs>>, long, global::Shop.OrderRow, TResolverChain, TResult> WithStampedAt(IReadOnlyCollection<long> values)
            => builder.UseIndex(CacheOf(in builder).StampedAtDerivedIndex, values);

        /// <summary>Keeps the rows whose StampedAt is within <paramref name="bounds"/>, <c>bounds =&gt; bounds.Gte(from).Lt(to)</c>.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.OrderRow, TArgs, NarrowerLink<TChain, DerivedRangeNarrower<long, global::Shop.OrderRow, long, TBounds, TArgs>, long, global::Shop.OrderRow, TArgs>>, long, global::Shop.OrderRow, TResolverChain, TResult> WithStampedAt<TBounds>(Func<RangeQueryBuilder<long>, TBounds> bounds)
            where TBounds : struct, IRangeQueryBuilder<long>
            => builder.UseIndex(CacheOf(in builder).StampedAtDerivedRangeIndexFor(bounds), bounds);

        /// <summary>Keeps the rows whose StampedAt is within the bounds <paramref name="bounds"/> makes from the arguments of an execution.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.OrderRow, TArgs, NarrowerLink<TChain, RangeArgNarrower<long, global::Shop.OrderRow, long, TBounds, TArgs>, long, global::Shop.OrderRow, TArgs>>, long, global::Shop.OrderRow, TResolverChain, TResult> WithStampedAt<TBounds>(Func<RangeQueryBuilder<long>, TArgs, TBounds> bounds)
            where TBounds : struct, IRangeQueryBuilder<long>
            => builder.UseIndex(CacheOf(in builder).StampedAtDerivedRangeIndex, bounds);

        /// <summary>Keeps the rows whose StampedAt is within two bounds taken from the arguments of an execution. A null bound is open; two keep every row.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.OrderRow, TArgs, NarrowerLink<TChain, RangeOptionalArgNarrower<long, global::Shop.OrderRow, long, TArgs>, long, global::Shop.OrderRow, TArgs>>, long, global::Shop.OrderRow, TResolverChain, TResult> WithStampedAt(Func<TArgs, long?> from, Func<TArgs, long?> to, bool fromInclusive = true, bool toInclusive = true)
            => builder.UseIndex(CacheOf(in builder).StampedAtDerivedRangeIndex, from, to, fromInclusive, toInclusive);

        /// <summary>Keeps the rows whose StampedAt is within two bounds. A null bound is open; two keep every row.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.OrderRow, TArgs, NarrowerLink<TChain, RangeOptionalNarrower<long, global::Shop.OrderRow, long, TArgs>, long, global::Shop.OrderRow, TArgs>>, long, global::Shop.OrderRow, TResolverChain, TResult> WithStampedAt(long? from, long? to, bool fromInclusive = true, bool toInclusive = true)
            => builder.UseIndex(CacheOf(in builder).StampedAtDerivedRangeIndex, from, to, fromInclusive, toInclusive);

        /// <summary>Keeps the rows whose StampedAt is not <paramref name="value"/>, which must be a constant.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.OrderRow, TArgs, NarrowerLink<TChain, KeySetNarrower<long, global::Shop.OrderRow, TArgs>, long, global::Shop.OrderRow, TArgs>>, long, global::Shop.OrderRow, TResolverChain, TResult> WithoutStampedAt(long value)
            => builder.UseIndex(CacheOf(in builder).StampedAtDerivedNotEqualIndexFor(value));
    }

    [MethodImpl(MethodImplOptions.AggressiveInlining)]
    private static OrderRowCache CacheOf<TDiscriminator, TExecutor, TResolverChain, TResult>(
        in CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.OrderRow, TResolverChain, TResult> builder)
        where TDiscriminator : struct, global::Prague.Core.TypeSystem.ICacheCarrier<OrderRowCache>
        where TExecutor : struct, ICandidatesExecutor<long, global::Shop.OrderRow>
        where TResolverChain : struct, IResolvers
        => CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.OrderRow, TResolverChain, TResult>
            .GetDiscriminator(ref Unsafe.AsRef(in builder)).Cache;
}
