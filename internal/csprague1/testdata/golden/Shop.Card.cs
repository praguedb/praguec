#nullable enable

using MessagePack;
using Prague.Core;

namespace Shop;

[MessagePackObject]
public partial class Card : global::Prague.Core.ICacheEquatable<Card>
{
    private protected string _last4 = "";

    [Key(0)]
    public string Last4 { get => _last4; init => _last4 = value ?? ""; }

    /// <summary>Creates a row to fill in an initializer.</summary>
    public Card() { }

    private protected Card(Card row)
    {
        _last4 = row._last4;
    }

    /// <summary>A copy of this row to edit and write. A nested row or a list is copied when the edit first reads it.</summary>
    public CardUpdate ToUpdate()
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
    public bool CacheEquals(Card? other) => CacheEquals(other, false);

    /// <summary>
    /// Whether <paramref name="other"/> holds the same values. With <paramref name="forceDeep"/>, one instance
    /// is compared with itself member by member too, at every depth.
    /// </summary>
    public bool CacheEquals(Card? other, bool forceDeep)
    {
        if (!forceDeep && ReferenceEquals(this, other))
            return true;
        return other is not null
            && this.Last4 == other.Last4;
    }

    /// <summary>A hash that is equal for two rows <see cref="CacheEquals(Card)">CacheEquals</see> calls equal.</summary>
    public int CacheGetHashCode()
    {
        var hash = new global::System.HashCode();
        hash.Add(this.Last4);
        return hash.ToHashCode();
    }
}
