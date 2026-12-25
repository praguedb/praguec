#nullable enable

using MessagePack;
using Prague.Core;

namespace Shop;

[MessagePackObject]
public partial class Line : global::Prague.Core.ICacheEquatable<Line>
{
    private protected string _sku = "";

    [Key(0)]
    public string Sku { get => _sku; init => _sku = value ?? ""; }

    private protected int _count;

    [Key(1)]
    public int Count { get => _count; init => _count = value; }

    private protected PragueList<string> _tags;

    [Key(2)]
    public PragueList<string> Tags { get => _tags; init => _tags = value; }

    /// <summary>Creates a row to fill in an initializer.</summary>
    public Line() { }

    private protected Line(Line row)
    {
        _sku = row._sku;
        _count = row._count;
        _tags = row._tags;
    }

    /// <summary>A copy of this row to edit and write. A nested row or a list is copied when the edit first reads it.</summary>
    public LineUpdate ToUpdate()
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
    }

    /// <summary>Whether <paramref name="other"/> holds the same values, compared at every depth.</summary>
    public bool CacheEquals(Line? other) => CacheEquals(other, false);

    /// <summary>
    /// Whether <paramref name="other"/> holds the same values. With <paramref name="forceDeep"/>, one instance
    /// is compared with itself member by member too, at every depth.
    /// </summary>
    public bool CacheEquals(Line? other, bool forceDeep)
    {
        if (!forceDeep && ReferenceEquals(this, other))
            return true;
        return other is not null
            && this.Sku == other.Sku
            && this.Count == other.Count
            && global::System.MemoryExtensions.SequenceEqual(this.Tags.AsSpan(), other.Tags.AsSpan(), null);
    }

    /// <summary>A hash that is equal for two rows <see cref="CacheEquals(Line)">CacheEquals</see> calls equal.</summary>
    public int CacheGetHashCode()
    {
        var hash = new global::System.HashCode();
        hash.Add(this.Sku);
        hash.Add(this.Count);
        foreach (var item in this.Tags.AsSpan())
        {
            hash.Add(item);
        }
        return hash.ToHashCode();
    }
}
