#nullable enable

using Prague.Core;

namespace Shop;

/// <summary>
/// A <see cref="Order">Order</see> to edit and write, from <see cref="Order.ToUpdate">ToUpdate</see> or new.
/// A write stores this object: do not change it afterwards, and call ToUpdate on the stored row to edit again.
/// </summary>
public sealed partial class OrderUpdate : Order
{
    /// <summary>Creates a row to fill.</summary>
    public OrderUpdate() { }

    internal OrderUpdate(Order row) : base(row) { }

    public new long Id { get => _id; set => _id = value; }

    public new string Name { get => _name; set => _name = value ?? ""; }

    public new string? Note { get => _note; set => _note = value; }

    public new string Currency { get => _currency; set => _currency = value ?? "EUR"; }

    public new int Priority { get => _priority; set => _priority = value; }

    public new Status Status { get => _status; set => _status = value; }

    public new Status? Previous { get => _previous; set => _previous = value; }

    public new double Weight { get => _weight; set => _weight = value; }

    public new double? Discount { get => _discount; set => _discount = value; }

    public new Guid Reference { get => _reference; set => _reference = value; }

    public new DateTime Placed { get => _placed; set => _placed = value; }

    private byte[]? __openSignature;

    public new byte[] Signature
    {
        get
        {
            if (__openSignature is null)
                _signature = PragueCollectionsMarshal.AsPragueArray(__openSignature = _signature.AsSpan().ToArray());
            return __openSignature;
        }
        set => _signature = PragueCollectionsMarshal.AsPragueArray(__openSignature = value ?? []);
    }

    private byte[]? __openThumbnail;

    public new byte[]? Thumbnail
    {
        get
        {
            if (__openThumbnail is null && _thumbnail is { } held)
                _thumbnail = PragueCollectionsMarshal.AsPragueArray(__openThumbnail = held.AsSpan().ToArray());
            return __openThumbnail;
        }
        set => _thumbnail = (__openThumbnail = value) is { } items ? PragueCollectionsMarshal.AsPragueArray(items) : null;
    }

    private PragueListUpdate<global::Shop.LineUpdate>? __openLines;

    private static PragueListUpdate<global::Shop.LineUpdate> __EditLines(PragueList<Line> from)
    {
        var rows = new PragueListUpdate<global::Shop.LineUpdate>(from.Count);
        foreach (var row in from.AsSpan())
            rows.Add(row?.ToUpdate()!);
        return rows;
    }

    public new PragueListUpdate<global::Shop.LineUpdate> Lines { get => __openLines ??= __EditLines(_lines); set => __openLines = value ?? new(); }

    private PragueListUpdate<global::Shop.LineUpdate>? __openReturned;

    private static PragueListUpdate<global::Shop.LineUpdate> __EditReturned(PragueList<Line> from)
    {
        var rows = new PragueListUpdate<global::Shop.LineUpdate>(from.Count);
        foreach (var row in from.AsSpan())
            rows.Add(row?.ToUpdate()!);
        return rows;
    }

    public new PragueListUpdate<global::Shop.LineUpdate>? Returned
    {
        get => __openReturned ??= _returned is { } held ? __EditReturned(held) : null;
        set
        {
            __openReturned = value;
            _returned = value is null ? null : default(PragueList<Line>);
        }
    }

    private PragueListUpdate<int>? __openCodes;

    public new PragueListUpdate<int> Codes { get => __openCodes ??= new(_codes.AsSpan()); set => __openCodes = value ?? new(); }

    private PragueListUpdate<Status>? __openHistory;

    public new PragueListUpdate<Status> History { get => __openHistory ??= new(_history.AsSpan()); set => __openHistory = value ?? new(); }

    private PragueListUpdate<PragueList<Line>>? __openGroups;

    public new PragueListUpdate<PragueList<Line>> Groups { get => __openGroups ??= new(_groups.AsSpan()); set => __openGroups = value ?? new(); }

    private PragueListUpdate<PragueArray<byte>>? __openParts;

    public new PragueListUpdate<PragueArray<byte>> Parts { get => __openParts ??= new(_parts.AsSpan()); set => __openParts = value ?? new(); }

    private global::Shop.LineUpdate? __openGift;

    public new global::Shop.LineUpdate Gift
    {
        get
        {
            if (__openGift is null)
                _gift = __openGift = _gift.ToUpdate();
            return __openGift;
        }
        set => _gift = __openGift = value ?? new();
    }

    private global::Shop.LineUpdate? __openExtra;

    public new global::Shop.LineUpdate? Extra
    {
        get
        {
            if (__openExtra is null)
                _extra = __openExtra = _extra?.ToUpdate();
            return __openExtra;
        }
        set => _extra = __openExtra = value;
    }

    public new Money Total { get => _total; set => _total = value; }

    public new Money? Tip { get => _tip; set => _tip = value; }

    public new Box Box { get => _box; set => _box = value; }

    private global::Shop.PaymentUpdate? __openPayment;

    public new global::Shop.PaymentUpdate Payment
    {
        get
        {
            if (__openPayment is null)
                _payment = __openPayment = _payment.ToUpdate();
            return __openPayment;
        }
        set => _payment = __openPayment = value ?? new();
    }

    private global::Shop.PaymentUpdate? __openRefund;

    public new global::Shop.PaymentUpdate? Refund
    {
        get
        {
            if (__openRefund is null)
                _refund = __openRefund = _refund?.ToUpdate();
            return __openRefund;
        }
        set => _refund = __openRefund = value;
    }

    private double[]? __openWeights;

    public new double[] Weights
    {
        get
        {
            if (__openWeights is null)
                _weights = PragueCollectionsMarshal.AsPragueArray(__openWeights = _weights.AsSpan().ToArray());
            return __openWeights;
        }
        set => _weights = PragueCollectionsMarshal.AsPragueArray(__openWeights = value ?? []);
    }

    public new Guid RawId { get => _rawId; set => _rawId = value; }

    public new string Token { get => _token; set => _token = value ?? ""; }

    public new string Ignored { get => _ignored; set => _ignored = value ?? ""; }

    public new Geo Place { get => _place; set => _place = value ?? new(); }

    public new Region RegionCode { get => _regionCode; set => _regionCode = value; }

    public new string Region { get => _region; set => _region = value ?? ""; }

    public new string? Tenant { get => _tenant; set => _tenant = value; }

    public new int Tier { get => _tier; set => _tier = value; }

    public new long? Trace { get => _trace; set => _trace = value; }

    public new Guid? Request { get => _request; set => _request = value; }

    public new Status? Stage { get => _stage; set => _stage = value; }

    public new long WrittenAt { get => _writtenAt; set => _writtenAt = value; }

    public new long OrderId { get => Id; set => Id = value; }

    /// <inheritdoc/>
    public override void __TakeEdits()
    {
        __openSignature = null;
        __openThumbnail = null;
        if (__openLines is { } editedLines)
        {
            foreach (var item0 in editedLines.AsSpan())
            {
                item0?.__TakeEdits();
            }
            _lines = PragueCollectionsMarshal.AsPragueList<Line>(PragueCollectionsMarshal.TakeArray(editedLines));
            __openLines = null;
        }
        if (__openReturned is { } editedReturned)
        {
            foreach (var item0 in editedReturned.AsSpan())
            {
                item0?.__TakeEdits();
            }
            _returned = PragueCollectionsMarshal.AsPragueList<Line>(PragueCollectionsMarshal.TakeArray(editedReturned));
            __openReturned = null;
        }
        if (__openCodes is { } editedCodes)
        {
            _codes = PragueCollectionsMarshal.AsPragueList<int>(PragueCollectionsMarshal.TakeArray(editedCodes));
            __openCodes = null;
        }
        if (__openHistory is { } editedHistory)
        {
            _history = PragueCollectionsMarshal.AsPragueList<Status>(PragueCollectionsMarshal.TakeArray(editedHistory));
            __openHistory = null;
        }
        if (__openGroups is { } editedGroups)
        {
            foreach (var item0 in editedGroups.AsSpan())
            {
                foreach (var item1 in item0.AsSpan())
                {
                    item1?.__TakeEdits();
                }
            }
            _groups = PragueCollectionsMarshal.AsPragueList<PragueList<Line>>(PragueCollectionsMarshal.TakeArray(editedGroups));
            __openGroups = null;
        }
        if (__openParts is { } editedParts)
        {
            _parts = PragueCollectionsMarshal.AsPragueList<PragueArray<byte>>(PragueCollectionsMarshal.TakeArray(editedParts));
            __openParts = null;
        }
        __openGift?.__TakeEdits();
        __openGift = null;
        __openExtra?.__TakeEdits();
        __openExtra = null;
        foreach (var item0 in _box.Lines.AsSpan())
        {
            item0?.__TakeEdits();
        }
        __openPayment?.__TakeEdits();
        __openPayment = null;
        __openRefund?.__TakeEdits();
        __openRefund = null;
        __openWeights = null;
    }
}
