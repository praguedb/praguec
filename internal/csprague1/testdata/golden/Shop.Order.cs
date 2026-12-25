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

    private protected global::System.Guid _reference;

    [Key(9)]
    public global::System.Guid Reference { get => _reference; init => _reference = value; }

    private protected global::System.DateTime _placed;

    [Key(10)]
    public global::System.DateTime Placed { get => _placed; init => _placed = value; }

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

    private static readonly Line s_emptyGift = new();

    private protected Line? _gift;

    [Key(19)]
    public Line Gift { get => _gift ?? s_emptyGift; init => _gift = value; }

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

    private static readonly Payment s_emptyPayment = new();

    private protected Payment? _payment;

    [Key(24)]
    public Payment Payment { get => _payment ?? s_emptyPayment; init => _payment = value; }

    private protected Payment? _refund;

    [Key(25)]
    public Payment? Refund { get => _refund; init => _refund = value; }

    private protected PragueArray<double> _weights;

    [Key(26)]
    public PragueArray<double> Weights { get => _weights; init => _weights = value; }

    private protected global::System.Guid _rawId;

    [Key(27)]
    [MessagePackFormatter(typeof(global::MessagePack.Formatters.DotNetOptimizedGuidFormatter<,>))]
    public global::System.Guid RawId { get => _rawId; init => _rawId = value; }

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

    private protected global::System.Guid? _request;

    [IgnoreMember]
    public global::System.Guid? Request { get => _request; init => _request = value; }

    private protected Status? _stage;

    [IgnoreMember]
    public Status? Stage { get => _stage; init => _stage = value; }

    private protected long _writtenAt;

    [IgnoreMember]
    public long WrittenAt { get => _writtenAt; init => _writtenAt = value; }

    [IgnoreMember]
    public long OrderId { get => this.Id; init => this.Id = value; }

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
        foreach (var held1 in _lines.AsSpan())
        {
            held1?.__TakeEdits();
        }
        if (_returned is { } held2)
        {
            foreach (var held3 in held2.AsSpan())
            {
                held3?.__TakeEdits();
            }
        }
        foreach (var held4 in _groups.AsSpan())
        {
            foreach (var held5 in held4.AsSpan())
            {
                held5?.__TakeEdits();
            }
        }
        _gift?.__TakeEdits();
        _extra?.__TakeEdits();
        __TakeBox0(_box);
        _payment?.__TakeEdits();
        _refund?.__TakeEdits();
    }

    private static void __TakeBox0(in global::Shop.Box value)
    {
        foreach (var held6 in value.Lines.AsSpan())
        {
            held6?.__TakeEdits();
        }
    }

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
            && this.Id == other.Id
            && this.Name == other.Name
            && this.Note == other.Note
            && this.Currency == other.Currency
            && this.Priority == other.Priority
            && this.Status == other.Status
            && this.Previous == other.Previous
            && this.Weight == other.Weight
            && global::System.Collections.Generic.EqualityComparer<double?>.Default.Equals(this.Discount, other.Discount)
            && this.Reference == other.Reference
            && this.Placed == other.Placed
            && global::System.MemoryExtensions.SequenceEqual(this.Signature.AsSpan(), other.Signature.AsSpan(), null)
            && (this.Thumbnail.HasValue == other.Thumbnail.HasValue && global::System.MemoryExtensions.SequenceEqual(this.Thumbnail.GetValueOrDefault().AsSpan(), other.Thumbnail.GetValueOrDefault().AsSpan(), null))
            && global::Prague.Core.PragueEquality.CacheEquals(this.Lines.AsSpan(), other.Lines.AsSpan(), forceDeep)
            && (this.Returned.HasValue == other.Returned.HasValue && global::Prague.Core.PragueEquality.CacheEquals(this.Returned.GetValueOrDefault().AsSpan(), other.Returned.GetValueOrDefault().AsSpan(), forceDeep))
            && global::System.MemoryExtensions.SequenceEqual(this.Codes.AsSpan(), other.Codes.AsSpan(), null)
            && global::System.MemoryExtensions.SequenceEqual(this.History.AsSpan(), other.History.AsSpan(), null)
            && __EqualGroups(this.Groups.AsSpan(), other.Groups.AsSpan(), forceDeep)
            && __EqualParts(this.Parts.AsSpan(), other.Parts.AsSpan(), forceDeep)
            && this.Gift.CacheEquals(other.Gift, forceDeep)
            && (this.Extra is null ? other.Extra is null : this.Extra.CacheEquals(other.Extra, forceDeep))
            && this.Total == other.Total
            && this.Tip == other.Tip
            && this.Box == other.Box
            && this.Payment.CacheEquals(other.Payment, forceDeep)
            && (this.Refund is null ? other.Refund is null : this.Refund.CacheEquals(other.Refund, forceDeep))
            && global::System.MemoryExtensions.SequenceEqual(this.Weights.AsSpan(), other.Weights.AsSpan(), null)
            && this.RawId == other.RawId
            && this.Token == other.Token
            && global::System.Collections.Generic.EqualityComparer<Geo>.Default.Equals(this.Place, other.Place)
            && this.RegionCode == other.RegionCode
            && this.Region == other.Region
            && this.Tenant == other.Tenant
            && this.Tier == other.Tier
            && this.Trace == other.Trace
            && this.Request == other.Request
            && this.Stage == other.Stage
            && this.WrittenAt == other.WrittenAt;
    }

    /// <summary>A hash that is equal for two rows <see cref="CacheEquals(Order)">CacheEquals</see> calls equal.</summary>
    public int CacheGetHashCode()
    {
        var hash = new global::System.HashCode();
        hash.Add(this.Id);
        hash.Add(this.Name);
        hash.Add(this.Note);
        hash.Add(this.Currency);
        hash.Add(this.Priority);
        hash.Add(this.Status);
        hash.Add(this.Previous);
        hash.Add(this.Weight);
        hash.Add(this.Discount);
        hash.Add(this.Reference);
        hash.Add(this.Placed);
        hash.AddBytes(this.Signature.AsSpan());
        hash.AddBytes(this.Thumbnail.GetValueOrDefault().AsSpan());
        global::Prague.Core.PragueEquality.AddCacheHash(ref hash, this.Lines.AsSpan());
        global::Prague.Core.PragueEquality.AddCacheHash(ref hash, this.Returned.GetValueOrDefault().AsSpan());
        foreach (var item in this.Codes.AsSpan())
        {
            hash.Add(item);
        }
        foreach (var item in this.History.AsSpan())
        {
            hash.Add(item);
        }
        foreach (var item in this.Groups.AsSpan())
        {
            global::Prague.Core.PragueEquality.AddCacheHash(ref hash, item.AsSpan());
        }
        foreach (var item in this.Parts.AsSpan())
        {
            hash.AddBytes(item.AsSpan());
        }
        hash.Add(this.Gift.CacheGetHashCode());
        hash.Add(this.Extra?.CacheGetHashCode() ?? 0);
        hash.Add(this.Total);
        hash.Add(this.Tip);
        hash.Add(this.Box);
        hash.Add(this.Payment.CacheGetHashCode());
        hash.Add(this.Refund?.CacheGetHashCode() ?? 0);
        foreach (var item in this.Weights.AsSpan())
        {
            hash.Add(item);
        }
        hash.Add(this.RawId);
        hash.Add(this.Token);
        hash.Add(this.Place);
        hash.Add(this.RegionCode);
        hash.Add(this.Region);
        hash.Add(this.Tenant);
        hash.Add(this.Tier);
        hash.Add(this.Trace);
        hash.Add(this.Request);
        hash.Add(this.Stage);
        hash.Add(this.WrittenAt);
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
            if (!(global::Prague.Core.PragueEquality.CacheEquals(left[i].AsSpan(), right[i].AsSpan(), forceDeep)))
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
            if (!(global::System.MemoryExtensions.SequenceEqual(left[i].AsSpan(), right[i].AsSpan(), null)))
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
