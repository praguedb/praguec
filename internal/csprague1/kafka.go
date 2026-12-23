package csprague1

import (
	"fmt"
	"strings"

	"github.com/praguedb/praguec/internal/check"
)

func writeMetadata(b *strings.Builder) {
	fmt.Fprintf(b, `
    private %[1]sPersistenceInfo __pragueMetadata__;

    /// <summary>Where the row came from: its message's timestamp, offset and partition.</summary>
    [IgnoreMember]
    [global::System.Text.Json.Serialization.JsonIgnore]
    public %[1]sPersistenceInfo __PragueMetadata__ => __pragueMetadata__;

    void %[1]sIPragueMetadataSettable.SetPragueMetadata(long timestamp, long offset)
        => __pragueMetadata__ = new %[1]sPersistenceInfo(timestamp, offset);

    void %[1]sIPragueMetadataSettable.SetPragueMetadata(long timestamp, long offset, int partition)
        => __pragueMetadata__ = new %[1]sPersistenceInfo(timestamp, offset, partition);
`, coreNS)
}

// writeEnricher writes IEnrichable<T>: the enricher that fills a consumed row
// from its message's headers and timestamp, and the two Derich that write the
// headers back. The enricher is nested in the row because it writes the row's
// private fields.
func writeEnricher(b *strings.Builder, d *check.Decl) {
	var headers, stamps []*check.Member
	for _, m := range d.Members {
		switch {
		case m.Header != nil:
			headers = append(headers, m)
		case m.FromTimestamp:
			stamps = append(stamps, m)
		}
	}
	instance := noOpEnricher + "<" + d.Name + ">.Instance"
	if len(headers)+len(stamps) > 0 {
		instance = "RowEnricher.Instance"
	}
	fmt.Fprintf(b, "\n    /// <summary>Fills a consumed row from its message's headers and timestamp.</summary>\n    public static %s<%s> GetEnricher() => %s;\n", enricherType, d.Name, instance)
	for _, sink := range []string{kafkaNS + "Headers headers", "ref " + kafkaNS + "KafkaHeaders headers"} {
		fmt.Fprintf(b, "\n    /// <summary>Adds the members read from headers to <paramref name=\"headers\"/>.</summary>\n    public static void Derich(%s entity, %s)\n    {\n", d.Name, sink)
		for _, m := range headers {
			writeDerich(b, d, m)
		}
		b.WriteString("    }\n")
	}
	if len(headers)+len(stamps) == 0 {
		return
	}
	fmt.Fprintf(b, `
    private sealed class RowEnricher : %[1]s<%[2]s>
    {
        public static readonly RowEnricher Instance = new();

        public override void Enrich(%[2]s entity, in %[3]sRawHeaders headers, %[3]sTimestamp timestamp)
        {
`, enricherType, d.Name, kafkaNS)
	if len(headers) > 0 {
		b.WriteString("            foreach (var (name, value) in headers)\n            {\n")
		for i, m := range headers {
			word := "else if"
			if i == 0 {
				word = "if"
			}
			fmt.Fprintf(b, "                %s (global::System.Text.Ascii.Equals(name, %qu8))\n                {\n", word, headerName(d, m))
			writeEnrich(b, d, m)
			b.WriteString("                }\n")
		}
		b.WriteString("            }\n")
	}
	for _, m := range stamps {
		value := "timestamp.UnixTimestampMs"
		if m.Type.Name == "timestamp" {
			value = "timestamp.UtcDateTime"
		}
		fmt.Fprintf(b, "            entity.%s = %s;\n", backingField(propertyName(d, m)), value)
	}
	b.WriteString("        }\n    }\n")
}

func headerName(d *check.Decl, m *check.Member) string { return or(m.Header.Name, propertyName(d, m)) }

// writeEnrich reads one header into its member, in the forms Prague.Codegen
// reads: an int or long as its raw bytes or as MessagePack, a string as UTF-8,
// a uuid as 16 bytes, anything else as MessagePack.
func writeEnrich(b *strings.Builder, d *check.Decl, m *check.Member) {
	const in = "                    "
	field := "entity." + backingField(propertyName(d, m))
	bare := m.Type
	bare.Optional = false
	try := func(word, call string) {
		fmt.Fprintf(b, "%s%s (%s%s)\n%s    %s = ", in, word, headersSerDe, call, in, field)
	}
	switch {
	case isString(m.Type):
		fmt.Fprintf(b, "%s%s = %sDeserializeString(value);\n", in, field, headersSerDe)
	case bare.Name == "int32" && bare.Kind == check.TypeScalar:
		try("if", "TryDeserializeInt(value, out var raw)")
		b.WriteString("raw;\n")
		try("else if", "TryDeserializeMessagePackExact<int>(value, out var packed)")
		b.WriteString("packed;\n")
	case bare.Name == "int64" && bare.Kind == check.TypeScalar:
		try("if", "TryDeserializeLong(value, out var raw)")
		b.WriteString("raw;\n")
		try("else if", "TryDeserializeMessagePackExact<long>(value, out var packed)")
		b.WriteString("packed;\n")
	case bare.Name == "uuid" && bare.Kind == check.TypeScalar:
		try("if", "TryDeserializeGuid(value, out var guid)")
		b.WriteString("guid;\n")
	default:
		try("if", "TryDeserializeMessagePack<"+fieldType(m)+">(value, out var packed)")
		b.WriteString("packed;\n")
	}
}

func writeDerich(b *strings.Builder, d *check.Decl, m *check.Member) {
	value := "entity." + propertyName(d, m)
	serialize := "SerializeMessagePack"
	switch {
	case isString(m.Type):
		serialize = "SerializeString"
	case m.Type.Kind == check.TypeScalar && m.Type.Name == "uuid":
		serialize = "SerializeGuid"
	}
	indent := "        "
	if m.Type.Optional {
		fmt.Fprintf(b, "%sif (%s is { } %s)\n", indent, value, "v"+propertyName(d, m))
		value = "v" + propertyName(d, m)
		indent += "    "
	}
	fmt.Fprintf(b, "%sheaders.Add(%q, %s%s(%s));\n", indent, headerName(d, m), headersSerDe, serialize, value)
}
