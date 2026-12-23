#nullable enable

using MessagePack;
using Prague.Core;

namespace Shop;

/// <summary>An order, as the shop writes it.</summary>
[MessagePackObject]
public sealed partial class Order :
    global::Prague.Core.IDataCacheItem<long, Order>,
    global::Prague.Core.ICacheEquatable<Order>,
    global::Prague.Kafka.IEnrichable<Order>
{
    /// <summary>The Kafka topic <see cref="Order">Order</see> rows arrive on.</summary>
    public const string TopicName = "shop.orders";

    /// <summary>The Kafka header <see cref="RegionCode">RegionCode</see> is read from.</summary>
    public const string RegionCodeHeader = "x-region-code";

    /// <summary>The Kafka header <see cref="Region">Region</see> is read from.</summary>
    public const string RegionHeader = "x-region";

    /// <summary>The Kafka header <see cref="Tenant">Tenant</see> is read from.</summary>
    public const string TenantHeader = "Tenant";

    /// <summary>The Kafka header <see cref="Tier">Tier</see> is read from.</summary>
    public const string TierHeader = "x-tier";

    /// <summary>The Kafka header <see cref="Trace">Trace</see> is read from.</summary>
    public const string TraceHeader = "x-trace";

    /// <summary>The Kafka header <see cref="Request">Request</see> is read from.</summary>
    public const string RequestHeader = "x-request";

    /// <summary>The Kafka header <see cref="Stage">Stage</see> is read from.</summary>
    public const string StageHeader = "x-stage";

    [Key(0)]
    public long Id { get; init; }

    private string _name = "";

    [Key(1)]
    public string Name { get => _name; init => _name = value ?? ""; }

    [Key(2)]
    public string? Note { get; init; }

    private string _currency = "EUR";

    [Key(3)]
    public string Currency { get => _currency; init => _currency = value ?? "EUR"; }

    [Key(4)]
    public int Priority { get; init; }

    [Key(5)]
    public Status Status { get; init; }

    [Key(6)]
    public Status? Previous { get; init; }

    [Key(7)]
    public double Weight { get; init; }

    [Key(8)]
    public double? Discount { get; init; }

    [Key(9)]
    public Guid Reference { get; init; }

    [Key(10)]
    public DateTime Placed { get; init; }

    [Key(11)]
    public PragueArray<byte> Signature { get; init; }

    [Key(12)]
    public PragueArray<byte>? Thumbnail { get; init; }

    [Key(13)]
    public PragueList<Line> Lines { get; init; }

    [Key(14)]
    public PragueList<Line>? Returned { get; init; }

    [Key(15)]
    public PragueList<int> Codes { get; init; }

    [Key(16)]
    public PragueList<Status> History { get; init; }

    [Key(17)]
    public PragueList<PragueList<Line>> Groups { get; init; }

    [Key(18)]
    public PragueList<PragueArray<byte>> Parts { get; init; }

    private Line _gift = new();

    [Key(19)]
    public Line Gift { get => _gift; init => _gift = value ?? new(); }

    [Key(20)]
    public Line? Extra { get; init; }

    [Key(21)]
    public Money Total { get; init; }

    [Key(22)]
    public Money? Tip { get; init; }

    [Key(23)]
    public Box Box { get; init; }

    private Payment _payment = new();

    [Key(24)]
    public Payment Payment { get => _payment; init => _payment = value ?? new(); }

    [Key(25)]
    public Payment? Refund { get; init; }

    [Key(26)]
    public PragueArray<double> Weights { get; init; }

    [Key(27)]
    [MessagePackFormatter(typeof(global::MessagePack.Formatters.DotNetOptimizedGuidFormatter<,>))]
    public Guid RawId { get; init; }

    private string _token = "";

    [Key(28)]
    [MessagePackFormatter(typeof(global::Prague.Kafka.SerDe.PragueStringFormatter<,>))]
    public string Token { get => _token; init => _token = value ?? ""; }

    private string _ignored = "";

    [Key(29)]
    [DataCacheIgnoreEquality]
    public string Ignored { get => _ignored; init => _ignored = value ?? ""; }

    private Geo _place = new();

    [Key(30)]
    public Geo Place { get => _place; init => _place = value ?? new(); }

    private Region _regionCode;

    [Key(31)]
    public Region RegionCode { get => _regionCode; init => _regionCode = value; }

    private string _region = "";

    [IgnoreMember]
    public string Region { get => _region; init => _region = value ?? ""; }

    private string? _tenant;

    [IgnoreMember]
    public string? Tenant { get => _tenant; init => _tenant = value; }

    private int _tier;

    [IgnoreMember]
    public int Tier { get => _tier; init => _tier = value; }

    private long? _trace;

    [IgnoreMember]
    public long? Trace { get => _trace; init => _trace = value; }

    private Guid? _request;

    [IgnoreMember]
    public Guid? Request { get => _request; init => _request = value; }

    private Status? _stage;

    [IgnoreMember]
    public Status? Stage { get => _stage; init => _stage = value; }

    private long _writtenAt;

    [IgnoreMember]
    public long WrittenAt { get => _writtenAt; init => _writtenAt = value; }

    [IgnoreMember]
    public long OrderId { get => Id; init => Id = value; }

    /// <summary>Whether <paramref name="other"/> holds the same values, compared at every depth.</summary>
    public bool CacheEquals(Order? other) => CacheEquals(other, false);

    /// <summary>
    /// Whether <paramref name="other"/> holds the same values. With <paramref name="forceDeep"/>, one instance
    /// is compared with itself member by member too, at every depth.
    /// </summary>
    public bool CacheEquals(Order? other, bool forceDeep)
    {
        if (!forceDeep && ReferenceEquals(this, other))
            return true;
        return other is not null
            && Id == other.Id
            && Name == other.Name
            && Note == other.Note
            && Currency == other.Currency
            && Priority == other.Priority
            && Status == other.Status
            && Previous == other.Previous
            && Weight == other.Weight
            && global::System.Collections.Generic.EqualityComparer<double?>.Default.Equals(Discount, other.Discount)
            && Reference == other.Reference
            && Placed == other.Placed
            && global::System.MemoryExtensions.SequenceEqual(Signature.AsSpan(), other.Signature.AsSpan(), null)
            && Thumbnail.HasValue == other.Thumbnail.HasValue && global::System.MemoryExtensions.SequenceEqual(Thumbnail.GetValueOrDefault().AsSpan(), other.Thumbnail.GetValueOrDefault().AsSpan(), null)
            && __EqualLines(Lines.AsSpan(), other.Lines.AsSpan(), forceDeep)
            && Returned.HasValue == other.Returned.HasValue && __EqualReturned(Returned.GetValueOrDefault().AsSpan(), other.Returned.GetValueOrDefault().AsSpan(), forceDeep)
            && global::System.MemoryExtensions.SequenceEqual(Codes.AsSpan(), other.Codes.AsSpan(), null)
            && global::System.MemoryExtensions.SequenceEqual(History.AsSpan(), other.History.AsSpan(), null)
            && __EqualGroups(Groups.AsSpan(), other.Groups.AsSpan(), forceDeep)
            && __EqualParts(Parts.AsSpan(), other.Parts.AsSpan(), forceDeep)
            && Gift.CacheEquals(other.Gift, forceDeep)
            && (Extra is null ? other.Extra is null : Extra.CacheEquals(other.Extra, forceDeep))
            && Total == other.Total
            && Tip == other.Tip
            && Box == other.Box
            && Payment.CacheEquals(other.Payment, forceDeep)
            && (Refund is null ? other.Refund is null : Refund.CacheEquals(other.Refund, forceDeep))
            && global::System.MemoryExtensions.SequenceEqual(Weights.AsSpan(), other.Weights.AsSpan(), null)
            && RawId == other.RawId
            && Token == other.Token
            && global::System.Collections.Generic.EqualityComparer<Geo>.Default.Equals(Place, other.Place)
            && RegionCode == other.RegionCode
            && Region == other.Region
            && Tenant == other.Tenant
            && Tier == other.Tier
            && Trace == other.Trace
            && Request == other.Request
            && Stage == other.Stage
            && WrittenAt == other.WrittenAt;
    }

    /// <summary>A hash that is equal for two rows <see cref="CacheEquals(Order)">CacheEquals</see> calls equal.</summary>
    public int CacheGetHashCode()
    {
        var hash = new global::System.HashCode();
        hash.Add(Id);
        hash.Add(Name);
        hash.Add(Note);
        hash.Add(Currency);
        hash.Add(Priority);
        hash.Add(Status);
        hash.Add(Previous);
        hash.Add(Weight);
        hash.Add(Discount);
        hash.Add(Reference);
        hash.Add(Placed);
        hash.AddBytes(Signature.AsSpan());
        hash.AddBytes(Thumbnail.GetValueOrDefault().AsSpan());
        foreach (var item in Lines.AsSpan())
        {
            hash.Add(item?.CacheGetHashCode() ?? 0);
        }
        foreach (var item in Returned.GetValueOrDefault().AsSpan())
        {
            hash.Add(item?.CacheGetHashCode() ?? 0);
        }
        foreach (var item in Codes.AsSpan())
        {
            hash.Add(item);
        }
        foreach (var item in History.AsSpan())
        {
            hash.Add(item);
        }
        foreach (var item in Groups.AsSpan())
        {
            foreach (var item2 in item.AsSpan())
            {
                hash.Add(item2?.CacheGetHashCode() ?? 0);
            }
        }
        foreach (var item in Parts.AsSpan())
        {
            hash.AddBytes(item.AsSpan());
        }
        hash.Add(Gift.CacheGetHashCode());
        hash.Add(Extra?.CacheGetHashCode() ?? 0);
        hash.Add(Total);
        hash.Add(Tip);
        hash.Add(Box);
        hash.Add(Payment.CacheGetHashCode());
        hash.Add(Refund?.CacheGetHashCode() ?? 0);
        foreach (var item in Weights.AsSpan())
        {
            hash.Add(item);
        }
        hash.Add(RawId);
        hash.Add(Token);
        hash.Add(Place);
        hash.Add(RegionCode);
        hash.Add(Region);
        hash.Add(Tenant);
        hash.Add(Tier);
        hash.Add(Trace);
        hash.Add(Request);
        hash.Add(Stage);
        hash.Add(WrittenAt);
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

    private static bool __EqualReturned(global::System.ReadOnlySpan<Line> left, global::System.ReadOnlySpan<Line> right, bool forceDeep)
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

    private static bool __EqualGroups(global::System.ReadOnlySpan<PragueList<Line>> left, global::System.ReadOnlySpan<PragueList<Line>> right, bool forceDeep)
    {
        if (left.Length != right.Length)
            return false;
        if (!forceDeep && left == right)
            return true;
        for (var i = 0; i < left.Length; i++)
        {
            if (!__EqualGroupsItem(left[i].AsSpan(), right[i].AsSpan(), forceDeep))
                return false;
        }
        return true;
    }

    private static bool __EqualGroupsItem(global::System.ReadOnlySpan<Line> left, global::System.ReadOnlySpan<Line> right, bool forceDeep)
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

    private static bool __EqualParts(global::System.ReadOnlySpan<PragueArray<byte>> left, global::System.ReadOnlySpan<PragueArray<byte>> right, bool forceDeep)
    {
        if (left.Length != right.Length)
            return false;
        if (!forceDeep && left == right)
            return true;
        for (var i = 0; i < left.Length; i++)
        {
            if (!global::System.MemoryExtensions.SequenceEqual(left[i].AsSpan(), right[i].AsSpan(), null))
                return false;
        }
        return true;
    }

    /// <summary>Compares rows with <see cref="CacheEquals(Order)">CacheEquals</see>.</summary>
    public static global::System.Collections.Generic.IEqualityComparer<Order> CacheEqualityComparer { get; } = new RowComparer();

    private sealed class RowComparer : global::System.Collections.Generic.IEqualityComparer<Order>
    {
        public bool Equals(Order? x, Order? y) => x is null ? y is null : x.CacheEquals(y);

        public int GetHashCode(Order obj) => obj.CacheGetHashCode();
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
    public static global::Prague.Kafka.Generated.Enricher<Order> GetEnricher() => RowEnricher.Instance;

    /// <summary>Adds the members read from headers to <paramref name="headers"/>.</summary>
    public static void Derich(Order entity, global::Nanov.Kafka.Headers headers)
    {
        headers.Add("x-region-code", global::Prague.Kafka.SerDe.HeadersSerDe.SerializeMessagePack(entity.RegionCode));
        headers.Add("x-region", global::Prague.Kafka.SerDe.HeadersSerDe.SerializeString(entity.Region));
        if (entity.Tenant is { } vTenant)
            headers.Add("Tenant", global::Prague.Kafka.SerDe.HeadersSerDe.SerializeString(vTenant));
        headers.Add("x-tier", global::Prague.Kafka.SerDe.HeadersSerDe.SerializeMessagePack(entity.Tier));
        if (entity.Trace is { } vTrace)
            headers.Add("x-trace", global::Prague.Kafka.SerDe.HeadersSerDe.SerializeMessagePack(vTrace));
        if (entity.Request is { } vRequest)
            headers.Add("x-request", global::Prague.Kafka.SerDe.HeadersSerDe.SerializeGuid(vRequest));
        if (entity.Stage is { } vStage)
            headers.Add("x-stage", global::Prague.Kafka.SerDe.HeadersSerDe.SerializeMessagePack(vStage));
    }

    /// <summary>Adds the members read from headers to <paramref name="headers"/>.</summary>
    public static void Derich(Order entity, ref global::Nanov.Kafka.KafkaHeaders headers)
    {
        headers.Add("x-region-code", global::Prague.Kafka.SerDe.HeadersSerDe.SerializeMessagePack(entity.RegionCode));
        headers.Add("x-region", global::Prague.Kafka.SerDe.HeadersSerDe.SerializeString(entity.Region));
        if (entity.Tenant is { } vTenant)
            headers.Add("Tenant", global::Prague.Kafka.SerDe.HeadersSerDe.SerializeString(vTenant));
        headers.Add("x-tier", global::Prague.Kafka.SerDe.HeadersSerDe.SerializeMessagePack(entity.Tier));
        if (entity.Trace is { } vTrace)
            headers.Add("x-trace", global::Prague.Kafka.SerDe.HeadersSerDe.SerializeMessagePack(vTrace));
        if (entity.Request is { } vRequest)
            headers.Add("x-request", global::Prague.Kafka.SerDe.HeadersSerDe.SerializeGuid(vRequest));
        if (entity.Stage is { } vStage)
            headers.Add("x-stage", global::Prague.Kafka.SerDe.HeadersSerDe.SerializeMessagePack(vStage));
    }

    private sealed class RowEnricher : global::Prague.Kafka.Generated.Enricher<Order>
    {
        public static readonly RowEnricher Instance = new();

        public override void Enrich(Order entity, in global::Nanov.Kafka.RawHeaders headers, global::Nanov.Kafka.Timestamp timestamp)
        {
            foreach (var (name, value) in headers)
            {
                if (global::System.Text.Ascii.Equals(name, "x-region-code"u8))
                {
                    if (global::Prague.Kafka.SerDe.HeadersSerDe.TryDeserializeMessagePack<Region>(value, out var packed))
                        entity._regionCode = packed;
                }
                else if (global::System.Text.Ascii.Equals(name, "x-region"u8))
                {
                    entity._region = global::Prague.Kafka.SerDe.HeadersSerDe.DeserializeString(value);
                }
                else if (global::System.Text.Ascii.Equals(name, "Tenant"u8))
                {
                    entity._tenant = global::Prague.Kafka.SerDe.HeadersSerDe.DeserializeString(value);
                }
                else if (global::System.Text.Ascii.Equals(name, "x-tier"u8))
                {
                    if (global::Prague.Kafka.SerDe.HeadersSerDe.TryDeserializeInt(value, out var raw))
                        entity._tier = raw;
                    else if (global::Prague.Kafka.SerDe.HeadersSerDe.TryDeserializeMessagePackExact<int>(value, out var packed))
                        entity._tier = packed;
                }
                else if (global::System.Text.Ascii.Equals(name, "x-trace"u8))
                {
                    if (global::Prague.Kafka.SerDe.HeadersSerDe.TryDeserializeLong(value, out var raw))
                        entity._trace = raw;
                    else if (global::Prague.Kafka.SerDe.HeadersSerDe.TryDeserializeMessagePackExact<long>(value, out var packed))
                        entity._trace = packed;
                }
                else if (global::System.Text.Ascii.Equals(name, "x-request"u8))
                {
                    if (global::Prague.Kafka.SerDe.HeadersSerDe.TryDeserializeGuid(value, out var guid))
                        entity._request = guid;
                }
                else if (global::System.Text.Ascii.Equals(name, "x-stage"u8))
                {
                    if (global::Prague.Kafka.SerDe.HeadersSerDe.TryDeserializeMessagePack<Status?>(value, out var packed))
                        entity._stage = packed;
                }
            }
            entity._writtenAt = timestamp.UnixTimestampMs;
        }
    }
}
