#nullable enable

using MessagePack;
using Prague.Core;

namespace Shop;

[MessagePackObject]
public sealed partial class Line : global::Prague.Core.ICacheEquatable<Line>
{
    private string _sku = "";

    [Key(0)]
    public string Sku { get => _sku; init => _sku = value ?? ""; }

    [Key(1)]
    public int Count { get; init; }

    [Key(2)]
    public PragueList<string> Tags { get; init; }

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
            && Sku == other.Sku
            && Count == other.Count
            && global::System.MemoryExtensions.SequenceEqual(Tags.AsSpan(), other.Tags.AsSpan(), null);
    }

    /// <summary>A hash that is equal for two rows <see cref="CacheEquals(Line)">CacheEquals</see> calls equal.</summary>
    public int CacheGetHashCode()
    {
        var hash = new global::System.HashCode();
        hash.Add(Sku);
        hash.Add(Count);
        foreach (var item in Tags.AsSpan())
        {
            hash.Add(item);
        }
        return hash.ToHashCode();
    }
}
