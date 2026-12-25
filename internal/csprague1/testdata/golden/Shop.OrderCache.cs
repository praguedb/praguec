#nullable enable

using Prague.Core;
using System;
using System.Collections.Generic;
using System.Diagnostics.CodeAnalysis;
using System.Runtime.CompilerServices;

namespace Shop;

/// <summary>The cache of <see cref="Order">Order</see> rows.</summary>
[PragueCache]
public sealed partial class OrderCache :
    IDataCache<long, global::Shop.Order>,
    IDataCache<OrderCache, long, global::Shop.Order>,
    ICacheRegisterable<OrderCache>,
    global::Prague.Kafka.IKafkaCache,
    global::Prague.Kafka.IKafkaConfigurable<OrderCache>,
    global::Prague.Kafka.IKafkaProducerConfigurable<OrderCache>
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

    /// <summary>An index the filters by Name use, which the executable registers.</summary>
    [global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)]
    public CacheKeyValueListIndex<long, global::Shop.Order, string> NameDerivedIndex
        => field ??= Cache.GetDerivedIndex<CacheKeyValueListIndex<long, global::Shop.Order, string>>("Name", DerivedIndexUse.Equality, "OrderCache");

    /// <summary>An index the filters by Name use, which the executable registers.</summary>
    [global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)]
    public CacheRangeIndex<long, global::Shop.Order, string> NameDerivedRangeIndex
        => field ??= Cache.GetDerivedIndex<CacheRangeIndex<long, global::Shop.Order, string>>("Name", DerivedIndexUse.Range, "OrderCache");

    /// <summary>The index WithName uses for the bounds <paramref name="bounds"/> gives.</summary>
    [global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)]
    public DerivedRangeIndex<long, global::Shop.Order, string> NameDerivedRangeIndexFor<TBounds>(Func<RangeQueryBuilder<string>, TBounds> bounds)
        where TBounds : struct, IRangeQueryBuilder<string>
        => Cache.FindDerivedWindow("Name", bounds) is { } window
            ? new(window, Cache.HasDerivedIndex("Name", DerivedIndexUse.Range) ? NameDerivedRangeIndex : null)
            : new(null, NameDerivedRangeIndex);

    /// <summary>The index WithoutName uses for <paramref name="value"/>.</summary>
    [global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)]
    public CacheKeySetIndex<long, global::Shop.Order> NameDerivedNotEqualIndexFor(string value)
        => Cache.GetDerivedNotEqual("Name", value, "OrderCache");

    /// <summary>An index the filters by Note use, which the executable registers.</summary>
    [global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)]
    public CacheKeyValueListIndex<long, global::Shop.Order, string> NoteDerivedIndex
        => field ??= Cache.GetDerivedIndex<CacheKeyValueListIndex<long, global::Shop.Order, string>>("Note", DerivedIndexUse.Equality, "OrderCache");

    /// <summary>An index the filters by Note use, which the executable registers.</summary>
    [global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)]
    public CacheRangeIndex<long, global::Shop.Order, string> NoteDerivedRangeIndex
        => field ??= Cache.GetDerivedIndex<CacheRangeIndex<long, global::Shop.Order, string>>("Note", DerivedIndexUse.Range, "OrderCache");

    /// <summary>The index WithNote uses for the bounds <paramref name="bounds"/> gives.</summary>
    [global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)]
    public DerivedRangeIndex<long, global::Shop.Order, string> NoteDerivedRangeIndexFor<TBounds>(Func<RangeQueryBuilder<string>, TBounds> bounds)
        where TBounds : struct, IRangeQueryBuilder<string>
        => Cache.FindDerivedWindow("Note", bounds) is { } window
            ? new(window, Cache.HasDerivedIndex("Note", DerivedIndexUse.Range) ? NoteDerivedRangeIndex : null)
            : new(null, NoteDerivedRangeIndex);

    /// <summary>The index WithoutNote uses for <paramref name="value"/>.</summary>
    [global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)]
    public CacheKeySetIndex<long, global::Shop.Order> NoteDerivedNotEqualIndexFor(string value)
        => Cache.GetDerivedNotEqual("Note", value, "OrderCache");

    /// <summary>An index the filters by Note use, which the executable registers.</summary>
    [global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)]
    public CacheKeySetIndex<long, global::Shop.Order> NoteDerivedHasValueIndex
        => field ??= Cache.GetDerivedIndex<CacheKeySetIndex<long, global::Shop.Order>>("Note", DerivedIndexUse.HasValue, "OrderCache");

    /// <summary>An index the filters by Note use, which the executable registers.</summary>
    [global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)]
    public CacheKeySetIndex<long, global::Shop.Order> NoteDerivedNoValueIndex
        => field ??= Cache.GetDerivedIndex<CacheKeySetIndex<long, global::Shop.Order>>("Note", DerivedIndexUse.NoValue, "OrderCache");

    /// <summary>An index the filters by Currency use, which the executable registers.</summary>
    [global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)]
    public CacheKeyValueListIndex<long, global::Shop.Order, string> CurrencyDerivedIndex
        => field ??= Cache.GetDerivedIndex<CacheKeyValueListIndex<long, global::Shop.Order, string>>("Currency", DerivedIndexUse.Equality, "OrderCache");

    /// <summary>An index the filters by Currency use, which the executable registers.</summary>
    [global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)]
    public CacheRangeIndex<long, global::Shop.Order, string> CurrencyDerivedRangeIndex
        => field ??= Cache.GetDerivedIndex<CacheRangeIndex<long, global::Shop.Order, string>>("Currency", DerivedIndexUse.Range, "OrderCache");

    /// <summary>The index WithCurrency uses for the bounds <paramref name="bounds"/> gives.</summary>
    [global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)]
    public DerivedRangeIndex<long, global::Shop.Order, string> CurrencyDerivedRangeIndexFor<TBounds>(Func<RangeQueryBuilder<string>, TBounds> bounds)
        where TBounds : struct, IRangeQueryBuilder<string>
        => Cache.FindDerivedWindow("Currency", bounds) is { } window
            ? new(window, Cache.HasDerivedIndex("Currency", DerivedIndexUse.Range) ? CurrencyDerivedRangeIndex : null)
            : new(null, CurrencyDerivedRangeIndex);

    /// <summary>The index WithoutCurrency uses for <paramref name="value"/>.</summary>
    [global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)]
    public CacheKeySetIndex<long, global::Shop.Order> CurrencyDerivedNotEqualIndexFor(string value)
        => Cache.GetDerivedNotEqual("Currency", value, "OrderCache");

    /// <summary>An index the filters by Priority use, which the executable registers.</summary>
    [global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)]
    public CacheKeyValueListIndex<long, global::Shop.Order, int> PriorityDerivedIndex
        => field ??= Cache.GetDerivedIndex<CacheKeyValueListIndex<long, global::Shop.Order, int>>("Priority", DerivedIndexUse.Equality, "OrderCache");

    /// <summary>An index the filters by Priority use, which the executable registers.</summary>
    [global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)]
    public CacheRangeIndex<long, global::Shop.Order, int> PriorityDerivedRangeIndex
        => field ??= Cache.GetDerivedIndex<CacheRangeIndex<long, global::Shop.Order, int>>("Priority", DerivedIndexUse.Range, "OrderCache");

    /// <summary>The index WithPriority uses for the bounds <paramref name="bounds"/> gives.</summary>
    [global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)]
    public DerivedRangeIndex<long, global::Shop.Order, int> PriorityDerivedRangeIndexFor<TBounds>(Func<RangeQueryBuilder<int>, TBounds> bounds)
        where TBounds : struct, IRangeQueryBuilder<int>
        => Cache.FindDerivedWindow("Priority", bounds) is { } window
            ? new(window, Cache.HasDerivedIndex("Priority", DerivedIndexUse.Range) ? PriorityDerivedRangeIndex : null)
            : new(null, PriorityDerivedRangeIndex);

    /// <summary>The index WithoutPriority uses for <paramref name="value"/>.</summary>
    [global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)]
    public CacheKeySetIndex<long, global::Shop.Order> PriorityDerivedNotEqualIndexFor(int value)
        => Cache.GetDerivedNotEqual("Priority", value, "OrderCache");

    /// <summary>An index the filters by Status use, which the executable registers.</summary>
    [global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)]
    public CacheKeyValueListIndex<long, global::Shop.Order, global::Shop.Status> StatusDerivedIndex
        => field ??= Cache.GetDerivedIndex<CacheKeyValueListIndex<long, global::Shop.Order, global::Shop.Status>>("Status", DerivedIndexUse.Equality, "OrderCache");

    /// <summary>The index WithoutStatus uses for <paramref name="value"/>.</summary>
    [global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)]
    public CacheKeySetIndex<long, global::Shop.Order> StatusDerivedNotEqualIndexFor(global::Shop.Status value)
        => Cache.GetDerivedNotEqual("Status", value, "OrderCache");

    /// <summary>An index the filters by Previous use, which the executable registers.</summary>
    [global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)]
    public CacheKeyValueListIndex<long, global::Shop.Order, global::Shop.Status> PreviousDerivedIndex
        => field ??= Cache.GetDerivedIndex<CacheKeyValueListIndex<long, global::Shop.Order, global::Shop.Status>>("Previous", DerivedIndexUse.Equality, "OrderCache");

    /// <summary>The index WithoutPrevious uses for <paramref name="value"/>.</summary>
    [global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)]
    public CacheKeySetIndex<long, global::Shop.Order> PreviousDerivedNotEqualIndexFor(global::Shop.Status value)
        => Cache.GetDerivedNotEqual("Previous", value, "OrderCache");

    /// <summary>An index the filters by Previous use, which the executable registers.</summary>
    [global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)]
    public CacheKeySetIndex<long, global::Shop.Order> PreviousDerivedHasValueIndex
        => field ??= Cache.GetDerivedIndex<CacheKeySetIndex<long, global::Shop.Order>>("Previous", DerivedIndexUse.HasValue, "OrderCache");

    /// <summary>An index the filters by Previous use, which the executable registers.</summary>
    [global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)]
    public CacheKeySetIndex<long, global::Shop.Order> PreviousDerivedNoValueIndex
        => field ??= Cache.GetDerivedIndex<CacheKeySetIndex<long, global::Shop.Order>>("Previous", DerivedIndexUse.NoValue, "OrderCache");

    /// <summary>An index the filters by Reference use, which the executable registers.</summary>
    [global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)]
    public CacheKeyValueListIndex<long, global::Shop.Order, global::System.Guid> ReferenceDerivedIndex
        => field ??= Cache.GetDerivedIndex<CacheKeyValueListIndex<long, global::Shop.Order, global::System.Guid>>("Reference", DerivedIndexUse.Equality, "OrderCache");

    /// <summary>An index the filters by Reference use, which the executable registers.</summary>
    [global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)]
    public CacheRangeIndex<long, global::Shop.Order, global::System.Guid> ReferenceDerivedRangeIndex
        => field ??= Cache.GetDerivedIndex<CacheRangeIndex<long, global::Shop.Order, global::System.Guid>>("Reference", DerivedIndexUse.Range, "OrderCache");

    /// <summary>The index WithReference uses for the bounds <paramref name="bounds"/> gives.</summary>
    [global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)]
    public DerivedRangeIndex<long, global::Shop.Order, global::System.Guid> ReferenceDerivedRangeIndexFor<TBounds>(Func<RangeQueryBuilder<global::System.Guid>, TBounds> bounds)
        where TBounds : struct, IRangeQueryBuilder<global::System.Guid>
        => Cache.FindDerivedWindow("Reference", bounds) is { } window
            ? new(window, Cache.HasDerivedIndex("Reference", DerivedIndexUse.Range) ? ReferenceDerivedRangeIndex : null)
            : new(null, ReferenceDerivedRangeIndex);

    /// <summary>An index the filters by Placed use, which the executable registers.</summary>
    [global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)]
    public CacheKeyValueListIndex<long, global::Shop.Order, global::System.DateTime> PlacedDerivedIndex
        => field ??= Cache.GetDerivedIndex<CacheKeyValueListIndex<long, global::Shop.Order, global::System.DateTime>>("Placed", DerivedIndexUse.Equality, "OrderCache");

    /// <summary>An index the filters by Placed use, which the executable registers.</summary>
    [global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)]
    public CacheRangeIndex<long, global::Shop.Order, global::System.DateTime> PlacedDerivedRangeIndex
        => field ??= Cache.GetDerivedIndex<CacheRangeIndex<long, global::Shop.Order, global::System.DateTime>>("Placed", DerivedIndexUse.Range, "OrderCache");

    /// <summary>The index WithPlaced uses for the bounds <paramref name="bounds"/> gives.</summary>
    [global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)]
    public DerivedRangeIndex<long, global::Shop.Order, global::System.DateTime> PlacedDerivedRangeIndexFor<TBounds>(Func<RangeQueryBuilder<global::System.DateTime>, TBounds> bounds)
        where TBounds : struct, IRangeQueryBuilder<global::System.DateTime>
        => Cache.FindDerivedWindow("Placed", bounds) is { } window
            ? new(window, Cache.HasDerivedIndex("Placed", DerivedIndexUse.Range) ? PlacedDerivedRangeIndex : null)
            : new(null, PlacedDerivedRangeIndex);

    /// <summary>An index the filters by Codes use, which the executable registers.</summary>
    [global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)]
    public CacheCollectionSymmetricKeyValueListIndex<long, global::Shop.Order, int> CodesDerivedIndex
        => field ??= Cache.GetDerivedIndex<CacheCollectionSymmetricKeyValueListIndex<long, global::Shop.Order, int>>("Codes", DerivedIndexUse.Equality, "OrderCache");

    /// <summary>An index the filters by History use, which the executable registers.</summary>
    [global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)]
    public CacheCollectionSymmetricKeyValueListIndex<long, global::Shop.Order, global::Shop.Status> HistoryDerivedIndex
        => field ??= Cache.GetDerivedIndex<CacheCollectionSymmetricKeyValueListIndex<long, global::Shop.Order, global::Shop.Status>>("History", DerivedIndexUse.Equality, "OrderCache");

    /// <summary>An index the filters by RawId use, which the executable registers.</summary>
    [global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)]
    public CacheKeyValueListIndex<long, global::Shop.Order, global::System.Guid> RawIdDerivedIndex
        => field ??= Cache.GetDerivedIndex<CacheKeyValueListIndex<long, global::Shop.Order, global::System.Guid>>("RawId", DerivedIndexUse.Equality, "OrderCache");

    /// <summary>An index the filters by RawId use, which the executable registers.</summary>
    [global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)]
    public CacheRangeIndex<long, global::Shop.Order, global::System.Guid> RawIdDerivedRangeIndex
        => field ??= Cache.GetDerivedIndex<CacheRangeIndex<long, global::Shop.Order, global::System.Guid>>("RawId", DerivedIndexUse.Range, "OrderCache");

    /// <summary>The index WithRawId uses for the bounds <paramref name="bounds"/> gives.</summary>
    [global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)]
    public DerivedRangeIndex<long, global::Shop.Order, global::System.Guid> RawIdDerivedRangeIndexFor<TBounds>(Func<RangeQueryBuilder<global::System.Guid>, TBounds> bounds)
        where TBounds : struct, IRangeQueryBuilder<global::System.Guid>
        => Cache.FindDerivedWindow("RawId", bounds) is { } window
            ? new(window, Cache.HasDerivedIndex("RawId", DerivedIndexUse.Range) ? RawIdDerivedRangeIndex : null)
            : new(null, RawIdDerivedRangeIndex);

    /// <summary>An index the filters by Token use, which the executable registers.</summary>
    [global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)]
    public CacheKeyValueListIndex<long, global::Shop.Order, string> TokenDerivedIndex
        => field ??= Cache.GetDerivedIndex<CacheKeyValueListIndex<long, global::Shop.Order, string>>("Token", DerivedIndexUse.Equality, "OrderCache");

    /// <summary>An index the filters by Token use, which the executable registers.</summary>
    [global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)]
    public CacheRangeIndex<long, global::Shop.Order, string> TokenDerivedRangeIndex
        => field ??= Cache.GetDerivedIndex<CacheRangeIndex<long, global::Shop.Order, string>>("Token", DerivedIndexUse.Range, "OrderCache");

    /// <summary>The index WithToken uses for the bounds <paramref name="bounds"/> gives.</summary>
    [global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)]
    public DerivedRangeIndex<long, global::Shop.Order, string> TokenDerivedRangeIndexFor<TBounds>(Func<RangeQueryBuilder<string>, TBounds> bounds)
        where TBounds : struct, IRangeQueryBuilder<string>
        => Cache.FindDerivedWindow("Token", bounds) is { } window
            ? new(window, Cache.HasDerivedIndex("Token", DerivedIndexUse.Range) ? TokenDerivedRangeIndex : null)
            : new(null, TokenDerivedRangeIndex);

    /// <summary>The index WithoutToken uses for <paramref name="value"/>.</summary>
    [global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)]
    public CacheKeySetIndex<long, global::Shop.Order> TokenDerivedNotEqualIndexFor(string value)
        => Cache.GetDerivedNotEqual("Token", value, "OrderCache");

    /// <summary>An index the filters by Ignored use, which the executable registers.</summary>
    [global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)]
    public CacheKeyValueListIndex<long, global::Shop.Order, string> IgnoredDerivedIndex
        => field ??= Cache.GetDerivedIndex<CacheKeyValueListIndex<long, global::Shop.Order, string>>("Ignored", DerivedIndexUse.Equality, "OrderCache");

    /// <summary>An index the filters by Ignored use, which the executable registers.</summary>
    [global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)]
    public CacheRangeIndex<long, global::Shop.Order, string> IgnoredDerivedRangeIndex
        => field ??= Cache.GetDerivedIndex<CacheRangeIndex<long, global::Shop.Order, string>>("Ignored", DerivedIndexUse.Range, "OrderCache");

    /// <summary>The index WithIgnored uses for the bounds <paramref name="bounds"/> gives.</summary>
    [global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)]
    public DerivedRangeIndex<long, global::Shop.Order, string> IgnoredDerivedRangeIndexFor<TBounds>(Func<RangeQueryBuilder<string>, TBounds> bounds)
        where TBounds : struct, IRangeQueryBuilder<string>
        => Cache.FindDerivedWindow("Ignored", bounds) is { } window
            ? new(window, Cache.HasDerivedIndex("Ignored", DerivedIndexUse.Range) ? IgnoredDerivedRangeIndex : null)
            : new(null, IgnoredDerivedRangeIndex);

    /// <summary>The index WithoutIgnored uses for <paramref name="value"/>.</summary>
    [global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)]
    public CacheKeySetIndex<long, global::Shop.Order> IgnoredDerivedNotEqualIndexFor(string value)
        => Cache.GetDerivedNotEqual("Ignored", value, "OrderCache");

    /// <summary>An index the filters by RegionCode use, which the executable registers.</summary>
    [global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)]
    public CacheKeyValueListIndex<long, global::Shop.Order, global::Shop.Region> RegionCodeDerivedIndex
        => field ??= Cache.GetDerivedIndex<CacheKeyValueListIndex<long, global::Shop.Order, global::Shop.Region>>("RegionCode", DerivedIndexUse.Equality, "OrderCache");

    /// <summary>The index WithoutRegionCode uses for <paramref name="value"/>.</summary>
    [global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)]
    public CacheKeySetIndex<long, global::Shop.Order> RegionCodeDerivedNotEqualIndexFor(global::Shop.Region value)
        => Cache.GetDerivedNotEqual("RegionCode", value, "OrderCache");

    /// <summary>An index the filters by Region use, which the executable registers.</summary>
    [global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)]
    public CacheKeyValueListIndex<long, global::Shop.Order, string> RegionDerivedIndex
        => field ??= Cache.GetDerivedIndex<CacheKeyValueListIndex<long, global::Shop.Order, string>>("Region", DerivedIndexUse.Equality, "OrderCache");

    /// <summary>An index the filters by Region use, which the executable registers.</summary>
    [global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)]
    public CacheRangeIndex<long, global::Shop.Order, string> RegionDerivedRangeIndex
        => field ??= Cache.GetDerivedIndex<CacheRangeIndex<long, global::Shop.Order, string>>("Region", DerivedIndexUse.Range, "OrderCache");

    /// <summary>The index WithRegion uses for the bounds <paramref name="bounds"/> gives.</summary>
    [global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)]
    public DerivedRangeIndex<long, global::Shop.Order, string> RegionDerivedRangeIndexFor<TBounds>(Func<RangeQueryBuilder<string>, TBounds> bounds)
        where TBounds : struct, IRangeQueryBuilder<string>
        => Cache.FindDerivedWindow("Region", bounds) is { } window
            ? new(window, Cache.HasDerivedIndex("Region", DerivedIndexUse.Range) ? RegionDerivedRangeIndex : null)
            : new(null, RegionDerivedRangeIndex);

    /// <summary>The index WithoutRegion uses for <paramref name="value"/>.</summary>
    [global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)]
    public CacheKeySetIndex<long, global::Shop.Order> RegionDerivedNotEqualIndexFor(string value)
        => Cache.GetDerivedNotEqual("Region", value, "OrderCache");

    /// <summary>An index the filters by Tenant use, which the executable registers.</summary>
    [global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)]
    public CacheKeyValueListIndex<long, global::Shop.Order, string> TenantDerivedIndex
        => field ??= Cache.GetDerivedIndex<CacheKeyValueListIndex<long, global::Shop.Order, string>>("Tenant", DerivedIndexUse.Equality, "OrderCache");

    /// <summary>An index the filters by Tenant use, which the executable registers.</summary>
    [global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)]
    public CacheRangeIndex<long, global::Shop.Order, string> TenantDerivedRangeIndex
        => field ??= Cache.GetDerivedIndex<CacheRangeIndex<long, global::Shop.Order, string>>("Tenant", DerivedIndexUse.Range, "OrderCache");

    /// <summary>The index WithTenant uses for the bounds <paramref name="bounds"/> gives.</summary>
    [global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)]
    public DerivedRangeIndex<long, global::Shop.Order, string> TenantDerivedRangeIndexFor<TBounds>(Func<RangeQueryBuilder<string>, TBounds> bounds)
        where TBounds : struct, IRangeQueryBuilder<string>
        => Cache.FindDerivedWindow("Tenant", bounds) is { } window
            ? new(window, Cache.HasDerivedIndex("Tenant", DerivedIndexUse.Range) ? TenantDerivedRangeIndex : null)
            : new(null, TenantDerivedRangeIndex);

    /// <summary>The index WithoutTenant uses for <paramref name="value"/>.</summary>
    [global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)]
    public CacheKeySetIndex<long, global::Shop.Order> TenantDerivedNotEqualIndexFor(string value)
        => Cache.GetDerivedNotEqual("Tenant", value, "OrderCache");

    /// <summary>An index the filters by Tenant use, which the executable registers.</summary>
    [global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)]
    public CacheKeySetIndex<long, global::Shop.Order> TenantDerivedHasValueIndex
        => field ??= Cache.GetDerivedIndex<CacheKeySetIndex<long, global::Shop.Order>>("Tenant", DerivedIndexUse.HasValue, "OrderCache");

    /// <summary>An index the filters by Tenant use, which the executable registers.</summary>
    [global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)]
    public CacheKeySetIndex<long, global::Shop.Order> TenantDerivedNoValueIndex
        => field ??= Cache.GetDerivedIndex<CacheKeySetIndex<long, global::Shop.Order>>("Tenant", DerivedIndexUse.NoValue, "OrderCache");

    /// <summary>An index the filters by Tier use, which the executable registers.</summary>
    [global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)]
    public CacheKeyValueListIndex<long, global::Shop.Order, int> TierDerivedIndex
        => field ??= Cache.GetDerivedIndex<CacheKeyValueListIndex<long, global::Shop.Order, int>>("Tier", DerivedIndexUse.Equality, "OrderCache");

    /// <summary>An index the filters by Tier use, which the executable registers.</summary>
    [global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)]
    public CacheRangeIndex<long, global::Shop.Order, int> TierDerivedRangeIndex
        => field ??= Cache.GetDerivedIndex<CacheRangeIndex<long, global::Shop.Order, int>>("Tier", DerivedIndexUse.Range, "OrderCache");

    /// <summary>The index WithTier uses for the bounds <paramref name="bounds"/> gives.</summary>
    [global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)]
    public DerivedRangeIndex<long, global::Shop.Order, int> TierDerivedRangeIndexFor<TBounds>(Func<RangeQueryBuilder<int>, TBounds> bounds)
        where TBounds : struct, IRangeQueryBuilder<int>
        => Cache.FindDerivedWindow("Tier", bounds) is { } window
            ? new(window, Cache.HasDerivedIndex("Tier", DerivedIndexUse.Range) ? TierDerivedRangeIndex : null)
            : new(null, TierDerivedRangeIndex);

    /// <summary>The index WithoutTier uses for <paramref name="value"/>.</summary>
    [global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)]
    public CacheKeySetIndex<long, global::Shop.Order> TierDerivedNotEqualIndexFor(int value)
        => Cache.GetDerivedNotEqual("Tier", value, "OrderCache");

    /// <summary>An index the filters by Trace use, which the executable registers.</summary>
    [global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)]
    public CacheKeyValueListIndex<long, global::Shop.Order, long> TraceDerivedIndex
        => field ??= Cache.GetDerivedIndex<CacheKeyValueListIndex<long, global::Shop.Order, long>>("Trace", DerivedIndexUse.Equality, "OrderCache");

    /// <summary>An index the filters by Trace use, which the executable registers.</summary>
    [global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)]
    public CacheRangeIndex<long, global::Shop.Order, long> TraceDerivedRangeIndex
        => field ??= Cache.GetDerivedIndex<CacheRangeIndex<long, global::Shop.Order, long>>("Trace", DerivedIndexUse.Range, "OrderCache");

    /// <summary>The index WithTrace uses for the bounds <paramref name="bounds"/> gives.</summary>
    [global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)]
    public DerivedRangeIndex<long, global::Shop.Order, long> TraceDerivedRangeIndexFor<TBounds>(Func<RangeQueryBuilder<long>, TBounds> bounds)
        where TBounds : struct, IRangeQueryBuilder<long>
        => Cache.FindDerivedWindow("Trace", bounds) is { } window
            ? new(window, Cache.HasDerivedIndex("Trace", DerivedIndexUse.Range) ? TraceDerivedRangeIndex : null)
            : new(null, TraceDerivedRangeIndex);

    /// <summary>The index WithoutTrace uses for <paramref name="value"/>.</summary>
    [global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)]
    public CacheKeySetIndex<long, global::Shop.Order> TraceDerivedNotEqualIndexFor(long value)
        => Cache.GetDerivedNotEqual("Trace", value, "OrderCache");

    /// <summary>An index the filters by Trace use, which the executable registers.</summary>
    [global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)]
    public CacheKeySetIndex<long, global::Shop.Order> TraceDerivedHasValueIndex
        => field ??= Cache.GetDerivedIndex<CacheKeySetIndex<long, global::Shop.Order>>("Trace", DerivedIndexUse.HasValue, "OrderCache");

    /// <summary>An index the filters by Trace use, which the executable registers.</summary>
    [global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)]
    public CacheKeySetIndex<long, global::Shop.Order> TraceDerivedNoValueIndex
        => field ??= Cache.GetDerivedIndex<CacheKeySetIndex<long, global::Shop.Order>>("Trace", DerivedIndexUse.NoValue, "OrderCache");

    /// <summary>An index the filters by Request use, which the executable registers.</summary>
    [global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)]
    public CacheKeyValueListIndex<long, global::Shop.Order, global::System.Guid> RequestDerivedIndex
        => field ??= Cache.GetDerivedIndex<CacheKeyValueListIndex<long, global::Shop.Order, global::System.Guid>>("Request", DerivedIndexUse.Equality, "OrderCache");

    /// <summary>An index the filters by Request use, which the executable registers.</summary>
    [global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)]
    public CacheRangeIndex<long, global::Shop.Order, global::System.Guid> RequestDerivedRangeIndex
        => field ??= Cache.GetDerivedIndex<CacheRangeIndex<long, global::Shop.Order, global::System.Guid>>("Request", DerivedIndexUse.Range, "OrderCache");

    /// <summary>The index WithRequest uses for the bounds <paramref name="bounds"/> gives.</summary>
    [global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)]
    public DerivedRangeIndex<long, global::Shop.Order, global::System.Guid> RequestDerivedRangeIndexFor<TBounds>(Func<RangeQueryBuilder<global::System.Guid>, TBounds> bounds)
        where TBounds : struct, IRangeQueryBuilder<global::System.Guid>
        => Cache.FindDerivedWindow("Request", bounds) is { } window
            ? new(window, Cache.HasDerivedIndex("Request", DerivedIndexUse.Range) ? RequestDerivedRangeIndex : null)
            : new(null, RequestDerivedRangeIndex);

    /// <summary>An index the filters by Request use, which the executable registers.</summary>
    [global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)]
    public CacheKeySetIndex<long, global::Shop.Order> RequestDerivedHasValueIndex
        => field ??= Cache.GetDerivedIndex<CacheKeySetIndex<long, global::Shop.Order>>("Request", DerivedIndexUse.HasValue, "OrderCache");

    /// <summary>An index the filters by Request use, which the executable registers.</summary>
    [global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)]
    public CacheKeySetIndex<long, global::Shop.Order> RequestDerivedNoValueIndex
        => field ??= Cache.GetDerivedIndex<CacheKeySetIndex<long, global::Shop.Order>>("Request", DerivedIndexUse.NoValue, "OrderCache");

    /// <summary>An index the filters by Stage use, which the executable registers.</summary>
    [global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)]
    public CacheKeyValueListIndex<long, global::Shop.Order, global::Shop.Status> StageDerivedIndex
        => field ??= Cache.GetDerivedIndex<CacheKeyValueListIndex<long, global::Shop.Order, global::Shop.Status>>("Stage", DerivedIndexUse.Equality, "OrderCache");

    /// <summary>The index WithoutStage uses for <paramref name="value"/>.</summary>
    [global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)]
    public CacheKeySetIndex<long, global::Shop.Order> StageDerivedNotEqualIndexFor(global::Shop.Status value)
        => Cache.GetDerivedNotEqual("Stage", value, "OrderCache");

    /// <summary>An index the filters by Stage use, which the executable registers.</summary>
    [global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)]
    public CacheKeySetIndex<long, global::Shop.Order> StageDerivedHasValueIndex
        => field ??= Cache.GetDerivedIndex<CacheKeySetIndex<long, global::Shop.Order>>("Stage", DerivedIndexUse.HasValue, "OrderCache");

    /// <summary>An index the filters by Stage use, which the executable registers.</summary>
    [global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)]
    public CacheKeySetIndex<long, global::Shop.Order> StageDerivedNoValueIndex
        => field ??= Cache.GetDerivedIndex<CacheKeySetIndex<long, global::Shop.Order>>("Stage", DerivedIndexUse.NoValue, "OrderCache");

    /// <summary>An index the filters by WrittenAt use, which the executable registers.</summary>
    [global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)]
    public CacheKeyValueListIndex<long, global::Shop.Order, long> WrittenAtDerivedIndex
        => field ??= Cache.GetDerivedIndex<CacheKeyValueListIndex<long, global::Shop.Order, long>>("WrittenAt", DerivedIndexUse.Equality, "OrderCache");

    /// <summary>An index the filters by WrittenAt use, which the executable registers.</summary>
    [global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)]
    public CacheRangeIndex<long, global::Shop.Order, long> WrittenAtDerivedRangeIndex
        => field ??= Cache.GetDerivedIndex<CacheRangeIndex<long, global::Shop.Order, long>>("WrittenAt", DerivedIndexUse.Range, "OrderCache");

    /// <summary>The index WithWrittenAt uses for the bounds <paramref name="bounds"/> gives.</summary>
    [global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)]
    public DerivedRangeIndex<long, global::Shop.Order, long> WrittenAtDerivedRangeIndexFor<TBounds>(Func<RangeQueryBuilder<long>, TBounds> bounds)
        where TBounds : struct, IRangeQueryBuilder<long>
        => Cache.FindDerivedWindow("WrittenAt", bounds) is { } window
            ? new(window, Cache.HasDerivedIndex("WrittenAt", DerivedIndexUse.Range) ? WrittenAtDerivedRangeIndex : null)
            : new(null, WrittenAtDerivedRangeIndex);

    /// <summary>The index WithoutWrittenAt uses for <paramref name="value"/>.</summary>
    [global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)]
    public CacheKeySetIndex<long, global::Shop.Order> WrittenAtDerivedNotEqualIndexFor(long value)
        => Cache.GetDerivedNotEqual("WrittenAt", value, "OrderCache");

    /// <summary>An index the filters by OrderId use, which the executable registers.</summary>
    [global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)]
    public CacheKeyValueListIndex<long, global::Shop.Order, long> OrderIdDerivedIndex
        => field ??= Cache.GetDerivedIndex<CacheKeyValueListIndex<long, global::Shop.Order, long>>("OrderId", DerivedIndexUse.Equality, "OrderCache");

    /// <summary>An index the filters by OrderId use, which the executable registers.</summary>
    [global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)]
    public CacheRangeIndex<long, global::Shop.Order, long> OrderIdDerivedRangeIndex
        => field ??= Cache.GetDerivedIndex<CacheRangeIndex<long, global::Shop.Order, long>>("OrderId", DerivedIndexUse.Range, "OrderCache");

    /// <summary>The index WithOrderId uses for the bounds <paramref name="bounds"/> gives.</summary>
    [global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)]
    public DerivedRangeIndex<long, global::Shop.Order, long> OrderIdDerivedRangeIndexFor<TBounds>(Func<RangeQueryBuilder<long>, TBounds> bounds)
        where TBounds : struct, IRangeQueryBuilder<long>
        => Cache.FindDerivedWindow("OrderId", bounds) is { } window
            ? new(window, Cache.HasDerivedIndex("OrderId", DerivedIndexUse.Range) ? OrderIdDerivedRangeIndex : null)
            : new(null, OrderIdDerivedRangeIndex);

    /// <summary>The index WithoutOrderId uses for <paramref name="value"/>.</summary>
    [global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)]
    public CacheKeySetIndex<long, global::Shop.Order> OrderIdDerivedNotEqualIndexFor(long value)
        => Cache.GetDerivedNotEqual("OrderId", value, "OrderCache");

    /// <summary>Stores a row under its key, as of now.</summary>
    public void AddOrUpdate(global::Shop.Order document)
        => Cache.AddOrUpdate(document.Id, Taken(document), Now());

    /// <summary>Stores a row under its key, as of <paramref name="timestamp"/> in Unix milliseconds.</summary>
    public void AddOrUpdate(global::Shop.Order document, long timestamp)
        => Cache.AddOrUpdate(document.Id, Taken(document), timestamp);

    /// <summary>
    /// Stores a row under its key, as of now, and gives the row it replaced. Returns false, and stores nothing, when
    /// the cache holds an equal row.
    /// </summary>
    public bool AddOrUpdate(global::Shop.Order document, out global::Shop.Order? oldDocument)
        => Cache.AddOrUpdate(document.Id, Taken(document), Now(), out oldDocument);

    /// <summary>
    /// Stores a row under its key, as of <paramref name="timestamp"/> in Unix milliseconds, and gives the row it
    /// replaced. Returns false, and stores nothing, when the cache holds an equal row.
    /// </summary>
    public bool AddOrUpdate(global::Shop.Order document, long timestamp, out global::Shop.Order? oldDocument)
        => Cache.AddOrUpdate(document.Id, Taken(document), timestamp, out oldDocument);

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

    /// <summary>
    /// Stores a row under its key, as of now. If the cache holds no equal row, <paramref name="onWrite"/> gets the row
    /// about to be stored, to edit it, and the row it replaces, or null for a new key. It runs at most once, under the
    /// store's lock: it must not use the cache. If it changes the key or throws, nothing is stored. Returns whether the row
    /// was stored.
    /// </summary>
    /// <exception cref="global::System.InvalidOperationException"><paramref name="onWrite"/> changed the key.</exception>
    public bool AddOrUpdate(global::Shop.OrderUpdate document, Action<global::Shop.OrderUpdate, global::Shop.Order?> onWrite)
        => AddOrUpdate(document, Now(), onWrite, out _);

    /// <summary>
    /// Stores a row as of <paramref name="timestamp"/> in Unix milliseconds, and gives the row it replaced. <paramref
    /// name="onWrite"/> edits it first, as in the overload without a timestamp.
    /// </summary>
    /// <exception cref="global::System.InvalidOperationException"><paramref name="onWrite"/> changed the key.</exception>
    public bool AddOrUpdate(global::Shop.OrderUpdate document, long timestamp, Action<global::Shop.OrderUpdate, global::Shop.Order?> onWrite, out global::Shop.Order? oldDocument)
    {
        ArgumentNullException.ThrowIfNull(onWrite);
        return AddOrUpdate(document, timestamp, onWrite, static (next, current, call) => call(next, current), out oldDocument);
    }

    /// <summary>
    /// Stores a row as of now. <paramref name="onWrite"/> edits it first, as in the overload without <paramref
    /// name="state"/>, which it is given so that it need not capture anything.
    /// </summary>
    /// <exception cref="global::System.InvalidOperationException"><paramref name="onWrite"/> changed the key.</exception>
    public bool AddOrUpdate<TState>(global::Shop.OrderUpdate document, TState state, Action<global::Shop.OrderUpdate, global::Shop.Order?, TState> onWrite)
        => AddOrUpdate(document, Now(), state, onWrite, out _);

    /// <summary>
    /// Stores a row as of <paramref name="timestamp"/> in Unix milliseconds, and gives the row it replaced. <paramref
    /// name="onWrite"/> edits it first, as in the overload without <paramref name="state"/>.
    /// </summary>
    /// <exception cref="global::System.InvalidOperationException"><paramref name="onWrite"/> changed the key.</exception>
    public bool AddOrUpdate<TState>(global::Shop.OrderUpdate document, long timestamp, TState state, Action<global::Shop.OrderUpdate, global::Shop.Order?, TState> onWrite, out global::Shop.Order? oldDocument)
    {
        ArgumentNullException.ThrowIfNull(onWrite);
        var key = document.Id;
        return Cache.AddOrUpdate(key, Taken(document), timestamp, (key, onWrite, state), static (next, current, call) =>
        {
            // The store hands back the object it was given.
            var update = Unsafe.As<global::Shop.OrderUpdate>(next);
            call.onWrite(update, current, call.state);
            update.__TakeEdits();
            if (!EqualityComparer<long>.Default.Equals(update.Id, call.key))
                throw new InvalidOperationException("The onWrite callback changed the key of the Order it was given. Nothing was stored.");
        }, out oldDocument);
    }

    private static global::Shop.Order Taken(global::Shop.Order document)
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

    static void global::Prague.Kafka.IKafkaConfigurable<OrderCache>.ConfigureTopic(OrderCache cache, string topicName)
        => cache._topic = topicName;

    static void global::Prague.Kafka.IKafkaConfigurable<OrderCache>.ConfigurePartitionCount(OrderCache cache, int partitionCount)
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
            global::Shop.Order.Derich(row, headers);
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
                Value = global::Prague.Kafka.Generated.CacheSerde<global::Shop.Order>.Serialize(row),
                Headers = written,
            });
        }
        var bytes = global::MessagePack.MessagePackSerializer.Serialize(records, global::Prague.Kafka.PragueMessagePack.Options);
        if (global::System.IO.Path.GetDirectoryName(path) is { Length: > 0 } directory)
            global::System.IO.Directory.CreateDirectory(directory);
        global::System.IO.File.WriteAllBytes(path, bytes);
    }

    private global::Prague.Kafka.IO.KafkaCacheProducer? _producer;

    static void global::Prague.Kafka.IKafkaProducerConfigurable<OrderCache>.ConfigureProducer(OrderCache cache, global::Prague.Kafka.IO.KafkaCacheProducer producer)
        => cache._producer = producer;

    /// <summary>
    /// Stores a row as of now, and produces it when the cache did not hold an equal one. A row that replaces another
    /// goes to that one's partition, and the producer chooses a new key's.
    /// </summary>
    public void AddOrUpdateAndProduce(global::Shop.Order document)
        => AddOrUpdateAndProduce(PersistenceInfo.UnknownPartition, document, false);

    /// <summary>
    /// Stores a row as of now, and produces it. Unless <paramref name="force"/> is true, a row the cache holds an equal
    /// of is not produced.
    /// </summary>
    public void AddOrUpdateAndProduce(global::Shop.Order document, bool force)
        => AddOrUpdateAndProduce(PersistenceInfo.UnknownPartition, document, force);

    /// <summary>
    /// Stores a row as of now, and produces it to <paramref name="partition"/> when the cache did not hold an equal one.
    /// </summary>
    /// <exception cref="global::System.ArgumentOutOfRangeException">The topic has no such partition.</exception>
    /// <exception cref="global::System.InvalidOperationException">The key is stored on another partition.</exception>
    public void AddOrUpdateAndProduce(int partition, global::Shop.Order document)
        => AddOrUpdateAndProduce(partition, document, false);

    /// <summary>
    /// Stores a row as of now, and produces it to <paramref name="partition"/>. Unless <paramref name="force"/> is true,
    /// a row the cache holds an equal of is not produced.
    /// </summary>
    /// <exception cref="global::System.ArgumentOutOfRangeException">The topic has no such partition.</exception>
    /// <exception cref="global::System.InvalidOperationException">The key is stored on another partition.</exception>
    public void AddOrUpdateAndProduce(int partition, global::Shop.Order document, bool force)
    {
        var key = document.Id;
        partition = Route(key, partition, document);
        if (Cache.AddOrUpdate(key, Taken(document)) || force)
            Producer.Produce(Topic, partition, key, document);
    }

    /// <summary>
    /// Stores a row as of now, and produces it when the cache did not hold an equal one. <paramref name="onWrite"/> edits
    /// it first, as in AddOrUpdate, and the message carries the edit.
    /// </summary>
    /// <exception cref="global::System.InvalidOperationException"><paramref name="onWrite"/> changed the key.</exception>
    public void AddOrUpdateAndProduce(global::Shop.OrderUpdate document, Action<global::Shop.OrderUpdate, global::Shop.Order?> onWrite)
        => AddOrUpdateAndProduce(PersistenceInfo.UnknownPartition, document, onWrite);

    /// <summary>
    /// Stores a row as of now, and produces it to <paramref name="partition"/> when the cache did not hold an equal one.
    /// <paramref name="onWrite"/> edits it first, as in AddOrUpdate, and the message carries the edit.
    /// </summary>
    /// <exception cref="global::System.ArgumentOutOfRangeException">The topic has no such partition.</exception>
    /// <exception cref="global::System.InvalidOperationException">The key is stored on another partition, or <paramref name="onWrite"/> changed it.</exception>
    public void AddOrUpdateAndProduce(int partition, global::Shop.OrderUpdate document, Action<global::Shop.OrderUpdate, global::Shop.Order?> onWrite)
    {
        var key = document.Id;
        partition = Route(key, partition, document);
        if (AddOrUpdate(document, onWrite))
            Producer.Produce(Topic, partition, key, (global::Shop.Order)document);
    }

    /// <summary>
    /// Stores a row as of now, and produces it when the cache did not hold an equal one. <paramref name="onWrite"/> edits
    /// it first, given <paramref name="state"/> so that it need not capture anything.
    /// </summary>
    /// <exception cref="global::System.InvalidOperationException"><paramref name="onWrite"/> changed the key.</exception>
    public void AddOrUpdateAndProduce<TState>(global::Shop.OrderUpdate document, TState state, Action<global::Shop.OrderUpdate, global::Shop.Order?, TState> onWrite)
        => AddOrUpdateAndProduce(PersistenceInfo.UnknownPartition, document, state, onWrite);

    /// <summary>
    /// Stores a row as of now, and produces it to <paramref name="partition"/> when the cache did not hold an equal one.
    /// <paramref name="onWrite"/> edits it first, given <paramref name="state"/> so that it need not capture anything.
    /// </summary>
    /// <exception cref="global::System.ArgumentOutOfRangeException">The topic has no such partition.</exception>
    /// <exception cref="global::System.InvalidOperationException">The key is stored on another partition, or <paramref name="onWrite"/> changed it.</exception>
    public void AddOrUpdateAndProduce<TState>(int partition, global::Shop.OrderUpdate document, TState state, Action<global::Shop.OrderUpdate, global::Shop.Order?, TState> onWrite)
    {
        var key = document.Id;
        partition = Route(key, partition, document);
        if (AddOrUpdate(document, state, onWrite))
            Producer.Produce(Topic, partition, key, (global::Shop.Order)document);
    }

    /// <summary>
    /// Removes the row under <paramref name="key"/> and produces its deletion, which is produced even when the cache
    /// holds no such row. Returns whether it held one.
    /// </summary>
    public bool RemoveAndProduce(long key) => RemoveAndProduce(PersistenceInfo.UnknownPartition, key);

    /// <summary>
    /// Removes the row under <paramref name="key"/> and produces its deletion to <paramref name="partition"/>, even when
    /// the cache holds no such row. Returns whether it held one.
    /// </summary>
    /// <exception cref="global::System.ArgumentOutOfRangeException">The topic has no such partition.</exception>
    /// <exception cref="global::System.InvalidOperationException">The key is stored on another partition.</exception>
    public bool RemoveAndProduce(int partition, long key)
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
    public void Produce(global::Shop.Order document) => Produce(PersistenceInfo.UnknownPartition, document);

    /// <summary>Produces a row to <paramref name="partition"/>, which is not checked, and leaves this cache as it is.</summary>
    public void Produce(int partition, global::Shop.Order document) => Producer.Produce(Topic, partition, document.Id, Taken(document));

    /// <summary>
    /// Produces the deletion of <paramref name="key"/> and leaves this cache as it is. The consumer drops what its own
    /// process produced, so the cache keeps the row.
    /// </summary>
    public void ProduceDelete(long key) => ProduceDelete(PersistenceInfo.UnknownPartition, key);

    /// <summary>
    /// Produces the deletion of <paramref name="key"/> to <paramref name="partition"/>, which is not checked, and leaves
    /// this cache as it is.
    /// </summary>
    public void ProduceDelete(int partition, long key) => Producer.Delete(Topic, partition, key);

    /// <summary>
    /// Produces every row the cache holds, and returns how many. It is for repairing a topic: it locks the whole store
    /// while it copies the rows, and does not wait for their delivery.
    /// </summary>
    public int ForceProduceAll()
    {
        var producer = Producer;
        using var rows = Cache.Query().ExecutePooled();
        for (var i = 0; i < rows.Count; i++)
            producer.Produce(Topic, rows[i].__PragueMetadata__.Partition, rows[i].Id, rows[i]);
        return rows.Count;
    }

    private global::Prague.Kafka.IO.KafkaCacheProducer Producer
        => _producer ?? throw new global::System.InvalidOperationException("OrderCache has no producer: it is not registered as a cache that Kafka feeds.");

    // The row remembers its partition, so that the next write of its key finds it.
    private int Route(long key, int partition, global::Shop.Order document)
    {
        partition = PartitionOf(key, partition);
        var origin = document.__PragueMetadata__;
        ((IPragueMetadataSettable)document).SetPragueMetadata(origin.Timestamp, origin.Offset, partition);
        return partition;
    }

    private int PartitionOf(long key, int requested)
    {
        var stored = Cache.TryGet(key, out var resident) ? resident.__PragueMetadata__.Partition : PersistenceInfo.UnknownPartition;
        return global::Prague.Kafka.Generated.PartitionRouting.Resolve(requested, stored, _partitionCount, Topic);
    }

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
            new("Reference", typeof(global::System.Guid), "Guid", false, QueryOperations.Equals | QueryOperations.Range),
            new("Placed", typeof(global::System.DateTime), "DateTime", false, QueryOperations.Equals | QueryOperations.Range),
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
            new("RawId", typeof(global::System.Guid), "Guid", false, QueryOperations.Equals | QueryOperations.Range),
            new("Token", typeof(string), "string", false, QueryOperations.Equals | QueryOperations.Range),
            new("Ignored", typeof(string), "string", false, QueryOperations.Equals | QueryOperations.Range),
            new("Place", typeof(Geo), "Geo", false, QueryOperations.Equals),
            new("RegionCode", typeof(Region), "Region", false, QueryOperations.Equals),
            new("Region", typeof(string), "string", false, QueryOperations.Equals | QueryOperations.Range),
            new("Tenant", typeof(string), "string", false, QueryOperations.Equals),
            new("Tier", typeof(int), "int", false, QueryOperations.Equals | QueryOperations.Range),
            new("Trace", typeof(long?), "long?", false, QueryOperations.Equals),
            new("Request", typeof(global::System.Guid?), "Guid?", false, QueryOperations.Equals),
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
                return Compare<global::System.Guid>(param, static row => row.Reference);
            if (Named(param, "placed"))
                return Compare<global::System.DateTime>(param, static row => row.Placed);
            if (Named(param, "rawid"))
                return Compare<global::System.Guid>(param, static row => row.RawId);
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
                return Compare<global::System.Guid>(param, static row => row.Request);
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

/// <summary>The filters of a OrderCache query, over its key and its own indexes, and its joins.</summary>
public static class OrderCacheQueryExtensions
{
    extension<TDiscriminator, TExecutor, TResolverChain, TResult>(
        in CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.Order, TResolverChain, TResult> builder)
        where TDiscriminator : struct, global::Prague.Core.TypeSystem.IIndexNarrower, global::Prague.Core.TypeSystem.ICacheCarrier<OrderCache>
        where TExecutor : struct, ICandidatesExecutor<long, global::Shop.Order>, ICandidatesFilterer<long, global::Shop.Order>
        where TResolverChain : struct, IResolvers
    {
        /// <summary>Keeps the rows whose Key is <paramref name="value"/>; null keeps every row.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.Order, TResolverChain, TResult> WithKey(long? value)
            => value is { } some ? Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder).Cache.KeyIndex, some) : builder;

        /// <summary>Keeps the rows whose Key is one of <paramref name="values"/>; none keeps every row.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.Order, TResolverChain, TResult> WithKey(ReadOnlySpan<long> values)
            => values.Length > 0 ? Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder).Cache.KeyIndex, values) : builder;

        /// <summary>Keeps the rows whose Key is one of <paramref name="values"/>; null or none keeps every row.</summary>
        [OverloadResolutionPriority(-1)]
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.Order, TResolverChain, TResult> WithKey(List<long>? values)
            => values?.Count > 0 ? Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder).Cache.KeyIndex, global::System.Runtime.InteropServices.CollectionsMarshal.AsSpan(values)) : builder;

        /// <summary>Keeps the rows whose Key is one of <paramref name="values"/>, read once, now; null or none keeps every row.</summary>
        [OverloadResolutionPriority(-2)]
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.Order, TResolverChain, TResult> WithKey(IReadOnlyCollection<long>? values)
            => values?.Count > 0 ? Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder).Cache.KeyIndex, values) : builder;

        /// <summary>Keeps the rows whose Id is <paramref name="value"/>; null keeps every row.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.Order, TResolverChain, TResult> WithId(long? value)
            => value is { } some ? Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder).Cache.KeyIndex, some) : builder;

        /// <summary>Keeps the rows whose Id is one of <paramref name="values"/>; none keeps every row.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.Order, TResolverChain, TResult> WithId(ReadOnlySpan<long> values)
            => values.Length > 0 ? Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder).Cache.KeyIndex, values) : builder;

        /// <summary>Keeps the rows whose Id is one of <paramref name="values"/>; null or none keeps every row.</summary>
        [OverloadResolutionPriority(-1)]
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.Order, TResolverChain, TResult> WithId(List<long>? values)
            => values?.Count > 0 ? Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder).Cache.KeyIndex, global::System.Runtime.InteropServices.CollectionsMarshal.AsSpan(values)) : builder;

        /// <summary>Keeps the rows whose Id is one of <paramref name="values"/>, read once, now; null or none keeps every row.</summary>
        [OverloadResolutionPriority(-2)]
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.Order, TResolverChain, TResult> WithId(IReadOnlyCollection<long>? values)
            => values?.Count > 0 ? Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder).Cache.KeyIndex, values) : builder;
    }

    [MethodImpl(MethodImplOptions.AggressiveInlining)]
    private static OrderCache CacheOf<TDiscriminator, TExecutor, TResolverChain, TResult>(
        in CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.Order, TResolverChain, TResult> builder)
        where TDiscriminator : struct, global::Prague.Core.TypeSystem.ICacheCarrier<OrderCache>
        where TExecutor : struct, ICandidatesExecutor<long, global::Shop.Order>
        where TResolverChain : struct, IResolvers
        => CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.Order, TResolverChain, TResult>
            .GetDiscriminator(ref Unsafe.AsRef(in builder)).Cache;
}

/// <summary>The filters of a prepared OrderCache query, over its key and its own indexes.</summary>
public static class OrderCachePreparedQueryExtensions
{
    extension<TDiscriminator, TArgs, TChain, TResolverChain, TResult>(
        in CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, TChain>, long, global::Shop.Order, TResolverChain, TResult> builder)
        where TDiscriminator : struct, global::Prague.Core.TypeSystem.IIndexNarrower, global::Prague.Core.TypeSystem.ICacheCarrier<OrderCache>
        where TChain : struct, INarrowerChain<long, global::Shop.Order, TArgs>
        where TResolverChain : struct, IResolvers
        where TArgs : struct
    {
        /// <summary>Keeps the rows whose Key is <paramref name="value"/>.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, UniqueIndexEq<long, global::Shop.Order, long, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithKey(long value)
            => builder.UseIndex(CacheOf(in builder).Cache.KeyIndex, value);

        /// <summary>Keeps the rows whose Key is the value <paramref name="selector"/> takes from the arguments of an execution.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, UniqueIndexEqArg<long, global::Shop.Order, long, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithKey(Func<TArgs, long> selector)
            => builder.UseIndex(CacheOf(in builder).Cache.KeyIndex, selector);

        /// <summary>Keeps the rows whose Key is one of <paramref name="values"/>; an empty set keeps no row.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, UniqueIndexIn<long, global::Shop.Order, long, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithKey(ReadOnlyMemory<long> values)
            => builder.UseIndex(CacheOf(in builder).Cache.KeyIndex, values);

        /// <summary>Keeps the rows whose Key is one of <paramref name="values"/>; an empty array keeps no row.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, UniqueIndexIn<long, global::Shop.Order, long, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithKey(long[] values)
            => builder.UseIndex(CacheOf(in builder).Cache.KeyIndex, values);

        /// <summary>Keeps the rows whose Key is one of the values <paramref name="selector"/> takes from the arguments of an execution.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, UniqueIndexInArg<long, global::Shop.Order, long, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithKey(Func<TArgs, ReadOnlyMemory<long>> selector)
            => builder.UseIndex(CacheOf(in builder).Cache.KeyIndex, selector);

        /// <summary>Keeps the rows whose Key is one of <paramref name="values"/>, copied now; an empty collection keeps no row.</summary>
        [OverloadResolutionPriority(-2)]
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, UniqueIndexIn<long, global::Shop.Order, long, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithKey(IReadOnlyCollection<long> values)
            => builder.UseIndex(CacheOf(in builder).Cache.KeyIndex, values);

        /// <summary>Keeps the rows whose Id is <paramref name="value"/>.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, UniqueIndexEq<long, global::Shop.Order, long, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithId(long value)
            => builder.UseIndex(CacheOf(in builder).Cache.KeyIndex, value);

        /// <summary>Keeps the rows whose Id is the value <paramref name="selector"/> takes from the arguments of an execution.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, UniqueIndexEqArg<long, global::Shop.Order, long, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithId(Func<TArgs, long> selector)
            => builder.UseIndex(CacheOf(in builder).Cache.KeyIndex, selector);

        /// <summary>Keeps the rows whose Id is one of <paramref name="values"/>; an empty set keeps no row.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, UniqueIndexIn<long, global::Shop.Order, long, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithId(ReadOnlyMemory<long> values)
            => builder.UseIndex(CacheOf(in builder).Cache.KeyIndex, values);

        /// <summary>Keeps the rows whose Id is one of <paramref name="values"/>; an empty array keeps no row.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, UniqueIndexIn<long, global::Shop.Order, long, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithId(long[] values)
            => builder.UseIndex(CacheOf(in builder).Cache.KeyIndex, values);

        /// <summary>Keeps the rows whose Id is one of the values <paramref name="selector"/> takes from the arguments of an execution.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, UniqueIndexInArg<long, global::Shop.Order, long, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithId(Func<TArgs, ReadOnlyMemory<long>> selector)
            => builder.UseIndex(CacheOf(in builder).Cache.KeyIndex, selector);

        /// <summary>Keeps the rows whose Id is one of <paramref name="values"/>, copied now; an empty collection keeps no row.</summary>
        [OverloadResolutionPriority(-2)]
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, UniqueIndexIn<long, global::Shop.Order, long, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithId(IReadOnlyCollection<long> values)
            => builder.UseIndex(CacheOf(in builder).Cache.KeyIndex, values);
    }

    [MethodImpl(MethodImplOptions.AggressiveInlining)]
    private static OrderCache CacheOf<TDiscriminator, TExecutor, TResolverChain, TResult>(
        in CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.Order, TResolverChain, TResult> builder)
        where TDiscriminator : struct, global::Prague.Core.TypeSystem.ICacheCarrier<OrderCache>
        where TExecutor : struct, ICandidatesExecutor<long, global::Shop.Order>
        where TResolverChain : struct, IResolvers
        => CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.Order, TResolverChain, TResult>
            .GetDiscriminator(ref Unsafe.AsRef(in builder)).Cache;
}

/// <summary>The filters of a OrderCache query over the indexes the executable registers.</summary>
public static class OrderCacheDerivedQueryExtensions
{
    extension<TDiscriminator, TExecutor, TResolverChain, TResult>(
        in CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.Order, TResolverChain, TResult> builder)
        where TDiscriminator : struct, global::Prague.Core.TypeSystem.IIndexNarrower, global::Prague.Core.TypeSystem.ICacheCarrier<OrderCache>
        where TExecutor : struct, ICandidatesExecutor<long, global::Shop.Order>, ICandidatesFilterer<long, global::Shop.Order>
        where TResolverChain : struct, IResolvers
    {
        /// <summary>Keeps the rows whose Name is <paramref name="value"/>; null keeps every row.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.Order, TResolverChain, TResult> WithName(string? value)
            => value is { } some ? Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder).NameDerivedIndex, some) : builder;

        /// <summary>Keeps the rows whose Name is one of <paramref name="values"/>; none keeps every row.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.Order, TResolverChain, TResult> WithName(ReadOnlySpan<string> values)
            => values.Length > 0 ? Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder).NameDerivedIndex, values) : builder;

        /// <summary>Keeps the rows whose Name is one of <paramref name="values"/>; null or none keeps every row.</summary>
        [OverloadResolutionPriority(-1)]
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.Order, TResolverChain, TResult> WithName(List<string>? values)
            => values?.Count > 0 ? Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder).NameDerivedIndex, global::System.Runtime.InteropServices.CollectionsMarshal.AsSpan(values)) : builder;

        /// <summary>Keeps the rows whose Name is one of <paramref name="values"/>, read once, now; null or none keeps every row.</summary>
        [OverloadResolutionPriority(-2)]
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.Order, TResolverChain, TResult> WithName(IReadOnlyCollection<string>? values)
            => values?.Count > 0 ? Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder).NameDerivedIndex, values) : builder;

        /// <summary>Keeps the rows whose Name is within <paramref name="bounds"/>, <c>bounds =&gt; bounds.Gte(from).Lt(to)</c>.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.Order, TResolverChain, TResult> WithName<TBounds>(Func<RangeQueryBuilder<string>, TBounds> bounds)
            where TBounds : struct, IRangeQueryBuilder<string>
        {
            var index = CacheOf(in builder).NameDerivedRangeIndexFor(bounds);
            return index.Window is { } window ? Unsafe.AsRef(in builder).UseIndex(window) : Unsafe.AsRef(in builder).UseIndex(index.Range!, bounds);
        }

        /// <summary>Keeps the rows whose Name is within the bounds <paramref name="bounds"/> makes from <paramref name="args"/>.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.Order, TResolverChain, TResult> WithName<TBounds, TArgs>(Func<RangeQueryBuilder<string>, TArgs, TBounds> bounds, TArgs args)
            where TBounds : struct, IRangeQueryBuilder<string>
            => Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder).NameDerivedRangeIndex, bounds, args);

        /// <summary>Keeps the rows whose Name is not <paramref name="value"/>, which must be a constant.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.Order, TResolverChain, TResult> WithoutName(string value)
            => Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder).NameDerivedNotEqualIndexFor(value));

        /// <summary>Keeps the rows whose Note is <paramref name="value"/>; null keeps every row.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.Order, TResolverChain, TResult> WithNote(string? value)
            => value is { } some ? Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder).NoteDerivedIndex, some) : builder;

        /// <summary>Keeps the rows whose Note is one of <paramref name="values"/>; none keeps every row.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.Order, TResolverChain, TResult> WithNote(ReadOnlySpan<string> values)
            => values.Length > 0 ? Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder).NoteDerivedIndex, values) : builder;

        /// <summary>Keeps the rows whose Note is one of <paramref name="values"/>; null or none keeps every row.</summary>
        [OverloadResolutionPriority(-1)]
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.Order, TResolverChain, TResult> WithNote(List<string>? values)
            => values?.Count > 0 ? Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder).NoteDerivedIndex, global::System.Runtime.InteropServices.CollectionsMarshal.AsSpan(values)) : builder;

        /// <summary>Keeps the rows whose Note is one of <paramref name="values"/>, read once, now; null or none keeps every row.</summary>
        [OverloadResolutionPriority(-2)]
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.Order, TResolverChain, TResult> WithNote(IReadOnlyCollection<string>? values)
            => values?.Count > 0 ? Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder).NoteDerivedIndex, values) : builder;

        /// <summary>Keeps the rows whose Note is within <paramref name="bounds"/>, <c>bounds =&gt; bounds.Gte(from).Lt(to)</c>.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.Order, TResolverChain, TResult> WithNote<TBounds>(Func<RangeQueryBuilder<string>, TBounds> bounds)
            where TBounds : struct, IRangeQueryBuilder<string>
        {
            var index = CacheOf(in builder).NoteDerivedRangeIndexFor(bounds);
            return index.Window is { } window ? Unsafe.AsRef(in builder).UseIndex(window) : Unsafe.AsRef(in builder).UseIndex(index.Range!, bounds);
        }

        /// <summary>Keeps the rows whose Note is within the bounds <paramref name="bounds"/> makes from <paramref name="args"/>.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.Order, TResolverChain, TResult> WithNote<TBounds, TArgs>(Func<RangeQueryBuilder<string>, TArgs, TBounds> bounds, TArgs args)
            where TBounds : struct, IRangeQueryBuilder<string>
            => Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder).NoteDerivedRangeIndex, bounds, args);

        /// <summary>Keeps the rows that have a Note.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.Order, TResolverChain, TResult> WithNote()
            => Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder).NoteDerivedHasValueIndex);

        /// <summary>Keeps the rows that have no Note.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.Order, TResolverChain, TResult> WithoutNote()
            => Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder).NoteDerivedNoValueIndex);

        /// <summary>Keeps the rows whose Note is not <paramref name="value"/>, which must be a constant.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.Order, TResolverChain, TResult> WithoutNote(string value)
            => Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder).NoteDerivedNotEqualIndexFor(value));

        /// <summary>Keeps the rows whose Currency is <paramref name="value"/>; null keeps every row.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.Order, TResolverChain, TResult> WithCurrency(string? value)
            => value is { } some ? Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder).CurrencyDerivedIndex, some) : builder;

        /// <summary>Keeps the rows whose Currency is one of <paramref name="values"/>; none keeps every row.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.Order, TResolverChain, TResult> WithCurrency(ReadOnlySpan<string> values)
            => values.Length > 0 ? Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder).CurrencyDerivedIndex, values) : builder;

        /// <summary>Keeps the rows whose Currency is one of <paramref name="values"/>; null or none keeps every row.</summary>
        [OverloadResolutionPriority(-1)]
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.Order, TResolverChain, TResult> WithCurrency(List<string>? values)
            => values?.Count > 0 ? Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder).CurrencyDerivedIndex, global::System.Runtime.InteropServices.CollectionsMarshal.AsSpan(values)) : builder;

        /// <summary>Keeps the rows whose Currency is one of <paramref name="values"/>, read once, now; null or none keeps every row.</summary>
        [OverloadResolutionPriority(-2)]
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.Order, TResolverChain, TResult> WithCurrency(IReadOnlyCollection<string>? values)
            => values?.Count > 0 ? Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder).CurrencyDerivedIndex, values) : builder;

        /// <summary>Keeps the rows whose Currency is within <paramref name="bounds"/>, <c>bounds =&gt; bounds.Gte(from).Lt(to)</c>.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.Order, TResolverChain, TResult> WithCurrency<TBounds>(Func<RangeQueryBuilder<string>, TBounds> bounds)
            where TBounds : struct, IRangeQueryBuilder<string>
        {
            var index = CacheOf(in builder).CurrencyDerivedRangeIndexFor(bounds);
            return index.Window is { } window ? Unsafe.AsRef(in builder).UseIndex(window) : Unsafe.AsRef(in builder).UseIndex(index.Range!, bounds);
        }

        /// <summary>Keeps the rows whose Currency is within the bounds <paramref name="bounds"/> makes from <paramref name="args"/>.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.Order, TResolverChain, TResult> WithCurrency<TBounds, TArgs>(Func<RangeQueryBuilder<string>, TArgs, TBounds> bounds, TArgs args)
            where TBounds : struct, IRangeQueryBuilder<string>
            => Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder).CurrencyDerivedRangeIndex, bounds, args);

        /// <summary>Keeps the rows whose Currency is not <paramref name="value"/>, which must be a constant.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.Order, TResolverChain, TResult> WithoutCurrency(string value)
            => Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder).CurrencyDerivedNotEqualIndexFor(value));

        /// <summary>Keeps the rows whose Priority is <paramref name="value"/>; null keeps every row.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.Order, TResolverChain, TResult> WithPriority(int? value)
            => value is { } some ? Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder).PriorityDerivedIndex, some) : builder;

        /// <summary>Keeps the rows whose Priority is one of <paramref name="values"/>; none keeps every row.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.Order, TResolverChain, TResult> WithPriority(ReadOnlySpan<int> values)
            => values.Length > 0 ? Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder).PriorityDerivedIndex, values) : builder;

        /// <summary>Keeps the rows whose Priority is one of <paramref name="values"/>; null or none keeps every row.</summary>
        [OverloadResolutionPriority(-1)]
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.Order, TResolverChain, TResult> WithPriority(List<int>? values)
            => values?.Count > 0 ? Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder).PriorityDerivedIndex, global::System.Runtime.InteropServices.CollectionsMarshal.AsSpan(values)) : builder;

        /// <summary>Keeps the rows whose Priority is one of <paramref name="values"/>, read once, now; null or none keeps every row.</summary>
        [OverloadResolutionPriority(-2)]
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.Order, TResolverChain, TResult> WithPriority(IReadOnlyCollection<int>? values)
            => values?.Count > 0 ? Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder).PriorityDerivedIndex, values) : builder;

        /// <summary>Keeps the rows whose Priority is within <paramref name="bounds"/>, <c>bounds =&gt; bounds.Gte(from).Lt(to)</c>.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.Order, TResolverChain, TResult> WithPriority<TBounds>(Func<RangeQueryBuilder<int>, TBounds> bounds)
            where TBounds : struct, IRangeQueryBuilder<int>
        {
            var index = CacheOf(in builder).PriorityDerivedRangeIndexFor(bounds);
            return index.Window is { } window ? Unsafe.AsRef(in builder).UseIndex(window) : Unsafe.AsRef(in builder).UseIndex(index.Range!, bounds);
        }

        /// <summary>Keeps the rows whose Priority is within the bounds <paramref name="bounds"/> makes from <paramref name="args"/>.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.Order, TResolverChain, TResult> WithPriority<TBounds, TArgs>(Func<RangeQueryBuilder<int>, TArgs, TBounds> bounds, TArgs args)
            where TBounds : struct, IRangeQueryBuilder<int>
            => Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder).PriorityDerivedRangeIndex, bounds, args);

        /// <summary>Keeps the rows whose Priority is not <paramref name="value"/>, which must be a constant.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.Order, TResolverChain, TResult> WithoutPriority(int value)
            => Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder).PriorityDerivedNotEqualIndexFor(value));

        /// <summary>Keeps the rows whose Status is <paramref name="value"/>; null keeps every row.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.Order, TResolverChain, TResult> WithStatus(global::Shop.Status? value)
            => value is { } some ? Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder).StatusDerivedIndex, some) : builder;

        /// <summary>Keeps the rows whose Status is one of <paramref name="values"/>; none keeps every row.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.Order, TResolverChain, TResult> WithStatus(ReadOnlySpan<global::Shop.Status> values)
            => values.Length > 0 ? Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder).StatusDerivedIndex, values) : builder;

        /// <summary>Keeps the rows whose Status is one of <paramref name="values"/>; null or none keeps every row.</summary>
        [OverloadResolutionPriority(-1)]
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.Order, TResolverChain, TResult> WithStatus(List<global::Shop.Status>? values)
            => values?.Count > 0 ? Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder).StatusDerivedIndex, global::System.Runtime.InteropServices.CollectionsMarshal.AsSpan(values)) : builder;

        /// <summary>Keeps the rows whose Status is one of <paramref name="values"/>, read once, now; null or none keeps every row.</summary>
        [OverloadResolutionPriority(-2)]
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.Order, TResolverChain, TResult> WithStatus(IReadOnlyCollection<global::Shop.Status>? values)
            => values?.Count > 0 ? Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder).StatusDerivedIndex, values) : builder;

        /// <summary>Keeps the rows whose Status is not <paramref name="value"/>, which must be a constant.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.Order, TResolverChain, TResult> WithoutStatus(global::Shop.Status value)
            => Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder).StatusDerivedNotEqualIndexFor(value));

        /// <summary>Keeps the rows whose Previous is <paramref name="value"/>; null keeps every row.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.Order, TResolverChain, TResult> WithPrevious(global::Shop.Status? value)
            => value is { } some ? Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder).PreviousDerivedIndex, some) : builder;

        /// <summary>Keeps the rows whose Previous is one of <paramref name="values"/>; none keeps every row.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.Order, TResolverChain, TResult> WithPrevious(ReadOnlySpan<global::Shop.Status> values)
            => values.Length > 0 ? Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder).PreviousDerivedIndex, values) : builder;

        /// <summary>Keeps the rows whose Previous is one of <paramref name="values"/>; null or none keeps every row.</summary>
        [OverloadResolutionPriority(-1)]
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.Order, TResolverChain, TResult> WithPrevious(List<global::Shop.Status>? values)
            => values?.Count > 0 ? Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder).PreviousDerivedIndex, global::System.Runtime.InteropServices.CollectionsMarshal.AsSpan(values)) : builder;

        /// <summary>Keeps the rows whose Previous is one of <paramref name="values"/>, read once, now; null or none keeps every row.</summary>
        [OverloadResolutionPriority(-2)]
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.Order, TResolverChain, TResult> WithPrevious(IReadOnlyCollection<global::Shop.Status>? values)
            => values?.Count > 0 ? Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder).PreviousDerivedIndex, values) : builder;

        /// <summary>Keeps the rows that have a Previous.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.Order, TResolverChain, TResult> WithPrevious()
            => Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder).PreviousDerivedHasValueIndex);

        /// <summary>Keeps the rows that have no Previous.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.Order, TResolverChain, TResult> WithoutPrevious()
            => Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder).PreviousDerivedNoValueIndex);

        /// <summary>Keeps the rows whose Previous is not <paramref name="value"/>, which must be a constant.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.Order, TResolverChain, TResult> WithoutPrevious(global::Shop.Status value)
            => Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder).PreviousDerivedNotEqualIndexFor(value));

        /// <summary>Keeps the rows whose Reference is <paramref name="value"/>; null keeps every row.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.Order, TResolverChain, TResult> WithReference(global::System.Guid? value)
            => value is { } some ? Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder).ReferenceDerivedIndex, some) : builder;

        /// <summary>Keeps the rows whose Reference is one of <paramref name="values"/>; none keeps every row.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.Order, TResolverChain, TResult> WithReference(ReadOnlySpan<global::System.Guid> values)
            => values.Length > 0 ? Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder).ReferenceDerivedIndex, values) : builder;

        /// <summary>Keeps the rows whose Reference is one of <paramref name="values"/>; null or none keeps every row.</summary>
        [OverloadResolutionPriority(-1)]
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.Order, TResolverChain, TResult> WithReference(List<global::System.Guid>? values)
            => values?.Count > 0 ? Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder).ReferenceDerivedIndex, global::System.Runtime.InteropServices.CollectionsMarshal.AsSpan(values)) : builder;

        /// <summary>Keeps the rows whose Reference is one of <paramref name="values"/>, read once, now; null or none keeps every row.</summary>
        [OverloadResolutionPriority(-2)]
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.Order, TResolverChain, TResult> WithReference(IReadOnlyCollection<global::System.Guid>? values)
            => values?.Count > 0 ? Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder).ReferenceDerivedIndex, values) : builder;

        /// <summary>Keeps the rows whose Reference is within <paramref name="bounds"/>, <c>bounds =&gt; bounds.Gte(from).Lt(to)</c>.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.Order, TResolverChain, TResult> WithReference<TBounds>(Func<RangeQueryBuilder<global::System.Guid>, TBounds> bounds)
            where TBounds : struct, IRangeQueryBuilder<global::System.Guid>
        {
            var index = CacheOf(in builder).ReferenceDerivedRangeIndexFor(bounds);
            return index.Window is { } window ? Unsafe.AsRef(in builder).UseIndex(window) : Unsafe.AsRef(in builder).UseIndex(index.Range!, bounds);
        }

        /// <summary>Keeps the rows whose Reference is within the bounds <paramref name="bounds"/> makes from <paramref name="args"/>.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.Order, TResolverChain, TResult> WithReference<TBounds, TArgs>(Func<RangeQueryBuilder<global::System.Guid>, TArgs, TBounds> bounds, TArgs args)
            where TBounds : struct, IRangeQueryBuilder<global::System.Guid>
            => Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder).ReferenceDerivedRangeIndex, bounds, args);

        /// <summary>Keeps the rows whose Placed is <paramref name="value"/>; null keeps every row.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.Order, TResolverChain, TResult> WithPlaced(global::System.DateTime? value)
            => value is { } some ? Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder).PlacedDerivedIndex, some) : builder;

        /// <summary>Keeps the rows whose Placed is one of <paramref name="values"/>; none keeps every row.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.Order, TResolverChain, TResult> WithPlaced(ReadOnlySpan<global::System.DateTime> values)
            => values.Length > 0 ? Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder).PlacedDerivedIndex, values) : builder;

        /// <summary>Keeps the rows whose Placed is one of <paramref name="values"/>; null or none keeps every row.</summary>
        [OverloadResolutionPriority(-1)]
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.Order, TResolverChain, TResult> WithPlaced(List<global::System.DateTime>? values)
            => values?.Count > 0 ? Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder).PlacedDerivedIndex, global::System.Runtime.InteropServices.CollectionsMarshal.AsSpan(values)) : builder;

        /// <summary>Keeps the rows whose Placed is one of <paramref name="values"/>, read once, now; null or none keeps every row.</summary>
        [OverloadResolutionPriority(-2)]
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.Order, TResolverChain, TResult> WithPlaced(IReadOnlyCollection<global::System.DateTime>? values)
            => values?.Count > 0 ? Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder).PlacedDerivedIndex, values) : builder;

        /// <summary>Keeps the rows whose Placed is within <paramref name="bounds"/>, <c>bounds =&gt; bounds.Gte(from).Lt(to)</c>.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.Order, TResolverChain, TResult> WithPlaced<TBounds>(Func<RangeQueryBuilder<global::System.DateTime>, TBounds> bounds)
            where TBounds : struct, IRangeQueryBuilder<global::System.DateTime>
        {
            var index = CacheOf(in builder).PlacedDerivedRangeIndexFor(bounds);
            return index.Window is { } window ? Unsafe.AsRef(in builder).UseIndex(window) : Unsafe.AsRef(in builder).UseIndex(index.Range!, bounds);
        }

        /// <summary>Keeps the rows whose Placed is within the bounds <paramref name="bounds"/> makes from <paramref name="args"/>.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.Order, TResolverChain, TResult> WithPlaced<TBounds, TArgs>(Func<RangeQueryBuilder<global::System.DateTime>, TArgs, TBounds> bounds, TArgs args)
            where TBounds : struct, IRangeQueryBuilder<global::System.DateTime>
            => Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder).PlacedDerivedRangeIndex, bounds, args);

        /// <summary>Keeps the rows whose Codes is <paramref name="value"/>; null keeps every row.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.Order, TResolverChain, TResult> WithCodes(int? value)
            => value is { } some ? Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder).CodesDerivedIndex.Forward, some) : builder;

        /// <summary>Keeps the rows whose Codes is one of <paramref name="values"/>; none keeps every row.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.Order, TResolverChain, TResult> WithCodes(ReadOnlySpan<int> values)
            => values.Length > 0 ? Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder).CodesDerivedIndex.Forward, values) : builder;

        /// <summary>Keeps the rows whose Codes is one of <paramref name="values"/>; null or none keeps every row.</summary>
        [OverloadResolutionPriority(-1)]
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.Order, TResolverChain, TResult> WithCodes(List<int>? values)
            => values?.Count > 0 ? Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder).CodesDerivedIndex.Forward, global::System.Runtime.InteropServices.CollectionsMarshal.AsSpan(values)) : builder;

        /// <summary>Keeps the rows whose Codes is one of <paramref name="values"/>, read once, now; null or none keeps every row.</summary>
        [OverloadResolutionPriority(-2)]
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.Order, TResolverChain, TResult> WithCodes(IReadOnlyCollection<int>? values)
            => values?.Count > 0 ? Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder).CodesDerivedIndex.Forward, values) : builder;

        /// <summary>Keeps the rows whose History is <paramref name="value"/>; null keeps every row.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.Order, TResolverChain, TResult> WithHistory(global::Shop.Status? value)
            => value is { } some ? Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder).HistoryDerivedIndex.Forward, some) : builder;

        /// <summary>Keeps the rows whose History is one of <paramref name="values"/>; none keeps every row.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.Order, TResolverChain, TResult> WithHistory(ReadOnlySpan<global::Shop.Status> values)
            => values.Length > 0 ? Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder).HistoryDerivedIndex.Forward, values) : builder;

        /// <summary>Keeps the rows whose History is one of <paramref name="values"/>; null or none keeps every row.</summary>
        [OverloadResolutionPriority(-1)]
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.Order, TResolverChain, TResult> WithHistory(List<global::Shop.Status>? values)
            => values?.Count > 0 ? Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder).HistoryDerivedIndex.Forward, global::System.Runtime.InteropServices.CollectionsMarshal.AsSpan(values)) : builder;

        /// <summary>Keeps the rows whose History is one of <paramref name="values"/>, read once, now; null or none keeps every row.</summary>
        [OverloadResolutionPriority(-2)]
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.Order, TResolverChain, TResult> WithHistory(IReadOnlyCollection<global::Shop.Status>? values)
            => values?.Count > 0 ? Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder).HistoryDerivedIndex.Forward, values) : builder;

        /// <summary>Keeps the rows whose RawId is <paramref name="value"/>; null keeps every row.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.Order, TResolverChain, TResult> WithRawId(global::System.Guid? value)
            => value is { } some ? Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder).RawIdDerivedIndex, some) : builder;

        /// <summary>Keeps the rows whose RawId is one of <paramref name="values"/>; none keeps every row.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.Order, TResolverChain, TResult> WithRawId(ReadOnlySpan<global::System.Guid> values)
            => values.Length > 0 ? Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder).RawIdDerivedIndex, values) : builder;

        /// <summary>Keeps the rows whose RawId is one of <paramref name="values"/>; null or none keeps every row.</summary>
        [OverloadResolutionPriority(-1)]
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.Order, TResolverChain, TResult> WithRawId(List<global::System.Guid>? values)
            => values?.Count > 0 ? Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder).RawIdDerivedIndex, global::System.Runtime.InteropServices.CollectionsMarshal.AsSpan(values)) : builder;

        /// <summary>Keeps the rows whose RawId is one of <paramref name="values"/>, read once, now; null or none keeps every row.</summary>
        [OverloadResolutionPriority(-2)]
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.Order, TResolverChain, TResult> WithRawId(IReadOnlyCollection<global::System.Guid>? values)
            => values?.Count > 0 ? Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder).RawIdDerivedIndex, values) : builder;

        /// <summary>Keeps the rows whose RawId is within <paramref name="bounds"/>, <c>bounds =&gt; bounds.Gte(from).Lt(to)</c>.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.Order, TResolverChain, TResult> WithRawId<TBounds>(Func<RangeQueryBuilder<global::System.Guid>, TBounds> bounds)
            where TBounds : struct, IRangeQueryBuilder<global::System.Guid>
        {
            var index = CacheOf(in builder).RawIdDerivedRangeIndexFor(bounds);
            return index.Window is { } window ? Unsafe.AsRef(in builder).UseIndex(window) : Unsafe.AsRef(in builder).UseIndex(index.Range!, bounds);
        }

        /// <summary>Keeps the rows whose RawId is within the bounds <paramref name="bounds"/> makes from <paramref name="args"/>.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.Order, TResolverChain, TResult> WithRawId<TBounds, TArgs>(Func<RangeQueryBuilder<global::System.Guid>, TArgs, TBounds> bounds, TArgs args)
            where TBounds : struct, IRangeQueryBuilder<global::System.Guid>
            => Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder).RawIdDerivedRangeIndex, bounds, args);

        /// <summary>Keeps the rows whose Token is <paramref name="value"/>; null keeps every row.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.Order, TResolverChain, TResult> WithToken(string? value)
            => value is { } some ? Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder).TokenDerivedIndex, some) : builder;

        /// <summary>Keeps the rows whose Token is one of <paramref name="values"/>; none keeps every row.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.Order, TResolverChain, TResult> WithToken(ReadOnlySpan<string> values)
            => values.Length > 0 ? Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder).TokenDerivedIndex, values) : builder;

        /// <summary>Keeps the rows whose Token is one of <paramref name="values"/>; null or none keeps every row.</summary>
        [OverloadResolutionPriority(-1)]
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.Order, TResolverChain, TResult> WithToken(List<string>? values)
            => values?.Count > 0 ? Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder).TokenDerivedIndex, global::System.Runtime.InteropServices.CollectionsMarshal.AsSpan(values)) : builder;

        /// <summary>Keeps the rows whose Token is one of <paramref name="values"/>, read once, now; null or none keeps every row.</summary>
        [OverloadResolutionPriority(-2)]
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.Order, TResolverChain, TResult> WithToken(IReadOnlyCollection<string>? values)
            => values?.Count > 0 ? Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder).TokenDerivedIndex, values) : builder;

        /// <summary>Keeps the rows whose Token is within <paramref name="bounds"/>, <c>bounds =&gt; bounds.Gte(from).Lt(to)</c>.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.Order, TResolverChain, TResult> WithToken<TBounds>(Func<RangeQueryBuilder<string>, TBounds> bounds)
            where TBounds : struct, IRangeQueryBuilder<string>
        {
            var index = CacheOf(in builder).TokenDerivedRangeIndexFor(bounds);
            return index.Window is { } window ? Unsafe.AsRef(in builder).UseIndex(window) : Unsafe.AsRef(in builder).UseIndex(index.Range!, bounds);
        }

        /// <summary>Keeps the rows whose Token is within the bounds <paramref name="bounds"/> makes from <paramref name="args"/>.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.Order, TResolverChain, TResult> WithToken<TBounds, TArgs>(Func<RangeQueryBuilder<string>, TArgs, TBounds> bounds, TArgs args)
            where TBounds : struct, IRangeQueryBuilder<string>
            => Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder).TokenDerivedRangeIndex, bounds, args);

        /// <summary>Keeps the rows whose Token is not <paramref name="value"/>, which must be a constant.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.Order, TResolverChain, TResult> WithoutToken(string value)
            => Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder).TokenDerivedNotEqualIndexFor(value));

        /// <summary>Keeps the rows whose Ignored is <paramref name="value"/>; null keeps every row.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.Order, TResolverChain, TResult> WithIgnored(string? value)
            => value is { } some ? Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder).IgnoredDerivedIndex, some) : builder;

        /// <summary>Keeps the rows whose Ignored is one of <paramref name="values"/>; none keeps every row.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.Order, TResolverChain, TResult> WithIgnored(ReadOnlySpan<string> values)
            => values.Length > 0 ? Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder).IgnoredDerivedIndex, values) : builder;

        /// <summary>Keeps the rows whose Ignored is one of <paramref name="values"/>; null or none keeps every row.</summary>
        [OverloadResolutionPriority(-1)]
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.Order, TResolverChain, TResult> WithIgnored(List<string>? values)
            => values?.Count > 0 ? Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder).IgnoredDerivedIndex, global::System.Runtime.InteropServices.CollectionsMarshal.AsSpan(values)) : builder;

        /// <summary>Keeps the rows whose Ignored is one of <paramref name="values"/>, read once, now; null or none keeps every row.</summary>
        [OverloadResolutionPriority(-2)]
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.Order, TResolverChain, TResult> WithIgnored(IReadOnlyCollection<string>? values)
            => values?.Count > 0 ? Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder).IgnoredDerivedIndex, values) : builder;

        /// <summary>Keeps the rows whose Ignored is within <paramref name="bounds"/>, <c>bounds =&gt; bounds.Gte(from).Lt(to)</c>.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.Order, TResolverChain, TResult> WithIgnored<TBounds>(Func<RangeQueryBuilder<string>, TBounds> bounds)
            where TBounds : struct, IRangeQueryBuilder<string>
        {
            var index = CacheOf(in builder).IgnoredDerivedRangeIndexFor(bounds);
            return index.Window is { } window ? Unsafe.AsRef(in builder).UseIndex(window) : Unsafe.AsRef(in builder).UseIndex(index.Range!, bounds);
        }

        /// <summary>Keeps the rows whose Ignored is within the bounds <paramref name="bounds"/> makes from <paramref name="args"/>.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.Order, TResolverChain, TResult> WithIgnored<TBounds, TArgs>(Func<RangeQueryBuilder<string>, TArgs, TBounds> bounds, TArgs args)
            where TBounds : struct, IRangeQueryBuilder<string>
            => Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder).IgnoredDerivedRangeIndex, bounds, args);

        /// <summary>Keeps the rows whose Ignored is not <paramref name="value"/>, which must be a constant.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.Order, TResolverChain, TResult> WithoutIgnored(string value)
            => Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder).IgnoredDerivedNotEqualIndexFor(value));

        /// <summary>Keeps the rows whose RegionCode is <paramref name="value"/>; null keeps every row.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.Order, TResolverChain, TResult> WithRegionCode(global::Shop.Region? value)
            => value is { } some ? Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder).RegionCodeDerivedIndex, some) : builder;

        /// <summary>Keeps the rows whose RegionCode is one of <paramref name="values"/>; none keeps every row.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.Order, TResolverChain, TResult> WithRegionCode(ReadOnlySpan<global::Shop.Region> values)
            => values.Length > 0 ? Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder).RegionCodeDerivedIndex, values) : builder;

        /// <summary>Keeps the rows whose RegionCode is one of <paramref name="values"/>; null or none keeps every row.</summary>
        [OverloadResolutionPriority(-1)]
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.Order, TResolverChain, TResult> WithRegionCode(List<global::Shop.Region>? values)
            => values?.Count > 0 ? Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder).RegionCodeDerivedIndex, global::System.Runtime.InteropServices.CollectionsMarshal.AsSpan(values)) : builder;

        /// <summary>Keeps the rows whose RegionCode is one of <paramref name="values"/>, read once, now; null or none keeps every row.</summary>
        [OverloadResolutionPriority(-2)]
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.Order, TResolverChain, TResult> WithRegionCode(IReadOnlyCollection<global::Shop.Region>? values)
            => values?.Count > 0 ? Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder).RegionCodeDerivedIndex, values) : builder;

        /// <summary>Keeps the rows whose RegionCode is not <paramref name="value"/>, which must be a constant.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.Order, TResolverChain, TResult> WithoutRegionCode(global::Shop.Region value)
            => Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder).RegionCodeDerivedNotEqualIndexFor(value));

        /// <summary>Keeps the rows whose Region is <paramref name="value"/>; null keeps every row.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.Order, TResolverChain, TResult> WithRegion(string? value)
            => value is { } some ? Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder).RegionDerivedIndex, some) : builder;

        /// <summary>Keeps the rows whose Region is one of <paramref name="values"/>; none keeps every row.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.Order, TResolverChain, TResult> WithRegion(ReadOnlySpan<string> values)
            => values.Length > 0 ? Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder).RegionDerivedIndex, values) : builder;

        /// <summary>Keeps the rows whose Region is one of <paramref name="values"/>; null or none keeps every row.</summary>
        [OverloadResolutionPriority(-1)]
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.Order, TResolverChain, TResult> WithRegion(List<string>? values)
            => values?.Count > 0 ? Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder).RegionDerivedIndex, global::System.Runtime.InteropServices.CollectionsMarshal.AsSpan(values)) : builder;

        /// <summary>Keeps the rows whose Region is one of <paramref name="values"/>, read once, now; null or none keeps every row.</summary>
        [OverloadResolutionPriority(-2)]
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.Order, TResolverChain, TResult> WithRegion(IReadOnlyCollection<string>? values)
            => values?.Count > 0 ? Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder).RegionDerivedIndex, values) : builder;

        /// <summary>Keeps the rows whose Region is within <paramref name="bounds"/>, <c>bounds =&gt; bounds.Gte(from).Lt(to)</c>.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.Order, TResolverChain, TResult> WithRegion<TBounds>(Func<RangeQueryBuilder<string>, TBounds> bounds)
            where TBounds : struct, IRangeQueryBuilder<string>
        {
            var index = CacheOf(in builder).RegionDerivedRangeIndexFor(bounds);
            return index.Window is { } window ? Unsafe.AsRef(in builder).UseIndex(window) : Unsafe.AsRef(in builder).UseIndex(index.Range!, bounds);
        }

        /// <summary>Keeps the rows whose Region is within the bounds <paramref name="bounds"/> makes from <paramref name="args"/>.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.Order, TResolverChain, TResult> WithRegion<TBounds, TArgs>(Func<RangeQueryBuilder<string>, TArgs, TBounds> bounds, TArgs args)
            where TBounds : struct, IRangeQueryBuilder<string>
            => Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder).RegionDerivedRangeIndex, bounds, args);

        /// <summary>Keeps the rows whose Region is not <paramref name="value"/>, which must be a constant.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.Order, TResolverChain, TResult> WithoutRegion(string value)
            => Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder).RegionDerivedNotEqualIndexFor(value));

        /// <summary>Keeps the rows whose Tenant is <paramref name="value"/>; null keeps every row.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.Order, TResolverChain, TResult> WithTenant(string? value)
            => value is { } some ? Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder).TenantDerivedIndex, some) : builder;

        /// <summary>Keeps the rows whose Tenant is one of <paramref name="values"/>; none keeps every row.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.Order, TResolverChain, TResult> WithTenant(ReadOnlySpan<string> values)
            => values.Length > 0 ? Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder).TenantDerivedIndex, values) : builder;

        /// <summary>Keeps the rows whose Tenant is one of <paramref name="values"/>; null or none keeps every row.</summary>
        [OverloadResolutionPriority(-1)]
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.Order, TResolverChain, TResult> WithTenant(List<string>? values)
            => values?.Count > 0 ? Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder).TenantDerivedIndex, global::System.Runtime.InteropServices.CollectionsMarshal.AsSpan(values)) : builder;

        /// <summary>Keeps the rows whose Tenant is one of <paramref name="values"/>, read once, now; null or none keeps every row.</summary>
        [OverloadResolutionPriority(-2)]
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.Order, TResolverChain, TResult> WithTenant(IReadOnlyCollection<string>? values)
            => values?.Count > 0 ? Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder).TenantDerivedIndex, values) : builder;

        /// <summary>Keeps the rows whose Tenant is within <paramref name="bounds"/>, <c>bounds =&gt; bounds.Gte(from).Lt(to)</c>.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.Order, TResolverChain, TResult> WithTenant<TBounds>(Func<RangeQueryBuilder<string>, TBounds> bounds)
            where TBounds : struct, IRangeQueryBuilder<string>
        {
            var index = CacheOf(in builder).TenantDerivedRangeIndexFor(bounds);
            return index.Window is { } window ? Unsafe.AsRef(in builder).UseIndex(window) : Unsafe.AsRef(in builder).UseIndex(index.Range!, bounds);
        }

        /// <summary>Keeps the rows whose Tenant is within the bounds <paramref name="bounds"/> makes from <paramref name="args"/>.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.Order, TResolverChain, TResult> WithTenant<TBounds, TArgs>(Func<RangeQueryBuilder<string>, TArgs, TBounds> bounds, TArgs args)
            where TBounds : struct, IRangeQueryBuilder<string>
            => Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder).TenantDerivedRangeIndex, bounds, args);

        /// <summary>Keeps the rows that have a Tenant.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.Order, TResolverChain, TResult> WithTenant()
            => Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder).TenantDerivedHasValueIndex);

        /// <summary>Keeps the rows that have no Tenant.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.Order, TResolverChain, TResult> WithoutTenant()
            => Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder).TenantDerivedNoValueIndex);

        /// <summary>Keeps the rows whose Tenant is not <paramref name="value"/>, which must be a constant.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.Order, TResolverChain, TResult> WithoutTenant(string value)
            => Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder).TenantDerivedNotEqualIndexFor(value));

        /// <summary>Keeps the rows whose Tier is <paramref name="value"/>; null keeps every row.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.Order, TResolverChain, TResult> WithTier(int? value)
            => value is { } some ? Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder).TierDerivedIndex, some) : builder;

        /// <summary>Keeps the rows whose Tier is one of <paramref name="values"/>; none keeps every row.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.Order, TResolverChain, TResult> WithTier(ReadOnlySpan<int> values)
            => values.Length > 0 ? Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder).TierDerivedIndex, values) : builder;

        /// <summary>Keeps the rows whose Tier is one of <paramref name="values"/>; null or none keeps every row.</summary>
        [OverloadResolutionPriority(-1)]
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.Order, TResolverChain, TResult> WithTier(List<int>? values)
            => values?.Count > 0 ? Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder).TierDerivedIndex, global::System.Runtime.InteropServices.CollectionsMarshal.AsSpan(values)) : builder;

        /// <summary>Keeps the rows whose Tier is one of <paramref name="values"/>, read once, now; null or none keeps every row.</summary>
        [OverloadResolutionPriority(-2)]
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.Order, TResolverChain, TResult> WithTier(IReadOnlyCollection<int>? values)
            => values?.Count > 0 ? Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder).TierDerivedIndex, values) : builder;

        /// <summary>Keeps the rows whose Tier is within <paramref name="bounds"/>, <c>bounds =&gt; bounds.Gte(from).Lt(to)</c>.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.Order, TResolverChain, TResult> WithTier<TBounds>(Func<RangeQueryBuilder<int>, TBounds> bounds)
            where TBounds : struct, IRangeQueryBuilder<int>
        {
            var index = CacheOf(in builder).TierDerivedRangeIndexFor(bounds);
            return index.Window is { } window ? Unsafe.AsRef(in builder).UseIndex(window) : Unsafe.AsRef(in builder).UseIndex(index.Range!, bounds);
        }

        /// <summary>Keeps the rows whose Tier is within the bounds <paramref name="bounds"/> makes from <paramref name="args"/>.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.Order, TResolverChain, TResult> WithTier<TBounds, TArgs>(Func<RangeQueryBuilder<int>, TArgs, TBounds> bounds, TArgs args)
            where TBounds : struct, IRangeQueryBuilder<int>
            => Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder).TierDerivedRangeIndex, bounds, args);

        /// <summary>Keeps the rows whose Tier is not <paramref name="value"/>, which must be a constant.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.Order, TResolverChain, TResult> WithoutTier(int value)
            => Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder).TierDerivedNotEqualIndexFor(value));

        /// <summary>Keeps the rows whose Trace is <paramref name="value"/>; null keeps every row.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.Order, TResolverChain, TResult> WithTrace(long? value)
            => value is { } some ? Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder).TraceDerivedIndex, some) : builder;

        /// <summary>Keeps the rows whose Trace is one of <paramref name="values"/>; none keeps every row.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.Order, TResolverChain, TResult> WithTrace(ReadOnlySpan<long> values)
            => values.Length > 0 ? Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder).TraceDerivedIndex, values) : builder;

        /// <summary>Keeps the rows whose Trace is one of <paramref name="values"/>; null or none keeps every row.</summary>
        [OverloadResolutionPriority(-1)]
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.Order, TResolverChain, TResult> WithTrace(List<long>? values)
            => values?.Count > 0 ? Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder).TraceDerivedIndex, global::System.Runtime.InteropServices.CollectionsMarshal.AsSpan(values)) : builder;

        /// <summary>Keeps the rows whose Trace is one of <paramref name="values"/>, read once, now; null or none keeps every row.</summary>
        [OverloadResolutionPriority(-2)]
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.Order, TResolverChain, TResult> WithTrace(IReadOnlyCollection<long>? values)
            => values?.Count > 0 ? Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder).TraceDerivedIndex, values) : builder;

        /// <summary>Keeps the rows whose Trace is within <paramref name="bounds"/>, <c>bounds =&gt; bounds.Gte(from).Lt(to)</c>.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.Order, TResolverChain, TResult> WithTrace<TBounds>(Func<RangeQueryBuilder<long>, TBounds> bounds)
            where TBounds : struct, IRangeQueryBuilder<long>
        {
            var index = CacheOf(in builder).TraceDerivedRangeIndexFor(bounds);
            return index.Window is { } window ? Unsafe.AsRef(in builder).UseIndex(window) : Unsafe.AsRef(in builder).UseIndex(index.Range!, bounds);
        }

        /// <summary>Keeps the rows whose Trace is within the bounds <paramref name="bounds"/> makes from <paramref name="args"/>.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.Order, TResolverChain, TResult> WithTrace<TBounds, TArgs>(Func<RangeQueryBuilder<long>, TArgs, TBounds> bounds, TArgs args)
            where TBounds : struct, IRangeQueryBuilder<long>
            => Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder).TraceDerivedRangeIndex, bounds, args);

        /// <summary>Keeps the rows that have a Trace.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.Order, TResolverChain, TResult> WithTrace()
            => Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder).TraceDerivedHasValueIndex);

        /// <summary>Keeps the rows that have no Trace.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.Order, TResolverChain, TResult> WithoutTrace()
            => Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder).TraceDerivedNoValueIndex);

        /// <summary>Keeps the rows whose Trace is not <paramref name="value"/>, which must be a constant.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.Order, TResolverChain, TResult> WithoutTrace(long value)
            => Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder).TraceDerivedNotEqualIndexFor(value));

        /// <summary>Keeps the rows whose Request is <paramref name="value"/>; null keeps every row.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.Order, TResolverChain, TResult> WithRequest(global::System.Guid? value)
            => value is { } some ? Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder).RequestDerivedIndex, some) : builder;

        /// <summary>Keeps the rows whose Request is one of <paramref name="values"/>; none keeps every row.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.Order, TResolverChain, TResult> WithRequest(ReadOnlySpan<global::System.Guid> values)
            => values.Length > 0 ? Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder).RequestDerivedIndex, values) : builder;

        /// <summary>Keeps the rows whose Request is one of <paramref name="values"/>; null or none keeps every row.</summary>
        [OverloadResolutionPriority(-1)]
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.Order, TResolverChain, TResult> WithRequest(List<global::System.Guid>? values)
            => values?.Count > 0 ? Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder).RequestDerivedIndex, global::System.Runtime.InteropServices.CollectionsMarshal.AsSpan(values)) : builder;

        /// <summary>Keeps the rows whose Request is one of <paramref name="values"/>, read once, now; null or none keeps every row.</summary>
        [OverloadResolutionPriority(-2)]
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.Order, TResolverChain, TResult> WithRequest(IReadOnlyCollection<global::System.Guid>? values)
            => values?.Count > 0 ? Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder).RequestDerivedIndex, values) : builder;

        /// <summary>Keeps the rows whose Request is within <paramref name="bounds"/>, <c>bounds =&gt; bounds.Gte(from).Lt(to)</c>.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.Order, TResolverChain, TResult> WithRequest<TBounds>(Func<RangeQueryBuilder<global::System.Guid>, TBounds> bounds)
            where TBounds : struct, IRangeQueryBuilder<global::System.Guid>
        {
            var index = CacheOf(in builder).RequestDerivedRangeIndexFor(bounds);
            return index.Window is { } window ? Unsafe.AsRef(in builder).UseIndex(window) : Unsafe.AsRef(in builder).UseIndex(index.Range!, bounds);
        }

        /// <summary>Keeps the rows whose Request is within the bounds <paramref name="bounds"/> makes from <paramref name="args"/>.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.Order, TResolverChain, TResult> WithRequest<TBounds, TArgs>(Func<RangeQueryBuilder<global::System.Guid>, TArgs, TBounds> bounds, TArgs args)
            where TBounds : struct, IRangeQueryBuilder<global::System.Guid>
            => Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder).RequestDerivedRangeIndex, bounds, args);

        /// <summary>Keeps the rows that have a Request.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.Order, TResolverChain, TResult> WithRequest()
            => Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder).RequestDerivedHasValueIndex);

        /// <summary>Keeps the rows that have no Request.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.Order, TResolverChain, TResult> WithoutRequest()
            => Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder).RequestDerivedNoValueIndex);

        /// <summary>Keeps the rows whose Stage is <paramref name="value"/>; null keeps every row.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.Order, TResolverChain, TResult> WithStage(global::Shop.Status? value)
            => value is { } some ? Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder).StageDerivedIndex, some) : builder;

        /// <summary>Keeps the rows whose Stage is one of <paramref name="values"/>; none keeps every row.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.Order, TResolverChain, TResult> WithStage(ReadOnlySpan<global::Shop.Status> values)
            => values.Length > 0 ? Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder).StageDerivedIndex, values) : builder;

        /// <summary>Keeps the rows whose Stage is one of <paramref name="values"/>; null or none keeps every row.</summary>
        [OverloadResolutionPriority(-1)]
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.Order, TResolverChain, TResult> WithStage(List<global::Shop.Status>? values)
            => values?.Count > 0 ? Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder).StageDerivedIndex, global::System.Runtime.InteropServices.CollectionsMarshal.AsSpan(values)) : builder;

        /// <summary>Keeps the rows whose Stage is one of <paramref name="values"/>, read once, now; null or none keeps every row.</summary>
        [OverloadResolutionPriority(-2)]
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.Order, TResolverChain, TResult> WithStage(IReadOnlyCollection<global::Shop.Status>? values)
            => values?.Count > 0 ? Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder).StageDerivedIndex, values) : builder;

        /// <summary>Keeps the rows that have a Stage.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.Order, TResolverChain, TResult> WithStage()
            => Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder).StageDerivedHasValueIndex);

        /// <summary>Keeps the rows that have no Stage.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.Order, TResolverChain, TResult> WithoutStage()
            => Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder).StageDerivedNoValueIndex);

        /// <summary>Keeps the rows whose Stage is not <paramref name="value"/>, which must be a constant.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.Order, TResolverChain, TResult> WithoutStage(global::Shop.Status value)
            => Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder).StageDerivedNotEqualIndexFor(value));

        /// <summary>Keeps the rows whose WrittenAt is <paramref name="value"/>; null keeps every row.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.Order, TResolverChain, TResult> WithWrittenAt(long? value)
            => value is { } some ? Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder).WrittenAtDerivedIndex, some) : builder;

        /// <summary>Keeps the rows whose WrittenAt is one of <paramref name="values"/>; none keeps every row.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.Order, TResolverChain, TResult> WithWrittenAt(ReadOnlySpan<long> values)
            => values.Length > 0 ? Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder).WrittenAtDerivedIndex, values) : builder;

        /// <summary>Keeps the rows whose WrittenAt is one of <paramref name="values"/>; null or none keeps every row.</summary>
        [OverloadResolutionPriority(-1)]
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.Order, TResolverChain, TResult> WithWrittenAt(List<long>? values)
            => values?.Count > 0 ? Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder).WrittenAtDerivedIndex, global::System.Runtime.InteropServices.CollectionsMarshal.AsSpan(values)) : builder;

        /// <summary>Keeps the rows whose WrittenAt is one of <paramref name="values"/>, read once, now; null or none keeps every row.</summary>
        [OverloadResolutionPriority(-2)]
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.Order, TResolverChain, TResult> WithWrittenAt(IReadOnlyCollection<long>? values)
            => values?.Count > 0 ? Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder).WrittenAtDerivedIndex, values) : builder;

        /// <summary>Keeps the rows whose WrittenAt is within <paramref name="bounds"/>, <c>bounds =&gt; bounds.Gte(from).Lt(to)</c>.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.Order, TResolverChain, TResult> WithWrittenAt<TBounds>(Func<RangeQueryBuilder<long>, TBounds> bounds)
            where TBounds : struct, IRangeQueryBuilder<long>
        {
            var index = CacheOf(in builder).WrittenAtDerivedRangeIndexFor(bounds);
            return index.Window is { } window ? Unsafe.AsRef(in builder).UseIndex(window) : Unsafe.AsRef(in builder).UseIndex(index.Range!, bounds);
        }

        /// <summary>Keeps the rows whose WrittenAt is within the bounds <paramref name="bounds"/> makes from <paramref name="args"/>.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.Order, TResolverChain, TResult> WithWrittenAt<TBounds, TArgs>(Func<RangeQueryBuilder<long>, TArgs, TBounds> bounds, TArgs args)
            where TBounds : struct, IRangeQueryBuilder<long>
            => Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder).WrittenAtDerivedRangeIndex, bounds, args);

        /// <summary>Keeps the rows whose WrittenAt is not <paramref name="value"/>, which must be a constant.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.Order, TResolverChain, TResult> WithoutWrittenAt(long value)
            => Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder).WrittenAtDerivedNotEqualIndexFor(value));

        /// <summary>Keeps the rows whose OrderId is <paramref name="value"/>; null keeps every row.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.Order, TResolverChain, TResult> WithOrderId(long? value)
            => value is { } some ? Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder).OrderIdDerivedIndex, some) : builder;

        /// <summary>Keeps the rows whose OrderId is one of <paramref name="values"/>; none keeps every row.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.Order, TResolverChain, TResult> WithOrderId(ReadOnlySpan<long> values)
            => values.Length > 0 ? Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder).OrderIdDerivedIndex, values) : builder;

        /// <summary>Keeps the rows whose OrderId is one of <paramref name="values"/>; null or none keeps every row.</summary>
        [OverloadResolutionPriority(-1)]
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.Order, TResolverChain, TResult> WithOrderId(List<long>? values)
            => values?.Count > 0 ? Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder).OrderIdDerivedIndex, global::System.Runtime.InteropServices.CollectionsMarshal.AsSpan(values)) : builder;

        /// <summary>Keeps the rows whose OrderId is one of <paramref name="values"/>, read once, now; null or none keeps every row.</summary>
        [OverloadResolutionPriority(-2)]
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.Order, TResolverChain, TResult> WithOrderId(IReadOnlyCollection<long>? values)
            => values?.Count > 0 ? Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder).OrderIdDerivedIndex, values) : builder;

        /// <summary>Keeps the rows whose OrderId is within <paramref name="bounds"/>, <c>bounds =&gt; bounds.Gte(from).Lt(to)</c>.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.Order, TResolverChain, TResult> WithOrderId<TBounds>(Func<RangeQueryBuilder<long>, TBounds> bounds)
            where TBounds : struct, IRangeQueryBuilder<long>
        {
            var index = CacheOf(in builder).OrderIdDerivedRangeIndexFor(bounds);
            return index.Window is { } window ? Unsafe.AsRef(in builder).UseIndex(window) : Unsafe.AsRef(in builder).UseIndex(index.Range!, bounds);
        }

        /// <summary>Keeps the rows whose OrderId is within the bounds <paramref name="bounds"/> makes from <paramref name="args"/>.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.Order, TResolverChain, TResult> WithOrderId<TBounds, TArgs>(Func<RangeQueryBuilder<long>, TArgs, TBounds> bounds, TArgs args)
            where TBounds : struct, IRangeQueryBuilder<long>
            => Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder).OrderIdDerivedRangeIndex, bounds, args);

        /// <summary>Keeps the rows whose OrderId is not <paramref name="value"/>, which must be a constant.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.Order, TResolverChain, TResult> WithoutOrderId(long value)
            => Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder).OrderIdDerivedNotEqualIndexFor(value));
    }

    [MethodImpl(MethodImplOptions.AggressiveInlining)]
    private static OrderCache CacheOf<TDiscriminator, TExecutor, TResolverChain, TResult>(
        in CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.Order, TResolverChain, TResult> builder)
        where TDiscriminator : struct, global::Prague.Core.TypeSystem.ICacheCarrier<OrderCache>
        where TExecutor : struct, ICandidatesExecutor<long, global::Shop.Order>
        where TResolverChain : struct, IResolvers
        => CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.Order, TResolverChain, TResult>
            .GetDiscriminator(ref Unsafe.AsRef(in builder)).Cache;
}

/// <summary>The filters of a prepared OrderCache query over the indexes the executable registers.</summary>
public static class OrderCacheDerivedPreparedQueryExtensions
{
    extension<TDiscriminator, TArgs, TChain, TResolverChain, TResult>(
        in CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, TChain>, long, global::Shop.Order, TResolverChain, TResult> builder)
        where TDiscriminator : struct, global::Prague.Core.TypeSystem.IIndexNarrower, global::Prague.Core.TypeSystem.ICacheCarrier<OrderCache>
        where TChain : struct, INarrowerChain<long, global::Shop.Order, TArgs>
        where TResolverChain : struct, IResolvers
        where TArgs : struct
    {
        /// <summary>Keeps the rows whose Name is <paramref name="value"/>.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, ListIndexEq<long, global::Shop.Order, string, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithName(string value)
            => builder.UseIndex(CacheOf(in builder).NameDerivedIndex, value);

        /// <summary>Keeps the rows whose Name is the value <paramref name="selector"/> takes from the arguments of an execution.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, ListIndexEqArg<long, global::Shop.Order, string, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithName(Func<TArgs, string> selector)
            => builder.UseIndex(CacheOf(in builder).NameDerivedIndex, selector);

        /// <summary>Keeps the rows whose Name is one of <paramref name="values"/>; an empty set keeps every row.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, ListIndexIn<long, global::Shop.Order, string, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithName(ReadOnlyMemory<string> values)
            => builder.UseIndex(CacheOf(in builder).NameDerivedIndex, values);

        /// <summary>Keeps the rows whose Name is one of <paramref name="values"/>; an empty array keeps every row.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, ListIndexIn<long, global::Shop.Order, string, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithName(string[] values)
            => builder.UseIndex(CacheOf(in builder).NameDerivedIndex, values);

        /// <summary>Keeps the rows whose Name is one of the values <paramref name="selector"/> takes from the arguments of an execution.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, ListIndexInArg<long, global::Shop.Order, string, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithName(Func<TArgs, ReadOnlyMemory<string>> selector)
            => builder.UseIndex(CacheOf(in builder).NameDerivedIndex, selector);

        /// <summary>Keeps the rows whose Name is one of <paramref name="values"/>, copied now; an empty collection keeps every row.</summary>
        [OverloadResolutionPriority(-2)]
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, ListIndexIn<long, global::Shop.Order, string, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithName(IReadOnlyCollection<string> values)
            => builder.UseIndex(CacheOf(in builder).NameDerivedIndex, values);

        /// <summary>Keeps the rows whose Name is within <paramref name="bounds"/>, <c>bounds =&gt; bounds.Gte(from).Lt(to)</c>.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, DerivedRangeNarrower<long, global::Shop.Order, string, TBounds, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithName<TBounds>(Func<RangeQueryBuilder<string>, TBounds> bounds)
            where TBounds : struct, IRangeQueryBuilder<string>
            => builder.UseIndex(CacheOf(in builder).NameDerivedRangeIndexFor(bounds), bounds);

        /// <summary>Keeps the rows whose Name is within the bounds <paramref name="bounds"/> makes from the arguments of an execution.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, RangeArgNarrower<long, global::Shop.Order, string, TBounds, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithName<TBounds>(Func<RangeQueryBuilder<string>, TArgs, TBounds> bounds)
            where TBounds : struct, IRangeQueryBuilder<string>
            => builder.UseIndex(CacheOf(in builder).NameDerivedRangeIndex, bounds);

        /// <summary>Keeps the rows whose Name is within two bounds taken from the arguments of an execution. A null bound is open; two keep every row.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, RangeOptionalRefArgNarrower<long, global::Shop.Order, string, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithName(Func<TArgs, string?> from, Func<TArgs, string?> to, bool fromInclusive = true, bool toInclusive = true)
            => builder.UseIndex(CacheOf(in builder).NameDerivedRangeIndex, from, to, fromInclusive, toInclusive);

        /// <summary>Keeps the rows whose Name is within two bounds. A null bound is open; two keep every row.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, RangeOptionalNarrower<long, global::Shop.Order, string, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithName(string? from, string? to, bool fromInclusive = true, bool toInclusive = true)
            => builder.UseIndex(CacheOf(in builder).NameDerivedRangeIndex, from, to, fromInclusive, toInclusive);

        /// <summary>Keeps the rows whose Name is not <paramref name="value"/>, which must be a constant.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, KeySetNarrower<long, global::Shop.Order, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithoutName(string value)
            => builder.UseIndex(CacheOf(in builder).NameDerivedNotEqualIndexFor(value));

        /// <summary>Keeps the rows whose Note is <paramref name="value"/>.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, ListIndexEq<long, global::Shop.Order, string, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithNote(string value)
            => builder.UseIndex(CacheOf(in builder).NoteDerivedIndex, value);

        /// <summary>Keeps the rows whose Note is the value <paramref name="selector"/> takes from the arguments of an execution.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, ListIndexEqArg<long, global::Shop.Order, string, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithNote(Func<TArgs, string> selector)
            => builder.UseIndex(CacheOf(in builder).NoteDerivedIndex, selector);

        /// <summary>Keeps the rows whose Note is one of <paramref name="values"/>; an empty set keeps every row.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, ListIndexIn<long, global::Shop.Order, string, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithNote(ReadOnlyMemory<string> values)
            => builder.UseIndex(CacheOf(in builder).NoteDerivedIndex, values);

        /// <summary>Keeps the rows whose Note is one of <paramref name="values"/>; an empty array keeps every row.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, ListIndexIn<long, global::Shop.Order, string, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithNote(string[] values)
            => builder.UseIndex(CacheOf(in builder).NoteDerivedIndex, values);

        /// <summary>Keeps the rows whose Note is one of the values <paramref name="selector"/> takes from the arguments of an execution.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, ListIndexInArg<long, global::Shop.Order, string, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithNote(Func<TArgs, ReadOnlyMemory<string>> selector)
            => builder.UseIndex(CacheOf(in builder).NoteDerivedIndex, selector);

        /// <summary>Keeps the rows whose Note is one of <paramref name="values"/>, copied now; an empty collection keeps every row.</summary>
        [OverloadResolutionPriority(-2)]
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, ListIndexIn<long, global::Shop.Order, string, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithNote(IReadOnlyCollection<string> values)
            => builder.UseIndex(CacheOf(in builder).NoteDerivedIndex, values);

        /// <summary>Keeps the rows whose Note is within <paramref name="bounds"/>, <c>bounds =&gt; bounds.Gte(from).Lt(to)</c>.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, DerivedRangeNarrower<long, global::Shop.Order, string, TBounds, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithNote<TBounds>(Func<RangeQueryBuilder<string>, TBounds> bounds)
            where TBounds : struct, IRangeQueryBuilder<string>
            => builder.UseIndex(CacheOf(in builder).NoteDerivedRangeIndexFor(bounds), bounds);

        /// <summary>Keeps the rows whose Note is within the bounds <paramref name="bounds"/> makes from the arguments of an execution.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, RangeArgNarrower<long, global::Shop.Order, string, TBounds, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithNote<TBounds>(Func<RangeQueryBuilder<string>, TArgs, TBounds> bounds)
            where TBounds : struct, IRangeQueryBuilder<string>
            => builder.UseIndex(CacheOf(in builder).NoteDerivedRangeIndex, bounds);

        /// <summary>Keeps the rows whose Note is within two bounds taken from the arguments of an execution. A null bound is open; two keep every row.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, RangeOptionalRefArgNarrower<long, global::Shop.Order, string, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithNote(Func<TArgs, string?> from, Func<TArgs, string?> to, bool fromInclusive = true, bool toInclusive = true)
            => builder.UseIndex(CacheOf(in builder).NoteDerivedRangeIndex, from, to, fromInclusive, toInclusive);

        /// <summary>Keeps the rows whose Note is within two bounds. A null bound is open; two keep every row.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, RangeOptionalNarrower<long, global::Shop.Order, string, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithNote(string? from, string? to, bool fromInclusive = true, bool toInclusive = true)
            => builder.UseIndex(CacheOf(in builder).NoteDerivedRangeIndex, from, to, fromInclusive, toInclusive);

        /// <summary>Keeps the rows that have a Note.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, KeySetNarrower<long, global::Shop.Order, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithNote()
            => builder.UseIndex(CacheOf(in builder).NoteDerivedHasValueIndex);

        /// <summary>Keeps the rows that have no Note.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, KeySetNarrower<long, global::Shop.Order, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithoutNote()
            => builder.UseIndex(CacheOf(in builder).NoteDerivedNoValueIndex);

        /// <summary>Keeps the rows whose Note is not <paramref name="value"/>, which must be a constant.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, KeySetNarrower<long, global::Shop.Order, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithoutNote(string value)
            => builder.UseIndex(CacheOf(in builder).NoteDerivedNotEqualIndexFor(value));

        /// <summary>Keeps the rows whose Currency is <paramref name="value"/>.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, ListIndexEq<long, global::Shop.Order, string, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithCurrency(string value)
            => builder.UseIndex(CacheOf(in builder).CurrencyDerivedIndex, value);

        /// <summary>Keeps the rows whose Currency is the value <paramref name="selector"/> takes from the arguments of an execution.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, ListIndexEqArg<long, global::Shop.Order, string, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithCurrency(Func<TArgs, string> selector)
            => builder.UseIndex(CacheOf(in builder).CurrencyDerivedIndex, selector);

        /// <summary>Keeps the rows whose Currency is one of <paramref name="values"/>; an empty set keeps every row.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, ListIndexIn<long, global::Shop.Order, string, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithCurrency(ReadOnlyMemory<string> values)
            => builder.UseIndex(CacheOf(in builder).CurrencyDerivedIndex, values);

        /// <summary>Keeps the rows whose Currency is one of <paramref name="values"/>; an empty array keeps every row.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, ListIndexIn<long, global::Shop.Order, string, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithCurrency(string[] values)
            => builder.UseIndex(CacheOf(in builder).CurrencyDerivedIndex, values);

        /// <summary>Keeps the rows whose Currency is one of the values <paramref name="selector"/> takes from the arguments of an execution.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, ListIndexInArg<long, global::Shop.Order, string, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithCurrency(Func<TArgs, ReadOnlyMemory<string>> selector)
            => builder.UseIndex(CacheOf(in builder).CurrencyDerivedIndex, selector);

        /// <summary>Keeps the rows whose Currency is one of <paramref name="values"/>, copied now; an empty collection keeps every row.</summary>
        [OverloadResolutionPriority(-2)]
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, ListIndexIn<long, global::Shop.Order, string, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithCurrency(IReadOnlyCollection<string> values)
            => builder.UseIndex(CacheOf(in builder).CurrencyDerivedIndex, values);

        /// <summary>Keeps the rows whose Currency is within <paramref name="bounds"/>, <c>bounds =&gt; bounds.Gte(from).Lt(to)</c>.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, DerivedRangeNarrower<long, global::Shop.Order, string, TBounds, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithCurrency<TBounds>(Func<RangeQueryBuilder<string>, TBounds> bounds)
            where TBounds : struct, IRangeQueryBuilder<string>
            => builder.UseIndex(CacheOf(in builder).CurrencyDerivedRangeIndexFor(bounds), bounds);

        /// <summary>Keeps the rows whose Currency is within the bounds <paramref name="bounds"/> makes from the arguments of an execution.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, RangeArgNarrower<long, global::Shop.Order, string, TBounds, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithCurrency<TBounds>(Func<RangeQueryBuilder<string>, TArgs, TBounds> bounds)
            where TBounds : struct, IRangeQueryBuilder<string>
            => builder.UseIndex(CacheOf(in builder).CurrencyDerivedRangeIndex, bounds);

        /// <summary>Keeps the rows whose Currency is within two bounds taken from the arguments of an execution. A null bound is open; two keep every row.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, RangeOptionalRefArgNarrower<long, global::Shop.Order, string, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithCurrency(Func<TArgs, string?> from, Func<TArgs, string?> to, bool fromInclusive = true, bool toInclusive = true)
            => builder.UseIndex(CacheOf(in builder).CurrencyDerivedRangeIndex, from, to, fromInclusive, toInclusive);

        /// <summary>Keeps the rows whose Currency is within two bounds. A null bound is open; two keep every row.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, RangeOptionalNarrower<long, global::Shop.Order, string, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithCurrency(string? from, string? to, bool fromInclusive = true, bool toInclusive = true)
            => builder.UseIndex(CacheOf(in builder).CurrencyDerivedRangeIndex, from, to, fromInclusive, toInclusive);

        /// <summary>Keeps the rows whose Currency is not <paramref name="value"/>, which must be a constant.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, KeySetNarrower<long, global::Shop.Order, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithoutCurrency(string value)
            => builder.UseIndex(CacheOf(in builder).CurrencyDerivedNotEqualIndexFor(value));

        /// <summary>Keeps the rows whose Priority is <paramref name="value"/>.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, ListIndexEq<long, global::Shop.Order, int, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithPriority(int value)
            => builder.UseIndex(CacheOf(in builder).PriorityDerivedIndex, value);

        /// <summary>Keeps the rows whose Priority is the value <paramref name="selector"/> takes from the arguments of an execution.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, ListIndexEqArg<long, global::Shop.Order, int, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithPriority(Func<TArgs, int> selector)
            => builder.UseIndex(CacheOf(in builder).PriorityDerivedIndex, selector);

        /// <summary>Keeps the rows whose Priority is one of <paramref name="values"/>; an empty set keeps every row.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, ListIndexIn<long, global::Shop.Order, int, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithPriority(ReadOnlyMemory<int> values)
            => builder.UseIndex(CacheOf(in builder).PriorityDerivedIndex, values);

        /// <summary>Keeps the rows whose Priority is one of <paramref name="values"/>; an empty array keeps every row.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, ListIndexIn<long, global::Shop.Order, int, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithPriority(int[] values)
            => builder.UseIndex(CacheOf(in builder).PriorityDerivedIndex, values);

        /// <summary>Keeps the rows whose Priority is one of the values <paramref name="selector"/> takes from the arguments of an execution.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, ListIndexInArg<long, global::Shop.Order, int, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithPriority(Func<TArgs, ReadOnlyMemory<int>> selector)
            => builder.UseIndex(CacheOf(in builder).PriorityDerivedIndex, selector);

        /// <summary>Keeps the rows whose Priority is one of <paramref name="values"/>, copied now; an empty collection keeps every row.</summary>
        [OverloadResolutionPriority(-2)]
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, ListIndexIn<long, global::Shop.Order, int, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithPriority(IReadOnlyCollection<int> values)
            => builder.UseIndex(CacheOf(in builder).PriorityDerivedIndex, values);

        /// <summary>Keeps the rows whose Priority is within <paramref name="bounds"/>, <c>bounds =&gt; bounds.Gte(from).Lt(to)</c>.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, DerivedRangeNarrower<long, global::Shop.Order, int, TBounds, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithPriority<TBounds>(Func<RangeQueryBuilder<int>, TBounds> bounds)
            where TBounds : struct, IRangeQueryBuilder<int>
            => builder.UseIndex(CacheOf(in builder).PriorityDerivedRangeIndexFor(bounds), bounds);

        /// <summary>Keeps the rows whose Priority is within the bounds <paramref name="bounds"/> makes from the arguments of an execution.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, RangeArgNarrower<long, global::Shop.Order, int, TBounds, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithPriority<TBounds>(Func<RangeQueryBuilder<int>, TArgs, TBounds> bounds)
            where TBounds : struct, IRangeQueryBuilder<int>
            => builder.UseIndex(CacheOf(in builder).PriorityDerivedRangeIndex, bounds);

        /// <summary>Keeps the rows whose Priority is within two bounds taken from the arguments of an execution. A null bound is open; two keep every row.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, RangeOptionalArgNarrower<long, global::Shop.Order, int, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithPriority(Func<TArgs, int?> from, Func<TArgs, int?> to, bool fromInclusive = true, bool toInclusive = true)
            => builder.UseIndex(CacheOf(in builder).PriorityDerivedRangeIndex, from, to, fromInclusive, toInclusive);

        /// <summary>Keeps the rows whose Priority is within two bounds. A null bound is open; two keep every row.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, RangeOptionalNarrower<long, global::Shop.Order, int, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithPriority(int? from, int? to, bool fromInclusive = true, bool toInclusive = true)
            => builder.UseIndex(CacheOf(in builder).PriorityDerivedRangeIndex, from, to, fromInclusive, toInclusive);

        /// <summary>Keeps the rows whose Priority is not <paramref name="value"/>, which must be a constant.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, KeySetNarrower<long, global::Shop.Order, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithoutPriority(int value)
            => builder.UseIndex(CacheOf(in builder).PriorityDerivedNotEqualIndexFor(value));

        /// <summary>Keeps the rows whose Status is <paramref name="value"/>.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, ListIndexEq<long, global::Shop.Order, global::Shop.Status, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithStatus(global::Shop.Status value)
            => builder.UseIndex(CacheOf(in builder).StatusDerivedIndex, value);

        /// <summary>Keeps the rows whose Status is the value <paramref name="selector"/> takes from the arguments of an execution.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, ListIndexEqArg<long, global::Shop.Order, global::Shop.Status, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithStatus(Func<TArgs, global::Shop.Status> selector)
            => builder.UseIndex(CacheOf(in builder).StatusDerivedIndex, selector);

        /// <summary>Keeps the rows whose Status is one of <paramref name="values"/>; an empty set keeps every row.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, ListIndexIn<long, global::Shop.Order, global::Shop.Status, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithStatus(ReadOnlyMemory<global::Shop.Status> values)
            => builder.UseIndex(CacheOf(in builder).StatusDerivedIndex, values);

        /// <summary>Keeps the rows whose Status is one of <paramref name="values"/>; an empty array keeps every row.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, ListIndexIn<long, global::Shop.Order, global::Shop.Status, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithStatus(global::Shop.Status[] values)
            => builder.UseIndex(CacheOf(in builder).StatusDerivedIndex, values);

        /// <summary>Keeps the rows whose Status is one of the values <paramref name="selector"/> takes from the arguments of an execution.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, ListIndexInArg<long, global::Shop.Order, global::Shop.Status, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithStatus(Func<TArgs, ReadOnlyMemory<global::Shop.Status>> selector)
            => builder.UseIndex(CacheOf(in builder).StatusDerivedIndex, selector);

        /// <summary>Keeps the rows whose Status is one of <paramref name="values"/>, copied now; an empty collection keeps every row.</summary>
        [OverloadResolutionPriority(-2)]
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, ListIndexIn<long, global::Shop.Order, global::Shop.Status, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithStatus(IReadOnlyCollection<global::Shop.Status> values)
            => builder.UseIndex(CacheOf(in builder).StatusDerivedIndex, values);

        /// <summary>Keeps the rows whose Status is not <paramref name="value"/>, which must be a constant.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, KeySetNarrower<long, global::Shop.Order, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithoutStatus(global::Shop.Status value)
            => builder.UseIndex(CacheOf(in builder).StatusDerivedNotEqualIndexFor(value));

        /// <summary>Keeps the rows whose Previous is <paramref name="value"/>.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, ListIndexEq<long, global::Shop.Order, global::Shop.Status, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithPrevious(global::Shop.Status value)
            => builder.UseIndex(CacheOf(in builder).PreviousDerivedIndex, value);

        /// <summary>Keeps the rows whose Previous is the value <paramref name="selector"/> takes from the arguments of an execution.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, ListIndexEqArg<long, global::Shop.Order, global::Shop.Status, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithPrevious(Func<TArgs, global::Shop.Status> selector)
            => builder.UseIndex(CacheOf(in builder).PreviousDerivedIndex, selector);

        /// <summary>Keeps the rows whose Previous is one of <paramref name="values"/>; an empty set keeps every row.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, ListIndexIn<long, global::Shop.Order, global::Shop.Status, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithPrevious(ReadOnlyMemory<global::Shop.Status> values)
            => builder.UseIndex(CacheOf(in builder).PreviousDerivedIndex, values);

        /// <summary>Keeps the rows whose Previous is one of <paramref name="values"/>; an empty array keeps every row.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, ListIndexIn<long, global::Shop.Order, global::Shop.Status, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithPrevious(global::Shop.Status[] values)
            => builder.UseIndex(CacheOf(in builder).PreviousDerivedIndex, values);

        /// <summary>Keeps the rows whose Previous is one of the values <paramref name="selector"/> takes from the arguments of an execution.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, ListIndexInArg<long, global::Shop.Order, global::Shop.Status, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithPrevious(Func<TArgs, ReadOnlyMemory<global::Shop.Status>> selector)
            => builder.UseIndex(CacheOf(in builder).PreviousDerivedIndex, selector);

        /// <summary>Keeps the rows whose Previous is one of <paramref name="values"/>, copied now; an empty collection keeps every row.</summary>
        [OverloadResolutionPriority(-2)]
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, ListIndexIn<long, global::Shop.Order, global::Shop.Status, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithPrevious(IReadOnlyCollection<global::Shop.Status> values)
            => builder.UseIndex(CacheOf(in builder).PreviousDerivedIndex, values);

        /// <summary>Keeps the rows that have a Previous.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, KeySetNarrower<long, global::Shop.Order, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithPrevious()
            => builder.UseIndex(CacheOf(in builder).PreviousDerivedHasValueIndex);

        /// <summary>Keeps the rows that have no Previous.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, KeySetNarrower<long, global::Shop.Order, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithoutPrevious()
            => builder.UseIndex(CacheOf(in builder).PreviousDerivedNoValueIndex);

        /// <summary>Keeps the rows whose Previous is not <paramref name="value"/>, which must be a constant.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, KeySetNarrower<long, global::Shop.Order, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithoutPrevious(global::Shop.Status value)
            => builder.UseIndex(CacheOf(in builder).PreviousDerivedNotEqualIndexFor(value));

        /// <summary>Keeps the rows whose Reference is <paramref name="value"/>.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, ListIndexEq<long, global::Shop.Order, global::System.Guid, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithReference(global::System.Guid value)
            => builder.UseIndex(CacheOf(in builder).ReferenceDerivedIndex, value);

        /// <summary>Keeps the rows whose Reference is the value <paramref name="selector"/> takes from the arguments of an execution.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, ListIndexEqArg<long, global::Shop.Order, global::System.Guid, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithReference(Func<TArgs, global::System.Guid> selector)
            => builder.UseIndex(CacheOf(in builder).ReferenceDerivedIndex, selector);

        /// <summary>Keeps the rows whose Reference is one of <paramref name="values"/>; an empty set keeps every row.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, ListIndexIn<long, global::Shop.Order, global::System.Guid, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithReference(ReadOnlyMemory<global::System.Guid> values)
            => builder.UseIndex(CacheOf(in builder).ReferenceDerivedIndex, values);

        /// <summary>Keeps the rows whose Reference is one of <paramref name="values"/>; an empty array keeps every row.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, ListIndexIn<long, global::Shop.Order, global::System.Guid, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithReference(global::System.Guid[] values)
            => builder.UseIndex(CacheOf(in builder).ReferenceDerivedIndex, values);

        /// <summary>Keeps the rows whose Reference is one of the values <paramref name="selector"/> takes from the arguments of an execution.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, ListIndexInArg<long, global::Shop.Order, global::System.Guid, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithReference(Func<TArgs, ReadOnlyMemory<global::System.Guid>> selector)
            => builder.UseIndex(CacheOf(in builder).ReferenceDerivedIndex, selector);

        /// <summary>Keeps the rows whose Reference is one of <paramref name="values"/>, copied now; an empty collection keeps every row.</summary>
        [OverloadResolutionPriority(-2)]
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, ListIndexIn<long, global::Shop.Order, global::System.Guid, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithReference(IReadOnlyCollection<global::System.Guid> values)
            => builder.UseIndex(CacheOf(in builder).ReferenceDerivedIndex, values);

        /// <summary>Keeps the rows whose Reference is within <paramref name="bounds"/>, <c>bounds =&gt; bounds.Gte(from).Lt(to)</c>.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, DerivedRangeNarrower<long, global::Shop.Order, global::System.Guid, TBounds, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithReference<TBounds>(Func<RangeQueryBuilder<global::System.Guid>, TBounds> bounds)
            where TBounds : struct, IRangeQueryBuilder<global::System.Guid>
            => builder.UseIndex(CacheOf(in builder).ReferenceDerivedRangeIndexFor(bounds), bounds);

        /// <summary>Keeps the rows whose Reference is within the bounds <paramref name="bounds"/> makes from the arguments of an execution.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, RangeArgNarrower<long, global::Shop.Order, global::System.Guid, TBounds, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithReference<TBounds>(Func<RangeQueryBuilder<global::System.Guid>, TArgs, TBounds> bounds)
            where TBounds : struct, IRangeQueryBuilder<global::System.Guid>
            => builder.UseIndex(CacheOf(in builder).ReferenceDerivedRangeIndex, bounds);

        /// <summary>Keeps the rows whose Reference is within two bounds taken from the arguments of an execution. A null bound is open; two keep every row.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, RangeOptionalArgNarrower<long, global::Shop.Order, global::System.Guid, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithReference(Func<TArgs, global::System.Guid?> from, Func<TArgs, global::System.Guid?> to, bool fromInclusive = true, bool toInclusive = true)
            => builder.UseIndex(CacheOf(in builder).ReferenceDerivedRangeIndex, from, to, fromInclusive, toInclusive);

        /// <summary>Keeps the rows whose Reference is within two bounds. A null bound is open; two keep every row.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, RangeOptionalNarrower<long, global::Shop.Order, global::System.Guid, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithReference(global::System.Guid? from, global::System.Guid? to, bool fromInclusive = true, bool toInclusive = true)
            => builder.UseIndex(CacheOf(in builder).ReferenceDerivedRangeIndex, from, to, fromInclusive, toInclusive);

        /// <summary>Keeps the rows whose Placed is <paramref name="value"/>.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, ListIndexEq<long, global::Shop.Order, global::System.DateTime, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithPlaced(global::System.DateTime value)
            => builder.UseIndex(CacheOf(in builder).PlacedDerivedIndex, value);

        /// <summary>Keeps the rows whose Placed is the value <paramref name="selector"/> takes from the arguments of an execution.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, ListIndexEqArg<long, global::Shop.Order, global::System.DateTime, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithPlaced(Func<TArgs, global::System.DateTime> selector)
            => builder.UseIndex(CacheOf(in builder).PlacedDerivedIndex, selector);

        /// <summary>Keeps the rows whose Placed is one of <paramref name="values"/>; an empty set keeps every row.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, ListIndexIn<long, global::Shop.Order, global::System.DateTime, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithPlaced(ReadOnlyMemory<global::System.DateTime> values)
            => builder.UseIndex(CacheOf(in builder).PlacedDerivedIndex, values);

        /// <summary>Keeps the rows whose Placed is one of <paramref name="values"/>; an empty array keeps every row.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, ListIndexIn<long, global::Shop.Order, global::System.DateTime, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithPlaced(global::System.DateTime[] values)
            => builder.UseIndex(CacheOf(in builder).PlacedDerivedIndex, values);

        /// <summary>Keeps the rows whose Placed is one of the values <paramref name="selector"/> takes from the arguments of an execution.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, ListIndexInArg<long, global::Shop.Order, global::System.DateTime, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithPlaced(Func<TArgs, ReadOnlyMemory<global::System.DateTime>> selector)
            => builder.UseIndex(CacheOf(in builder).PlacedDerivedIndex, selector);

        /// <summary>Keeps the rows whose Placed is one of <paramref name="values"/>, copied now; an empty collection keeps every row.</summary>
        [OverloadResolutionPriority(-2)]
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, ListIndexIn<long, global::Shop.Order, global::System.DateTime, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithPlaced(IReadOnlyCollection<global::System.DateTime> values)
            => builder.UseIndex(CacheOf(in builder).PlacedDerivedIndex, values);

        /// <summary>Keeps the rows whose Placed is within <paramref name="bounds"/>, <c>bounds =&gt; bounds.Gte(from).Lt(to)</c>.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, DerivedRangeNarrower<long, global::Shop.Order, global::System.DateTime, TBounds, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithPlaced<TBounds>(Func<RangeQueryBuilder<global::System.DateTime>, TBounds> bounds)
            where TBounds : struct, IRangeQueryBuilder<global::System.DateTime>
            => builder.UseIndex(CacheOf(in builder).PlacedDerivedRangeIndexFor(bounds), bounds);

        /// <summary>Keeps the rows whose Placed is within the bounds <paramref name="bounds"/> makes from the arguments of an execution.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, RangeArgNarrower<long, global::Shop.Order, global::System.DateTime, TBounds, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithPlaced<TBounds>(Func<RangeQueryBuilder<global::System.DateTime>, TArgs, TBounds> bounds)
            where TBounds : struct, IRangeQueryBuilder<global::System.DateTime>
            => builder.UseIndex(CacheOf(in builder).PlacedDerivedRangeIndex, bounds);

        /// <summary>Keeps the rows whose Placed is within two bounds taken from the arguments of an execution. A null bound is open; two keep every row.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, RangeOptionalArgNarrower<long, global::Shop.Order, global::System.DateTime, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithPlaced(Func<TArgs, global::System.DateTime?> from, Func<TArgs, global::System.DateTime?> to, bool fromInclusive = true, bool toInclusive = true)
            => builder.UseIndex(CacheOf(in builder).PlacedDerivedRangeIndex, from, to, fromInclusive, toInclusive);

        /// <summary>Keeps the rows whose Placed is within two bounds. A null bound is open; two keep every row.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, RangeOptionalNarrower<long, global::Shop.Order, global::System.DateTime, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithPlaced(global::System.DateTime? from, global::System.DateTime? to, bool fromInclusive = true, bool toInclusive = true)
            => builder.UseIndex(CacheOf(in builder).PlacedDerivedRangeIndex, from, to, fromInclusive, toInclusive);

        /// <summary>Keeps the rows whose Codes is <paramref name="value"/>.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, ListIndexEq<long, global::Shop.Order, int, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithCodes(int value)
            => builder.UseIndex(CacheOf(in builder).CodesDerivedIndex.Forward, value);

        /// <summary>Keeps the rows whose Codes is the value <paramref name="selector"/> takes from the arguments of an execution.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, ListIndexEqArg<long, global::Shop.Order, int, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithCodes(Func<TArgs, int> selector)
            => builder.UseIndex(CacheOf(in builder).CodesDerivedIndex.Forward, selector);

        /// <summary>Keeps the rows whose Codes is one of <paramref name="values"/>; an empty set keeps every row.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, ListIndexIn<long, global::Shop.Order, int, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithCodes(ReadOnlyMemory<int> values)
            => builder.UseIndex(CacheOf(in builder).CodesDerivedIndex.Forward, values);

        /// <summary>Keeps the rows whose Codes is one of <paramref name="values"/>; an empty array keeps every row.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, ListIndexIn<long, global::Shop.Order, int, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithCodes(int[] values)
            => builder.UseIndex(CacheOf(in builder).CodesDerivedIndex.Forward, values);

        /// <summary>Keeps the rows whose Codes is one of the values <paramref name="selector"/> takes from the arguments of an execution.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, ListIndexInArg<long, global::Shop.Order, int, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithCodes(Func<TArgs, ReadOnlyMemory<int>> selector)
            => builder.UseIndex(CacheOf(in builder).CodesDerivedIndex.Forward, selector);

        /// <summary>Keeps the rows whose Codes is one of <paramref name="values"/>, copied now; an empty collection keeps every row.</summary>
        [OverloadResolutionPriority(-2)]
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, ListIndexIn<long, global::Shop.Order, int, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithCodes(IReadOnlyCollection<int> values)
            => builder.UseIndex(CacheOf(in builder).CodesDerivedIndex.Forward, values);

        /// <summary>Keeps the rows whose History is <paramref name="value"/>.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, ListIndexEq<long, global::Shop.Order, global::Shop.Status, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithHistory(global::Shop.Status value)
            => builder.UseIndex(CacheOf(in builder).HistoryDerivedIndex.Forward, value);

        /// <summary>Keeps the rows whose History is the value <paramref name="selector"/> takes from the arguments of an execution.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, ListIndexEqArg<long, global::Shop.Order, global::Shop.Status, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithHistory(Func<TArgs, global::Shop.Status> selector)
            => builder.UseIndex(CacheOf(in builder).HistoryDerivedIndex.Forward, selector);

        /// <summary>Keeps the rows whose History is one of <paramref name="values"/>; an empty set keeps every row.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, ListIndexIn<long, global::Shop.Order, global::Shop.Status, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithHistory(ReadOnlyMemory<global::Shop.Status> values)
            => builder.UseIndex(CacheOf(in builder).HistoryDerivedIndex.Forward, values);

        /// <summary>Keeps the rows whose History is one of <paramref name="values"/>; an empty array keeps every row.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, ListIndexIn<long, global::Shop.Order, global::Shop.Status, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithHistory(global::Shop.Status[] values)
            => builder.UseIndex(CacheOf(in builder).HistoryDerivedIndex.Forward, values);

        /// <summary>Keeps the rows whose History is one of the values <paramref name="selector"/> takes from the arguments of an execution.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, ListIndexInArg<long, global::Shop.Order, global::Shop.Status, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithHistory(Func<TArgs, ReadOnlyMemory<global::Shop.Status>> selector)
            => builder.UseIndex(CacheOf(in builder).HistoryDerivedIndex.Forward, selector);

        /// <summary>Keeps the rows whose History is one of <paramref name="values"/>, copied now; an empty collection keeps every row.</summary>
        [OverloadResolutionPriority(-2)]
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, ListIndexIn<long, global::Shop.Order, global::Shop.Status, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithHistory(IReadOnlyCollection<global::Shop.Status> values)
            => builder.UseIndex(CacheOf(in builder).HistoryDerivedIndex.Forward, values);

        /// <summary>Keeps the rows whose RawId is <paramref name="value"/>.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, ListIndexEq<long, global::Shop.Order, global::System.Guid, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithRawId(global::System.Guid value)
            => builder.UseIndex(CacheOf(in builder).RawIdDerivedIndex, value);

        /// <summary>Keeps the rows whose RawId is the value <paramref name="selector"/> takes from the arguments of an execution.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, ListIndexEqArg<long, global::Shop.Order, global::System.Guid, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithRawId(Func<TArgs, global::System.Guid> selector)
            => builder.UseIndex(CacheOf(in builder).RawIdDerivedIndex, selector);

        /// <summary>Keeps the rows whose RawId is one of <paramref name="values"/>; an empty set keeps every row.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, ListIndexIn<long, global::Shop.Order, global::System.Guid, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithRawId(ReadOnlyMemory<global::System.Guid> values)
            => builder.UseIndex(CacheOf(in builder).RawIdDerivedIndex, values);

        /// <summary>Keeps the rows whose RawId is one of <paramref name="values"/>; an empty array keeps every row.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, ListIndexIn<long, global::Shop.Order, global::System.Guid, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithRawId(global::System.Guid[] values)
            => builder.UseIndex(CacheOf(in builder).RawIdDerivedIndex, values);

        /// <summary>Keeps the rows whose RawId is one of the values <paramref name="selector"/> takes from the arguments of an execution.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, ListIndexInArg<long, global::Shop.Order, global::System.Guid, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithRawId(Func<TArgs, ReadOnlyMemory<global::System.Guid>> selector)
            => builder.UseIndex(CacheOf(in builder).RawIdDerivedIndex, selector);

        /// <summary>Keeps the rows whose RawId is one of <paramref name="values"/>, copied now; an empty collection keeps every row.</summary>
        [OverloadResolutionPriority(-2)]
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, ListIndexIn<long, global::Shop.Order, global::System.Guid, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithRawId(IReadOnlyCollection<global::System.Guid> values)
            => builder.UseIndex(CacheOf(in builder).RawIdDerivedIndex, values);

        /// <summary>Keeps the rows whose RawId is within <paramref name="bounds"/>, <c>bounds =&gt; bounds.Gte(from).Lt(to)</c>.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, DerivedRangeNarrower<long, global::Shop.Order, global::System.Guid, TBounds, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithRawId<TBounds>(Func<RangeQueryBuilder<global::System.Guid>, TBounds> bounds)
            where TBounds : struct, IRangeQueryBuilder<global::System.Guid>
            => builder.UseIndex(CacheOf(in builder).RawIdDerivedRangeIndexFor(bounds), bounds);

        /// <summary>Keeps the rows whose RawId is within the bounds <paramref name="bounds"/> makes from the arguments of an execution.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, RangeArgNarrower<long, global::Shop.Order, global::System.Guid, TBounds, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithRawId<TBounds>(Func<RangeQueryBuilder<global::System.Guid>, TArgs, TBounds> bounds)
            where TBounds : struct, IRangeQueryBuilder<global::System.Guid>
            => builder.UseIndex(CacheOf(in builder).RawIdDerivedRangeIndex, bounds);

        /// <summary>Keeps the rows whose RawId is within two bounds taken from the arguments of an execution. A null bound is open; two keep every row.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, RangeOptionalArgNarrower<long, global::Shop.Order, global::System.Guid, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithRawId(Func<TArgs, global::System.Guid?> from, Func<TArgs, global::System.Guid?> to, bool fromInclusive = true, bool toInclusive = true)
            => builder.UseIndex(CacheOf(in builder).RawIdDerivedRangeIndex, from, to, fromInclusive, toInclusive);

        /// <summary>Keeps the rows whose RawId is within two bounds. A null bound is open; two keep every row.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, RangeOptionalNarrower<long, global::Shop.Order, global::System.Guid, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithRawId(global::System.Guid? from, global::System.Guid? to, bool fromInclusive = true, bool toInclusive = true)
            => builder.UseIndex(CacheOf(in builder).RawIdDerivedRangeIndex, from, to, fromInclusive, toInclusive);

        /// <summary>Keeps the rows whose Token is <paramref name="value"/>.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, ListIndexEq<long, global::Shop.Order, string, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithToken(string value)
            => builder.UseIndex(CacheOf(in builder).TokenDerivedIndex, value);

        /// <summary>Keeps the rows whose Token is the value <paramref name="selector"/> takes from the arguments of an execution.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, ListIndexEqArg<long, global::Shop.Order, string, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithToken(Func<TArgs, string> selector)
            => builder.UseIndex(CacheOf(in builder).TokenDerivedIndex, selector);

        /// <summary>Keeps the rows whose Token is one of <paramref name="values"/>; an empty set keeps every row.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, ListIndexIn<long, global::Shop.Order, string, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithToken(ReadOnlyMemory<string> values)
            => builder.UseIndex(CacheOf(in builder).TokenDerivedIndex, values);

        /// <summary>Keeps the rows whose Token is one of <paramref name="values"/>; an empty array keeps every row.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, ListIndexIn<long, global::Shop.Order, string, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithToken(string[] values)
            => builder.UseIndex(CacheOf(in builder).TokenDerivedIndex, values);

        /// <summary>Keeps the rows whose Token is one of the values <paramref name="selector"/> takes from the arguments of an execution.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, ListIndexInArg<long, global::Shop.Order, string, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithToken(Func<TArgs, ReadOnlyMemory<string>> selector)
            => builder.UseIndex(CacheOf(in builder).TokenDerivedIndex, selector);

        /// <summary>Keeps the rows whose Token is one of <paramref name="values"/>, copied now; an empty collection keeps every row.</summary>
        [OverloadResolutionPriority(-2)]
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, ListIndexIn<long, global::Shop.Order, string, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithToken(IReadOnlyCollection<string> values)
            => builder.UseIndex(CacheOf(in builder).TokenDerivedIndex, values);

        /// <summary>Keeps the rows whose Token is within <paramref name="bounds"/>, <c>bounds =&gt; bounds.Gte(from).Lt(to)</c>.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, DerivedRangeNarrower<long, global::Shop.Order, string, TBounds, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithToken<TBounds>(Func<RangeQueryBuilder<string>, TBounds> bounds)
            where TBounds : struct, IRangeQueryBuilder<string>
            => builder.UseIndex(CacheOf(in builder).TokenDerivedRangeIndexFor(bounds), bounds);

        /// <summary>Keeps the rows whose Token is within the bounds <paramref name="bounds"/> makes from the arguments of an execution.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, RangeArgNarrower<long, global::Shop.Order, string, TBounds, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithToken<TBounds>(Func<RangeQueryBuilder<string>, TArgs, TBounds> bounds)
            where TBounds : struct, IRangeQueryBuilder<string>
            => builder.UseIndex(CacheOf(in builder).TokenDerivedRangeIndex, bounds);

        /// <summary>Keeps the rows whose Token is within two bounds taken from the arguments of an execution. A null bound is open; two keep every row.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, RangeOptionalRefArgNarrower<long, global::Shop.Order, string, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithToken(Func<TArgs, string?> from, Func<TArgs, string?> to, bool fromInclusive = true, bool toInclusive = true)
            => builder.UseIndex(CacheOf(in builder).TokenDerivedRangeIndex, from, to, fromInclusive, toInclusive);

        /// <summary>Keeps the rows whose Token is within two bounds. A null bound is open; two keep every row.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, RangeOptionalNarrower<long, global::Shop.Order, string, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithToken(string? from, string? to, bool fromInclusive = true, bool toInclusive = true)
            => builder.UseIndex(CacheOf(in builder).TokenDerivedRangeIndex, from, to, fromInclusive, toInclusive);

        /// <summary>Keeps the rows whose Token is not <paramref name="value"/>, which must be a constant.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, KeySetNarrower<long, global::Shop.Order, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithoutToken(string value)
            => builder.UseIndex(CacheOf(in builder).TokenDerivedNotEqualIndexFor(value));

        /// <summary>Keeps the rows whose Ignored is <paramref name="value"/>.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, ListIndexEq<long, global::Shop.Order, string, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithIgnored(string value)
            => builder.UseIndex(CacheOf(in builder).IgnoredDerivedIndex, value);

        /// <summary>Keeps the rows whose Ignored is the value <paramref name="selector"/> takes from the arguments of an execution.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, ListIndexEqArg<long, global::Shop.Order, string, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithIgnored(Func<TArgs, string> selector)
            => builder.UseIndex(CacheOf(in builder).IgnoredDerivedIndex, selector);

        /// <summary>Keeps the rows whose Ignored is one of <paramref name="values"/>; an empty set keeps every row.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, ListIndexIn<long, global::Shop.Order, string, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithIgnored(ReadOnlyMemory<string> values)
            => builder.UseIndex(CacheOf(in builder).IgnoredDerivedIndex, values);

        /// <summary>Keeps the rows whose Ignored is one of <paramref name="values"/>; an empty array keeps every row.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, ListIndexIn<long, global::Shop.Order, string, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithIgnored(string[] values)
            => builder.UseIndex(CacheOf(in builder).IgnoredDerivedIndex, values);

        /// <summary>Keeps the rows whose Ignored is one of the values <paramref name="selector"/> takes from the arguments of an execution.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, ListIndexInArg<long, global::Shop.Order, string, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithIgnored(Func<TArgs, ReadOnlyMemory<string>> selector)
            => builder.UseIndex(CacheOf(in builder).IgnoredDerivedIndex, selector);

        /// <summary>Keeps the rows whose Ignored is one of <paramref name="values"/>, copied now; an empty collection keeps every row.</summary>
        [OverloadResolutionPriority(-2)]
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, ListIndexIn<long, global::Shop.Order, string, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithIgnored(IReadOnlyCollection<string> values)
            => builder.UseIndex(CacheOf(in builder).IgnoredDerivedIndex, values);

        /// <summary>Keeps the rows whose Ignored is within <paramref name="bounds"/>, <c>bounds =&gt; bounds.Gte(from).Lt(to)</c>.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, DerivedRangeNarrower<long, global::Shop.Order, string, TBounds, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithIgnored<TBounds>(Func<RangeQueryBuilder<string>, TBounds> bounds)
            where TBounds : struct, IRangeQueryBuilder<string>
            => builder.UseIndex(CacheOf(in builder).IgnoredDerivedRangeIndexFor(bounds), bounds);

        /// <summary>Keeps the rows whose Ignored is within the bounds <paramref name="bounds"/> makes from the arguments of an execution.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, RangeArgNarrower<long, global::Shop.Order, string, TBounds, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithIgnored<TBounds>(Func<RangeQueryBuilder<string>, TArgs, TBounds> bounds)
            where TBounds : struct, IRangeQueryBuilder<string>
            => builder.UseIndex(CacheOf(in builder).IgnoredDerivedRangeIndex, bounds);

        /// <summary>Keeps the rows whose Ignored is within two bounds taken from the arguments of an execution. A null bound is open; two keep every row.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, RangeOptionalRefArgNarrower<long, global::Shop.Order, string, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithIgnored(Func<TArgs, string?> from, Func<TArgs, string?> to, bool fromInclusive = true, bool toInclusive = true)
            => builder.UseIndex(CacheOf(in builder).IgnoredDerivedRangeIndex, from, to, fromInclusive, toInclusive);

        /// <summary>Keeps the rows whose Ignored is within two bounds. A null bound is open; two keep every row.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, RangeOptionalNarrower<long, global::Shop.Order, string, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithIgnored(string? from, string? to, bool fromInclusive = true, bool toInclusive = true)
            => builder.UseIndex(CacheOf(in builder).IgnoredDerivedRangeIndex, from, to, fromInclusive, toInclusive);

        /// <summary>Keeps the rows whose Ignored is not <paramref name="value"/>, which must be a constant.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, KeySetNarrower<long, global::Shop.Order, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithoutIgnored(string value)
            => builder.UseIndex(CacheOf(in builder).IgnoredDerivedNotEqualIndexFor(value));

        /// <summary>Keeps the rows whose RegionCode is <paramref name="value"/>.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, ListIndexEq<long, global::Shop.Order, global::Shop.Region, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithRegionCode(global::Shop.Region value)
            => builder.UseIndex(CacheOf(in builder).RegionCodeDerivedIndex, value);

        /// <summary>Keeps the rows whose RegionCode is the value <paramref name="selector"/> takes from the arguments of an execution.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, ListIndexEqArg<long, global::Shop.Order, global::Shop.Region, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithRegionCode(Func<TArgs, global::Shop.Region> selector)
            => builder.UseIndex(CacheOf(in builder).RegionCodeDerivedIndex, selector);

        /// <summary>Keeps the rows whose RegionCode is one of <paramref name="values"/>; an empty set keeps every row.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, ListIndexIn<long, global::Shop.Order, global::Shop.Region, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithRegionCode(ReadOnlyMemory<global::Shop.Region> values)
            => builder.UseIndex(CacheOf(in builder).RegionCodeDerivedIndex, values);

        /// <summary>Keeps the rows whose RegionCode is one of <paramref name="values"/>; an empty array keeps every row.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, ListIndexIn<long, global::Shop.Order, global::Shop.Region, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithRegionCode(global::Shop.Region[] values)
            => builder.UseIndex(CacheOf(in builder).RegionCodeDerivedIndex, values);

        /// <summary>Keeps the rows whose RegionCode is one of the values <paramref name="selector"/> takes from the arguments of an execution.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, ListIndexInArg<long, global::Shop.Order, global::Shop.Region, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithRegionCode(Func<TArgs, ReadOnlyMemory<global::Shop.Region>> selector)
            => builder.UseIndex(CacheOf(in builder).RegionCodeDerivedIndex, selector);

        /// <summary>Keeps the rows whose RegionCode is one of <paramref name="values"/>, copied now; an empty collection keeps every row.</summary>
        [OverloadResolutionPriority(-2)]
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, ListIndexIn<long, global::Shop.Order, global::Shop.Region, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithRegionCode(IReadOnlyCollection<global::Shop.Region> values)
            => builder.UseIndex(CacheOf(in builder).RegionCodeDerivedIndex, values);

        /// <summary>Keeps the rows whose RegionCode is not <paramref name="value"/>, which must be a constant.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, KeySetNarrower<long, global::Shop.Order, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithoutRegionCode(global::Shop.Region value)
            => builder.UseIndex(CacheOf(in builder).RegionCodeDerivedNotEqualIndexFor(value));

        /// <summary>Keeps the rows whose Region is <paramref name="value"/>.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, ListIndexEq<long, global::Shop.Order, string, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithRegion(string value)
            => builder.UseIndex(CacheOf(in builder).RegionDerivedIndex, value);

        /// <summary>Keeps the rows whose Region is the value <paramref name="selector"/> takes from the arguments of an execution.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, ListIndexEqArg<long, global::Shop.Order, string, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithRegion(Func<TArgs, string> selector)
            => builder.UseIndex(CacheOf(in builder).RegionDerivedIndex, selector);

        /// <summary>Keeps the rows whose Region is one of <paramref name="values"/>; an empty set keeps every row.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, ListIndexIn<long, global::Shop.Order, string, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithRegion(ReadOnlyMemory<string> values)
            => builder.UseIndex(CacheOf(in builder).RegionDerivedIndex, values);

        /// <summary>Keeps the rows whose Region is one of <paramref name="values"/>; an empty array keeps every row.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, ListIndexIn<long, global::Shop.Order, string, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithRegion(string[] values)
            => builder.UseIndex(CacheOf(in builder).RegionDerivedIndex, values);

        /// <summary>Keeps the rows whose Region is one of the values <paramref name="selector"/> takes from the arguments of an execution.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, ListIndexInArg<long, global::Shop.Order, string, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithRegion(Func<TArgs, ReadOnlyMemory<string>> selector)
            => builder.UseIndex(CacheOf(in builder).RegionDerivedIndex, selector);

        /// <summary>Keeps the rows whose Region is one of <paramref name="values"/>, copied now; an empty collection keeps every row.</summary>
        [OverloadResolutionPriority(-2)]
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, ListIndexIn<long, global::Shop.Order, string, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithRegion(IReadOnlyCollection<string> values)
            => builder.UseIndex(CacheOf(in builder).RegionDerivedIndex, values);

        /// <summary>Keeps the rows whose Region is within <paramref name="bounds"/>, <c>bounds =&gt; bounds.Gte(from).Lt(to)</c>.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, DerivedRangeNarrower<long, global::Shop.Order, string, TBounds, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithRegion<TBounds>(Func<RangeQueryBuilder<string>, TBounds> bounds)
            where TBounds : struct, IRangeQueryBuilder<string>
            => builder.UseIndex(CacheOf(in builder).RegionDerivedRangeIndexFor(bounds), bounds);

        /// <summary>Keeps the rows whose Region is within the bounds <paramref name="bounds"/> makes from the arguments of an execution.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, RangeArgNarrower<long, global::Shop.Order, string, TBounds, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithRegion<TBounds>(Func<RangeQueryBuilder<string>, TArgs, TBounds> bounds)
            where TBounds : struct, IRangeQueryBuilder<string>
            => builder.UseIndex(CacheOf(in builder).RegionDerivedRangeIndex, bounds);

        /// <summary>Keeps the rows whose Region is within two bounds taken from the arguments of an execution. A null bound is open; two keep every row.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, RangeOptionalRefArgNarrower<long, global::Shop.Order, string, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithRegion(Func<TArgs, string?> from, Func<TArgs, string?> to, bool fromInclusive = true, bool toInclusive = true)
            => builder.UseIndex(CacheOf(in builder).RegionDerivedRangeIndex, from, to, fromInclusive, toInclusive);

        /// <summary>Keeps the rows whose Region is within two bounds. A null bound is open; two keep every row.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, RangeOptionalNarrower<long, global::Shop.Order, string, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithRegion(string? from, string? to, bool fromInclusive = true, bool toInclusive = true)
            => builder.UseIndex(CacheOf(in builder).RegionDerivedRangeIndex, from, to, fromInclusive, toInclusive);

        /// <summary>Keeps the rows whose Region is not <paramref name="value"/>, which must be a constant.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, KeySetNarrower<long, global::Shop.Order, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithoutRegion(string value)
            => builder.UseIndex(CacheOf(in builder).RegionDerivedNotEqualIndexFor(value));

        /// <summary>Keeps the rows whose Tenant is <paramref name="value"/>.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, ListIndexEq<long, global::Shop.Order, string, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithTenant(string value)
            => builder.UseIndex(CacheOf(in builder).TenantDerivedIndex, value);

        /// <summary>Keeps the rows whose Tenant is the value <paramref name="selector"/> takes from the arguments of an execution.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, ListIndexEqArg<long, global::Shop.Order, string, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithTenant(Func<TArgs, string> selector)
            => builder.UseIndex(CacheOf(in builder).TenantDerivedIndex, selector);

        /// <summary>Keeps the rows whose Tenant is one of <paramref name="values"/>; an empty set keeps every row.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, ListIndexIn<long, global::Shop.Order, string, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithTenant(ReadOnlyMemory<string> values)
            => builder.UseIndex(CacheOf(in builder).TenantDerivedIndex, values);

        /// <summary>Keeps the rows whose Tenant is one of <paramref name="values"/>; an empty array keeps every row.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, ListIndexIn<long, global::Shop.Order, string, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithTenant(string[] values)
            => builder.UseIndex(CacheOf(in builder).TenantDerivedIndex, values);

        /// <summary>Keeps the rows whose Tenant is one of the values <paramref name="selector"/> takes from the arguments of an execution.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, ListIndexInArg<long, global::Shop.Order, string, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithTenant(Func<TArgs, ReadOnlyMemory<string>> selector)
            => builder.UseIndex(CacheOf(in builder).TenantDerivedIndex, selector);

        /// <summary>Keeps the rows whose Tenant is one of <paramref name="values"/>, copied now; an empty collection keeps every row.</summary>
        [OverloadResolutionPriority(-2)]
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, ListIndexIn<long, global::Shop.Order, string, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithTenant(IReadOnlyCollection<string> values)
            => builder.UseIndex(CacheOf(in builder).TenantDerivedIndex, values);

        /// <summary>Keeps the rows whose Tenant is within <paramref name="bounds"/>, <c>bounds =&gt; bounds.Gte(from).Lt(to)</c>.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, DerivedRangeNarrower<long, global::Shop.Order, string, TBounds, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithTenant<TBounds>(Func<RangeQueryBuilder<string>, TBounds> bounds)
            where TBounds : struct, IRangeQueryBuilder<string>
            => builder.UseIndex(CacheOf(in builder).TenantDerivedRangeIndexFor(bounds), bounds);

        /// <summary>Keeps the rows whose Tenant is within the bounds <paramref name="bounds"/> makes from the arguments of an execution.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, RangeArgNarrower<long, global::Shop.Order, string, TBounds, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithTenant<TBounds>(Func<RangeQueryBuilder<string>, TArgs, TBounds> bounds)
            where TBounds : struct, IRangeQueryBuilder<string>
            => builder.UseIndex(CacheOf(in builder).TenantDerivedRangeIndex, bounds);

        /// <summary>Keeps the rows whose Tenant is within two bounds taken from the arguments of an execution. A null bound is open; two keep every row.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, RangeOptionalRefArgNarrower<long, global::Shop.Order, string, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithTenant(Func<TArgs, string?> from, Func<TArgs, string?> to, bool fromInclusive = true, bool toInclusive = true)
            => builder.UseIndex(CacheOf(in builder).TenantDerivedRangeIndex, from, to, fromInclusive, toInclusive);

        /// <summary>Keeps the rows whose Tenant is within two bounds. A null bound is open; two keep every row.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, RangeOptionalNarrower<long, global::Shop.Order, string, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithTenant(string? from, string? to, bool fromInclusive = true, bool toInclusive = true)
            => builder.UseIndex(CacheOf(in builder).TenantDerivedRangeIndex, from, to, fromInclusive, toInclusive);

        /// <summary>Keeps the rows that have a Tenant.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, KeySetNarrower<long, global::Shop.Order, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithTenant()
            => builder.UseIndex(CacheOf(in builder).TenantDerivedHasValueIndex);

        /// <summary>Keeps the rows that have no Tenant.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, KeySetNarrower<long, global::Shop.Order, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithoutTenant()
            => builder.UseIndex(CacheOf(in builder).TenantDerivedNoValueIndex);

        /// <summary>Keeps the rows whose Tenant is not <paramref name="value"/>, which must be a constant.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, KeySetNarrower<long, global::Shop.Order, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithoutTenant(string value)
            => builder.UseIndex(CacheOf(in builder).TenantDerivedNotEqualIndexFor(value));

        /// <summary>Keeps the rows whose Tier is <paramref name="value"/>.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, ListIndexEq<long, global::Shop.Order, int, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithTier(int value)
            => builder.UseIndex(CacheOf(in builder).TierDerivedIndex, value);

        /// <summary>Keeps the rows whose Tier is the value <paramref name="selector"/> takes from the arguments of an execution.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, ListIndexEqArg<long, global::Shop.Order, int, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithTier(Func<TArgs, int> selector)
            => builder.UseIndex(CacheOf(in builder).TierDerivedIndex, selector);

        /// <summary>Keeps the rows whose Tier is one of <paramref name="values"/>; an empty set keeps every row.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, ListIndexIn<long, global::Shop.Order, int, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithTier(ReadOnlyMemory<int> values)
            => builder.UseIndex(CacheOf(in builder).TierDerivedIndex, values);

        /// <summary>Keeps the rows whose Tier is one of <paramref name="values"/>; an empty array keeps every row.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, ListIndexIn<long, global::Shop.Order, int, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithTier(int[] values)
            => builder.UseIndex(CacheOf(in builder).TierDerivedIndex, values);

        /// <summary>Keeps the rows whose Tier is one of the values <paramref name="selector"/> takes from the arguments of an execution.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, ListIndexInArg<long, global::Shop.Order, int, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithTier(Func<TArgs, ReadOnlyMemory<int>> selector)
            => builder.UseIndex(CacheOf(in builder).TierDerivedIndex, selector);

        /// <summary>Keeps the rows whose Tier is one of <paramref name="values"/>, copied now; an empty collection keeps every row.</summary>
        [OverloadResolutionPriority(-2)]
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, ListIndexIn<long, global::Shop.Order, int, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithTier(IReadOnlyCollection<int> values)
            => builder.UseIndex(CacheOf(in builder).TierDerivedIndex, values);

        /// <summary>Keeps the rows whose Tier is within <paramref name="bounds"/>, <c>bounds =&gt; bounds.Gte(from).Lt(to)</c>.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, DerivedRangeNarrower<long, global::Shop.Order, int, TBounds, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithTier<TBounds>(Func<RangeQueryBuilder<int>, TBounds> bounds)
            where TBounds : struct, IRangeQueryBuilder<int>
            => builder.UseIndex(CacheOf(in builder).TierDerivedRangeIndexFor(bounds), bounds);

        /// <summary>Keeps the rows whose Tier is within the bounds <paramref name="bounds"/> makes from the arguments of an execution.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, RangeArgNarrower<long, global::Shop.Order, int, TBounds, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithTier<TBounds>(Func<RangeQueryBuilder<int>, TArgs, TBounds> bounds)
            where TBounds : struct, IRangeQueryBuilder<int>
            => builder.UseIndex(CacheOf(in builder).TierDerivedRangeIndex, bounds);

        /// <summary>Keeps the rows whose Tier is within two bounds taken from the arguments of an execution. A null bound is open; two keep every row.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, RangeOptionalArgNarrower<long, global::Shop.Order, int, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithTier(Func<TArgs, int?> from, Func<TArgs, int?> to, bool fromInclusive = true, bool toInclusive = true)
            => builder.UseIndex(CacheOf(in builder).TierDerivedRangeIndex, from, to, fromInclusive, toInclusive);

        /// <summary>Keeps the rows whose Tier is within two bounds. A null bound is open; two keep every row.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, RangeOptionalNarrower<long, global::Shop.Order, int, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithTier(int? from, int? to, bool fromInclusive = true, bool toInclusive = true)
            => builder.UseIndex(CacheOf(in builder).TierDerivedRangeIndex, from, to, fromInclusive, toInclusive);

        /// <summary>Keeps the rows whose Tier is not <paramref name="value"/>, which must be a constant.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, KeySetNarrower<long, global::Shop.Order, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithoutTier(int value)
            => builder.UseIndex(CacheOf(in builder).TierDerivedNotEqualIndexFor(value));

        /// <summary>Keeps the rows whose Trace is <paramref name="value"/>.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, ListIndexEq<long, global::Shop.Order, long, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithTrace(long value)
            => builder.UseIndex(CacheOf(in builder).TraceDerivedIndex, value);

        /// <summary>Keeps the rows whose Trace is the value <paramref name="selector"/> takes from the arguments of an execution.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, ListIndexEqArg<long, global::Shop.Order, long, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithTrace(Func<TArgs, long> selector)
            => builder.UseIndex(CacheOf(in builder).TraceDerivedIndex, selector);

        /// <summary>Keeps the rows whose Trace is one of <paramref name="values"/>; an empty set keeps every row.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, ListIndexIn<long, global::Shop.Order, long, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithTrace(ReadOnlyMemory<long> values)
            => builder.UseIndex(CacheOf(in builder).TraceDerivedIndex, values);

        /// <summary>Keeps the rows whose Trace is one of <paramref name="values"/>; an empty array keeps every row.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, ListIndexIn<long, global::Shop.Order, long, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithTrace(long[] values)
            => builder.UseIndex(CacheOf(in builder).TraceDerivedIndex, values);

        /// <summary>Keeps the rows whose Trace is one of the values <paramref name="selector"/> takes from the arguments of an execution.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, ListIndexInArg<long, global::Shop.Order, long, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithTrace(Func<TArgs, ReadOnlyMemory<long>> selector)
            => builder.UseIndex(CacheOf(in builder).TraceDerivedIndex, selector);

        /// <summary>Keeps the rows whose Trace is one of <paramref name="values"/>, copied now; an empty collection keeps every row.</summary>
        [OverloadResolutionPriority(-2)]
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, ListIndexIn<long, global::Shop.Order, long, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithTrace(IReadOnlyCollection<long> values)
            => builder.UseIndex(CacheOf(in builder).TraceDerivedIndex, values);

        /// <summary>Keeps the rows whose Trace is within <paramref name="bounds"/>, <c>bounds =&gt; bounds.Gte(from).Lt(to)</c>.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, DerivedRangeNarrower<long, global::Shop.Order, long, TBounds, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithTrace<TBounds>(Func<RangeQueryBuilder<long>, TBounds> bounds)
            where TBounds : struct, IRangeQueryBuilder<long>
            => builder.UseIndex(CacheOf(in builder).TraceDerivedRangeIndexFor(bounds), bounds);

        /// <summary>Keeps the rows whose Trace is within the bounds <paramref name="bounds"/> makes from the arguments of an execution.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, RangeArgNarrower<long, global::Shop.Order, long, TBounds, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithTrace<TBounds>(Func<RangeQueryBuilder<long>, TArgs, TBounds> bounds)
            where TBounds : struct, IRangeQueryBuilder<long>
            => builder.UseIndex(CacheOf(in builder).TraceDerivedRangeIndex, bounds);

        /// <summary>Keeps the rows whose Trace is within two bounds taken from the arguments of an execution. A null bound is open; two keep every row.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, RangeOptionalArgNarrower<long, global::Shop.Order, long, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithTrace(Func<TArgs, long?> from, Func<TArgs, long?> to, bool fromInclusive = true, bool toInclusive = true)
            => builder.UseIndex(CacheOf(in builder).TraceDerivedRangeIndex, from, to, fromInclusive, toInclusive);

        /// <summary>Keeps the rows whose Trace is within two bounds. A null bound is open; two keep every row.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, RangeOptionalNarrower<long, global::Shop.Order, long, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithTrace(long? from, long? to, bool fromInclusive = true, bool toInclusive = true)
            => builder.UseIndex(CacheOf(in builder).TraceDerivedRangeIndex, from, to, fromInclusive, toInclusive);

        /// <summary>Keeps the rows that have a Trace.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, KeySetNarrower<long, global::Shop.Order, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithTrace()
            => builder.UseIndex(CacheOf(in builder).TraceDerivedHasValueIndex);

        /// <summary>Keeps the rows that have no Trace.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, KeySetNarrower<long, global::Shop.Order, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithoutTrace()
            => builder.UseIndex(CacheOf(in builder).TraceDerivedNoValueIndex);

        /// <summary>Keeps the rows whose Trace is not <paramref name="value"/>, which must be a constant.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, KeySetNarrower<long, global::Shop.Order, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithoutTrace(long value)
            => builder.UseIndex(CacheOf(in builder).TraceDerivedNotEqualIndexFor(value));

        /// <summary>Keeps the rows whose Request is <paramref name="value"/>.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, ListIndexEq<long, global::Shop.Order, global::System.Guid, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithRequest(global::System.Guid value)
            => builder.UseIndex(CacheOf(in builder).RequestDerivedIndex, value);

        /// <summary>Keeps the rows whose Request is the value <paramref name="selector"/> takes from the arguments of an execution.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, ListIndexEqArg<long, global::Shop.Order, global::System.Guid, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithRequest(Func<TArgs, global::System.Guid> selector)
            => builder.UseIndex(CacheOf(in builder).RequestDerivedIndex, selector);

        /// <summary>Keeps the rows whose Request is one of <paramref name="values"/>; an empty set keeps every row.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, ListIndexIn<long, global::Shop.Order, global::System.Guid, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithRequest(ReadOnlyMemory<global::System.Guid> values)
            => builder.UseIndex(CacheOf(in builder).RequestDerivedIndex, values);

        /// <summary>Keeps the rows whose Request is one of <paramref name="values"/>; an empty array keeps every row.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, ListIndexIn<long, global::Shop.Order, global::System.Guid, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithRequest(global::System.Guid[] values)
            => builder.UseIndex(CacheOf(in builder).RequestDerivedIndex, values);

        /// <summary>Keeps the rows whose Request is one of the values <paramref name="selector"/> takes from the arguments of an execution.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, ListIndexInArg<long, global::Shop.Order, global::System.Guid, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithRequest(Func<TArgs, ReadOnlyMemory<global::System.Guid>> selector)
            => builder.UseIndex(CacheOf(in builder).RequestDerivedIndex, selector);

        /// <summary>Keeps the rows whose Request is one of <paramref name="values"/>, copied now; an empty collection keeps every row.</summary>
        [OverloadResolutionPriority(-2)]
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, ListIndexIn<long, global::Shop.Order, global::System.Guid, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithRequest(IReadOnlyCollection<global::System.Guid> values)
            => builder.UseIndex(CacheOf(in builder).RequestDerivedIndex, values);

        /// <summary>Keeps the rows whose Request is within <paramref name="bounds"/>, <c>bounds =&gt; bounds.Gte(from).Lt(to)</c>.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, DerivedRangeNarrower<long, global::Shop.Order, global::System.Guid, TBounds, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithRequest<TBounds>(Func<RangeQueryBuilder<global::System.Guid>, TBounds> bounds)
            where TBounds : struct, IRangeQueryBuilder<global::System.Guid>
            => builder.UseIndex(CacheOf(in builder).RequestDerivedRangeIndexFor(bounds), bounds);

        /// <summary>Keeps the rows whose Request is within the bounds <paramref name="bounds"/> makes from the arguments of an execution.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, RangeArgNarrower<long, global::Shop.Order, global::System.Guid, TBounds, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithRequest<TBounds>(Func<RangeQueryBuilder<global::System.Guid>, TArgs, TBounds> bounds)
            where TBounds : struct, IRangeQueryBuilder<global::System.Guid>
            => builder.UseIndex(CacheOf(in builder).RequestDerivedRangeIndex, bounds);

        /// <summary>Keeps the rows whose Request is within two bounds taken from the arguments of an execution. A null bound is open; two keep every row.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, RangeOptionalArgNarrower<long, global::Shop.Order, global::System.Guid, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithRequest(Func<TArgs, global::System.Guid?> from, Func<TArgs, global::System.Guid?> to, bool fromInclusive = true, bool toInclusive = true)
            => builder.UseIndex(CacheOf(in builder).RequestDerivedRangeIndex, from, to, fromInclusive, toInclusive);

        /// <summary>Keeps the rows whose Request is within two bounds. A null bound is open; two keep every row.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, RangeOptionalNarrower<long, global::Shop.Order, global::System.Guid, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithRequest(global::System.Guid? from, global::System.Guid? to, bool fromInclusive = true, bool toInclusive = true)
            => builder.UseIndex(CacheOf(in builder).RequestDerivedRangeIndex, from, to, fromInclusive, toInclusive);

        /// <summary>Keeps the rows that have a Request.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, KeySetNarrower<long, global::Shop.Order, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithRequest()
            => builder.UseIndex(CacheOf(in builder).RequestDerivedHasValueIndex);

        /// <summary>Keeps the rows that have no Request.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, KeySetNarrower<long, global::Shop.Order, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithoutRequest()
            => builder.UseIndex(CacheOf(in builder).RequestDerivedNoValueIndex);

        /// <summary>Keeps the rows whose Stage is <paramref name="value"/>.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, ListIndexEq<long, global::Shop.Order, global::Shop.Status, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithStage(global::Shop.Status value)
            => builder.UseIndex(CacheOf(in builder).StageDerivedIndex, value);

        /// <summary>Keeps the rows whose Stage is the value <paramref name="selector"/> takes from the arguments of an execution.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, ListIndexEqArg<long, global::Shop.Order, global::Shop.Status, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithStage(Func<TArgs, global::Shop.Status> selector)
            => builder.UseIndex(CacheOf(in builder).StageDerivedIndex, selector);

        /// <summary>Keeps the rows whose Stage is one of <paramref name="values"/>; an empty set keeps every row.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, ListIndexIn<long, global::Shop.Order, global::Shop.Status, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithStage(ReadOnlyMemory<global::Shop.Status> values)
            => builder.UseIndex(CacheOf(in builder).StageDerivedIndex, values);

        /// <summary>Keeps the rows whose Stage is one of <paramref name="values"/>; an empty array keeps every row.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, ListIndexIn<long, global::Shop.Order, global::Shop.Status, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithStage(global::Shop.Status[] values)
            => builder.UseIndex(CacheOf(in builder).StageDerivedIndex, values);

        /// <summary>Keeps the rows whose Stage is one of the values <paramref name="selector"/> takes from the arguments of an execution.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, ListIndexInArg<long, global::Shop.Order, global::Shop.Status, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithStage(Func<TArgs, ReadOnlyMemory<global::Shop.Status>> selector)
            => builder.UseIndex(CacheOf(in builder).StageDerivedIndex, selector);

        /// <summary>Keeps the rows whose Stage is one of <paramref name="values"/>, copied now; an empty collection keeps every row.</summary>
        [OverloadResolutionPriority(-2)]
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, ListIndexIn<long, global::Shop.Order, global::Shop.Status, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithStage(IReadOnlyCollection<global::Shop.Status> values)
            => builder.UseIndex(CacheOf(in builder).StageDerivedIndex, values);

        /// <summary>Keeps the rows that have a Stage.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, KeySetNarrower<long, global::Shop.Order, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithStage()
            => builder.UseIndex(CacheOf(in builder).StageDerivedHasValueIndex);

        /// <summary>Keeps the rows that have no Stage.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, KeySetNarrower<long, global::Shop.Order, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithoutStage()
            => builder.UseIndex(CacheOf(in builder).StageDerivedNoValueIndex);

        /// <summary>Keeps the rows whose Stage is not <paramref name="value"/>, which must be a constant.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, KeySetNarrower<long, global::Shop.Order, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithoutStage(global::Shop.Status value)
            => builder.UseIndex(CacheOf(in builder).StageDerivedNotEqualIndexFor(value));

        /// <summary>Keeps the rows whose WrittenAt is <paramref name="value"/>.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, ListIndexEq<long, global::Shop.Order, long, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithWrittenAt(long value)
            => builder.UseIndex(CacheOf(in builder).WrittenAtDerivedIndex, value);

        /// <summary>Keeps the rows whose WrittenAt is the value <paramref name="selector"/> takes from the arguments of an execution.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, ListIndexEqArg<long, global::Shop.Order, long, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithWrittenAt(Func<TArgs, long> selector)
            => builder.UseIndex(CacheOf(in builder).WrittenAtDerivedIndex, selector);

        /// <summary>Keeps the rows whose WrittenAt is one of <paramref name="values"/>; an empty set keeps every row.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, ListIndexIn<long, global::Shop.Order, long, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithWrittenAt(ReadOnlyMemory<long> values)
            => builder.UseIndex(CacheOf(in builder).WrittenAtDerivedIndex, values);

        /// <summary>Keeps the rows whose WrittenAt is one of <paramref name="values"/>; an empty array keeps every row.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, ListIndexIn<long, global::Shop.Order, long, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithWrittenAt(long[] values)
            => builder.UseIndex(CacheOf(in builder).WrittenAtDerivedIndex, values);

        /// <summary>Keeps the rows whose WrittenAt is one of the values <paramref name="selector"/> takes from the arguments of an execution.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, ListIndexInArg<long, global::Shop.Order, long, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithWrittenAt(Func<TArgs, ReadOnlyMemory<long>> selector)
            => builder.UseIndex(CacheOf(in builder).WrittenAtDerivedIndex, selector);

        /// <summary>Keeps the rows whose WrittenAt is one of <paramref name="values"/>, copied now; an empty collection keeps every row.</summary>
        [OverloadResolutionPriority(-2)]
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, ListIndexIn<long, global::Shop.Order, long, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithWrittenAt(IReadOnlyCollection<long> values)
            => builder.UseIndex(CacheOf(in builder).WrittenAtDerivedIndex, values);

        /// <summary>Keeps the rows whose WrittenAt is within <paramref name="bounds"/>, <c>bounds =&gt; bounds.Gte(from).Lt(to)</c>.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, DerivedRangeNarrower<long, global::Shop.Order, long, TBounds, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithWrittenAt<TBounds>(Func<RangeQueryBuilder<long>, TBounds> bounds)
            where TBounds : struct, IRangeQueryBuilder<long>
            => builder.UseIndex(CacheOf(in builder).WrittenAtDerivedRangeIndexFor(bounds), bounds);

        /// <summary>Keeps the rows whose WrittenAt is within the bounds <paramref name="bounds"/> makes from the arguments of an execution.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, RangeArgNarrower<long, global::Shop.Order, long, TBounds, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithWrittenAt<TBounds>(Func<RangeQueryBuilder<long>, TArgs, TBounds> bounds)
            where TBounds : struct, IRangeQueryBuilder<long>
            => builder.UseIndex(CacheOf(in builder).WrittenAtDerivedRangeIndex, bounds);

        /// <summary>Keeps the rows whose WrittenAt is within two bounds taken from the arguments of an execution. A null bound is open; two keep every row.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, RangeOptionalArgNarrower<long, global::Shop.Order, long, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithWrittenAt(Func<TArgs, long?> from, Func<TArgs, long?> to, bool fromInclusive = true, bool toInclusive = true)
            => builder.UseIndex(CacheOf(in builder).WrittenAtDerivedRangeIndex, from, to, fromInclusive, toInclusive);

        /// <summary>Keeps the rows whose WrittenAt is within two bounds. A null bound is open; two keep every row.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, RangeOptionalNarrower<long, global::Shop.Order, long, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithWrittenAt(long? from, long? to, bool fromInclusive = true, bool toInclusive = true)
            => builder.UseIndex(CacheOf(in builder).WrittenAtDerivedRangeIndex, from, to, fromInclusive, toInclusive);

        /// <summary>Keeps the rows whose WrittenAt is not <paramref name="value"/>, which must be a constant.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, KeySetNarrower<long, global::Shop.Order, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithoutWrittenAt(long value)
            => builder.UseIndex(CacheOf(in builder).WrittenAtDerivedNotEqualIndexFor(value));

        /// <summary>Keeps the rows whose OrderId is <paramref name="value"/>.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, ListIndexEq<long, global::Shop.Order, long, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithOrderId(long value)
            => builder.UseIndex(CacheOf(in builder).OrderIdDerivedIndex, value);

        /// <summary>Keeps the rows whose OrderId is the value <paramref name="selector"/> takes from the arguments of an execution.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, ListIndexEqArg<long, global::Shop.Order, long, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithOrderId(Func<TArgs, long> selector)
            => builder.UseIndex(CacheOf(in builder).OrderIdDerivedIndex, selector);

        /// <summary>Keeps the rows whose OrderId is one of <paramref name="values"/>; an empty set keeps every row.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, ListIndexIn<long, global::Shop.Order, long, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithOrderId(ReadOnlyMemory<long> values)
            => builder.UseIndex(CacheOf(in builder).OrderIdDerivedIndex, values);

        /// <summary>Keeps the rows whose OrderId is one of <paramref name="values"/>; an empty array keeps every row.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, ListIndexIn<long, global::Shop.Order, long, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithOrderId(long[] values)
            => builder.UseIndex(CacheOf(in builder).OrderIdDerivedIndex, values);

        /// <summary>Keeps the rows whose OrderId is one of the values <paramref name="selector"/> takes from the arguments of an execution.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, ListIndexInArg<long, global::Shop.Order, long, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithOrderId(Func<TArgs, ReadOnlyMemory<long>> selector)
            => builder.UseIndex(CacheOf(in builder).OrderIdDerivedIndex, selector);

        /// <summary>Keeps the rows whose OrderId is one of <paramref name="values"/>, copied now; an empty collection keeps every row.</summary>
        [OverloadResolutionPriority(-2)]
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, ListIndexIn<long, global::Shop.Order, long, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithOrderId(IReadOnlyCollection<long> values)
            => builder.UseIndex(CacheOf(in builder).OrderIdDerivedIndex, values);

        /// <summary>Keeps the rows whose OrderId is within <paramref name="bounds"/>, <c>bounds =&gt; bounds.Gte(from).Lt(to)</c>.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, DerivedRangeNarrower<long, global::Shop.Order, long, TBounds, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithOrderId<TBounds>(Func<RangeQueryBuilder<long>, TBounds> bounds)
            where TBounds : struct, IRangeQueryBuilder<long>
            => builder.UseIndex(CacheOf(in builder).OrderIdDerivedRangeIndexFor(bounds), bounds);

        /// <summary>Keeps the rows whose OrderId is within the bounds <paramref name="bounds"/> makes from the arguments of an execution.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, RangeArgNarrower<long, global::Shop.Order, long, TBounds, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithOrderId<TBounds>(Func<RangeQueryBuilder<long>, TArgs, TBounds> bounds)
            where TBounds : struct, IRangeQueryBuilder<long>
            => builder.UseIndex(CacheOf(in builder).OrderIdDerivedRangeIndex, bounds);

        /// <summary>Keeps the rows whose OrderId is within two bounds taken from the arguments of an execution. A null bound is open; two keep every row.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, RangeOptionalArgNarrower<long, global::Shop.Order, long, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithOrderId(Func<TArgs, long?> from, Func<TArgs, long?> to, bool fromInclusive = true, bool toInclusive = true)
            => builder.UseIndex(CacheOf(in builder).OrderIdDerivedRangeIndex, from, to, fromInclusive, toInclusive);

        /// <summary>Keeps the rows whose OrderId is within two bounds. A null bound is open; two keep every row.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, RangeOptionalNarrower<long, global::Shop.Order, long, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithOrderId(long? from, long? to, bool fromInclusive = true, bool toInclusive = true)
            => builder.UseIndex(CacheOf(in builder).OrderIdDerivedRangeIndex, from, to, fromInclusive, toInclusive);

        /// <summary>Keeps the rows whose OrderId is not <paramref name="value"/>, which must be a constant.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<long, global::Shop.Order, TArgs, NarrowerLink<TChain, KeySetNarrower<long, global::Shop.Order, TArgs>, long, global::Shop.Order, TArgs>>, long, global::Shop.Order, TResolverChain, TResult> WithoutOrderId(long value)
            => builder.UseIndex(CacheOf(in builder).OrderIdDerivedNotEqualIndexFor(value));
    }

    [MethodImpl(MethodImplOptions.AggressiveInlining)]
    private static OrderCache CacheOf<TDiscriminator, TExecutor, TResolverChain, TResult>(
        in CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.Order, TResolverChain, TResult> builder)
        where TDiscriminator : struct, global::Prague.Core.TypeSystem.ICacheCarrier<OrderCache>
        where TExecutor : struct, ICandidatesExecutor<long, global::Shop.Order>
        where TResolverChain : struct, IResolvers
        => CacheQueryBuilderCombined<TDiscriminator, TExecutor, long, global::Shop.Order, TResolverChain, TResult>
            .GetDiscriminator(ref Unsafe.AsRef(in builder)).Cache;
}
