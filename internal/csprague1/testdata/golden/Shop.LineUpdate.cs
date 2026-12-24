#nullable enable

using Prague.Core;

namespace Shop;

/// <summary>
/// A <see cref="Line">Line</see> to edit and write, from <see cref="Line.ToUpdate">ToUpdate</see> or new.
/// A write stores this object: do not change it afterwards, and call ToUpdate on the stored row to edit again.
/// A write or a ToUpdate ends the lists read before it, which then throw: read them again.
/// </summary>
public sealed partial class LineUpdate : Line
{
    /// <summary>Creates a row to fill.</summary>
    public LineUpdate() { }

    internal LineUpdate(Line row) : base(row) { }

    public new string Sku { get => _sku; set => _sku = value ?? ""; }

    public new int Count { get => _count; set => _count = value; }

    private PragueListUpdate<string>? __openTags;

    public new PragueListUpdate<string> Tags { get => __openTags ??= new PragueListUpdate<string>(_tags.AsSpan()); set => __openTags = value ?? new(); }

    /// <inheritdoc/>
    private protected override void __CloseEdits()
    {
        if (__openTags is { } editedTags)
        {
            _tags = PragueCollectionsMarshal.AsPragueList<string>(PragueCollectionsMarshal.TakeArray(editedTags));
            __openTags = null;
        }
    }
}
