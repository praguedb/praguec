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
        => this.Id == other.Id
            && global::System.MemoryExtensions.SequenceEqual(this.Sizes.AsSpan(), other.Sizes.AsSpan(), null)
            && global::Prague.Core.PragueEquality.CacheEquals(this.Lines.AsSpan(), other.Lines.AsSpan(), false);

    /// <inheritdoc/>
    public override bool Equals(object? obj) => obj is Box other && Equals(other);

    /// <inheritdoc/>
    public override int GetHashCode()
    {
        var hash = new global::System.HashCode();
        hash.Add(this.Id);
        foreach (var item in this.Sizes.AsSpan())
        {
            hash.Add(item);
        }
        global::Prague.Core.PragueEquality.AddCacheHash(ref hash, this.Lines.AsSpan());
        return hash.ToHashCode();
    }

    /// <summary>Compares two <see cref="Box">Box</see> values by value: whether they are equal.</summary>
    public static bool operator ==(Box left, Box right) => left.Equals(right);

    /// <summary>Compares two <see cref="Box">Box</see> values by value: whether they differ.</summary>
    public static bool operator !=(Box left, Box right) => !left.Equals(right);
}
