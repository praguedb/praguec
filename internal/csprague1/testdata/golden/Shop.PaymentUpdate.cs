#nullable enable

using Prague.Core;

namespace Shop;

/// <summary>
/// A <see cref="Payment">Payment</see> to edit and write, from <see cref="Payment.ToUpdate">ToUpdate</see> or new.
/// A write stores this object: do not change it afterwards, and call ToUpdate on the stored row to edit again.
/// A write or a ToUpdate ends the lists read before it, which then throw: read them again.
/// </summary>
public sealed partial class PaymentUpdate : Payment
{
    /// <summary>Creates a row to fill.</summary>
    public PaymentUpdate() { }

    internal PaymentUpdate(Payment row) : base(row) { }

    public new PaymentKind Kind { get => _kind; set => _kind = value; }

    private global::Shop.CardUpdate? __openCard;

    public new global::Shop.CardUpdate? Card
    {
        get
        {
            if (__openCard is null)
                _card = __openCard = _card?.ToUpdate();
            return __openCard;
        }
        set => _card = __openCard = value;
    }

    public new long Cents { get => _cents; set => _cents = value; }

    public new global::System.ReadOnlyMemory<byte> Blob { get => _blob; set => _blob = value; }

    public new string? Note { get => _note; set => _note = value; }

    private PragueListUpdate<string>? __openTags;

    public new PragueListUpdate<string> Tags { get => __openTags ??= new PragueListUpdate<string>(_tags.AsSpan()); set => __openTags = value ?? new(); }

    public new int? Maybe { get => _maybe; set => _maybe = value; }

    /// <summary>The payload of an arm this schema gives no type, as written.</summary>
    public new global::System.ReadOnlyMemory<byte> Raw { get => _raw; set => _raw = value; }

    /// <inheritdoc/>
    private protected override void __CloseEdits()
    {
        __openCard = null;
        if (__openTags is { } editedTags)
        {
            _tags = PragueCollectionsMarshal.AsPragueList<string>(PragueCollectionsMarshal.TakeArray(editedTags));
            __openTags = null;
        }
    }
}
