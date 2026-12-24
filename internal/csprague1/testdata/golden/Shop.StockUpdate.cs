#nullable enable

using Prague.Core;

namespace Shop;

/// <summary>
/// A <see cref="Stock">Stock</see> to edit and write, from <see cref="Stock.ToUpdate">ToUpdate</see> or new.
/// A write stores this object: do not change it afterwards, and call ToUpdate on the stored row to edit again.
/// A write or a ToUpdate ends the lists read before it, which then throw: read them again.
/// </summary>
public sealed partial class StockUpdate : Stock
{
    /// <summary>Creates a row to fill.</summary>
    public StockUpdate() { }

    internal StockUpdate(Stock row) : base(row) { }

    public new int Shop { get => _shop; set => _shop = value; }

    public new string Sku { get => _sku; set => _sku = value ?? ""; }

    public new int Left { get => _left; set => _left = value; }
}
