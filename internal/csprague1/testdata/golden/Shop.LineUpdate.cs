#nullable enable

using Prague.Core;

namespace Shop;

/// <summary>
/// A <see cref="Line">Line</see> to edit and write, from <see cref="Line.ToUpdate">ToUpdate</see> or new.
/// A write stores this object: do not change it afterwards, and call ToUpdate on the stored row to edit again.
/// </summary>
public sealed partial class LineUpdate : Line
{
    /// <summary>Creates a row to fill.</summary>
    public LineUpdate() { }

    internal LineUpdate(Line row) : base(row) { }

    public new string Sku { get => _sku; set => _sku = value ?? ""; }

    public new int Count { get => _count; set => _count = value; }

    private PragueListUpdate<string>? __openTags;

    public new PragueListUpdate<string> Tags { get => __openTags ??= new(_tags.AsSpan()); set => __openTags = value ?? new(); }

    /// <inheritdoc/>
    public override void __TakeEdits()
    {
        if (__openTags is { } editedTags)
        {
            _tags = PragueCollectionsMarshal.AsPragueList<string>(PragueCollectionsMarshal.TakeArray(editedTags));
            __openTags = null;
        }
    }
}
