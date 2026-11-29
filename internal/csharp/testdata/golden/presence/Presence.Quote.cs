#nullable enable

using MessagePack;

namespace Presence;

[MessagePackObject]
public sealed partial class Quote
{
    [Key(0)]
    public bool Live { get; set; }
}
