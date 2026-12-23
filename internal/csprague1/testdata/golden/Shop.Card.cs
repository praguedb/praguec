#nullable enable

using MessagePack;
using Prague.Core;

namespace Shop;

[MessagePackObject]
public sealed partial class Card : global::Prague.Core.ICacheEquatable<Card>
{
    private string _last4 = "";

    [Key(0)]
    public string Last4 { get => _last4; init => _last4 = value ?? ""; }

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
            && Last4 == other.Last4;
    }

    /// <summary>A hash that is equal for two rows <see cref="CacheEquals(Card)">CacheEquals</see> calls equal.</summary>
    public int CacheGetHashCode()
    {
        var hash = new global::System.HashCode();
        hash.Add(Last4);
        return hash.ToHashCode();
    }
}
