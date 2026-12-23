#nullable enable

using Prague.Core;
using System;
using System.Collections.Generic;
using System.Diagnostics.CodeAnalysis;
using System.Runtime.CompilerServices;

namespace Shop;

/// <summary>The cache of <see cref="Stock">Stock</see> rows.</summary>
[PragueCache]
public sealed partial class StockCache :
    IDataCache<(int, string), global::Shop.Stock>,
    IDataCache<StockCache, (int, string), global::Shop.Stock>,
    ICacheRegisterable<StockCache>,
    global::Prague.Kafka.IKafkaCache,
    global::Prague.Kafka.IKafkaConfigurable<StockCache>,
    global::Prague.Kafka.IKafkaProducerConfigurable<StockCache>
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

    /// <summary>The index WithShop and WithoutShop use, which the executable registers.</summary>
    [global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)]
    public CacheKeyValueListIndex<(int, string), global::Shop.Stock, int> ShopDerivedIndex
        => field ??= Cache.GetDerivedIndex<CacheKeyValueListIndex<(int, string), global::Shop.Stock, int>>("Shop", DerivedIndexUse.Equality, "StockCache");

    /// <summary>The index WithShop and WithoutShop use, which the executable registers.</summary>
    [global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)]
    public CacheRangeIndex<(int, string), global::Shop.Stock, int> ShopDerivedRangeIndex
        => field ??= Cache.GetDerivedIndex<CacheRangeIndex<(int, string), global::Shop.Stock, int>>("Shop", DerivedIndexUse.Range, "StockCache");

    /// <summary>The index WithShop uses for the bounds <paramref name="bounds"/> gives.</summary>
    [global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)]
    public DerivedRangeIndex<(int, string), global::Shop.Stock, int> ShopDerivedRangeIndexFor<TBounds>(Func<RangeQueryBuilder<int>, TBounds> bounds)
        where TBounds : struct, IRangeQueryBuilder<int>
        => Cache.FindDerivedWindow("Shop", bounds) is { } window
            ? new(window, Cache.HasDerivedIndex("Shop", DerivedIndexUse.Range) ? ShopDerivedRangeIndex : null)
            : new(null, ShopDerivedRangeIndex);

    /// <summary>The index WithoutShop uses for <paramref name="value"/>.</summary>
    [global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)]
    public CacheKeySetIndex<(int, string), global::Shop.Stock> ShopDerivedNotEqualIndexFor(int value)
        => Cache.GetDerivedNotEqual("Shop", value, "StockCache");

    /// <summary>The index WithSku and WithoutSku use, which the executable registers.</summary>
    [global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)]
    public CacheKeyValueListIndex<(int, string), global::Shop.Stock, string> SkuDerivedIndex
        => field ??= Cache.GetDerivedIndex<CacheKeyValueListIndex<(int, string), global::Shop.Stock, string>>("Sku", DerivedIndexUse.Equality, "StockCache");

    /// <summary>The index WithSku and WithoutSku use, which the executable registers.</summary>
    [global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)]
    public CacheRangeIndex<(int, string), global::Shop.Stock, string> SkuDerivedRangeIndex
        => field ??= Cache.GetDerivedIndex<CacheRangeIndex<(int, string), global::Shop.Stock, string>>("Sku", DerivedIndexUse.Range, "StockCache");

    /// <summary>The index WithSku uses for the bounds <paramref name="bounds"/> gives.</summary>
    [global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)]
    public DerivedRangeIndex<(int, string), global::Shop.Stock, string> SkuDerivedRangeIndexFor<TBounds>(Func<RangeQueryBuilder<string>, TBounds> bounds)
        where TBounds : struct, IRangeQueryBuilder<string>
        => Cache.FindDerivedWindow("Sku", bounds) is { } window
            ? new(window, Cache.HasDerivedIndex("Sku", DerivedIndexUse.Range) ? SkuDerivedRangeIndex : null)
            : new(null, SkuDerivedRangeIndex);

    /// <summary>The index WithoutSku uses for <paramref name="value"/>.</summary>
    [global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)]
    public CacheKeySetIndex<(int, string), global::Shop.Stock> SkuDerivedNotEqualIndexFor(string value)
        => Cache.GetDerivedNotEqual("Sku", value, "StockCache");

    /// <summary>The index WithLeft and WithoutLeft use, which the executable registers.</summary>
    [global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)]
    public CacheKeyValueListIndex<(int, string), global::Shop.Stock, int> LeftDerivedIndex
        => field ??= Cache.GetDerivedIndex<CacheKeyValueListIndex<(int, string), global::Shop.Stock, int>>("Left", DerivedIndexUse.Equality, "StockCache");

    /// <summary>The index WithLeft and WithoutLeft use, which the executable registers.</summary>
    [global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)]
    public CacheRangeIndex<(int, string), global::Shop.Stock, int> LeftDerivedRangeIndex
        => field ??= Cache.GetDerivedIndex<CacheRangeIndex<(int, string), global::Shop.Stock, int>>("Left", DerivedIndexUse.Range, "StockCache");

    /// <summary>The index WithLeft uses for the bounds <paramref name="bounds"/> gives.</summary>
    [global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)]
    public DerivedRangeIndex<(int, string), global::Shop.Stock, int> LeftDerivedRangeIndexFor<TBounds>(Func<RangeQueryBuilder<int>, TBounds> bounds)
        where TBounds : struct, IRangeQueryBuilder<int>
        => Cache.FindDerivedWindow("Left", bounds) is { } window
            ? new(window, Cache.HasDerivedIndex("Left", DerivedIndexUse.Range) ? LeftDerivedRangeIndex : null)
            : new(null, LeftDerivedRangeIndex);

    /// <summary>The index WithoutLeft uses for <paramref name="value"/>.</summary>
    [global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)]
    public CacheKeySetIndex<(int, string), global::Shop.Stock> LeftDerivedNotEqualIndexFor(int value)
        => Cache.GetDerivedNotEqual("Left", value, "StockCache");

    /// <summary>Stores a row under its key, as of now.</summary>
    public void AddOrUpdate(global::Shop.Stock document)
        => Cache.AddOrUpdate(document.Key, Taken(document), Now());

    /// <summary>Stores a row under its key, as of <paramref name="timestamp"/> in Unix milliseconds.</summary>
    public void AddOrUpdate(global::Shop.Stock document, long timestamp)
        => Cache.AddOrUpdate(document.Key, Taken(document), timestamp);

    /// <summary>
    /// Stores a row under its key, as of now, and gives the row it replaced. Returns false, and stores nothing, when
    /// the cache holds an equal row.
    /// </summary>
    public bool AddOrUpdate(global::Shop.Stock document, out global::Shop.Stock? oldDocument)
        => Cache.AddOrUpdate(document.Key, Taken(document), Now(), out oldDocument);

    /// <summary>
    /// Stores a row under its key, as of <paramref name="timestamp"/> in Unix milliseconds, and gives the row it
    /// replaced. Returns false, and stores nothing, when the cache holds an equal row.
    /// </summary>
    public bool AddOrUpdate(global::Shop.Stock document, long timestamp, out global::Shop.Stock? oldDocument)
        => Cache.AddOrUpdate(document.Key, Taken(document), timestamp, out oldDocument);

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

    /// <summary>
    /// Stores a row under its key, as of now. If the cache holds no equal row, <paramref name="onWrite"/> gets the row
    /// about to be stored, to edit it, and the row it replaces, or null for a new key. It runs at most once, under the
    /// store's lock: it must not use the cache, and a new key or an exception stores nothing. Returns whether the row was
    /// stored.
    /// </summary>
    /// <exception cref="global::System.InvalidOperationException"><paramref name="onWrite"/> changed the key.</exception>
    public bool AddOrUpdate(global::Shop.StockUpdate document, Action<global::Shop.StockUpdate, global::Shop.Stock?> onWrite)
        => AddOrUpdate(document, Now(), onWrite, out _);

    /// <summary>
    /// Stores a row as of <paramref name="timestamp"/> in Unix milliseconds, and gives the row it replaced. <paramref
    /// name="onWrite"/> edits it first, as in the overload without a timestamp.
    /// </summary>
    /// <exception cref="global::System.InvalidOperationException"><paramref name="onWrite"/> changed the key.</exception>
    public bool AddOrUpdate(global::Shop.StockUpdate document, long timestamp, Action<global::Shop.StockUpdate, global::Shop.Stock?> onWrite, out global::Shop.Stock? oldDocument)
    {
        ArgumentNullException.ThrowIfNull(onWrite);
        return AddOrUpdate(document, timestamp, onWrite, static (next, current, call) => call(next, current), out oldDocument);
    }

    /// <summary>
    /// Stores a row as of now. <paramref name="onWrite"/> edits it first, as in the overload without <paramref
    /// name="state"/>, which it is given so that it need not capture anything.
    /// </summary>
    /// <exception cref="global::System.InvalidOperationException"><paramref name="onWrite"/> changed the key.</exception>
    public bool AddOrUpdate<TState>(global::Shop.StockUpdate document, TState state, Action<global::Shop.StockUpdate, global::Shop.Stock?, TState> onWrite)
        => AddOrUpdate(document, Now(), state, onWrite, out _);

    /// <summary>
    /// Stores a row as of <paramref name="timestamp"/> in Unix milliseconds, and gives the row it replaced. <paramref
    /// name="onWrite"/> edits it first, as in the overload without <paramref name="state"/>.
    /// </summary>
    /// <exception cref="global::System.InvalidOperationException"><paramref name="onWrite"/> changed the key.</exception>
    public bool AddOrUpdate<TState>(global::Shop.StockUpdate document, long timestamp, TState state, Action<global::Shop.StockUpdate, global::Shop.Stock?, TState> onWrite, out global::Shop.Stock? oldDocument)
    {
        ArgumentNullException.ThrowIfNull(onWrite);
        var key = document.Key;
        return Cache.AddOrUpdate(key, Taken(document), timestamp, (key, onWrite, state), static (next, current, call) =>
        {
            // The store hands back the object it was given.
            var update = Unsafe.As<global::Shop.StockUpdate>(next);
            call.onWrite(update, current, call.state);
            update.__TakeEdits();
            if (!EqualityComparer<(int, string)>.Default.Equals(update.Key, call.key))
                throw new InvalidOperationException("The onWrite callback changed the key of the Stock it was given. Nothing was stored.");
        }, out oldDocument);
    }

    private static global::Shop.Stock Taken(global::Shop.Stock document)
    {
        document.__TakeEdits();
        return document;
    }

    private string? _topic;
    private int _partitionCount;

    /// <summary>The topic the rows are read from: the one its registration resolved, else <see cref="TopicNameTemplate"/>.</summary>
    public string Topic => _topic ?? TopicNameTemplate;

    /// <summary>How many partitions the topic has, read when the consumer starts. 0 until then, or when it is not known.</summary>
    public int PartitionCount => _partitionCount;

    static void global::Prague.Kafka.IKafkaConfigurable<StockCache>.ConfigureTopic(StockCache cache, string topicName)
        => cache._topic = topicName;

    static void global::Prague.Kafka.IKafkaConfigurable<StockCache>.ConfigurePartitionCount(StockCache cache, int partitionCount)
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
            global::Shop.Stock.Derich(row, headers);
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
                Key = global::Prague.Kafka.Generated.CacheSerde<(int, string)>.Serialize(row.Key),
                Value = global::Prague.Kafka.Generated.CacheSerde<global::Shop.Stock>.Serialize(row),
                Headers = written,
            });
        }
        var bytes = global::MessagePack.MessagePackSerializer.Serialize(records, global::Prague.Kafka.PragueMessagePack.Options);
        if (global::System.IO.Path.GetDirectoryName(path) is { Length: > 0 } directory)
            global::System.IO.Directory.CreateDirectory(directory);
        global::System.IO.File.WriteAllBytes(path, bytes);
    }

    private global::Prague.Kafka.IO.KafkaCacheProducer? _producer;

    static void global::Prague.Kafka.IKafkaProducerConfigurable<StockCache>.ConfigureProducer(StockCache cache, global::Prague.Kafka.IO.KafkaCacheProducer producer)
        => cache._producer = producer;

    /// <summary>
    /// Stores a row as of now, and produces it when the cache did not hold an equal one. A row that replaces another
    /// goes to that one's partition, and the producer chooses a new key's.
    /// </summary>
    public void AddOrUpdateAndProduce(global::Shop.Stock document)
        => AddOrUpdateAndProduce(PersistenceInfo.UnknownPartition, document, false);

    /// <summary>
    /// Stores a row as of now, and produces it. Unless <paramref name="force"/> is true, a row the cache holds an equal
    /// of is not produced.
    /// </summary>
    public void AddOrUpdateAndProduce(global::Shop.Stock document, bool force)
        => AddOrUpdateAndProduce(PersistenceInfo.UnknownPartition, document, force);

    /// <summary>
    /// Stores a row as of now, and produces it to <paramref name="partition"/> when the cache did not hold an equal one.
    /// </summary>
    /// <exception cref="global::System.ArgumentOutOfRangeException">The topic has no such partition.</exception>
    /// <exception cref="global::System.InvalidOperationException">The key is stored on another partition.</exception>
    public void AddOrUpdateAndProduce(int partition, global::Shop.Stock document)
        => AddOrUpdateAndProduce(partition, document, false);

    /// <summary>
    /// Stores a row as of now, and produces it to <paramref name="partition"/>. Unless <paramref name="force"/> is true,
    /// a row the cache holds an equal of is not produced.
    /// </summary>
    /// <exception cref="global::System.ArgumentOutOfRangeException">The topic has no such partition.</exception>
    /// <exception cref="global::System.InvalidOperationException">The key is stored on another partition.</exception>
    public void AddOrUpdateAndProduce(int partition, global::Shop.Stock document, bool force)
    {
        var key = document.Key;
        partition = Route(key, partition, document);
        if (Cache.AddOrUpdate(key, Taken(document)) || force)
            Producer.Produce(Topic, partition, key, document);
    }

    /// <summary>
    /// Stores a row as of now, and produces it when the cache did not hold an equal one. <paramref name="onWrite"/> edits
    /// it first, as in AddOrUpdate, and the message carries the edit.
    /// </summary>
    /// <exception cref="global::System.InvalidOperationException"><paramref name="onWrite"/> changed the key.</exception>
    public void AddOrUpdateAndProduce(global::Shop.StockUpdate document, Action<global::Shop.StockUpdate, global::Shop.Stock?> onWrite)
        => AddOrUpdateAndProduce(PersistenceInfo.UnknownPartition, document, onWrite);

    /// <summary>
    /// Stores a row as of now, and produces it to <paramref name="partition"/> when the cache did not hold an equal one.
    /// <paramref name="onWrite"/> edits it first, as in AddOrUpdate, and the message carries the edit.
    /// </summary>
    /// <exception cref="global::System.ArgumentOutOfRangeException">The topic has no such partition.</exception>
    /// <exception cref="global::System.InvalidOperationException">The key is stored on another partition, or <paramref name="onWrite"/> changed it.</exception>
    public void AddOrUpdateAndProduce(int partition, global::Shop.StockUpdate document, Action<global::Shop.StockUpdate, global::Shop.Stock?> onWrite)
    {
        var key = document.Key;
        partition = Route(key, partition, document);
        if (AddOrUpdate(document, onWrite))
            Producer.Produce(Topic, partition, key, (global::Shop.Stock)document);
    }

    /// <summary>
    /// Stores a row as of now, and produces it when the cache did not hold an equal one. <paramref name="onWrite"/> edits
    /// it first, given <paramref name="state"/> so that it need not capture anything.
    /// </summary>
    /// <exception cref="global::System.InvalidOperationException"><paramref name="onWrite"/> changed the key.</exception>
    public void AddOrUpdateAndProduce<TState>(global::Shop.StockUpdate document, TState state, Action<global::Shop.StockUpdate, global::Shop.Stock?, TState> onWrite)
        => AddOrUpdateAndProduce(PersistenceInfo.UnknownPartition, document, state, onWrite);

    /// <summary>
    /// Stores a row as of now, and produces it to <paramref name="partition"/> when the cache did not hold an equal one.
    /// <paramref name="onWrite"/> edits it first, given <paramref name="state"/> so that it need not capture anything.
    /// </summary>
    /// <exception cref="global::System.ArgumentOutOfRangeException">The topic has no such partition.</exception>
    /// <exception cref="global::System.InvalidOperationException">The key is stored on another partition, or <paramref name="onWrite"/> changed it.</exception>
    public void AddOrUpdateAndProduce<TState>(int partition, global::Shop.StockUpdate document, TState state, Action<global::Shop.StockUpdate, global::Shop.Stock?, TState> onWrite)
    {
        var key = document.Key;
        partition = Route(key, partition, document);
        if (AddOrUpdate(document, state, onWrite))
            Producer.Produce(Topic, partition, key, (global::Shop.Stock)document);
    }

    /// <summary>
    /// Removes the row under <paramref name="key"/> and produces its deletion, which is produced even when the cache
    /// holds no such row. Returns whether it held one.
    /// </summary>
    public bool RemoveAndProduce((int, string) key) => RemoveAndProduce(PersistenceInfo.UnknownPartition, key);

    /// <summary>
    /// Removes the row under <paramref name="key"/> and produces its deletion to <paramref name="partition"/>, even when
    /// the cache holds no such row. Returns whether it held one.
    /// </summary>
    /// <exception cref="global::System.ArgumentOutOfRangeException">The topic has no such partition.</exception>
    /// <exception cref="global::System.InvalidOperationException">The key is stored on another partition.</exception>
    public bool RemoveAndProduce(int partition, (int, string) key)
    {
        partition = PartitionOf(key, partition);
        var removed = Cache.Remove(key, out _);
        Producer.Delete(Topic, partition, key);
        return removed;
    }

    /// <summary>
    /// Produces a row and leaves this cache as it is. The consumer drops what its own process produced, so the cache
    /// does not get the row from the topic either.
    /// </summary>
    public void Produce(global::Shop.Stock document) => Produce(PersistenceInfo.UnknownPartition, document);

    /// <summary>Produces a row to <paramref name="partition"/>, which is not checked, and leaves this cache as it is.</summary>
    public void Produce(int partition, global::Shop.Stock document) => Producer.Produce(Topic, partition, document.Key, Taken(document));

    /// <summary>
    /// Produces the deletion of <paramref name="key"/> and leaves this cache as it is. The consumer drops what its own
    /// process produced, so the cache keeps the row.
    /// </summary>
    public void ProduceDelete((int, string) key) => ProduceDelete(PersistenceInfo.UnknownPartition, key);

    /// <summary>
    /// Produces the deletion of <paramref name="key"/> to <paramref name="partition"/>, which is not checked, and leaves
    /// this cache as it is.
    /// </summary>
    public void ProduceDelete(int partition, (int, string) key) => Producer.Delete(Topic, partition, key);

    /// <summary>
    /// Produces every row the cache holds, and returns how many. It is for repairing a topic: it locks the whole store
    /// while it copies the rows, and does not wait for their delivery.
    /// </summary>
    public int ForceProduceAll()
    {
        var producer = Producer;
        using var rows = Cache.Query().ExecutePooled();
        for (var i = 0; i < rows.Count; i++)
            producer.Produce(Topic, rows[i].__PragueMetadata__.Partition, rows[i].Key, rows[i]);
        return rows.Count;
    }

    private global::Prague.Kafka.IO.KafkaCacheProducer Producer
        => _producer ?? throw new global::System.InvalidOperationException("StockCache has no producer: it is not registered as a cache that Kafka feeds.");

    // The row remembers its partition, so that the next write of its key finds it.
    private int Route((int, string) key, int partition, global::Shop.Stock document)
    {
        partition = PartitionOf(key, partition);
        var origin = document.__PragueMetadata__;
        ((IPragueMetadataSettable)document).SetPragueMetadata(origin.Timestamp, origin.Offset, partition);
        return partition;
    }

    private int PartitionOf((int, string) key, int requested)
    {
        var stored = Cache.TryGet(key, out var resident) ? resident.__PragueMetadata__.Partition : PersistenceInfo.UnknownPartition;
        return global::Prague.Kafka.Generated.PartitionRouting.Resolve(requested, stored, _partitionCount, Topic);
    }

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

/// <summary>The filters of a StockCache query, over its key and its own indexes, and its joins.</summary>
public static class StockCacheQueryExtensions
{
    extension<TDiscriminator, TExecutor, TResolverChain, TResult>(
        in CacheQueryBuilderCombined<TDiscriminator, TExecutor, (int, string), global::Shop.Stock, TResolverChain, TResult> builder)
        where TDiscriminator : struct, global::Prague.Core.TypeSystem.IIndexNarrower, global::Prague.Core.TypeSystem.ICacheCarrier<StockCache>
        where TExecutor : struct, ICandidatesExecutor<(int, string), global::Shop.Stock>, ICandidatesFilterer<(int, string), global::Shop.Stock>
        where TResolverChain : struct, IResolvers
    {
        /// <summary>Keeps the rows whose Key is <paramref name="value"/>; null keeps every row.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, (int, string), global::Shop.Stock, TResolverChain, TResult> WithKey((int, string)? value)
            => value is { } some ? Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder).Cache.KeyIndex, some) : builder;

        /// <summary>Keeps the rows whose Key is one of <paramref name="values"/>; none keeps every row.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, (int, string), global::Shop.Stock, TResolverChain, TResult> WithKey(ReadOnlySpan<(int, string)> values)
            => values.Length > 0 ? Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder).Cache.KeyIndex, values) : builder;

        /// <summary>Keeps the rows whose Key is one of <paramref name="values"/>; null or none keeps every row.</summary>
        [OverloadResolutionPriority(-1)]
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, (int, string), global::Shop.Stock, TResolverChain, TResult> WithKey(List<(int, string)>? values)
            => values?.Count > 0 ? Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder).Cache.KeyIndex, global::System.Runtime.InteropServices.CollectionsMarshal.AsSpan(values)) : builder;

        /// <summary>Keeps the rows whose Key is one of <paramref name="values"/>, read once, now; null or none keeps every row.</summary>
        [OverloadResolutionPriority(-2)]
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, (int, string), global::Shop.Stock, TResolverChain, TResult> WithKey(IReadOnlyCollection<(int, string)>? values)
            => values?.Count > 0 ? Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder).Cache.KeyIndex, values) : builder;
    }

    [MethodImpl(MethodImplOptions.AggressiveInlining)]
    private static StockCache CacheOf<TDiscriminator, TExecutor, TResolverChain, TResult>(
        in CacheQueryBuilderCombined<TDiscriminator, TExecutor, (int, string), global::Shop.Stock, TResolverChain, TResult> builder)
        where TDiscriminator : struct, global::Prague.Core.TypeSystem.ICacheCarrier<StockCache>
        where TExecutor : struct, ICandidatesExecutor<(int, string), global::Shop.Stock>
        where TResolverChain : struct, IResolvers
        => CacheQueryBuilderCombined<TDiscriminator, TExecutor, (int, string), global::Shop.Stock, TResolverChain, TResult>
            .GetDiscriminator(ref Unsafe.AsRef(in builder)).Cache;
}

/// <summary>The filters of a prepared StockCache query, over its key and its own indexes.</summary>
public static class StockCachePreparedQueryExtensions
{
    extension<TDiscriminator, TArgs, TChain, TResolverChain, TResult>(
        in CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<(int, string), global::Shop.Stock, TArgs, TChain>, (int, string), global::Shop.Stock, TResolverChain, TResult> builder)
        where TDiscriminator : struct, global::Prague.Core.TypeSystem.IIndexNarrower, global::Prague.Core.TypeSystem.ICacheCarrier<StockCache>
        where TChain : struct, INarrowerChain<(int, string), global::Shop.Stock, TArgs>
        where TResolverChain : struct, IResolvers
        where TArgs : struct
    {
        /// <summary>Keeps the rows whose Key is <paramref name="value"/>.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<(int, string), global::Shop.Stock, TArgs, NarrowerLink<TChain, UniqueIndexEq<(int, string), global::Shop.Stock, (int, string), TArgs>, (int, string), global::Shop.Stock, TArgs>>, (int, string), global::Shop.Stock, TResolverChain, TResult> WithKey((int, string) value)
            => builder.UseIndex(CacheOf(in builder).Cache.KeyIndex, value);

        /// <summary>Keeps the rows whose Key is the value <paramref name="selector"/> takes from the arguments of an execution.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<(int, string), global::Shop.Stock, TArgs, NarrowerLink<TChain, UniqueIndexEqArg<(int, string), global::Shop.Stock, (int, string), TArgs>, (int, string), global::Shop.Stock, TArgs>>, (int, string), global::Shop.Stock, TResolverChain, TResult> WithKey(Func<TArgs, (int, string)> selector)
            => builder.UseIndex(CacheOf(in builder).Cache.KeyIndex, selector);

        /// <summary>Keeps the rows whose Key is one of <paramref name="values"/>; an empty set keeps no row.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<(int, string), global::Shop.Stock, TArgs, NarrowerLink<TChain, UniqueIndexIn<(int, string), global::Shop.Stock, (int, string), TArgs>, (int, string), global::Shop.Stock, TArgs>>, (int, string), global::Shop.Stock, TResolverChain, TResult> WithKey(ReadOnlyMemory<(int, string)> values)
            => builder.UseIndex(CacheOf(in builder).Cache.KeyIndex, values);

        /// <summary>Keeps the rows whose Key is one of <paramref name="values"/>; an empty array keeps no row.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<(int, string), global::Shop.Stock, TArgs, NarrowerLink<TChain, UniqueIndexIn<(int, string), global::Shop.Stock, (int, string), TArgs>, (int, string), global::Shop.Stock, TArgs>>, (int, string), global::Shop.Stock, TResolverChain, TResult> WithKey((int, string)[] values)
            => builder.UseIndex(CacheOf(in builder).Cache.KeyIndex, values);

        /// <summary>Keeps the rows whose Key is one of the values <paramref name="selector"/> takes from the arguments of an execution.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<(int, string), global::Shop.Stock, TArgs, NarrowerLink<TChain, UniqueIndexInArg<(int, string), global::Shop.Stock, (int, string), TArgs>, (int, string), global::Shop.Stock, TArgs>>, (int, string), global::Shop.Stock, TResolverChain, TResult> WithKey(Func<TArgs, ReadOnlyMemory<(int, string)>> selector)
            => builder.UseIndex(CacheOf(in builder).Cache.KeyIndex, selector);

        /// <summary>Keeps the rows whose Key is one of <paramref name="values"/>, copied now; an empty collection keeps no row.</summary>
        [OverloadResolutionPriority(-2)]
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<(int, string), global::Shop.Stock, TArgs, NarrowerLink<TChain, UniqueIndexIn<(int, string), global::Shop.Stock, (int, string), TArgs>, (int, string), global::Shop.Stock, TArgs>>, (int, string), global::Shop.Stock, TResolverChain, TResult> WithKey(IReadOnlyCollection<(int, string)> values)
            => builder.UseIndex(CacheOf(in builder).Cache.KeyIndex, values);
    }

    [MethodImpl(MethodImplOptions.AggressiveInlining)]
    private static StockCache CacheOf<TDiscriminator, TExecutor, TResolverChain, TResult>(
        in CacheQueryBuilderCombined<TDiscriminator, TExecutor, (int, string), global::Shop.Stock, TResolverChain, TResult> builder)
        where TDiscriminator : struct, global::Prague.Core.TypeSystem.ICacheCarrier<StockCache>
        where TExecutor : struct, ICandidatesExecutor<(int, string), global::Shop.Stock>
        where TResolverChain : struct, IResolvers
        => CacheQueryBuilderCombined<TDiscriminator, TExecutor, (int, string), global::Shop.Stock, TResolverChain, TResult>
            .GetDiscriminator(ref Unsafe.AsRef(in builder)).Cache;
}

/// <summary>The filters of a StockCache query over the indexes the executable registers.</summary>
public static class StockCacheDerivedQueryExtensions
{
    extension<TDiscriminator, TExecutor, TResolverChain, TResult>(
        in CacheQueryBuilderCombined<TDiscriminator, TExecutor, (int, string), global::Shop.Stock, TResolverChain, TResult> builder)
        where TDiscriminator : struct, global::Prague.Core.TypeSystem.IIndexNarrower, global::Prague.Core.TypeSystem.ICacheCarrier<StockCache>
        where TExecutor : struct, ICandidatesExecutor<(int, string), global::Shop.Stock>, ICandidatesFilterer<(int, string), global::Shop.Stock>
        where TResolverChain : struct, IResolvers
    {
        /// <summary>Keeps the rows whose Shop is <paramref name="value"/>; null keeps every row.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, (int, string), global::Shop.Stock, TResolverChain, TResult> WithShop(int? value)
            => value is { } some ? Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder).ShopDerivedIndex, some) : builder;

        /// <summary>Keeps the rows whose Shop is one of <paramref name="values"/>; none keeps every row.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, (int, string), global::Shop.Stock, TResolverChain, TResult> WithShop(ReadOnlySpan<int> values)
            => values.Length > 0 ? Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder).ShopDerivedIndex, values) : builder;

        /// <summary>Keeps the rows whose Shop is one of <paramref name="values"/>; null or none keeps every row.</summary>
        [OverloadResolutionPriority(-1)]
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, (int, string), global::Shop.Stock, TResolverChain, TResult> WithShop(List<int>? values)
            => values?.Count > 0 ? Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder).ShopDerivedIndex, global::System.Runtime.InteropServices.CollectionsMarshal.AsSpan(values)) : builder;

        /// <summary>Keeps the rows whose Shop is one of <paramref name="values"/>, read once, now; null or none keeps every row.</summary>
        [OverloadResolutionPriority(-2)]
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, (int, string), global::Shop.Stock, TResolverChain, TResult> WithShop(IReadOnlyCollection<int>? values)
            => values?.Count > 0 ? Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder).ShopDerivedIndex, values) : builder;

        /// <summary>Keeps the rows whose Shop is within <paramref name="bounds"/>, <c>bounds =&gt; bounds.Gte(from).Lt(to)</c>.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, (int, string), global::Shop.Stock, TResolverChain, TResult> WithShop<TBounds>(Func<RangeQueryBuilder<int>, TBounds> bounds)
            where TBounds : struct, IRangeQueryBuilder<int>
        {
            var index = CacheOf(in builder).ShopDerivedRangeIndexFor(bounds);
            return index.Window is { } window ? Unsafe.AsRef(in builder).UseIndex(window) : Unsafe.AsRef(in builder).UseIndex(index.Range!, bounds);
        }

        /// <summary>Keeps the rows whose Shop is within the bounds <paramref name="bounds"/> makes from <paramref name="args"/>.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, (int, string), global::Shop.Stock, TResolverChain, TResult> WithShop<TBounds, TArgs>(Func<RangeQueryBuilder<int>, TArgs, TBounds> bounds, TArgs args)
            where TBounds : struct, IRangeQueryBuilder<int>
            => Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder).ShopDerivedRangeIndex, bounds, args);

        /// <summary>Keeps the rows whose Shop is not <paramref name="value"/>, which must be a constant.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, (int, string), global::Shop.Stock, TResolverChain, TResult> WithoutShop(int value)
            => Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder).ShopDerivedNotEqualIndexFor(value));

        /// <summary>Keeps the rows whose Sku is <paramref name="value"/>; null keeps every row.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, (int, string), global::Shop.Stock, TResolverChain, TResult> WithSku(string? value)
            => value is { } some ? Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder).SkuDerivedIndex, some) : builder;

        /// <summary>Keeps the rows whose Sku is one of <paramref name="values"/>; none keeps every row.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, (int, string), global::Shop.Stock, TResolverChain, TResult> WithSku(ReadOnlySpan<string> values)
            => values.Length > 0 ? Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder).SkuDerivedIndex, values) : builder;

        /// <summary>Keeps the rows whose Sku is one of <paramref name="values"/>; null or none keeps every row.</summary>
        [OverloadResolutionPriority(-1)]
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, (int, string), global::Shop.Stock, TResolverChain, TResult> WithSku(List<string>? values)
            => values?.Count > 0 ? Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder).SkuDerivedIndex, global::System.Runtime.InteropServices.CollectionsMarshal.AsSpan(values)) : builder;

        /// <summary>Keeps the rows whose Sku is one of <paramref name="values"/>, read once, now; null or none keeps every row.</summary>
        [OverloadResolutionPriority(-2)]
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, (int, string), global::Shop.Stock, TResolverChain, TResult> WithSku(IReadOnlyCollection<string>? values)
            => values?.Count > 0 ? Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder).SkuDerivedIndex, values) : builder;

        /// <summary>Keeps the rows whose Sku is within <paramref name="bounds"/>, <c>bounds =&gt; bounds.Gte(from).Lt(to)</c>.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, (int, string), global::Shop.Stock, TResolverChain, TResult> WithSku<TBounds>(Func<RangeQueryBuilder<string>, TBounds> bounds)
            where TBounds : struct, IRangeQueryBuilder<string>
        {
            var index = CacheOf(in builder).SkuDerivedRangeIndexFor(bounds);
            return index.Window is { } window ? Unsafe.AsRef(in builder).UseIndex(window) : Unsafe.AsRef(in builder).UseIndex(index.Range!, bounds);
        }

        /// <summary>Keeps the rows whose Sku is within the bounds <paramref name="bounds"/> makes from <paramref name="args"/>.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, (int, string), global::Shop.Stock, TResolverChain, TResult> WithSku<TBounds, TArgs>(Func<RangeQueryBuilder<string>, TArgs, TBounds> bounds, TArgs args)
            where TBounds : struct, IRangeQueryBuilder<string>
            => Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder).SkuDerivedRangeIndex, bounds, args);

        /// <summary>Keeps the rows whose Sku is not <paramref name="value"/>, which must be a constant.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, (int, string), global::Shop.Stock, TResolverChain, TResult> WithoutSku(string value)
            => Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder).SkuDerivedNotEqualIndexFor(value));

        /// <summary>Keeps the rows whose Left is <paramref name="value"/>; null keeps every row.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, (int, string), global::Shop.Stock, TResolverChain, TResult> WithLeft(int? value)
            => value is { } some ? Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder).LeftDerivedIndex, some) : builder;

        /// <summary>Keeps the rows whose Left is one of <paramref name="values"/>; none keeps every row.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, (int, string), global::Shop.Stock, TResolverChain, TResult> WithLeft(ReadOnlySpan<int> values)
            => values.Length > 0 ? Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder).LeftDerivedIndex, values) : builder;

        /// <summary>Keeps the rows whose Left is one of <paramref name="values"/>; null or none keeps every row.</summary>
        [OverloadResolutionPriority(-1)]
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, (int, string), global::Shop.Stock, TResolverChain, TResult> WithLeft(List<int>? values)
            => values?.Count > 0 ? Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder).LeftDerivedIndex, global::System.Runtime.InteropServices.CollectionsMarshal.AsSpan(values)) : builder;

        /// <summary>Keeps the rows whose Left is one of <paramref name="values"/>, read once, now; null or none keeps every row.</summary>
        [OverloadResolutionPriority(-2)]
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, (int, string), global::Shop.Stock, TResolverChain, TResult> WithLeft(IReadOnlyCollection<int>? values)
            => values?.Count > 0 ? Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder).LeftDerivedIndex, values) : builder;

        /// <summary>Keeps the rows whose Left is within <paramref name="bounds"/>, <c>bounds =&gt; bounds.Gte(from).Lt(to)</c>.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, (int, string), global::Shop.Stock, TResolverChain, TResult> WithLeft<TBounds>(Func<RangeQueryBuilder<int>, TBounds> bounds)
            where TBounds : struct, IRangeQueryBuilder<int>
        {
            var index = CacheOf(in builder).LeftDerivedRangeIndexFor(bounds);
            return index.Window is { } window ? Unsafe.AsRef(in builder).UseIndex(window) : Unsafe.AsRef(in builder).UseIndex(index.Range!, bounds);
        }

        /// <summary>Keeps the rows whose Left is within the bounds <paramref name="bounds"/> makes from <paramref name="args"/>.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, (int, string), global::Shop.Stock, TResolverChain, TResult> WithLeft<TBounds, TArgs>(Func<RangeQueryBuilder<int>, TArgs, TBounds> bounds, TArgs args)
            where TBounds : struct, IRangeQueryBuilder<int>
            => Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder).LeftDerivedRangeIndex, bounds, args);

        /// <summary>Keeps the rows whose Left is not <paramref name="value"/>, which must be a constant.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, (int, string), global::Shop.Stock, TResolverChain, TResult> WithoutLeft(int value)
            => Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder).LeftDerivedNotEqualIndexFor(value));
    }

    [MethodImpl(MethodImplOptions.AggressiveInlining)]
    private static StockCache CacheOf<TDiscriminator, TExecutor, TResolverChain, TResult>(
        in CacheQueryBuilderCombined<TDiscriminator, TExecutor, (int, string), global::Shop.Stock, TResolverChain, TResult> builder)
        where TDiscriminator : struct, global::Prague.Core.TypeSystem.ICacheCarrier<StockCache>
        where TExecutor : struct, ICandidatesExecutor<(int, string), global::Shop.Stock>
        where TResolverChain : struct, IResolvers
        => CacheQueryBuilderCombined<TDiscriminator, TExecutor, (int, string), global::Shop.Stock, TResolverChain, TResult>
            .GetDiscriminator(ref Unsafe.AsRef(in builder)).Cache;
}

/// <summary>The filters of a prepared StockCache query over the indexes the executable registers.</summary>
public static class StockCacheDerivedPreparedQueryExtensions
{
    extension<TDiscriminator, TArgs, TChain, TResolverChain, TResult>(
        in CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<(int, string), global::Shop.Stock, TArgs, TChain>, (int, string), global::Shop.Stock, TResolverChain, TResult> builder)
        where TDiscriminator : struct, global::Prague.Core.TypeSystem.IIndexNarrower, global::Prague.Core.TypeSystem.ICacheCarrier<StockCache>
        where TChain : struct, INarrowerChain<(int, string), global::Shop.Stock, TArgs>
        where TResolverChain : struct, IResolvers
        where TArgs : struct
    {
        /// <summary>Keeps the rows whose Shop is <paramref name="value"/>.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<(int, string), global::Shop.Stock, TArgs, NarrowerLink<TChain, ListIndexEq<(int, string), global::Shop.Stock, int, TArgs>, (int, string), global::Shop.Stock, TArgs>>, (int, string), global::Shop.Stock, TResolverChain, TResult> WithShop(int value)
            => builder.UseIndex(CacheOf(in builder).ShopDerivedIndex, value);

        /// <summary>Keeps the rows whose Shop is the value <paramref name="selector"/> takes from the arguments of an execution.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<(int, string), global::Shop.Stock, TArgs, NarrowerLink<TChain, ListIndexEqArg<(int, string), global::Shop.Stock, int, TArgs>, (int, string), global::Shop.Stock, TArgs>>, (int, string), global::Shop.Stock, TResolverChain, TResult> WithShop(Func<TArgs, int> selector)
            => builder.UseIndex(CacheOf(in builder).ShopDerivedIndex, selector);

        /// <summary>Keeps the rows whose Shop is one of <paramref name="values"/>; an empty set keeps no row.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<(int, string), global::Shop.Stock, TArgs, NarrowerLink<TChain, ListIndexIn<(int, string), global::Shop.Stock, int, TArgs>, (int, string), global::Shop.Stock, TArgs>>, (int, string), global::Shop.Stock, TResolverChain, TResult> WithShop(ReadOnlyMemory<int> values)
            => builder.UseIndex(CacheOf(in builder).ShopDerivedIndex, values);

        /// <summary>Keeps the rows whose Shop is one of <paramref name="values"/>; an empty array keeps no row.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<(int, string), global::Shop.Stock, TArgs, NarrowerLink<TChain, ListIndexIn<(int, string), global::Shop.Stock, int, TArgs>, (int, string), global::Shop.Stock, TArgs>>, (int, string), global::Shop.Stock, TResolverChain, TResult> WithShop(int[] values)
            => builder.UseIndex(CacheOf(in builder).ShopDerivedIndex, values);

        /// <summary>Keeps the rows whose Shop is one of the values <paramref name="selector"/> takes from the arguments of an execution.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<(int, string), global::Shop.Stock, TArgs, NarrowerLink<TChain, ListIndexInArg<(int, string), global::Shop.Stock, int, TArgs>, (int, string), global::Shop.Stock, TArgs>>, (int, string), global::Shop.Stock, TResolverChain, TResult> WithShop(Func<TArgs, ReadOnlyMemory<int>> selector)
            => builder.UseIndex(CacheOf(in builder).ShopDerivedIndex, selector);

        /// <summary>Keeps the rows whose Shop is one of <paramref name="values"/>, copied now; an empty collection keeps every row.</summary>
        [OverloadResolutionPriority(-2)]
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<(int, string), global::Shop.Stock, TArgs, NarrowerLink<TChain, ListIndexIn<(int, string), global::Shop.Stock, int, TArgs>, (int, string), global::Shop.Stock, TArgs>>, (int, string), global::Shop.Stock, TResolverChain, TResult> WithShop(IReadOnlyCollection<int> values)
            => builder.UseIndex(CacheOf(in builder).ShopDerivedIndex, values);

        /// <summary>Keeps the rows whose Shop is within <paramref name="bounds"/>, <c>bounds =&gt; bounds.Gte(from).Lt(to)</c>.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<(int, string), global::Shop.Stock, TArgs, NarrowerLink<TChain, DerivedRangeNarrower<(int, string), global::Shop.Stock, int, TBounds, TArgs>, (int, string), global::Shop.Stock, TArgs>>, (int, string), global::Shop.Stock, TResolverChain, TResult> WithShop<TBounds>(Func<RangeQueryBuilder<int>, TBounds> bounds)
            where TBounds : struct, IRangeQueryBuilder<int>
            => builder.UseIndex(CacheOf(in builder).ShopDerivedRangeIndexFor(bounds), bounds);

        /// <summary>Keeps the rows whose Shop is within the bounds <paramref name="bounds"/> makes from the arguments of an execution.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<(int, string), global::Shop.Stock, TArgs, NarrowerLink<TChain, RangeArgNarrower<(int, string), global::Shop.Stock, int, TBounds, TArgs>, (int, string), global::Shop.Stock, TArgs>>, (int, string), global::Shop.Stock, TResolverChain, TResult> WithShop<TBounds>(Func<RangeQueryBuilder<int>, TArgs, TBounds> bounds)
            where TBounds : struct, IRangeQueryBuilder<int>
            => builder.UseIndex(CacheOf(in builder).ShopDerivedRangeIndex, bounds);

        /// <summary>Keeps the rows whose Shop is within two bounds taken from the arguments of an execution. A null bound is open; two keep every row.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<(int, string), global::Shop.Stock, TArgs, NarrowerLink<TChain, RangeOptionalArgNarrower<(int, string), global::Shop.Stock, int, TArgs>, (int, string), global::Shop.Stock, TArgs>>, (int, string), global::Shop.Stock, TResolverChain, TResult> WithShop(Func<TArgs, int?> from, Func<TArgs, int?> to, bool fromInclusive = true, bool toInclusive = true)
            => builder.UseIndex(CacheOf(in builder).ShopDerivedRangeIndex, from, to, fromInclusive, toInclusive);

        /// <summary>Keeps the rows whose Shop is within two bounds. A null bound is open; two keep every row.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<(int, string), global::Shop.Stock, TArgs, NarrowerLink<TChain, RangeOptionalNarrower<(int, string), global::Shop.Stock, int, TArgs>, (int, string), global::Shop.Stock, TArgs>>, (int, string), global::Shop.Stock, TResolverChain, TResult> WithShop(int? from, int? to, bool fromInclusive = true, bool toInclusive = true)
            => builder.UseIndex(CacheOf(in builder).ShopDerivedRangeIndex, from, to, fromInclusive, toInclusive);

        /// <summary>Keeps the rows whose Shop is not <paramref name="value"/>, which must be a constant.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<(int, string), global::Shop.Stock, TArgs, NarrowerLink<TChain, KeySetNarrower<(int, string), global::Shop.Stock, TArgs>, (int, string), global::Shop.Stock, TArgs>>, (int, string), global::Shop.Stock, TResolverChain, TResult> WithoutShop(int value)
            => builder.UseIndex(CacheOf(in builder).ShopDerivedNotEqualIndexFor(value));

        /// <summary>Keeps the rows whose Sku is <paramref name="value"/>.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<(int, string), global::Shop.Stock, TArgs, NarrowerLink<TChain, ListIndexEq<(int, string), global::Shop.Stock, string, TArgs>, (int, string), global::Shop.Stock, TArgs>>, (int, string), global::Shop.Stock, TResolverChain, TResult> WithSku(string value)
            => builder.UseIndex(CacheOf(in builder).SkuDerivedIndex, value);

        /// <summary>Keeps the rows whose Sku is the value <paramref name="selector"/> takes from the arguments of an execution.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<(int, string), global::Shop.Stock, TArgs, NarrowerLink<TChain, ListIndexEqArg<(int, string), global::Shop.Stock, string, TArgs>, (int, string), global::Shop.Stock, TArgs>>, (int, string), global::Shop.Stock, TResolverChain, TResult> WithSku(Func<TArgs, string> selector)
            => builder.UseIndex(CacheOf(in builder).SkuDerivedIndex, selector);

        /// <summary>Keeps the rows whose Sku is one of <paramref name="values"/>; an empty set keeps no row.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<(int, string), global::Shop.Stock, TArgs, NarrowerLink<TChain, ListIndexIn<(int, string), global::Shop.Stock, string, TArgs>, (int, string), global::Shop.Stock, TArgs>>, (int, string), global::Shop.Stock, TResolverChain, TResult> WithSku(ReadOnlyMemory<string> values)
            => builder.UseIndex(CacheOf(in builder).SkuDerivedIndex, values);

        /// <summary>Keeps the rows whose Sku is one of <paramref name="values"/>; an empty array keeps no row.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<(int, string), global::Shop.Stock, TArgs, NarrowerLink<TChain, ListIndexIn<(int, string), global::Shop.Stock, string, TArgs>, (int, string), global::Shop.Stock, TArgs>>, (int, string), global::Shop.Stock, TResolverChain, TResult> WithSku(string[] values)
            => builder.UseIndex(CacheOf(in builder).SkuDerivedIndex, values);

        /// <summary>Keeps the rows whose Sku is one of the values <paramref name="selector"/> takes from the arguments of an execution.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<(int, string), global::Shop.Stock, TArgs, NarrowerLink<TChain, ListIndexInArg<(int, string), global::Shop.Stock, string, TArgs>, (int, string), global::Shop.Stock, TArgs>>, (int, string), global::Shop.Stock, TResolverChain, TResult> WithSku(Func<TArgs, ReadOnlyMemory<string>> selector)
            => builder.UseIndex(CacheOf(in builder).SkuDerivedIndex, selector);

        /// <summary>Keeps the rows whose Sku is one of <paramref name="values"/>, copied now; an empty collection keeps every row.</summary>
        [OverloadResolutionPriority(-2)]
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<(int, string), global::Shop.Stock, TArgs, NarrowerLink<TChain, ListIndexIn<(int, string), global::Shop.Stock, string, TArgs>, (int, string), global::Shop.Stock, TArgs>>, (int, string), global::Shop.Stock, TResolverChain, TResult> WithSku(IReadOnlyCollection<string> values)
            => builder.UseIndex(CacheOf(in builder).SkuDerivedIndex, values);

        /// <summary>Keeps the rows whose Sku is within <paramref name="bounds"/>, <c>bounds =&gt; bounds.Gte(from).Lt(to)</c>.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<(int, string), global::Shop.Stock, TArgs, NarrowerLink<TChain, DerivedRangeNarrower<(int, string), global::Shop.Stock, string, TBounds, TArgs>, (int, string), global::Shop.Stock, TArgs>>, (int, string), global::Shop.Stock, TResolverChain, TResult> WithSku<TBounds>(Func<RangeQueryBuilder<string>, TBounds> bounds)
            where TBounds : struct, IRangeQueryBuilder<string>
            => builder.UseIndex(CacheOf(in builder).SkuDerivedRangeIndexFor(bounds), bounds);

        /// <summary>Keeps the rows whose Sku is within the bounds <paramref name="bounds"/> makes from the arguments of an execution.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<(int, string), global::Shop.Stock, TArgs, NarrowerLink<TChain, RangeArgNarrower<(int, string), global::Shop.Stock, string, TBounds, TArgs>, (int, string), global::Shop.Stock, TArgs>>, (int, string), global::Shop.Stock, TResolverChain, TResult> WithSku<TBounds>(Func<RangeQueryBuilder<string>, TArgs, TBounds> bounds)
            where TBounds : struct, IRangeQueryBuilder<string>
            => builder.UseIndex(CacheOf(in builder).SkuDerivedRangeIndex, bounds);

        /// <summary>Keeps the rows whose Sku is within two bounds taken from the arguments of an execution. A null bound is open; two keep every row.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<(int, string), global::Shop.Stock, TArgs, NarrowerLink<TChain, RangeOptionalRefArgNarrower<(int, string), global::Shop.Stock, string, TArgs>, (int, string), global::Shop.Stock, TArgs>>, (int, string), global::Shop.Stock, TResolverChain, TResult> WithSku(Func<TArgs, string?> from, Func<TArgs, string?> to, bool fromInclusive = true, bool toInclusive = true)
            => builder.UseIndex(CacheOf(in builder).SkuDerivedRangeIndex, from, to, fromInclusive, toInclusive);

        /// <summary>Keeps the rows whose Sku is within two bounds. A null bound is open; two keep every row.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<(int, string), global::Shop.Stock, TArgs, NarrowerLink<TChain, RangeOptionalNarrower<(int, string), global::Shop.Stock, string, TArgs>, (int, string), global::Shop.Stock, TArgs>>, (int, string), global::Shop.Stock, TResolverChain, TResult> WithSku(string? from, string? to, bool fromInclusive = true, bool toInclusive = true)
            => builder.UseIndex(CacheOf(in builder).SkuDerivedRangeIndex, from, to, fromInclusive, toInclusive);

        /// <summary>Keeps the rows whose Sku is not <paramref name="value"/>, which must be a constant.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<(int, string), global::Shop.Stock, TArgs, NarrowerLink<TChain, KeySetNarrower<(int, string), global::Shop.Stock, TArgs>, (int, string), global::Shop.Stock, TArgs>>, (int, string), global::Shop.Stock, TResolverChain, TResult> WithoutSku(string value)
            => builder.UseIndex(CacheOf(in builder).SkuDerivedNotEqualIndexFor(value));

        /// <summary>Keeps the rows whose Left is <paramref name="value"/>.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<(int, string), global::Shop.Stock, TArgs, NarrowerLink<TChain, ListIndexEq<(int, string), global::Shop.Stock, int, TArgs>, (int, string), global::Shop.Stock, TArgs>>, (int, string), global::Shop.Stock, TResolverChain, TResult> WithLeft(int value)
            => builder.UseIndex(CacheOf(in builder).LeftDerivedIndex, value);

        /// <summary>Keeps the rows whose Left is the value <paramref name="selector"/> takes from the arguments of an execution.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<(int, string), global::Shop.Stock, TArgs, NarrowerLink<TChain, ListIndexEqArg<(int, string), global::Shop.Stock, int, TArgs>, (int, string), global::Shop.Stock, TArgs>>, (int, string), global::Shop.Stock, TResolverChain, TResult> WithLeft(Func<TArgs, int> selector)
            => builder.UseIndex(CacheOf(in builder).LeftDerivedIndex, selector);

        /// <summary>Keeps the rows whose Left is one of <paramref name="values"/>; an empty set keeps no row.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<(int, string), global::Shop.Stock, TArgs, NarrowerLink<TChain, ListIndexIn<(int, string), global::Shop.Stock, int, TArgs>, (int, string), global::Shop.Stock, TArgs>>, (int, string), global::Shop.Stock, TResolverChain, TResult> WithLeft(ReadOnlyMemory<int> values)
            => builder.UseIndex(CacheOf(in builder).LeftDerivedIndex, values);

        /// <summary>Keeps the rows whose Left is one of <paramref name="values"/>; an empty array keeps no row.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<(int, string), global::Shop.Stock, TArgs, NarrowerLink<TChain, ListIndexIn<(int, string), global::Shop.Stock, int, TArgs>, (int, string), global::Shop.Stock, TArgs>>, (int, string), global::Shop.Stock, TResolverChain, TResult> WithLeft(int[] values)
            => builder.UseIndex(CacheOf(in builder).LeftDerivedIndex, values);

        /// <summary>Keeps the rows whose Left is one of the values <paramref name="selector"/> takes from the arguments of an execution.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<(int, string), global::Shop.Stock, TArgs, NarrowerLink<TChain, ListIndexInArg<(int, string), global::Shop.Stock, int, TArgs>, (int, string), global::Shop.Stock, TArgs>>, (int, string), global::Shop.Stock, TResolverChain, TResult> WithLeft(Func<TArgs, ReadOnlyMemory<int>> selector)
            => builder.UseIndex(CacheOf(in builder).LeftDerivedIndex, selector);

        /// <summary>Keeps the rows whose Left is one of <paramref name="values"/>, copied now; an empty collection keeps every row.</summary>
        [OverloadResolutionPriority(-2)]
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<(int, string), global::Shop.Stock, TArgs, NarrowerLink<TChain, ListIndexIn<(int, string), global::Shop.Stock, int, TArgs>, (int, string), global::Shop.Stock, TArgs>>, (int, string), global::Shop.Stock, TResolverChain, TResult> WithLeft(IReadOnlyCollection<int> values)
            => builder.UseIndex(CacheOf(in builder).LeftDerivedIndex, values);

        /// <summary>Keeps the rows whose Left is within <paramref name="bounds"/>, <c>bounds =&gt; bounds.Gte(from).Lt(to)</c>.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<(int, string), global::Shop.Stock, TArgs, NarrowerLink<TChain, DerivedRangeNarrower<(int, string), global::Shop.Stock, int, TBounds, TArgs>, (int, string), global::Shop.Stock, TArgs>>, (int, string), global::Shop.Stock, TResolverChain, TResult> WithLeft<TBounds>(Func<RangeQueryBuilder<int>, TBounds> bounds)
            where TBounds : struct, IRangeQueryBuilder<int>
            => builder.UseIndex(CacheOf(in builder).LeftDerivedRangeIndexFor(bounds), bounds);

        /// <summary>Keeps the rows whose Left is within the bounds <paramref name="bounds"/> makes from the arguments of an execution.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<(int, string), global::Shop.Stock, TArgs, NarrowerLink<TChain, RangeArgNarrower<(int, string), global::Shop.Stock, int, TBounds, TArgs>, (int, string), global::Shop.Stock, TArgs>>, (int, string), global::Shop.Stock, TResolverChain, TResult> WithLeft<TBounds>(Func<RangeQueryBuilder<int>, TArgs, TBounds> bounds)
            where TBounds : struct, IRangeQueryBuilder<int>
            => builder.UseIndex(CacheOf(in builder).LeftDerivedRangeIndex, bounds);

        /// <summary>Keeps the rows whose Left is within two bounds taken from the arguments of an execution. A null bound is open; two keep every row.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<(int, string), global::Shop.Stock, TArgs, NarrowerLink<TChain, RangeOptionalArgNarrower<(int, string), global::Shop.Stock, int, TArgs>, (int, string), global::Shop.Stock, TArgs>>, (int, string), global::Shop.Stock, TResolverChain, TResult> WithLeft(Func<TArgs, int?> from, Func<TArgs, int?> to, bool fromInclusive = true, bool toInclusive = true)
            => builder.UseIndex(CacheOf(in builder).LeftDerivedRangeIndex, from, to, fromInclusive, toInclusive);

        /// <summary>Keeps the rows whose Left is within two bounds. A null bound is open; two keep every row.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<(int, string), global::Shop.Stock, TArgs, NarrowerLink<TChain, RangeOptionalNarrower<(int, string), global::Shop.Stock, int, TArgs>, (int, string), global::Shop.Stock, TArgs>>, (int, string), global::Shop.Stock, TResolverChain, TResult> WithLeft(int? from, int? to, bool fromInclusive = true, bool toInclusive = true)
            => builder.UseIndex(CacheOf(in builder).LeftDerivedRangeIndex, from, to, fromInclusive, toInclusive);

        /// <summary>Keeps the rows whose Left is not <paramref name="value"/>, which must be a constant.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<(int, string), global::Shop.Stock, TArgs, NarrowerLink<TChain, KeySetNarrower<(int, string), global::Shop.Stock, TArgs>, (int, string), global::Shop.Stock, TArgs>>, (int, string), global::Shop.Stock, TResolverChain, TResult> WithoutLeft(int value)
            => builder.UseIndex(CacheOf(in builder).LeftDerivedNotEqualIndexFor(value));
    }

    [MethodImpl(MethodImplOptions.AggressiveInlining)]
    private static StockCache CacheOf<TDiscriminator, TExecutor, TResolverChain, TResult>(
        in CacheQueryBuilderCombined<TDiscriminator, TExecutor, (int, string), global::Shop.Stock, TResolverChain, TResult> builder)
        where TDiscriminator : struct, global::Prague.Core.TypeSystem.ICacheCarrier<StockCache>
        where TExecutor : struct, ICandidatesExecutor<(int, string), global::Shop.Stock>
        where TResolverChain : struct, IResolvers
        => CacheQueryBuilderCombined<TDiscriminator, TExecutor, (int, string), global::Shop.Stock, TResolverChain, TResult>
            .GetDiscriminator(ref Unsafe.AsRef(in builder)).Cache;
}
