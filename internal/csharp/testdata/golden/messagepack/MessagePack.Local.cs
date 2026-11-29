#nullable enable

namespace MessagePack;

[MessagePackObject]
public sealed partial class Local
{
    [Key(0)]
    public long Id { get; set; }
}
