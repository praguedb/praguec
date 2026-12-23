#nullable enable

namespace Shop;

public enum PaymentKind
{
    None = 0,
    Card = 1,
    Cents = 2,
    Blob = 3,
    Note = 4,
    Tags = 5,
    Maybe = 6,
}
