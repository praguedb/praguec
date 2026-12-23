#nullable enable

using MessagePack;
using Prague.Core;

namespace Shop;

[MessagePackObject]
public partial struct Box : global::System.IEquatable<Box>
{
    [Key(0)]
    public int Id { get; set; }

    [Key(1)]
    public PragueList<int> Sizes { get; set; }

    [Key(2)]
    public PragueList<Line> Lines { get; set; }

    /// <inheritdoc/>
    public bool Equals(Box other)
        => Id == other.Id
            && global::System.MemoryExtensions.SequenceEqual(Sizes.AsSpan(), other.Sizes.AsSpan(), null)
            && __EqualLines(Lines.AsSpan(), other.Lines.AsSpan(), false);

    /// <inheritdoc/>
    public override bool Equals(object? obj) => obj is Box other && Equals(other);

    /// <inheritdoc/>
    public override int GetHashCode()
    {
        var hash = new global::System.HashCode();
        hash.Add(Id);
        foreach (var item in Sizes.AsSpan())
        {
            hash.Add(item);
        }
        foreach (var item in Lines.AsSpan())
        {
            hash.Add(item?.CacheGetHashCode() ?? 0);
        }
        return hash.ToHashCode();
    }

    /// <summary>Compares two <see cref="Box">Box</see> values by value: whether they are equal.</summary>
    public static bool operator ==(Box left, Box right) => left.Equals(right);

    /// <summary>Compares two <see cref="Box">Box</see> values by value: whether they differ.</summary>
    public static bool operator !=(Box left, Box right) => !left.Equals(right);

    private static bool __EqualLines(global::System.ReadOnlySpan<Line> left, global::System.ReadOnlySpan<Line> right, bool forceDeep)
    {
        if (left.Length != right.Length)
            return false;
        if (!forceDeep && left == right)
            return true;
        for (var i = 0; i < left.Length; i++)
        {
            if (!(left[i] is null ? right[i] is null : left[i].CacheEquals(right[i], forceDeep)))
                return false;
        }
        return true;
    }
}
