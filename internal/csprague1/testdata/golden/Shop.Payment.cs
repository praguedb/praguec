#nullable enable

using MessagePack;
using Prague.Core;

namespace Shop;

[MessagePackFormatter(typeof(PaymentFormatter<,>))]
public sealed partial class Payment : global::Prague.Core.ICacheEquatable<Payment>
{
    public PaymentKind Kind { get; init; }

    public Card? Card { get; init; }

    public long Cents { get; init; }

    public ReadOnlyMemory<byte> Blob { get; init; }

    public string? Note { get; init; }

    public PragueList<string> Tags { get; init; }

    public int? Maybe { get; init; }

    /// <summary>The payload of an arm this schema gives no type, as written.</summary>
    public global::System.ReadOnlyMemory<byte> Raw { get; init; }

    /// <summary>Whether <paramref name="other"/> holds the same values, compared at every depth.</summary>
    public bool CacheEquals(Payment? other) => CacheEquals(other, false);

    /// <summary>
    /// Whether <paramref name="other"/> holds the same values. With <paramref name="forceDeep"/>, one instance
    /// is compared with itself member by member too, at every depth.
    /// </summary>
    public bool CacheEquals(Payment? other, bool forceDeep)
    {
        if (!forceDeep && ReferenceEquals(this, other))
            return true;
        return other is not null
            && Kind == other.Kind
            && (Card is null ? other.Card is null : Card.CacheEquals(other.Card, forceDeep))
            && Cents == other.Cents
            && global::System.MemoryExtensions.SequenceEqual(Blob.Span, other.Blob.Span)
            && Note == other.Note
            && global::System.MemoryExtensions.SequenceEqual(Tags.AsSpan(), other.Tags.AsSpan(), null)
            && Maybe == other.Maybe
            && global::System.MemoryExtensions.SequenceEqual(Raw.Span, other.Raw.Span);
    }

    /// <summary>A hash that is equal for two rows <see cref="CacheEquals(Payment)">CacheEquals</see> calls equal.</summary>
    public int CacheGetHashCode()
    {
        var hash = new global::System.HashCode();
        hash.Add(Kind);
        hash.Add(Card?.CacheGetHashCode() ?? 0);
        hash.Add(Cents);
        hash.AddBytes(Blob.Span);
        hash.Add(Note);
        foreach (var item in Tags.AsSpan())
        {
            hash.Add(item);
        }
        hash.Add(Maybe);
        hash.AddBytes(Raw.Span);
        return hash.ToHashCode();
    }
}

/// <summary>Writes a <see cref="Payment">Payment</see> as [kind, payload].</summary>
public sealed partial class PaymentFormatter<TWriteBuffer, TReadBuffer> : IMessagePackFormatter<TWriteBuffer, TReadBuffer, Payment?>
{
    private IMessagePackFormatter<TWriteBuffer, TReadBuffer, PaymentKind> _kind = null!;
    private IMessagePackFormatter<TWriteBuffer, TReadBuffer, Card?> _armCard = null!;
    private IMessagePackFormatter<TWriteBuffer, TReadBuffer, long> _armCents = null!;
    private IMessagePackFormatter<TWriteBuffer, TReadBuffer, string?> _armNote = null!;
    private IMessagePackFormatter<TWriteBuffer, TReadBuffer, PragueList<string>> _armTags = null!;
    private IMessagePackFormatter<TWriteBuffer, TReadBuffer, int?> _armMaybe = null!;

    /// <inheritdoc/>
    public void Initialize(MessagePackFormatterResolver resolver)
    {
        _kind = resolver.GetFormatter<TWriteBuffer, TReadBuffer, PaymentKind>();
        _armCard = resolver.GetFormatter<TWriteBuffer, TReadBuffer, Card?>();
        _armCents = resolver.GetFormatter<TWriteBuffer, TReadBuffer, long>();
        _armNote = resolver.GetFormatter<TWriteBuffer, TReadBuffer, string?>();
        _armTags = resolver.GetFormatter<TWriteBuffer, TReadBuffer, PragueList<string>>();
        _armMaybe = resolver.GetFormatter<TWriteBuffer, TReadBuffer, int?>();
    }

    /// <inheritdoc/>
    public void Serialize(ref TWriteBuffer buffer, ref SerializeState state, Payment? value)
    {
        if (value is null)
        {
            buffer.WriteNil();
            return;
        }
        state.Enter();
        buffer.WriteArrayHeader(2);
        _kind.Serialize(ref buffer, ref state, value.Kind);
        switch (value.Kind)
        {
            case PaymentKind.None:
                buffer.WriteNil();
                break;
            case PaymentKind.Card:
                _armCard.Serialize(ref buffer, ref state, value.Card);
                break;
            case PaymentKind.Cents:
                buffer.WriteForcedInt64(value.Cents);
                break;
            case PaymentKind.Blob:
                if (value.Blob.IsEmpty)
                    buffer.WriteNil();
                else
                    buffer.WriteRaw(value.Blob.Span);
                break;
            case PaymentKind.Note:
                _armNote.Serialize(ref buffer, ref state, value.Note);
                break;
            case PaymentKind.Tags:
                _armTags.Serialize(ref buffer, ref state, value.Tags);
                break;
            case PaymentKind.Maybe:
                if (value.Maybe is { } payloadMaybe)
                    buffer.WriteForcedInt32(payloadMaybe);
                else
                    buffer.WriteNil();
                break;
            default:
                if (value.Raw.IsEmpty)
                    buffer.WriteNil();
                else
                    buffer.WriteRaw(value.Raw.Span);
                break;
        }
        state.Exit();
    }

    /// <inheritdoc/>
    public void Deserialize(ref TReadBuffer buffer, ref DeserializeState state, ref Payment? value)
    {
        if (buffer.TryReadNil())
        {
            value = null;
            return;
        }
        state.Enter();
        var count = buffer.ReadArrayHeader(ref state);
        if (count < 2)
            throw new MessagePackSerializationException("Payment is [kind, payload]; this array has " + count + " elements.");
        PaymentKind kind = default;
        _kind.Deserialize(ref buffer, ref state, ref kind);
        switch (kind)
        {
            case PaymentKind.None:
                buffer.Skip();
                value = new Payment { Kind = kind };
                break;
            case PaymentKind.Card:
                Card? payloadCard = default;
                _armCard.Deserialize(ref buffer, ref state, ref payloadCard);
                value = new Payment { Kind = kind, Card = payloadCard };
                break;
            case PaymentKind.Cents:
                long payloadCents = default;
                _armCents.Deserialize(ref buffer, ref state, ref payloadCents);
                value = new Payment { Kind = kind, Cents = payloadCents };
                break;
            case PaymentKind.Blob:
                value = new Payment { Kind = kind, Blob = buffer.ReadRaw().ToArray() };
                break;
            case PaymentKind.Note:
                string? payloadNote = default;
                _armNote.Deserialize(ref buffer, ref state, ref payloadNote);
                value = new Payment { Kind = kind, Note = payloadNote };
                break;
            case PaymentKind.Tags:
                PragueList<string> payloadTags = default;
                _armTags.Deserialize(ref buffer, ref state, ref payloadTags);
                value = new Payment { Kind = kind, Tags = payloadTags };
                break;
            case PaymentKind.Maybe:
                int? payloadMaybe = default;
                _armMaybe.Deserialize(ref buffer, ref state, ref payloadMaybe);
                value = new Payment { Kind = kind, Maybe = payloadMaybe };
                break;
            default:
                value = new Payment { Kind = kind, Raw = buffer.ReadRaw().ToArray() };
                break;
        }
        for (var i = 2; i < count; i++)
            buffer.Skip();
        state.Exit();
    }
}
