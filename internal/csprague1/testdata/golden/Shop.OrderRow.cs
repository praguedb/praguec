#nullable enable

using MessagePack;
using Prague.Core;

namespace Shop;

[MessagePackObject]
public sealed partial class OrderRow :
    global::Prague.Core.IDataCacheItem<long, OrderRow>,
    global::Prague.Core.ICacheEquatable<OrderRow>,
    global::Prague.Kafka.IEnrichable<OrderRow>
{
    /// <summary>The Kafka topic <see cref="OrderRow">OrderRow</see> rows arrive on.</summary>
    public const string TopicName = "shop.orders";

    /// <summary>The Kafka header <see cref="Region">Region</see> is read from.</summary>
    public const string RegionHeader = "x-region";

    [Key(0)]
    public long Id { get; init; }

    private string _name = "";

    [Key(1)]
    public string Name { get => _name; init => _name = value ?? ""; }

    [Key(13)]
    public PragueList<Line> Lines { get; init; }

    private string _region = "";

    [IgnoreMember]
    public string Region { get => _region; init => _region = value ?? ""; }

    private long _stampedAt;

    [IgnoreMember]
    public long StampedAt { get => _stampedAt; init => _stampedAt = value; }

    /// <summary>Whether <paramref name="other"/> holds the same values, compared at every depth.</summary>
    public bool CacheEquals(OrderRow? other) => CacheEquals(other, false);

    /// <summary>
    /// Whether <paramref name="other"/> holds the same values. With <paramref name="forceDeep"/>, one instance
    /// is compared with itself member by member too, at every depth.
    /// </summary>
    public bool CacheEquals(OrderRow? other, bool forceDeep)
    {
        if (!forceDeep && ReferenceEquals(this, other))
            return true;
        return other is not null
            && Id == other.Id
            && Name == other.Name
            && __EqualLines(Lines.AsSpan(), other.Lines.AsSpan(), forceDeep)
            && Region == other.Region
            && StampedAt == other.StampedAt;
    }

    /// <summary>A hash that is equal for two rows <see cref="CacheEquals(OrderRow)">CacheEquals</see> calls equal.</summary>
    public int CacheGetHashCode()
    {
        var hash = new global::System.HashCode();
        hash.Add(Id);
        hash.Add(Name);
        foreach (var item in Lines.AsSpan())
        {
            hash.Add(item?.CacheGetHashCode() ?? 0);
        }
        hash.Add(Region);
        hash.Add(StampedAt);
        return hash.ToHashCode();
    }

    private static bool __EqualLines(global::System.ReadOnlySpan<Line> left, global::System.ReadOnlySpan<Line> right, bool forceDeep)
    {
        if (left.Length != right.Length)
            return false;
        if (!forceDeep && left == right)
            return true;
        for (var i = 0; i < left.Length; i++)
        {
            if (!(left[i] is null ? right[i] is null : left[i].CacheEquals(right[i], forceDeep)))
                return false;
        }
        return true;
    }

    /// <summary>Compares rows with <see cref="CacheEquals(OrderRow)">CacheEquals</see>.</summary>
    public static global::System.Collections.Generic.IEqualityComparer<OrderRow> CacheEqualityComparer { get; } = new RowComparer();

    private sealed class RowComparer : global::System.Collections.Generic.IEqualityComparer<OrderRow>
    {
        public bool Equals(OrderRow? x, OrderRow? y) => x is null ? y is null : x.CacheEquals(y);

        public int GetHashCode(OrderRow obj) => obj.CacheGetHashCode();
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
    public static global::Prague.Kafka.Generated.Enricher<OrderRow> GetEnricher() => RowEnricher.Instance;

    /// <summary>Adds the members read from headers to <paramref name="headers"/>.</summary>
    public static void Derich(OrderRow entity, global::Nanov.Kafka.Headers headers)
    {
        headers.Add("x-region", global::Prague.Kafka.SerDe.HeadersSerDe.SerializeString(entity.Region));
    }

    /// <summary>Adds the members read from headers to <paramref name="headers"/>.</summary>
    public static void Derich(OrderRow entity, ref global::Nanov.Kafka.KafkaHeaders headers)
    {
        headers.Add("x-region", global::Prague.Kafka.SerDe.HeadersSerDe.SerializeString(entity.Region));
    }

    private sealed class RowEnricher : global::Prague.Kafka.Generated.Enricher<OrderRow>
    {
        public static readonly RowEnricher Instance = new();

        public override void Enrich(OrderRow entity, in global::Nanov.Kafka.RawHeaders headers, global::Nanov.Kafka.Timestamp timestamp)
        {
            foreach (var (name, value) in headers)
            {
                if (global::System.Text.Ascii.Equals(name, "x-region"u8))
                {
                    entity._region = global::Prague.Kafka.SerDe.HeadersSerDe.DeserializeString(value);
                }
            }
            entity._stampedAt = timestamp.UnixTimestampMs;
        }
    }
}
