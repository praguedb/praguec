namespace Prague.Core;

/// <summary>Stands in for the attribute until Prague has it: which foreign key a named join uses.</summary>
[AttributeUsage(AttributeTargets.Method)]
sealed class PragueJoinAttribute(Type cache, string member) : Attribute {
	public Type Cache { get; } = cache;
	public string Member { get; } = member;
}
