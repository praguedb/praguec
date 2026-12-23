package csprague1

import (
	"fmt"
	"strings"

	"github.com/praguedb/praguec/internal/check"
)

// forcedWrites are MessagePack 4's full-width integer writes. A union arm's
// integer payload is written at its declared width; see unions.md.
var forcedWrites = map[string]string{
	"int8": "WriteForcedInt8", "int16": "WriteForcedInt16", "int32": "WriteForcedInt32", "int64": "WriteForcedInt64",
	"uint8": "WriteForcedUInt8", "uint16": "WriteForcedUInt16", "uint32": "WriteForcedUInt32", "uint64": "WriteForcedUInt64",
}

// armType is the payload type of an arm. Only the arm the kind names holds a
// payload, so a class or string arm is null in the others.
func armType(a *check.UnionArm) check.Type {
	t := *a.Type
	if isString(t) || t.Kind == check.TypeDecl && isClass(t.Decl) {
		t.Optional = true
	}
	return t
}

// unionValues are what a union holds: its kind, a payload per arm, and Raw.
func unionValues(d *check.Decl) []stored {
	disc := d.Discriminant.Name
	out := []stored{{name: "Kind", read: disc, typ: check.Type{Kind: check.TypeDecl, Name: disc, Decl: d.Discriminant}}}
	for _, a := range d.Arms {
		if a.Type != nil {
			t := armType(a)
			out = append(out, stored{name: keepName(check.KeepCase(d.Discriminant.Annotations), a.Name), read: typeName(t), typ: t, array: isBytes(t), doc: a.Doc})
		}
	}
	return append(out, stored{name: "Raw", read: "global::System.ReadOnlyMemory<byte>", typ: check.Type{Kind: check.TypeScalar, Name: "raw"},
		doc: "The payload of an arm this schema gives no type, as written."})
}

// writeUnion writes a class with the kind, a property per payload and Raw, which
// keeps the payload of a kind this schema does not know.
func writeUnion(b *strings.Builder, d *check.Decl, update string) {
	disc := d.Discriminant.Name
	arm := func(a *check.UnionArm) string {
		return keepName(check.KeepCase(d.Discriminant.Annotations), a.Name)
	}
	// An update writes a field of each property.
	sealed := "sealed "
	property := func(name, typ string) {
		fmt.Fprintf(b, "    public %s %s { get; init; }\n", typ, name)
	}
	if update != "" {
		sealed = ""
		property = func(name, typ string) {
			field := backingField(name)
			fmt.Fprintf(b, "    public %s %s { get => %s; init => %s = value; }\n\n    private protected %s %s;\n", typ, name, field, field, typ, field)
		}
	}

	writeDoc(b, "", d.Doc)
	writeAnnotations(b, "", d.Annotations)
	fmt.Fprintf(b, "[MessagePackFormatter(typeof(%[1]sFormatter<,>))]\npublic %[3]spartial class %[1]s : %[2]sICacheEquatable<%[1]s>\n{\n", d.Name, coreNS, sealed)
	property("Kind", disc)

	c := &comparison{deep: "forceDeep"}
	equal := []string{"Kind == other.Kind"}
	var hashes strings.Builder
	hashes.WriteString("        hash.Add(Kind);\n")
	raw := func(name string) {
		equal = append(equal, fmt.Sprintf("global::System.MemoryExtensions.SequenceEqual(%s.Span, other.%s.Span)", name, name))
		fmt.Fprintf(&hashes, "        hash.AddBytes(%s.Span);\n", name)
	}
	for _, a := range d.Arms {
		if a.Type == nil {
			continue
		}
		b.WriteString("\n")
		writeDoc(b, "    ", a.Doc)
		property(arm(a), typeName(armType(a)))
		if isRaw(a) {
			raw(arm(a))
			continue
		}
		equal = append(equal, c.equal(*a.Type, arm(a), "other."+arm(a), arm(a), true))
		hash(&hashes, *a.Type, arm(a), "        ", 0, true)
	}
	raw("Raw")
	b.WriteString("\n    /// <summary>The payload of an arm this schema gives no type, as written.</summary>\n")
	property("Raw", "global::System.ReadOnlyMemory<byte>")
	if update != "" {
		writeUpdatable(b, d.Name, update, unionValues(d), false)
	}
	writeCacheEquatable(b, d.Name, strings.Join(equal, "\n            && "), hashes.String())
	b.WriteString(c.helpers.String())
	b.WriteString("}\n\n")
	writeUnionFormatter(b, d)
}

// isRaw is an arm whose payload is kept undecoded.
func isRaw(a *check.UnionArm) bool { return a.Type != nil && a.Type.Name == "raw" }

// writeUnionFormatter writes d's MessagePack 4 formatter, which reads and
// writes [kind, payload]. The value is built in one initializer, so the properties may be
// init-only.
func writeUnionFormatter(b *strings.Builder, d *check.Decl) {
	disc := d.Discriminant.Name
	arm := func(a *check.UnionArm) string {
		return keepName(check.KeepCase(d.Discriminant.Annotations), a.Name)
	}
	fmt.Fprintf(b, "/// <summary>Writes a %s as [kind, payload].</summary>\n", see(d.Name))
	fmt.Fprintf(b, "public sealed partial class %[1]sFormatter<TWriteBuffer, TReadBuffer> : IMessagePackFormatter<TWriteBuffer, TReadBuffer, %[1]s?>\n{\n", d.Name)
	formatter := func(typ string) string { return "IMessagePackFormatter<TWriteBuffer, TReadBuffer, " + typ + ">" }
	fmt.Fprintf(b, "    private %s _kind = null!;\n", formatter(disc))
	for _, a := range d.Arms {
		if a.Type != nil && !isRaw(a) {
			fmt.Fprintf(b, "    private %s _arm%s = null!;\n", formatter(typeName(armType(a))), arm(a))
		}
	}
	b.WriteString("\n    /// <inheritdoc/>\n    public void Initialize(MessagePackFormatterResolver resolver)\n    {\n")
	fmt.Fprintf(b, "        _kind = resolver.GetFormatter<TWriteBuffer, TReadBuffer, %s>();\n", disc)
	for _, a := range d.Arms {
		if a.Type != nil && !isRaw(a) {
			fmt.Fprintf(b, "        _arm%s = resolver.GetFormatter<TWriteBuffer, TReadBuffer, %s>();\n", arm(a), typeName(armType(a)))
		}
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
        buffer.WriteArrayHeader(2);
        _kind.Serialize(ref buffer, ref state, value.Kind);
        switch (value.Kind)
        {
`, d.Name)
	// An empty Raw is no payload, and writing nothing would leave the array an
	// element short.
	writeRaw := func(name string) {
		fmt.Fprintf(b, "                if (value.%[1]s.IsEmpty)\n                    buffer.WriteNil();\n                else\n                    buffer.WriteRaw(value.%[1]s.Span);\n", name)
	}
	for _, a := range d.Arms {
		fmt.Fprintf(b, "            case %s.%s:\n", disc, arm(a))
		forced := ""
		if a.Type != nil && a.Type.Kind == check.TypeScalar {
			forced = forcedWrites[a.Type.Name]
		}
		switch {
		case a.Type == nil:
			b.WriteString("                buffer.WriteNil();\n")
		case isRaw(a):
			writeRaw(arm(a))
		case forced != "" && a.Type.Optional:
			fmt.Fprintf(b, "                if (value.%s is { } payload%s)\n                    buffer.%s(payload%s);\n                else\n                    buffer.WriteNil();\n", arm(a), arm(a), forced, arm(a))
		case forced != "":
			fmt.Fprintf(b, "                buffer.%s(value.%s);\n", forced, arm(a))
		default:
			fmt.Fprintf(b, "                _arm%s.Serialize(ref buffer, ref state, value.%s);\n", arm(a), arm(a))
		}
		b.WriteString("                break;\n")
	}
	b.WriteString("            default:\n")
	writeRaw("Raw")
	fmt.Fprintf(b, `                break;
        }
        state.Exit();
    }

    /// <inheritdoc/>
    public void Deserialize(ref TReadBuffer buffer, ref DeserializeState state, ref %[1]s? value)
    {
        if (buffer.TryReadNil())
        {
            value = null;
            return;
        }
        state.Enter();
        var count = buffer.ReadArrayHeader(ref state);
        if (count < 2)
            throw new MessagePackSerializationException("%[1]s is [kind, payload]; this array has " + count + " elements.");
        %[2]s kind = default;
        _kind.Deserialize(ref buffer, ref state, ref kind);
        switch (kind)
        {
`, d.Name, disc)
	for _, a := range d.Arms {
		fmt.Fprintf(b, "            case %s.%s:\n", disc, arm(a))
		switch {
		case a.Type == nil:
			fmt.Fprintf(b, "                buffer.Skip();\n                value = new %s { Kind = kind };\n", d.Name)
		case isRaw(a):
			fmt.Fprintf(b, "                value = new %s { Kind = kind, %s = buffer.ReadRaw().ToArray() };\n", d.Name, arm(a))
		default:
			fmt.Fprintf(b, "                %[1]s payload%[2]s = default;\n                _arm%[2]s.Deserialize(ref buffer, ref state, ref payload%[2]s);\n                value = new %[3]s { Kind = kind, %[2]s = payload%[2]s };\n", typeName(armType(a)), arm(a), d.Name)
		}
		b.WriteString("                break;\n")
	}
	fmt.Fprintf(b, `            default:
                value = new %s { Kind = kind, Raw = buffer.ReadRaw().ToArray() };
                break;
        }
        for (var i = 2; i < count; i++)
            buffer.Skip();
        state.Exit();
    }
}
`, d.Name)
}
