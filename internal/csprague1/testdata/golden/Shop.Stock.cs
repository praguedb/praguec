#nullable enable

using MessagePack;
using Prague.Core;

namespace Shop;

[MessagePackObject]
public partial class Stock :
    global::Prague.Core.IDataCacheItem<(int, string), Stock>,
    global::Prague.Core.ICacheEquatable<Stock>,
    global::Prague.Kafka.IEnrichable<Stock>
{
    [Key(0)]
    public (int Shop, string Sku) Key => (this.Shop, this.Sku);

    private protected int _shop;

    [Key(1)]
    public int Shop { get => _shop; init => _shop = value; }

    private protected string _sku = "";

    [Key(2)]
    public string Sku { get => _sku; init => _sku = value ?? ""; }

    private protected int _left;

    [Key(3)]
    public int Left { get => _left; init => _left = value; }

    /// <summary>Creates a row to fill in an initializer.</summary>
    public Stock() { }

    private protected Stock(Stock row)
    {
        _shop = row._shop;
        _sku = row._sku;
        _left = row._left;
        __pragueMetadata__ = row.__pragueMetadata__;
    }

    /// <summary>A copy of this row to edit and write. A nested row or a list is copied when the edit first reads it.</summary>
    public StockUpdate ToUpdate()
    {
        __CloseEdits();
        return new(this);
    }

    /// <summary>For an update: moves the lists and nested rows it has opened into the row, and lets go of them.</summary>
    private protected virtual void __CloseEdits() { }

    /// <summary>For the cache, before a write: closes the edits of this row and of every row in it.</summary>
    [global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)]
    public void __TakeEdits()
    {
        __CloseEdits();
    }

    /// <summary>Whether <paramref name="other"/> holds the same values, compared at every depth.</summary>
    public bool CacheEquals(Stock? other) => CacheEquals(other, false);

    /// <summary>
    /// Whether <paramref name="other"/> holds the same values. With <paramref name="forceDeep"/>, one instance
    /// is compared with itself member by member too, at every depth.
    /// </summary>
    public bool CacheEquals(Stock? other, bool forceDeep)
    {
        if (!forceDeep && ReferenceEquals(this, other))
            return true;
        return other is not null
            && this.Shop == other.Shop
            && this.Sku == other.Sku
            && this.Left == other.Left;
    }

    /// <summary>A hash that is equal for two rows <see cref="CacheEquals(Stock)">CacheEquals</see> calls equal.</summary>
    public int CacheGetHashCode()
    {
        var hash = new global::System.HashCode();
        hash.Add(this.Shop);
        hash.Add(this.Sku);
        hash.Add(this.Left);
        return hash.ToHashCode();
    }

    /// <summary>Compares rows with <see cref="CacheEquals(Stock)">CacheEquals</see>.</summary>
    public static global::System.Collections.Generic.IEqualityComparer<Stock> CacheEqualityComparer { get; } = new RowComparer();

    private sealed class RowComparer : global::System.Collections.Generic.IEqualityComparer<Stock>
    {
        public bool Equals(Stock? x, Stock? y) => x is null ? y is null : x.CacheEquals(y);

        public int GetHashCode(Stock obj) => obj.CacheGetHashCode();
    }

    private global::Prague.Core.PersistenceInfo __pragueMetadata__;

    /// <summary>Where the row came from: its message's timestamp, offset and partition.</summary>
    [IgnoreMember]
    [global::System.Text.Json.Serialization.JsonIgnore]
    public global::Prague.Core.PersistenceInfo __PragueMetadata__ => __pragueMetadata__;

    void global::Prague.Core.IPragueMetadataSettable.SetPragueMetadata(long timestamp, long offset)
        => __pragueMetadata__ = new global::Prague.Core.PersistenceInfo(timestamp, offset);

    void global::Prague.Core.IPragueMetadataSettable.SetPragueMetadata(long timestamp, long offset, int partition)
        => __pragueMetadata__ = new global::Prague.Core.PersistenceInfo(timestamp, offset, partition);

    /// <summary>Fills a consumed row from its message's headers and timestamp.</summary>
    public static global::Prague.Kafka.Generated.Enricher<Stock> GetEnricher() => global::Prague.Kafka.Generated.NoOpEnricher<Stock>.Instance;

    /// <summary>Adds the members read from headers to <paramref name="headers"/>.</summary>
    public static void Derich(Stock entity, global::Nanov.Kafka.Headers headers)
    {
    }

    /// <summary>Adds the members read from headers to <paramref name="headers"/>.</summary>
    public static void Derich(Stock entity, ref global::Nanov.Kafka.KafkaHeaders headers)
    {
    }
}
