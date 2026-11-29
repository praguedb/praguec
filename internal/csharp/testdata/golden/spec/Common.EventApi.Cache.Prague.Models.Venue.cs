#nullable enable

using MessagePack;

namespace Common.EventApi.Cache.Prague.Models;

[MessagePackObject]
public partial struct Venue : global::System.IEquatable<Venue>
{
    [Key(1)]
    public long Id { get; set; }

    [Key(2)]
    public string Name { get; set; }

    /// <inheritdoc/>
    public bool Equals(Venue other) => Id == other.Id
        && Name == other.Name;

    /// <inheritdoc/>
    public override bool Equals(object? obj) => obj is Venue other && Equals(other);

    /// <inheritdoc/>
    public override int GetHashCode() => global::System.HashCode.Combine(Id, Name);

    /// <summary>Whether two <see cref="Venue"/> values are equal.</summary>
    public static bool operator ==(Venue left, Venue right) => left.Equals(right);

    /// <summary>Whether two <see cref="Venue"/> values differ.</summary>
    public static bool operator !=(Venue left, Venue right) => !left.Equals(right);
}
