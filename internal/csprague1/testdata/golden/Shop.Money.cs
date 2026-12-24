#nullable enable

using MessagePack;
using Prague.Core;

namespace Shop;

[MessagePackObject]
public partial struct Money : global::System.IEquatable<Money>
{
    [Key(0)]
    public decimal Amount { get; set; }

    [Key(1)]
    public string Currency { get; set; }

    /// <inheritdoc/>
    public bool Equals(Money other) => this.Amount == other.Amount
        && this.Currency == other.Currency;

    /// <inheritdoc/>
    public override bool Equals(object? obj) => obj is Money other && Equals(other);

    /// <inheritdoc/>
    public override int GetHashCode() => global::System.HashCode.Combine(Amount, Currency);

    /// <summary>Compares two <see cref="Money">Money</see> values by value: whether they are equal.</summary>
    public static bool operator ==(Money left, Money right) => left.Equals(right);

    /// <summary>Compares two <see cref="Money">Money</see> values by value: whether they differ.</summary>
    public static bool operator !=(Money left, Money right) => !left.Equals(right);
}
