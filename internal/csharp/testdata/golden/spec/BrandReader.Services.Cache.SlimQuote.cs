#nullable enable

using MessagePack;

namespace BrandReader.Services.Cache;

[MessagePackObject]
public sealed partial class SlimQuote
{
    [Key(0)]
    public string Name { get; set; } = "";

    [Key(4)]
    public long Timestamp { get; set; }
}
