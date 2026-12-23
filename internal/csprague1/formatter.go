package csprague1

import (
	"fmt"
	"slices"
	"strings"

	"github.com/praguedb/praguec/internal/check"
	"github.com/praguedb/praguec/internal/syntax"
)

// A row with a `[default(...)]` that MessagePack's own generated formatter
// would lose gets a formatter here. That one builds a row in one initializer,
// so it assigns every init member, and a slot an older message lacks becomes
// zero or null. This one starts each slot at the schema's default. The bytes
// it writes are the same.

// lossy is a member whose default a missing slot loses. A non-optional string
// is not one: its accessor reads null as its default.
func lossy(m *check.Member) bool {
	return m.Kind == check.MemberField && m.HasTag() && defaultOf(m) != "" && !nullMeansDefault(m)
}

// ownFormatter reports whether d gets a formatter of its own.
func ownFormatter(d *check.Decl) bool {
	return slices.ContainsFunc(d.Members, lossy) && !namesFormatter(d)
}

// namesFormatter is a `[cs: MessagePackFormatter(...)]` on d or on a member,
// which praguec cannot carry into a formatter it writes.
func namesFormatter(d *check.Decl) bool {
	names := func(as []*syntax.Annotation) bool {
		return slices.ContainsFunc(as, func(a *syntax.Annotation) bool {
			return a.Prefix != nil && a.Prefix.Text == prefix &&
				strings.TrimSuffix(attributeName(a.Text), "Attribute") == "MessagePackFormatter"
		})
	}
	return names(d.Annotations) || slices.ContainsFunc(d.Members, func(m *check.Member) bool { return names(m.Annotations) })
}

// LostDefaults are the members of d that read as zero or null, not as their
// `[default(...)]`, from a message without their slot: the lossy ones of a
// declaration that keeps MessagePack's formatter because it names one.
func LostDefaults(d *check.Decl) []*check.Member {
	if ownFormatter(d) {
		return nil
	}
	return slices.DeleteFunc(slices.Clone(d.Members), func(m *check.Member) bool { return !lossy(m) })
}

// inline are the scalars read and written without a formatter call, as
// MessagePack's generated formatters do.
var inline = map[string]string{
	"int8": "SByte", "int16": "Int16", "int32": "Int32", "int64": "Int64",
	"uint8": "Byte", "uint16": "UInt16", "uint32": "UInt32", "uint64": "UInt64",
	"double": "Double", "bool": "Boolean",
}

func inlined(m *check.Member) string {
	if m.Kind != check.MemberField || m.Type.Kind != check.TypeScalar || m.Type.Optional {
		return ""
	}
	return inline[m.Type.Name]
}

func writeRowFormatter(b *strings.Builder, d *check.Decl) {
	const generic = "<TWriteBuffer, TReadBuffer"
	bySlot := map[uint64]*check.Member{}
	var slots []*check.Member
	size := uint64(0)
	for _, m := range d.Members {
		if m.HasTag() {
			slots = append(slots, m)
			bySlot[m.Tag-1] = m
			size = max(size, m.Tag)
		}
	}
	slices.SortFunc(slots, func(a, z *check.Member) int { return int(a.Tag) - int(z.Tag) })
	name := func(m *check.Member) string { return strings.TrimPrefix(propertyName(d, m), "@") }
	// What the wire may hold: a string or class slot may be nil whatever the
	// schema says, and the row's accessor answers it.
	wire := func(m *check.Member) string {
		if m.Kind == check.MemberCompositeKey {
			return keyType(&check.Decl{Key: m})
		}
		if nullMeansDefault(m) {
			return fieldType(m) + "?"
		}
		return fieldType(m)
	}

	fmt.Fprintf(b, "\n/// <summary>Reads and writes a %s, giving a member its message lacks the schema's default.</summary>\n", see(d.Name))
	fmt.Fprintf(b, "public sealed partial class %[1]sFormatter%[2]s> : IMessagePackFormatter%[2]s, %[1]s?>\n{\n", d.Name, generic)
	for _, m := range slots {
		if inlined(m) == "" {
			fmt.Fprintf(b, "    private IMessagePackFormatter%s, %s> _slot%s = null!;\n", generic, wire(m), name(m))
		}
	}
	b.WriteString("\n    /// <inheritdoc/>\n    public void Initialize(MessagePackFormatterResolver resolver)\n    {\n")
	for _, m := range slots {
		if inlined(m) != "" {
			continue
		}
		// The formatters writeKey and writeField name in attributes.
		from := fmt.Sprintf("resolver.GetFormatter%s, %s>()", generic, wire(m))
		switch {
		case m.IsBin():
			from = "new global::MessagePack.Formatters.DotNetOptimizedGuidFormatter" + generic + ">()"
		case m.OptsOutOfInterning():
			from = "new global::Prague.Kafka.SerDe.PragueStringFormatter" + generic + ">()"
		}
		fmt.Fprintf(b, "        _slot%s = %s;\n", name(m), from)
	}
	fmt.Fprintf(b, `    }

    /// <inheritdoc/>
    public void Serialize(ref TWriteBuffer buffer, ref SerializeState state, %s? value)
    {
        if (value is null)
        {
            buffer.WriteNil();
            return;
        }
        state.Enter();
        buffer.WriteArrayHeader(%d);
`, d.Name, size)
	for i := range size {
		m := bySlot[i]
		switch {
		case m == nil:
			b.WriteString("        buffer.WriteNil();\n")
		case inlined(m) != "":
			fmt.Fprintf(b, "        buffer.Write%s(value.%s);\n", inlined(m), propertyName(d, m))
		default:
			fmt.Fprintf(b, "        _slot%s.Serialize(ref buffer, ref state, value.%s);\n", name(m), propertyName(d, m))
		}
	}
	fmt.Fprintf(b, `        state.Exit();
    }

    /// <inheritdoc/>
    public void Deserialize(ref TReadBuffer buffer, ref DeserializeState state, ref %s? value)
    {
        if (buffer.TryReadNil())
        {
            value = null;
            return;
        }
        state.Enter();
        var count = buffer.ReadArrayHeader(ref state);
`, d.Name)
	// A composite key is computed from its parts, so its slot is skipped.
	read := slices.DeleteFunc(slots, func(m *check.Member) bool { return m.Kind != check.MemberField })
	for _, m := range read {
		start := "default"
		if lossy(m) {
			start = defaultOf(m)
		}
		fmt.Fprintf(b, "        %s v%s = %s;\n", wire(m), name(m), start)
	}
	b.WriteString("        for (var i = 0; i < count; i++)\n        {\n            switch (i)\n            {\n")
	for _, m := range read {
		fmt.Fprintf(b, "                case %d:\n", m.Tag-1)
		if in := inlined(m); in != "" {
			fmt.Fprintf(b, "                    v%s = buffer.Read%s();\n", name(m), in)
		} else {
			fmt.Fprintf(b, "                    _slot%[1]s.Deserialize(ref buffer, ref state, ref v%[1]s);\n", name(m))
		}
		b.WriteString("                    break;\n")
	}
	fmt.Fprintf(b, "                default:\n                    buffer.Skip();\n                    break;\n            }\n        }\n        state.Exit();\n        value = new %s\n        {\n", d.Name)
	for _, m := range read {
		bang := ""
		if nullMeansDefault(m) {
			bang = "!"
		}
		fmt.Fprintf(b, "            %s = v%s%s,\n", propertyName(d, m), name(m), bang)
	}
	b.WriteString("        };\n    }\n}\n")
}
