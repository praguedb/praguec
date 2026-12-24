// Package csprague1 is protop's C# backend for Prague 1: a checked schema
// becomes C# that needs no source generator. Package csharp, which it
// replaces, writes [DataCache] types and leaves the rest to Prague.Codegen;
// this one writes that code itself, so its types carry no [DataCache] and
// Prague.Codegen generates nothing from them. The two share no code, so that
// csharp can be deleted.
//
// It writes immutable rows, their equality and hash, the persistence metadata
// and the Kafka enricher; a cache class per keyed row, with its indexes, WithX
// filters, joins and Kafka half; an update class per row a service can write;
// and a registration class per client.
//
// The text targets the runtime that has Prague.Primitives, and MessagePack 4.
package csprague1

import (
	"fmt"
	"slices"
	"strings"

	"github.com/praguedb/praguec/internal/check"
	"github.com/praguedb/praguec/internal/syntax"
)

// The runtime's names, from the global namespace: a generated row must not
// depend on what its namespace happens to declare.
const (
	coreNS       = "global::Prague.Core."
	enricherType = "global::Prague.Kafka.Generated.Enricher"
	noOpEnricher = "global::Prague.Kafka.Generated.NoOpEnricher"
	headersSerDe = "global::Prague.Kafka.SerDe.HeadersSerDe."
	kafkaNS      = "global::Nanov.Kafka."
	hashCode     = "global::System.HashCode"
	comparerOf   = "global::System.Collections.Generic.EqualityComparer"
)

// Unit is one declaration's emission.
type Unit struct {
	Decl *check.Decl
	// Client is set, and Decl nil, on a client's registration class.
	Client    *check.Client
	Namespace string
	TypeName  string
	Source    string
}

// Emit turns a checked schema into one Unit per declaration, in the schema's
// own order, and one more after a cached row for its cache class. An extern is
// written by hand, and a client that only produces registers no cache.
func Emit(s *check.Schema) []Unit {
	ups := updatesOf(s)
	var units []Unit
	for _, f := range s.Files {
		for _, d := range f.Decls {
			if d.Kind != check.DeclExtern {
				units = append(units, Unit{Decl: d, Namespace: f.Namespace, TypeName: d.Name, Source: emitDecl(d, ups)})
			}
			if ups[d] != "" {
				units = append(units, Unit{Decl: d, Namespace: f.Namespace, TypeName: ups[d], Source: ups.emit(d)})
			}
			if isCache(d) {
				units = append(units, Unit{Decl: d, Namespace: f.Namespace, TypeName: cacheName(d), Source: emitCache(s, d, ups)})
			}
		}
		for _, cl := range f.Clients {
			if len(cl.Consumes) > 0 {
				units = append(units, Unit{Client: cl, Namespace: f.Namespace, TypeName: clientClass(cl), Source: emitClient(cl)})
			}
		}
	}
	return units
}

func emitDecl(d *check.Decl, ups updates) string {
	var b strings.Builder
	b.WriteString("#nullable enable\n\n")
	for _, u := range usings(d) {
		b.WriteString("using " + u + ";\n")
	}
	if d.Kind != check.DeclEnum {
		b.WriteString("\n")
	}
	b.WriteString("namespace " + d.File.Namespace + ";\n\n")
	switch d.Kind {
	case check.DeclEnum:
		writeEnum(&b, d)
	case check.DeclUnion:
		writeUnion(&b, d, ups)
	default:
		writeRow(&b, d, ups)
	}
	return b.String()
}

// usings are none for an enum, and else always Prague.Core, for the
// collections and for the attributes a `[cs: ...]` may name.
func usings(d *check.Decl) []string {
	if d.Kind == check.DeclEnum {
		return nil
	}
	out := []string{"MessagePack", "Prague.Core"}
	add := func(namespaces ...string) {
		for _, ns := range namespaces {
			if !slices.Contains(out, ns) {
				out = append(out, ns)
			}
		}
	}
	if d.Kind == check.DeclUnion {
		add(d.Discriminant.File.Namespace)
		for _, a := range d.Arms {
			if a.Type != nil {
				add(typeNamespaces(*a.Type)...)
			}
		}
	}
	for _, m := range d.Members {
		add(typeNamespaces(emittedType(d, m))...)
	}
	out = slices.DeleteFunc(out, func(ns string) bool { return ns == d.File.Namespace })
	slices.Sort(out)
	return out
}

// nullMeansDefault is a member MessagePack may hand a null that the row must
// not hold: a non-optional string or class.
func nullMeansDefault(m *check.Member) bool {
	return !m.Type.Optional && isReference(m.Type)
}

func enriched(m *check.Member) bool { return m.Header != nil || m.FromTimestamp }

// writeRow writes d's class or struct.
func writeRow(b *strings.Builder, d *check.Decl, ups updates) {
	update := ups[d]
	writeDoc(b, "", d.Doc)
	b.WriteString("[MessagePackObject]\n")
	if ownFormatter(d) {
		fmt.Fprintf(b, "[MessagePackFormatter(typeof(%sFormatter<,>))]\n", d.Name)
	}
	// A schema's own [cs: DataCache(...)] would have Prague.Codegen write a
	// second cache from this type.
	writeAnnotations(b, "", slices.DeleteFunc(slices.Clone(d.Annotations), func(a *syntax.Annotation) bool {
		return isDataCache(a.Text)
	}))
	b.WriteString(modifiers(d, update != "") + " " + d.Name)
	switch {
	case emitsStruct(d):
		fmt.Fprintf(b, " : global::System.IEquatable<%s>", d.Name)
	case isCache(d):
		fmt.Fprintf(b, " :\n    %sIDataCacheItem<%s, %s>,\n    %sICacheEquatable<%s>,\n    global::Prague.Kafka.IEnrichable<%s>",
			coreNS, keyType(d), d.Name, coreNS, d.Name, d.Name)
	default:
		fmt.Fprintf(b, " : %sICacheEquatable<%s>", coreNS, d.Name)
	}
	b.WriteString("\n{\n")
	consts := writeConsts(b, d)
	for i, m := range d.Members {
		if i > 0 || consts {
			b.WriteString("\n")
		}
		writeMember(b, d, m, update != "")
	}
	if update != "" {
		ups.writeUpdatable(b, d.Name, update, storedOf(d), isCache(d))
	}
	if emitsStruct(d) {
		if readonlyStruct(d) {
			writeConstructor(b, d)
		}
		writeRowStructEquality(b, d)
	} else {
		writeCacheEquality(b, d)
	}
	if isCache(d) {
		writeMetadata(b)
		writeEnricher(b, d)
	}
	b.WriteString("}\n")
	if ownFormatter(d) {
		writeRowFormatter(b, d)
	}
}

func writeMember(b *strings.Builder, d *check.Decl, m *check.Member, updated bool) {
	switch m.Kind {
	case check.MemberAlias:
		writeDoc(b, "    ", m.Doc)
		writeAlias(b, d, m)
	case check.MemberCompositeKey:
		writeDoc(b, "    ", m.Doc)
		writeCompositeKey(b, d, m)
	default:
		writeField(b, d, m, updated)
	}
}

// writeUnique says a cached row's member is `[unique]`. Prague.Codegen reads it
// when it registers the member's derived index, whose type must be the one
// the cache's property has: an enum has no unique index, because it is not an
// IEquatable<T>.
func writeUnique(b *strings.Builder, d *check.Decl, m *check.Member) {
	if isCache(d) && isUnique(m) && !isEnum(emittedType(d, m)) {
		fmt.Fprintf(b, "    [%sDataCacheUnique]\n", coreNS)
	}
}

func writeField(b *strings.Builder, d *check.Decl, m *check.Member, updated bool) {
	name, typ := propertyName(d, m), fieldType(m)
	start := defaultOf(m)
	if start == "" {
		start = initializer(d, m.Type)
	}
	// The enricher runs after the row is built, where an init accessor cannot
	// be called, so an enriched member has a field of its own too. An update
	// writes every field of its row.
	field := !emitsStruct(d) && (updated || nullMeansDefault(m) || enriched(m))
	access := "private"
	if updated {
		access = "private protected"
	}
	// A row is not built for a member until something reads one that was never
	// set: the message's own row would replace it at once. Rows do not change,
	// so one empty row serves them all.
	empty := isRow(m.Type) && nullMeansDefault(m) && !emitsStruct(d)
	if empty {
		fmt.Fprintf(b, "    private static readonly %s s_empty%s = new();\n\n    %s %s? %s;\n\n", typ, bare(name), access, typ, backingField(name))
	} else if field {
		fmt.Fprintf(b, "    %s %s %s", access, typ, backingField(name))
		if start != "" {
			b.WriteString(" = " + start)
		}
		b.WriteString(";\n\n")
	}
	writeDoc(b, "    ", m.Doc)
	writeKey(b, m)
	writeUnique(b, d, m)
	if m.OptsOutOfInterning() {
		b.WriteString("    [MessagePackFormatter(typeof(global::Prague.Kafka.SerDe.PragueStringFormatter<,>))]\n")
	}
	writeAnnotations(b, "    ", m.Annotations)
	fmt.Fprintf(b, "    public %s %s", typ, name)
	switch {
	case empty:
		fmt.Fprintf(b, " { get => %s ?? s_empty%s; init => %s = value; }\n", backingField(name), bare(name), backingField(name))
	case field && nullMeansDefault(m):
		fmt.Fprintf(b, " { get => %s; init => %s = value ?? %s; }\n", backingField(name), backingField(name), start)
	case field:
		fmt.Fprintf(b, " { get => %s; init => %s = value; }\n", backingField(name), backingField(name))
	case readonlyStruct(d):
		b.WriteString(" { get; }\n")
	case emitsStruct(d):
		b.WriteString(" { get; set; }\n") // a getter returns a copy
	case start != "":
		b.WriteString(" { get; init; } = " + start + ";\n")
	default:
		b.WriteString(" { get; init; }\n")
	}
}

// initializer is what a non-optional string or class starts at, "" for every
// other type. A struct's members get none: C# rejects one without a declared
// constructor (CS8983).
func initializer(d *check.Decl, t check.Type) string {
	switch {
	case t.Optional || emitsStruct(d) || !isReference(t):
		return ""
	case isString(t):
		return `""`
	}
	return "new()"
}

// writeKey writes a member's slot: a MessagePack key is the tag minus one, and
// a member with no tag has none, which MessagePack wants said (MsgPack004).
func writeKey(b *strings.Builder, m *check.Member) {
	if !m.HasTag() {
		b.WriteString("    [IgnoreMember]\n")
		return
	}
	fmt.Fprintf(b, "    [Key(%d)]\n", m.Tag-1)
	if m.IsBin() {
		// A Guid as its 16 little-endian bytes, Guid.ToByteArray's order.
		b.WriteString("    [MessagePackFormatter(typeof(global::MessagePack.Formatters.DotNetOptimizedGuidFormatter<,>))]\n")
	}
}

func writeAlias(b *strings.Builder, d *check.Decl, m *check.Member) {
	target := aliasTarget(d, m)
	if aliased := m.Aliased; aliased != nil && aliased.Kind == check.MemberCompositeKey {
		b.WriteString("    [IgnoreMember]\n")
		writeAnnotations(b, "    ", m.Annotations)
		fmt.Fprintf(b, "    public %s %s => this.%s;\n", tupleType(aliased), propertyName(d, m), aliasTo(d, m))
		return
	}
	typ := typeName(emittedType(d, m))
	if target != nil {
		typ = fieldType(target)
	}
	to := aliasTo(d, m)
	set := "init"
	if emitsStruct(d) {
		set = "set"
	}
	b.WriteString("    [IgnoreMember]\n")
	writeUnique(b, d, m)
	writeAnnotations(b, "    ", m.Annotations)
	fmt.Fprintf(b, "    public %s %s { get => this.%s;", typ, propertyName(d, m), to)
	if !readonlyStruct(d) {
		fmt.Fprintf(b, " %s => this.%s = value;", set, to)
	}
	b.WriteString(" }\n")
}

// writeCompositeKey writes a composite key as the tuple of its parts. It is
// written on every message and skipped on the way back, because its parts have
// slots of their own. MessagePack 4 warns of that (MsgPack007), as it does of
// a view's unread slots (MsgPack111); its generator ignores a #pragma, so only
// the consuming project can turn them off.
func writeCompositeKey(b *strings.Builder, d *check.Decl, m *check.Member) {
	writeKey(b, m)
	writeAnnotations(b, "    ", m.Annotations)
	types, names := make([]string, len(m.Parts)), make([]string, len(m.Parts))
	for i, p := range m.Parts {
		names[i] = "this." + propertyName(d, p)
		types[i] = typeName(p.Type) + " " + propertyName(d, p)
	}
	if len(m.Parts) == 1 {
		fmt.Fprintf(b, "    public global::System.ValueTuple<%s> %s => new(%s);\n", typeName(m.Parts[0].Type), propertyName(d, m), names[0])
		return
	}
	fmt.Fprintf(b, "    public (%s) %s => (%s);\n", strings.Join(types, ", "), propertyName(d, m), strings.Join(names, ", "))
}

func writeConstructor(b *strings.Builder, d *check.Decl) {
	var params, body []string
	for _, m := range fields(d) {
		name := propertyName(d, m)
		params = append(params, fieldType(m)+" "+parameterName(name))
		body = append(body, fmt.Sprintf("        this.%s = %s;\n", name, parameterName(name)))
	}
	fmt.Fprintf(b, "\n    /// <summary>Creates a %s from its fields.</summary>\n    [SerializationConstructor]\n    [global::System.Text.Json.Serialization.JsonConstructor]\n    public %s(%s)\n    {\n%s    }\n",
		see(d.Name), d.Name, strings.Join(params, ", "), strings.Join(body, ""))
}

// isDataCache reports whether an annotation's text is Prague's DataCache
// attribute, by any spelling of its name: `DataCache`, `DataCacheAttribute`,
// qualified or not. DataCacheTopic and the other DataCache* attributes are
// not it.
func isDataCache(text string) bool {
	name := attributeName(text)
	return name == "DataCache" || name == "DataCacheAttribute"
}

// attributeName is the unqualified name of the attribute an annotation's text
// writes, without its arguments, or "" for a generic one: DataCache<T> is a
// cache for a type praguec does not emit.
func attributeName(text string) string {
	name := strings.TrimSpace(text)
	if i := strings.IndexAny(name, "(<"); i >= 0 {
		if name[i] == '<' {
			return ""
		}
		name = strings.TrimSpace(name[:i])
	}
	if i := strings.LastIndexAny(name, ".:"); i >= 0 {
		name = name[i+1:]
	}
	return name
}
