#nullable enable

using MessagePack;

namespace Common.EventApi.Cache.Prague.Models;

[MessagePackObject]
[BsonIgnoreExtraElements]
public sealed partial class StaticDataRef
{
    [Key(0)]
    public long Id { get; set; }

    [Key(1)]
    public string Name { get; set; } = "";

    [Key(2)]
    public string? ProviderSourceKey { get; set; }

    [Key(3)]
    public long ProviderKey { get; set; }
}
