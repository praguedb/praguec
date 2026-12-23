#nullable enable

using MessagePack;
using Prague.Core;

namespace Shop;

/// <summary>An order, as the shop writes it.</summary>
[MessagePackObject]
public partial class Order :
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

    private protected long _id;

    [Key(0)]
    public long Id { get => _id; init => _id = value; }

    private protected string _name = "";

    [Key(1)]
    public string Name { get => _name; init => _name = value ?? ""; }

    private protected string? _note;

    [Key(2)]
    public string? Note { get => _note; init => _note = value; }

    private protected string _currency = "EUR";

    [Key(3)]
    public string Currency { get => _currency; init => _currency = value ?? "EUR"; }

    private protected int _priority;

    [Key(4)]
    public int Priority { get => _priority; init => _priority = value; }

    private protected Status _status;

    [Key(5)]
    public Status Status { get => _status; init => _status = value; }

    private protected Status? _previous;

    [Key(6)]
    public Status? Previous { get => _previous; init => _previous = value; }

    private protected double _weight;

    [Key(7)]
    public double Weight { get => _weight; init => _weight = value; }

    private protected double? _discount;

    [Key(8)]
    public double? Discount { get => _discount; init => _discount = value; }

    private protected Guid _reference;

    [Key(9)]
    public Guid Reference { get => _reference; init => _reference = value; }

    private protected DateTime _placed;

    [Key(10)]
    public DateTime Placed { get => _placed; init => _placed = value; }

    private protected PragueArray<byte> _signature;

    [Key(11)]
    public PragueArray<byte> Signature { get => _signature; init => _signature = value; }

    private protected PragueArray<byte>? _thumbnail;

    [Key(12)]
    public PragueArray<byte>? Thumbnail { get => _thumbnail; init => _thumbnail = value; }

    private protected PragueList<Line> _lines;

    [Key(13)]
    public PragueList<Line> Lines { get => _lines; init => _lines = value; }

    private protected PragueList<Line>? _returned;

    [Key(14)]
    public PragueList<Line>? Returned { get => _returned; init => _returned = value; }

    private protected PragueList<int> _codes;

    [Key(15)]
    public PragueList<int> Codes { get => _codes; init => _codes = value; }

    private protected PragueList<Status> _history;

    [Key(16)]
    public PragueList<Status> History { get => _history; init => _history = value; }

    private protected PragueList<PragueList<Line>> _groups;

    [Key(17)]
    public PragueList<PragueList<Line>> Groups { get => _groups; init => _groups = value; }

    private protected PragueList<PragueArray<byte>> _parts;

    [Key(18)]
    public PragueList<PragueArray<byte>> Parts { get => _parts; init => _parts = value; }

    private protected Line _gift = new();

    [Key(19)]
    public Line Gift { get => _gift; init => _gift = value ?? new(); }

    private protected Line? _extra;

    [Key(20)]
    public Line? Extra { get => _extra; init => _extra = value; }

    private protected Money _total;

    [Key(21)]
    public Money Total { get => _total; init => _total = value; }

    private protected Money? _tip;

    [Key(22)]
    public Money? Tip { get => _tip; init => _tip = value; }

    private protected Box _box;

    [Key(23)]
    public Box Box { get => _box; init => _box = value; }

    private protected Payment _payment = new();

    [Key(24)]
    public Payment Payment { get => _payment; init => _payment = value ?? new(); }

    private protected Payment? _refund;

    [Key(25)]
    public Payment? Refund { get => _refund; init => _refund = value; }

    private protected PragueArray<double> _weights;

    [Key(26)]
    public PragueArray<double> Weights { get => _weights; init => _weights = value; }

    private protected Guid _rawId;

    [Key(27)]
    [MessagePackFormatter(typeof(global::MessagePack.Formatters.DotNetOptimizedGuidFormatter<,>))]
    public Guid RawId { get => _rawId; init => _rawId = value; }

    private protected string _token = "";

    [Key(28)]
    [MessagePackFormatter(typeof(global::Prague.Kafka.SerDe.PragueStringFormatter<,>))]
    public string Token { get => _token; init => _token = value ?? ""; }

    private protected string _ignored = "";

    [Key(29)]
    [DataCacheIgnoreEquality]
    public string Ignored { get => _ignored; init => _ignored = value ?? ""; }

    private protected Geo _place = new();

    [Key(30)]
    public Geo Place { get => _place; init => _place = value ?? new(); }

    private protected Region _regionCode;

    [Key(31)]
    public Region RegionCode { get => _regionCode; init => _regionCode = value; }

    private protected string _region = "";

    [IgnoreMember]
    public string Region { get => _region; init => _region = value ?? ""; }

    private protected string? _tenant;

    [IgnoreMember]
    public string? Tenant { get => _tenant; init => _tenant = value; }

    private protected int _tier;

    [IgnoreMember]
    public int Tier { get => _tier; init => _tier = value; }

    private protected long? _trace;

    [IgnoreMember]
    public long? Trace { get => _trace; init => _trace = value; }

    private protected Guid? _request;

    [IgnoreMember]
    public Guid? Request { get => _request; init => _request = value; }

    private protected Status? _stage;

    [IgnoreMember]
    public Status? Stage { get => _stage; init => _stage = value; }

    private protected long _writtenAt;

    [IgnoreMember]
    public long WrittenAt { get => _writtenAt; init => _writtenAt = value; }

    [IgnoreMember]
    public long OrderId { get => Id; init => Id = value; }

    /// <summary>Creates a row to fill in an initializer.</summary>
    public Order() { }

    private protected Order(Order row)
    {
        _id = row._id;
        _name = row._name;
        _note = row._note;
        _currency = row._currency;
        _priority = row._priority;
        _status = row._status;
        _previous = row._previous;
        _weight = row._weight;
        _discount = row._discount;
        _reference = row._reference;
        _placed = row._placed;
        _signature = row._signature;
        _thumbnail = row._thumbnail;
        _lines = row._lines;
        _returned = row._returned;
        _codes = row._codes;
        _history = row._history;
        _groups = row._groups;
        _parts = row._parts;
        _gift = row._gift;
        _extra = row._extra;
        _total = row._total;
        _tip = row._tip;
        _box = row._box;
        _payment = row._payment;
        _refund = row._refund;
        _weights = row._weights;
        _rawId = row._rawId;
        _token = row._token;
        _ignored = row._ignored;
        _place = row._place;
        _regionCode = row._regionCode;
        _region = row._region;
        _tenant = row._tenant;
        _tier = row._tier;
        _trace = row._trace;
        _request = row._request;
        _stage = row._stage;
        _writtenAt = row._writtenAt;
        __pragueMetadata__ = row.__pragueMetadata__;
    }

    /// <summary>A copy of this row to edit and write. A nested row or a list is copied when the edit first reads it.</summary>
    public OrderUpdate ToUpdate()
    {
        __TakeEdits();
        return new(this);
    }

    /// <summary>For the cache, before a write: moves the lists and nested rows an update has opened into the row.</summary>
    [global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)]
    public virtual void __TakeEdits() { }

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
            && global::Prague.Core.PragueEquality.CacheEquals(Lines.AsSpan(), other.Lines.AsSpan(), forceDeep)
            && Returned.HasValue == other.Returned.HasValue && global::Prague.Core.PragueEquality.CacheEquals(Returned.GetValueOrDefault().AsSpan(), other.Returned.GetValueOrDefault().AsSpan(), forceDeep)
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
        global::Prague.Core.PragueEquality.AddCacheHash(ref hash, Lines.AsSpan());
        global::Prague.Core.PragueEquality.AddCacheHash(ref hash, Returned.GetValueOrDefault().AsSpan());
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
            global::Prague.Core.PragueEquality.AddCacheHash(ref hash, item.AsSpan());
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

    private static bool __EqualGroups(global::System.ReadOnlySpan<PragueList<Line>> left, global::System.ReadOnlySpan<PragueList<Line>> right, bool forceDeep)
    {
        if (left.Length != right.Length)
            return false;
        if (!forceDeep && left == right)
            return true;
        for (var i = 0; i < left.Length; i++)
        {
            if (!global::Prague.Core.PragueEquality.CacheEquals(left[i].AsSpan(), right[i].AsSpan(), forceDeep))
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
