package csharp

import (
	"fmt"
	"strings"

	"github.com/praguedb/praguec/internal/check"
)

// ClientClass is the static class a client's registration is emitted into.
func ClientClass(cl *check.Client) string { return cl.Name + "Client" }

// ClientMethod is the extension method a client emits:
// `client BrandReader` is `AddPragueBrandReaderCaches`.
func ClientMethod(cl *check.Client) string { return "AddPrague" + cl.Name + "Caches" }

// Prague.Kafka's registration entry point and the types its signature names.
// Written fully qualified, so the emission needs no using and no implicit
// usings in the consuming project.
const (
	kafkaDI       = "global::Prague.Kafka.KafkaDataCachesDependencyInjection"
	kafkaOptions  = "global::Prague.Kafka.Options.KafkaCachesOptions"
	serviceCollex = "global::Microsoft.Extensions.DependencyInjection.IServiceCollection"
)

// EmitClient renders a client as a compilation unit: a static class holding
// one extension method that registers a cache per member with Prague.Kafka.
//
// The method adds to the consumer of the cluster it is given. Prague.Kafka
// keeps one consumer per cluster and one handler per cache, so calling it
// twice, or calling two clients that share a member, registers each cache
// once on one consumer.
func EmitClient(cl *check.Client) string {
	var b strings.Builder
	b.WriteString("#nullable enable\n\n")
	b.WriteString("namespace ")
	b.WriteString(cl.File.Namespace)
	b.WriteString(";\n\n")
	if cl.Doc != "" {
		writeDoc(&b, "", cl.Doc)
	} else {
		fmt.Fprintf(&b, "/// <summary>The caches client <c>%s</c> reads, registered with Prague.Kafka.</summary>\n", cl.Name)
	}
	fmt.Fprintf(&b, "public static class %s\n{\n", ClientClass(cl))
	b.WriteString("    /// <summary>\n")
	fmt.Fprintf(&b, "    /// Loads %s from Kafka into Prague caches, on the consumer of <paramref name=\"cluster\"/>.\n", cacheList(cl))
	b.WriteString("    /// The first registration for a cluster creates its consumer; every later one, of this\n")
	b.WriteString("    /// client or another, adds to it, and a cache two of them list is registered once.\n")
	b.WriteString("    /// </summary>\n")
	b.WriteString("    /// <param name=\"services\">The service collection.</param>\n")
	b.WriteString("    /// <param name=\"configure\">Broker options for the cluster, applied over its configuration section.</param>\n")
	b.WriteString("    /// <param name=\"cluster\">The cluster: its configuration section, and the consumer the caches join.</param>\n")
	fmt.Fprintf(&b, "    public static %s %s(\n", serviceCollex, ClientMethod(cl))
	fmt.Fprintf(&b, "        this %s services,\n", serviceCollex)
	fmt.Fprintf(&b, "        global::System.Action<%s>? configure = null,\n", kafkaOptions)
	fmt.Fprintf(&b, "        string cluster = %s.DefaultConfigsSectionName)\n", kafkaDI)
	fmt.Fprintf(&b, "        => %s.AddKafkaCaches(services, cluster, configure ?? (static _ => { }), static b =>\n", kafkaDI)
	b.WriteString("        {\n")
	for _, d := range cl.Consumes {
		fmt.Fprintf(&b, "            b.AddCache<%s, %s, %s>();\n", cacheClass(d), keyType(d), qualified(d))
	}
	b.WriteString("        });\n")
	b.WriteString("}\n")
	return b.String()
}

// cacheList names the client's members for its doc comment.
func cacheList(cl *check.Client) string {
	names := make([]string, len(cl.Consumes))
	for i, d := range cl.Consumes {
		// The client's namespace need not be its members': a cref names the
		// member from its own namespace, or C# cannot resolve it (CS1574).
		ref := d.Name
		if d.File != nil && d.File.Namespace != "" && d.File.Namespace != cl.File.Namespace {
			ref = d.File.Namespace + "." + d.Name
		}
		names[i] = `<see cref="` + ref + `">` + d.Name + `</see>`
	}
	switch len(names) {
	case 1:
		return names[0]
	case 2:
		return names[0] + " and " + names[1]
	}
	return strings.Join(names[:len(names)-1], ", ") + " and " + names[len(names)-1]
}

// qualified is a declaration's C# name, from the global namespace.
func qualified(d *check.Decl) string {
	if cs := d.Spellings["cs"]; cs != "" {
		return cs
	}
	return "global::" + d.File.Namespace + "." + d.Name
}

// cacheClass is the class Prague's generator writes for a [DataCache] type:
// the name `[DataCache]` gives, else the type's name and `Cache`, in the
// type's own namespace.
func cacheClass(d *check.Decl) string {
	name := d.Name + "Cache"
	for _, a := range d.Annotations {
		if a.Prefix == nil || a.Prefix.Text != Prefix || !isDataCache(a.Text) {
			continue
		}
		if n := dataCacheName(a.Text); n != "" {
			name = n
		}
	}
	return "global::" + d.File.Namespace + "." + name
}

// hasDataCache reports a `[cs: DataCache...]` already written on d, which
// emission keeps as written rather than adding a second.
func hasDataCache(d *check.Decl) bool {
	for _, a := range d.Annotations {
		if a.Prefix != nil && a.Prefix.Text == Prefix && isDataCache(a.Text) {
			return true
		}
	}
	return false
}

// isDataCache reports whether an annotation's text is Prague's DataCache
// attribute, by any spelling of its name: `DataCache`, `DataCacheAttribute`,
// qualified or not. DataCacheTopic and the other DataCache* attributes are
// not it.
func isDataCache(text string) bool {
	name := strings.TrimSpace(text)
	if i := strings.IndexAny(name, "(<"); i >= 0 {
		if name[i] == '<' {
			return false // DataCache<T>, a cache for a type praguec does not emit
		}
		name = strings.TrimSpace(name[:i])
	}
	if i := strings.LastIndexAny(name, ".:"); i >= 0 {
		name = name[i+1:]
	}
	return name == "DataCache" || name == "DataCacheAttribute"
}

// dataCacheName is the cache class name a DataCache attribute's arguments
// give, or "": the first string literal, or the last name of a `nameof(...)`,
// whether positional or `CacheClassName = ...`. Prague's generator reads the
// same value, and nameof yields the last name.
func dataCacheName(text string) string {
	open := strings.IndexByte(text, '(')
	if open < 0 {
		return ""
	}
	args := text[open+1:]
	quote, nameof := strings.IndexByte(args, '"'), strings.Index(args, "nameof(")
	if quote >= 0 && (nameof < 0 || quote < nameof) {
		if end := strings.IndexByte(args[quote+1:], '"'); end >= 0 {
			return args[quote+1 : quote+1+end]
		}
	}
	if i := nameof; i >= 0 {
		inner := args[i+len("nameof("):]
		if end := strings.IndexByte(inner, ')'); end >= 0 {
			inner = strings.TrimSpace(inner[:end])
			if j := strings.LastIndexAny(inner, ".:"); j >= 0 {
				inner = inner[j+1:]
			}
			return inner
		}
	}
	return ""
}

// keyType is the C# type of d's identity, as Prague's cache takes it: the
// key member's type, or the tuple a composite key is.
func keyType(d *check.Decl) string {
	m := d.Key
	if m.Kind != check.MemberCompositeKey {
		return qualifiedType(m.Type)
	}
	parts := m.Parts
	if len(parts) == 1 {
		return "global::System.ValueTuple<" + qualifiedType(parts[0].Type) + ">"
	}
	types := make([]string, len(parts))
	for i, p := range parts {
		types[i] = qualifiedType(p.Type)
	}
	return "(" + strings.Join(types, ", ") + ")"
}

// qualifiedType is TypeName with every declared type from the global
// namespace, since the registration class names types from any file.
func qualifiedType(t check.Type) string {
	switch {
	case t.Kind == check.TypeDecl && t.Decl != nil:
		name := qualified(t.Decl)
		if t.Optional {
			name += "?"
		}
		return name
	case t.Kind == check.TypeCollection && t.Name == listCollection && len(t.Args) == 1:
		name := "global::System.Collections.Generic.List<" + qualifiedType(t.Args[0]) + ">"
		if t.Optional {
			name += "?"
		}
		return name
	}
	return TypeName(t)
}
