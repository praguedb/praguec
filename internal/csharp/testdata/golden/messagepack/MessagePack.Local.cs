#nullable disable

namespace MessagePack;

[MessagePackObject]
public class Local
{
    [Key(0)]
    public long Id { get; set; }
}
