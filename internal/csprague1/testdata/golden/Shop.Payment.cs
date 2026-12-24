#nullable enable

using MessagePack;
using Prague.Core;

namespace Shop;

[MessagePackFormatter(typeof(PaymentFormatter<,>))]
public partial class Payment : global::Prague.Core.ICacheEquatable<Payment>
{
    public PaymentKind Kind { get => _kind; init => _kind = value; }

    private protected PaymentKind _kind;

    public Card? Card { get => _card; init => _card = value; }

    private protected Card? _card;

    public long Cents { get => _cents; init => _cents = value; }

    private protected long _cents;

    public global::System.ReadOnlyMemory<byte> Blob { get => _blob; init => _blob = value; }

    private protected global::System.ReadOnlyMemory<byte> _blob;

    public string? Note { get => _note; init => _note = value; }

    private protected string? _note;

    public PragueList<string> Tags { get => _tags; init => _tags = value; }

    private protected PragueList<string> _tags;

    public int? Maybe { get => _maybe; init => _maybe = value; }

    private protected int? _maybe;

    /// <summary>The payload of an arm this schema gives no type, as written.</summary>
    public global::System.ReadOnlyMemory<byte> Raw { get => _raw; init => _raw = value; }

    private protected global::System.ReadOnlyMemory<byte> _raw;

    /// <summary>Creates a row to fill in an initializer.</summary>
    public Payment() { }

    private protected Payment(Payment row)
    {
        _kind = row._kind;
        _card = row._card;
        _cents = row._cents;
        _blob = row._blob;
        _note = row._note;
        _tags = row._tags;
        _maybe = row._maybe;
        _raw = row._raw;
    }

    /// <summary>A copy of this row to edit and write. A nested row or a list is copied when the edit first reads it.</summary>
    public PaymentUpdate ToUpdate()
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
        _card?.__TakeEdits();
    }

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
            && Kind == other.Kind && Kind switch
        {
            global::Shop.PaymentKind.None => true,
            global::Shop.PaymentKind.Card => (this.Card is null ? other.Card is null : this.Card.CacheEquals(other.Card, forceDeep)),
            global::Shop.PaymentKind.Cents => this.Cents == other.Cents,
            global::Shop.PaymentKind.Blob => global::System.MemoryExtensions.SequenceEqual(this.Blob.Span, other.Blob.Span),
            global::Shop.PaymentKind.Note => this.Note == other.Note,
            global::Shop.PaymentKind.Tags => global::System.MemoryExtensions.SequenceEqual(this.Tags.AsSpan(), other.Tags.AsSpan(), null),
            global::Shop.PaymentKind.Maybe => this.Maybe == other.Maybe,
            _ => global::System.MemoryExtensions.SequenceEqual(this.Raw.Span, other.Raw.Span),
        };
    }

    /// <summary>A hash that is equal for two rows <see cref="CacheEquals(Payment)">CacheEquals</see> calls equal.</summary>
    public int CacheGetHashCode()
    {
        var hash = new global::System.HashCode();
        hash.Add(Kind);
        switch (Kind)
        {
            case global::Shop.PaymentKind.None:
                break;
            case global::Shop.PaymentKind.Card:
                hash.Add(this.Card?.CacheGetHashCode() ?? 0);
                break;
            case global::Shop.PaymentKind.Cents:
                hash.Add(this.Cents);
                break;
            case global::Shop.PaymentKind.Blob:
                hash.AddBytes(this.Blob.Span);
                break;
            case global::Shop.PaymentKind.Note:
                hash.Add(this.Note);
                break;
            case global::Shop.PaymentKind.Tags:
                foreach (var item in this.Tags.AsSpan())
                {
                    hash.Add(item);
                }
                break;
            case global::Shop.PaymentKind.Maybe:
                hash.Add(this.Maybe);
                break;
            default:
                hash.AddBytes(this.Raw.Span);
                break;
        }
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
