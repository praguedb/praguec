#nullable enable

using Prague.Core;

namespace Shop;

/// <summary>
/// A <see cref="Card">Card</see> to edit and write, from <see cref="Card.ToUpdate">ToUpdate</see> or new.
/// A write stores this object: do not change it afterwards, and call ToUpdate on the stored row to edit again.
/// A write or a ToUpdate ends the lists read before it, which then throw: read them again.
/// </summary>
public sealed partial class CardUpdate : Card
{
    /// <summary>Creates a row to fill.</summary>
    public CardUpdate() { }

    internal CardUpdate(Card row) : base(row) { }

    public new string Last4 { get => _last4; set => _last4 = value ?? ""; }
}
