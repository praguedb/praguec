#nullable enable

using MessagePack;
using Prague.Core;

namespace Shop;

/// <summary>
/// Its count needs a formatter of its own: MessagePack's would read a message
/// without the slot as zero.
/// </summary>
[MessagePackObject]
[MessagePackFormatter(typeof(TunedFormatter<,>))]
public sealed partial class Tuned : global::Prague.Core.ICacheEquatable<Tuned>
{
    [Key(0)]
    public int Count { get; init; } = 5;

    [Key(1)]
    [MessagePackFormatter(typeof(global::MessagePack.Formatters.DotNetOptimizedGuidFormatter<,>))]
    public global::System.Guid Id { get; init; }

    private string _token = "";

    [Key(3)]
    [MessagePackFormatter(typeof(global::Prague.Kafka.SerDe.PragueStringFormatter<,>))]
    public string Token { get => _token; init => _token = value ?? ""; }

    /// <summary>Whether <paramref name="other"/> holds the same values, compared at every depth.</summary>
    public bool CacheEquals(Tuned? other) => CacheEquals(other, false);

    /// <summary>
    /// Whether <paramref name="other"/> holds the same values. With <paramref name="forceDeep"/>, one instance
    /// is compared with itself member by member too, at every depth.
    /// </summary>
    public bool CacheEquals(Tuned? other, bool forceDeep)
    {
        if (!forceDeep && ReferenceEquals(this, other))
            return true;
        return other is not null
            && this.Count == other.Count
            && this.Id == other.Id
            && this.Token == other.Token;
    }

    /// <summary>A hash that is equal for two rows <see cref="CacheEquals(Tuned)">CacheEquals</see> calls equal.</summary>
    public int CacheGetHashCode()
    {
        var hash = new global::System.HashCode();
        hash.Add(this.Count);
        hash.Add(this.Id);
        hash.Add(this.Token);
        return hash.ToHashCode();
    }
}

/// <summary>Reads and writes a <see cref="Tuned">Tuned</see>, giving a member its message lacks the schema's default.</summary>
public sealed partial class TunedFormatter<TWriteBuffer, TReadBuffer> : IMessagePackFormatter<TWriteBuffer, TReadBuffer, Tuned?>
{
    private IMessagePackFormatter<TWriteBuffer, TReadBuffer, global::System.Guid> _slotId = null!;
    private IMessagePackFormatter<TWriteBuffer, TReadBuffer, string?> _slotToken = null!;

    /// <inheritdoc/>
    public void Initialize(MessagePackFormatterResolver resolver)
    {
        _slotId = new global::MessagePack.Formatters.DotNetOptimizedGuidFormatter<TWriteBuffer, TReadBuffer>();
        _slotToken = new global::Prague.Kafka.SerDe.PragueStringFormatter<TWriteBuffer, TReadBuffer>();
    }

    /// <inheritdoc/>
    public void Serialize(ref TWriteBuffer buffer, ref SerializeState state, Tuned? value)
    {
        if (value is null)
        {
            buffer.WriteNil();
            return;
        }
        state.Enter();
        buffer.WriteArrayHeader(4);
        buffer.WriteInt32(value.Count);
        _slotId.Serialize(ref buffer, ref state, value.Id);
        buffer.WriteNil();
        _slotToken.Serialize(ref buffer, ref state, value.Token);
        state.Exit();
    }

    /// <inheritdoc/>
    public void Deserialize(ref TReadBuffer buffer, ref DeserializeState state, ref Tuned? value)
    {
        if (buffer.TryReadNil())
        {
            value = null;
            return;
        }
        state.Enter();
        var count = buffer.ReadArrayHeader(ref state);
        int vCount = 5;
        global::System.Guid vId = default;
        string? vToken = default;
        for (var i = 0; i < count; i++)
        {
            switch (i)
            {
                case 0:
                    vCount = buffer.ReadInt32();
                    break;
                case 1:
                    _slotId.Deserialize(ref buffer, ref state, ref vId);
                    break;
                case 3:
                    _slotToken.Deserialize(ref buffer, ref state, ref vToken);
                    break;
                default:
                    buffer.Skip();
                    break;
            }
        }
        state.Exit();
        value = new Tuned
        {
            Count = vCount,
            Id = vId,
            Token = vToken!,
        };
    }
}
