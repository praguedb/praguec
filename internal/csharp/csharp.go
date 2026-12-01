// Package csharp is protop's C# backend: a checked schema becomes C# source
// text.
//
// The package is named for the annotation prefix rather than for what it does.
// Section 3 says the legal prefix set is exactly the backends praguec has, so
// `[cs: X]` and this package are one fact spelled twice; naming the package
// `emit` or `gen` would let the two drift, and adding a `go:` prefix means
// adding a package next to this one rather than a word to a list.
//
// What this package does not decide is where the text goes. A file name, a
// directory, a header comment and a `.g.cs` suffix are all
// praguedb/praguec#25, and #25 is human-in-the-loop because
// the downstream generator silently skips any file that ends `.g.cs` or carries
// `auto-generated` in its first 500 bytes. So Emit returns text keyed by the
// declaration it came from, and nothing here writes a file or names one.
//
// The frontend's conventions are inherited whole. The model is read and never
// mutated, a backend runs only on a schema whose bag has no errors, and
// annotation contents are copied and never inspected.
package csharp

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/praguedb/praguec/internal/check"
	"github.com/praguedb/praguec/internal/doc"
	"github.com/praguedb/praguec/internal/syntax"
)

// Unit is one declaration's emission: the C# text, and enough about where it
// came from to let a driver decide what to call it.
//
// Namespace and TypeName are carried separately rather than left for a caller
// to re-derive from the model, because the two of them are what a file name is
// built out of and #25 is the ticket that gets to build it.
type Unit struct {
	Decl *check.Decl
	// Client is set, and Decl nil, on a client's registration class.
	Client    *check.Client
	Namespace string
	TypeName  string
	Source    string
}

// Emit turns a checked schema into one Unit per declaration, in the schema's
// own order -- file order, then source order within a file.
//
// Every declaration emits. `reserved` does not appear here because it retires
// tags rather than declaring a member and the model does not carry it at all,
// which is the mapping table's "emits nothing" row arriving as an absence
// rather than as a branch.
func Emit(s *check.Schema) []Unit {
	var units []Unit
	for _, f := range s.Files {
		for _, d := range f.Decls {
			if d.Kind == check.DeclExtern {
				continue // written by hand
			}
			units = append(units, Unit{
				Decl:      d,
				Namespace: f.Namespace,
				TypeName:  d.Name,
				Source:    EmitDecl(d),
			})
		}
		for _, cl := range f.Clients {
			if len(cl.Consumes) == 0 {
				continue // it only produces, and producing emits nothing yet
			}
			units = append(units, Unit{
				Client:    cl,
				Namespace: f.Namespace,
				TypeName:  ClientClass(cl),
				Source:    EmitClient(cl),
			})
		}
	}
	return units
}

// EmitDecl renders one declaration as a complete C# compilation unit: the
// nullable context, usings, file-scoped namespace, and the type.
//
// `#nullable enable` first, because the schema already says which members can
// be null -- `string` against `string?` -- and the directive is what makes the
// compiler hold a consumer to it, whatever the consuming project's own
// setting. Under it a non-optional reference member is initialised to its
// default (see initializer), so nothing is CS8618, and nil on the wire decodes
// to the same default. It is a directive, not the conventional generated-code
// header. That header was kept out because Prague.Feed.Cache's generator once
// skipped any file whose opening text said "auto-generated" (#44); since
// Prague 0.11.0 (nanov/prague.net#136) it skips only its own output, so the
// header would be harmless there, but nothing needs it: Prague.Tools marks
// its output directory `generated_code = true` for dotnet format and the
// analyzers instead.
func EmitDecl(d *check.Decl) string {
	var b strings.Builder
	b.WriteString("#nullable enable\n\n")
	us := usings(d)
	for _, u := range us {
		b.WriteString("using ")
		b.WriteString(u)
		b.WriteString(";\n")
	}
	if len(us) > 0 {
		b.WriteString("\n")
	}
	b.WriteString("namespace ")
	b.WriteString(d.File.Namespace)
	b.WriteString(";\n\n")
	switch d.Kind {
	case check.DeclEnum:
		writeEnum(&b, d)
	case check.DeclUnion:
		writeUnion(&b, d)
	default:
		writeType(&b, d)
	}
	return b.String()
}

// messagePackNamespace is the one namespace praguec knows the name of. Every
// non-enum declaration carries `[MessagePackObject]` and every wire member
// carries `[Key(N)]`, so the using follows from the emission rather than from
// anything the schema says.
const messagePackNamespace = "MessagePack"

// pragueNamespace is where Prague's attributes live -- DataCacheKey,
// DataCacheIndex and DataCacheIndexType, DataCacheHeader,
// DataCacheFromTimestamp. praguec writes those itself, rather than copying them
// from a `[cs: ...]`, so it knows when a file needs the using, and a consumer
// needs no project-wide <Using> to compile what it generates.
const pragueNamespace = "Prague.Core"

// usesPragueAttributes reports whether the declaration's emission writes one
// of Prague's attributes: the key, the topic, an index, a foreign key or an
// enrichment.
func usesPragueAttributes(d *check.Decl) bool {
	if d.Key != nil && !d.EmbeddedOnly || d.Topic != "" || d.Cached {
		return true
	}
	for _, m := range d.Members {
		if m.Index != check.IndexNone || m.Header != nil || m.FromTimestamp || len(m.Relations) > 0 || m.Interned() == check.InternOff {
			return true
		}
	}
	return false
}

// Prefix is the annotation prefix this backend reads. An annotation for
// another backend -- `[go: json:"x"]` -- is that backend's and is not copied.
const Prefix = "cs"

// usings is `using MessagePack;` plus the namespace of every declaration this
// one names, minus its own, sorted ordinally as the corpus sorts them.
//
// It is deliberately derived from types alone. praguec never inspects an
// annotation's contents (section 3), so the namespace `[cs: DataCache(...)]`
// needs is not a thing this function could know: an annotation that needs a
// using is written fully qualified, or the using is in the hand-written half.
// That is a real limit of the passthrough rule and not an oversight -- the
// corpus's own `using Prague.Feed.Cache.Core;` is unreachable from here.
//
// An enum names no types and carries no MessagePack attribute, so it emits no
// usings at all.
func usings(d *check.Decl) []string {
	if d.Kind == check.DeclEnum {
		return nil
	}
	if d.Kind == check.DeclUnion {
		out := []string{messagePackNamespace, "MessagePack.Formatters", "System.Buffers"}
		if ns := d.Discriminant.File.Namespace; ns != d.File.Namespace {
			out = append(out, ns)
		}
		for _, a := range d.Arms {
			if a.Type != nil {
				for _, ns := range typeNamespaces(*a.Type) {
					if ns != d.File.Namespace && !slices.Contains(out, ns) {
						out = append(out, ns)
					}
				}
			}
		}
		slices.Sort(out)
		return out
	}
	seen := map[string]bool{d.File.Namespace: true}
	out := []string{messagePackNamespace}
	if d.File.Namespace == messagePackNamespace {
		out = nil
	}
	seen[messagePackNamespace] = true
	if usesPragueAttributes(d) && !seen[pragueNamespace] {
		seen[pragueNamespace] = true
		out = append(out, pragueNamespace)
	}
	for _, m := range d.Members {
		for _, ns := range typeNamespaces(emittedType(d, m)) {
			if seen[ns] {
				continue
			}
			seen[ns] = true
			out = append(out, ns)
		}
	}
	slices.Sort(out)
	return out
}

// typeNamespaces is every namespace a type reference reaches, which for a
// collection is its arguments' and for a declared type is the file that
// declares it.
func typeNamespaces(t check.Type) []string {
	switch t.Kind {
	case check.TypeDecl:
		if t.Decl == nil || t.Decl.File == nil || t.Decl.Spellings["cs"] != "" {
			return nil // an extern's own spelling is a full name
		}
		return []string{t.Decl.File.Namespace}
	case check.TypeCollection:
		var out []string
		for _, a := range t.Args {
			out = append(out, typeNamespaces(a)...)
		}
		return out
	}
	return nil
}

// modifiers is section 4's emission column, and the row that reads strangest is
// the right one: a protop `record` emits a C# *class*. #20 measured that a
// computed member at key 0 breaks deserializing-constructor matching on both
// MessagePack paths, so praguec never emits a C# `record`. The two keywords
// collide in spelling and mean opposite things. The one immutable shape is
// `[readonly]` on a struct: its constructor is over its fields alone, so no
// computed member is in it.
//
// Every class and struct is `partial`, so a hand-written half can add to it,
// and records are `sealed` as tables are. The corpus's records and structs
// (`StaticDataRef`, `BaseProviderObject`, `Venue`, `BOVenue`) are neither;
// the consumers mirroring frozen packages asked for both, and the corpus
// harness lists it as a normalisation.
//
// A view emits whatever its source emits, which is a correction to #45's
// mapping table rather than a reading of it. The ticket says a view emits "as
// table" and cites `Slim*.cs`; two of those three files agree and
// `corpus/prague/payloads/SlimQuote.cs:7` does not -- it is `public class
// SlimQuote`, and it is the one Slim type whose source is a `record` rather than
// a `table`. Section 4 already has a view *inherit its source's identity*, and
// the shape follows the identity: a view of a table is cached and has the
// hand-written partial half that `partial` exists for, and a view of a record
// is embedded in whatever holds it and has neither. Under that rule the corpus
// is 3 for 3 instead of 2 for 3. See the report on #45.
func modifiers(d *check.Decl) string {
	k := d.Kind
	if k == check.DeclView {
		if d.Of == nil {
			// A view whose source did not resolve never reaches a backend:
			// PRAGUEC0205 is an error and bag.HasErrors stops emission. Written
			// so the function is total rather than to describe a real case.
			return "public sealed partial class"
		}
		k = d.Of.Kind
	}
	switch k {
	case check.DeclStruct:
		if d.Readonly || (d.Kind == check.DeclView && d.Of.Readonly) {
			return "public readonly partial struct"
		}
		return "public partial struct"
	case check.DeclRecord:
		return "public sealed partial class"
	case check.DeclTable:
		return "public sealed partial class"
	}
	return "public class"
}

// writeDoc writes a `///` block above what follows, in C#'s XML doc format:
// as written when the schema wrote XML, wrapped in <summary> when it wrote
// plain text.
func writeDoc(b *strings.Builder, indent, text string) {
	for _, l := range doc.CSharp(text) {
		b.WriteString(indent)
		b.WriteString("///")
		if l != "" {
			b.WriteString(" ")
			b.WriteString(l)
		}
		b.WriteString("\n")
	}
}

// isCache reports whether d is a Prague cache: a keyed table or view, or one a
// client consumes. A table the run only embeds is a plain record.
func isCache(d *check.Decl) bool {
	return d.Cached || d.Key != nil && !d.EmbeddedOnly && (d.Kind == check.DeclTable || d.Kind == check.DeclView)
}

// readOnly reports whether d is a cache no service writes to, which Prague's
// [PragueReadOnly] marks so its generator writes no Add or Remove methods: a
// view a client consumes, which is only ever selected from its table, or a
// table a client of the run consumes and none produces. Only the consumer
// fills it. A type no client lists is not marked, whatever it writes itself.
func readOnly(d *check.Decl) bool {
	return d.Cached && (d.Kind == check.DeclView || !d.Produced)
}

func writeType(b *strings.Builder, d *check.Decl) {
	writeDoc(b, "", d.Doc)
	b.WriteString("[MessagePackObject]\n")
	if d.Topic != "" {
		// protop's `[topic]`, on the table and inherited by every view. The
		// name holds no quote or backslash, so it is a C# literal as written.
		fmt.Fprintf(b, "[DataCacheTopic(%q)]\n", d.Topic)
	}
	if isCache(d) && !hasDataCache(d) {
		// Every keyed table and view is a cache, and Prague's generator
		// writes it one for a [DataCache] type. A schema's own
		// [cs: DataCache(...)], a cache class name, is written instead.
		b.WriteString("[DataCache]\n")
	}
	if readOnly(d) {
		b.WriteString("[PragueReadOnly]\n")
	}
	writeAnnotations(b, "", d.Annotations)
	b.WriteString(modifiers(d))
	b.WriteString(" ")
	b.WriteString(d.Name)
	if emitsStruct(d) {
		fmt.Fprintf(b, " : global::System.IEquatable<%s>", d.Name)
	}
	b.WriteString("\n{\n")
	consts := writeConsts(b, d)
	for i, m := range d.Members {
		if i > 0 || consts {
			b.WriteString("\n")
		}
		writeMember(b, d, m)
	}
	if emitsStruct(d) {
		if readonlyStruct(d) {
			writeConstructor(b, d)
		}
		writeEquality(b, d)
	}
	b.WriteString("}\n")
}

// writeConsts names the strings a hand-written half would otherwise repeat:
// the table's topic, `TopicName`, and each header a member is read from,
// `<Member>Header`, each renamed where the schema says `const:`. It reports
// whether it wrote any.
func writeConsts(b *strings.Builder, d *check.Decl) bool {
	wrote := false
	if d.Topic != "" {
		writeConst(b, d.TopicDoc, fmt.Sprintf("<summary>The Kafka topic %s rows arrive on.</summary>", see(d.Name)),
			fmt.Sprintf("public const string %s = %q;", or(d.TopicConst, "TopicName"), d.Topic))
		wrote = true
	}
	for _, m := range d.Members {
		if m.Header == nil {
			continue
		}
		name := keepName(keepOf(d, m), m.Name)
		header := m.Header.Name
		if header == "" {
			header = name
		}
		if wrote {
			b.WriteString("\n")
		}
		writeConst(b, m.Header.Doc, fmt.Sprintf("<summary>The Kafka header %s is read from.</summary>", see(name)),
			fmt.Sprintf("public const string %s = %q;", or(m.Header.Const, name+"Header"), header))
		wrote = true
	}
	return wrote
}

// or is s, or def where s is empty.
func or(s, def string) string {
	if s != "" {
		return s
	}
	return def
}

// writeConst writes a generated constant under the schema's doc for it, or
// under def when the schema gives none. An empty doc is no doc: CS1591 is
// held off for the one line, as it is for [names]' class.
func writeConst(b *strings.Builder, doc *string, def, decl string) {
	switch {
	case doc == nil:
		writeDoc(b, "    ", def)
	case *doc == "":
		fmt.Fprintf(b, "#pragma warning disable CS1591\n    %s\n#pragma warning restore CS1591\n", decl)
		return
	case strings.Contains(*doc, "<summary"):
		writeDoc(b, "    ", *doc)
	default:
		writeDoc(b, "    ", "<summary>"+*doc+"</summary>")
	}
	b.WriteString("    " + decl + "\n")
}

// see is a cref that also carries its name as text, so a doc read with its
// tags stripped -- a reflection dump, a plain-text viewer -- still says what
// it names.
func see(name string) string { return `<see cref="` + name + `">` + name + `</see>` }

// readonlyStruct is a `[readonly]` struct, or a view of one.
func readonlyStruct(d *check.Decl) bool {
	if d.Kind == check.DeclView && d.Of != nil {
		d = d.Of
	}
	return d.Kind == check.DeclStruct && d.Readonly
}

// fields are the members a struct's value is: its wire fields, in tag order
// as written, without the computed ones.
func fields(d *check.Decl) []*check.Member {
	var out []*check.Member
	for _, m := range d.Members {
		if m.Kind == check.MemberField {
			out = append(out, m)
		}
	}
	return out
}

// writeConstructor is a readonly struct's way in: one parameter per field,
// in tag order, which MessagePack's [SerializationConstructor] matches to the
// keys by name.
func writeConstructor(b *strings.Builder, d *check.Decl) {
	fs := fields(d)
	fmt.Fprintf(b, "\n    /// <summary>Creates a %s from its fields.</summary>\n    [SerializationConstructor]\n    [global::System.Text.Json.Serialization.JsonConstructor]\n    public %s(", see(d.Name), d.Name)
	for i, m := range fs {
		if i > 0 {
			b.WriteString(", ")
		}
		fmt.Fprintf(b, "%s %s", fieldType(m), parameterName(keepName(keepOf(d, m), m.Name)))
	}
	b.WriteString(")\n    {\n")
	for _, m := range fs {
		name := keepName(keepOf(d, m), m.Name)
		fmt.Fprintf(b, "        %s = %s;\n", name, parameterName(name))
	}
	b.WriteString("    }\n")
}

// writeEquality gives a struct value equality over its fields. Without it a
// struct compares through ValueType.Equals, which reflects -- slow for a
// cache key, and a struct is a value whichever way it is used.
func writeEquality(b *strings.Builder, d *check.Decl) {
	fs := fields(d)
	n := d.Name
	b.WriteString("\n    /// <inheritdoc/>\n    public bool Equals(" + n + " other) => ")
	if len(fs) == 0 {
		b.WriteString("true")
	}
	for i, m := range fs {
		if i > 0 {
			b.WriteString("\n        && ")
		}
		name := keepName(keepOf(d, m), m.Name)
		if plainEquals(m.Type) {
			fmt.Fprintf(b, "%s == other.%s", name, name)
		} else {
			fmt.Fprintf(b, "global::System.Collections.Generic.EqualityComparer<%s>.Default.Equals(%s, other.%s)", fieldType(m), name, name)
		}
	}
	b.WriteString(";\n")
	fmt.Fprintf(b, "\n    /// <inheritdoc/>\n    public override bool Equals(object? obj) => obj is %s other && Equals(other);\n", n)
	b.WriteString("\n    /// <inheritdoc/>\n    public override int GetHashCode()")
	switch {
	case len(fs) == 0:
		b.WriteString(" => 0;\n")
	case len(fs) <= 8:
		b.WriteString(" => global::System.HashCode.Combine(")
		for i, m := range fs {
			if i > 0 {
				b.WriteString(", ")
			}
			b.WriteString(keepName(keepOf(d, m), m.Name))
		}
		b.WriteString(");\n")
	default:
		b.WriteString("\n    {\n        var hash = new global::System.HashCode();\n")
		for _, m := range fs {
			fmt.Fprintf(b, "        hash.Add(%s);\n", keepName(keepOf(d, m), m.Name))
		}
		b.WriteString("        return hash.ToHashCode();\n    }\n")
	}
	fmt.Fprintf(b, "\n    /// <summary>Compares two %s values by value: whether they are equal.</summary>\n    public static bool operator ==(%s left, %s right) => left.Equals(right);\n", see(n), n, n)
	fmt.Fprintf(b, "\n    /// <summary>Compares two %s values by value: whether they differ.</summary>\n    public static bool operator !=(%s left, %s right) => !left.Equals(right);\n", see(n), n, n)
}

// plainEquals is a type whose C# == is value equality: the integers, bool,
// string, decimal, Guid, the date types and enums. A double's == says NaN is
// not itself, and a reference type's compares references, so those go
// through EqualityComparer.
func plainEquals(t check.Type) bool {
	switch t.Kind {
	case check.TypeScalar:
		switch t.Name {
		case "double", "bytes", "raw":
			return false
		}
		return true
	case check.TypeDecl:
		return t.Decl != nil && t.Decl.Kind == check.DeclEnum
	}
	return false
}

// parameterName is a constructor parameter for a property: camelCase,
// escaped where that is a C# keyword.
func parameterName(property string) string {
	if property == "" {
		return property
	}
	p := strings.ToLower(property[:1]) + property[1:]
	if csKeywords[p] {
		return "@" + p
	}
	return p
}

var csKeywords = map[string]bool{
	"abstract": true, "as": true, "base": true, "bool": true, "break": true, "byte": true, "case": true, "catch": true,
	"char": true, "checked": true, "class": true, "const": true, "continue": true, "decimal": true, "default": true,
	"delegate": true, "do": true, "double": true, "else": true, "enum": true, "event": true, "explicit": true,
	"extern": true, "false": true, "finally": true, "fixed": true, "float": true, "for": true, "foreach": true,
	"goto": true, "if": true, "implicit": true, "in": true, "int": true, "interface": true, "internal": true, "is": true,
	"lock": true, "long": true, "namespace": true, "new": true, "null": true, "object": true, "operator": true,
	"out": true, "override": true, "params": true, "private": true, "protected": true, "public": true,
	"readonly": true, "ref": true, "return": true, "sbyte": true, "sealed": true, "short": true, "sizeof": true,
	"stackalloc": true, "static": true, "string": true, "struct": true, "switch": true, "this": true, "throw": true,
	"true": true, "try": true, "typeof": true, "uint": true, "ulong": true, "unchecked": true, "unsafe": true,
	"ushort": true, "using": true, "virtual": true, "void": true, "volatile": true, "while": true,
}

// fieldType is the C# type a field is declared with: its type, or, under
// `[array]` here or on the member a view selects, the list as an array.
func fieldType(m *check.Member) string {
	if !arrayOf(m) {
		return TypeName(m.Type)
	}
	name := TypeName(check.Type{Kind: m.Type.Args[0].Kind, Name: m.Type.Args[0].Name, Decl: m.Type.Args[0].Decl, Args: m.Type.Args[0].Args, Optional: m.Type.Args[0].Optional}) + "[]"
	if m.Type.Optional {
		name += "?"
	}
	return name
}

func arrayOf(m *check.Member) bool {
	for ; m != nil; m = m.From {
		if m.Array {
			return true
		}
	}
	return false
}

// defaultOf is the C# spelling of the `[default(...)]` on m or on the member
// a view selects, "" for none.
func defaultOf(m *check.Member) string {
	for ; m != nil; m = m.From {
		if m.Default == "" {
			continue
		}
		t := m.Type
		switch {
		case m.DefaultArm != nil:
			e := t.Decl
			keep := check.KeepCase(e.Annotations) || check.KeepCase(m.DefaultArm.Annotations)
			return "global::" + e.File.Namespace + "." + e.Name + "." + keepName(keep, m.DefaultArm.Name)
		case t.Kind == check.TypeScalar && t.Name == "decimal":
			return m.Default + "m"
		case t.Kind == check.TypeScalar && t.Name == "double" && !strings.ContainsAny(m.Default, ".eE"):
			return m.Default + ".0"
		}
		return m.Default
	}
	return ""
}

// writeEnum emits the obvious thing, and nothing in the corpus checks it.
// `corpus/prague/SOURCE.md` lists the enum declarations among the types
// deliberately not copied, so there are zero enum declarations corpus-wide and
// this row has no oracle at all -- neither the shape below nor the trailing
// comma is held against anything. Whether an enum is open or closed on the wire
// is #23 and is untouched here: protop's arms carry numbers, and a number is
// what is written.
// backingType is an enum backing as C# spells it after `enum X :`. "" is the
// default, int, which is C#'s own default too -- so the emission omits it,
// the same way it omits nothing else it does not mean.
func backingType(backing string) string {
	if backing == "" {
		return "int"
	}
	if t, ok := csScalars[backing]; ok {
		return t
	}
	return backing
}

// keepName is the name an emission spells under [keep_case]: verbatim when
// keep is on, Pascal's default when not.
func keepName(keep bool, name string) string {
	if keep {
		return name
	}
	return pascal(name)
}

// keepOf is a member's keep flag: its own [keep_case], or the declaration's.
func keepOf(d *check.Decl, m *check.Member) bool {
	if m == nil {
		return check.KeepCase(d.Annotations)
	}
	return check.KeepCase(d.Annotations) || check.KeepCase(m.Annotations)
}

func writeEnum(b *strings.Builder, d *check.Decl) {
	writeDoc(b, "", d.Doc)
	writeAnnotations(b, "", d.Annotations)
	b.WriteString("public enum ")
	b.WriteString(d.Name)
	// The backing spells the corpus's real widths -- `enum Currency : ushort`
	// emits `public enum Currency : ushort` -- so the shared enum's consumers
	// see the width the C# contracts actually carry. An enum written before
	// widening names none, and an enum with none emits none: C#'s own default
	// is int, which is protop's default backing too.
	if backing := backingType(d.Backing); backing != "int" {
		b.WriteString(" : ")
		b.WriteString(backing)
	}
	b.WriteString("\n{\n")
	keep := check.KeepCase(d.Annotations)
	for _, m := range d.EnumMembers {
		writeDoc(b, "    ", m.Doc)
		writeAnnotations(b, "    ", m.Annotations)
		b.WriteString("    ")
		b.WriteString(keepName(keep, m.Name))
		b.WriteString(" = ")
		b.WriteString(strconv.FormatUint(m.Number, 10))
		b.WriteString(",\n")
	}
	b.WriteString("}\n")
	if d.Names != "" {
		writeNames(b, d)
	}
}

// writeNames emits an enum's `[names("Class")]`: a static partial class of
// that name beside the enum, holding its lookup tables over every arm not
// `[unlisted]` -- the arms in the order the schema declares them, an arm's
// name, and a name's arm.
// An arm's name is its C# identifier, so `[keep_case]` names an arm as
// written. No reflection, no Enum.GetName, no allocation: a switch the
// compiler checks and a span switch over the literals.
//
// The members are private, under fixed names, and the class is partial: the
// public surface -- what the members are called and who sees them -- is the
// consumer's hand-written half, which wraps them. That keeps an existing
// package's API exactly as it was.
func writeNames(b *strings.Builder, d *check.Decl) {
	keep := check.KeepCase(d.Annotations)
	var arms []*check.EnumMember
	for _, m := range d.EnumMembers {
		if !m.Unlisted {
			arms = append(arms, m)
		}
	}
	arm := func(m *check.EnumMember) string { return d.Name + "." + keepName(keep, m.Name) }
	name := func(m *check.EnumMember) string {
		return strconv.Quote(strings.TrimPrefix(keepName(keep, m.Name), "@"))
	}

	// No summary: C# concatenates the summaries of a partial class's parts,
	// so the doc is the hand-written half's to give. CS1591 is held off for
	// the declaration here, in case that half gives none.
	fmt.Fprintf(b, "\n#pragma warning disable CS1591\npublic static partial class %s\n#pragma warning restore CS1591\n{\n", d.Names)
	// Read by the hand-written half; CS0414 would flag a private field
	// nothing in this file reads.
	b.WriteString("#pragma warning disable CS0414\n")
	fmt.Fprintf(b, "    private static readonly %s[] _all =\n    [\n", d.Name)
	for _, m := range arms {
		fmt.Fprintf(b, "        %s,\n", arm(m))
	}
	b.WriteString("    ];\n#pragma warning restore CS0414\n\n")

	fmt.Fprintf(b, "    private static string? ArmName(%s value) => value switch\n    {\n", d.Name)
	for _, m := range arms {
		fmt.Fprintf(b, "        %s => %s,\n", arm(m), name(m))
	}
	b.WriteString("        _ => null,\n    };\n\n")

	fmt.Fprintf(b, "    private static bool TryParseArm(global::System.ReadOnlySpan<char> name, out %s value)\n    {\n", d.Name)
	b.WriteString("        switch (name)\n        {\n")
	for _, m := range arms {
		fmt.Fprintf(b, "            case %s:\n                value = %s;\n                return true;\n", name(m), arm(m))
	}
	b.WriteString("        }\n        value = default;\n        return false;\n    }\n}\n")
}

// writeUnion emits a union as a class carrying the arm and one property per
// payload, and the formatter that writes it as [arm, payload]. An arm the
// schema gives no payload type round-trips through Raw, as written, so a
// reader passes on what a newer writer put there.
func writeUnion(b *strings.Builder, d *check.Decl) {
	disc := d.Discriminant.Name
	armName := func(n string) string { return keepName(check.KeepCase(d.Discriminant.Annotations), n) }
	writeDoc(b, "", d.Doc)
	writeAnnotations(b, "", d.Annotations)
	fmt.Fprintf(b, "[MessagePackFormatter(typeof(%sFormatter))]\npublic sealed partial class %s\n{\n", d.Name, d.Name)
	fmt.Fprintf(b, "    public %s Kind { get; set; }\n", disc)
	for _, a := range d.Arms {
		if a.Type != nil {
			b.WriteString("\n")
			writeDoc(b, "    ", a.Doc)
			// Only the arm the kind names holds a payload, so a reference-typed
			// arm is nullable: the others are null.
			t := typeName(*a.Type)
			if isReference(*a.Type) && !a.Type.Optional {
				t += "?"
			}
			fmt.Fprintf(b, "    public %s %s { get; set; }\n", t, armName(a.Name))
		}
	}
	b.WriteString("\n    /// <summary>The payload of an arm this schema gives no type, as written.</summary>\n")
	b.WriteString("    public ReadOnlyMemory<byte> Raw { get; set; }\n}\n\n")

	fmt.Fprintf(b, "public sealed class %sFormatter : IMessagePackFormatter<%s?>\n{\n", d.Name, d.Name)
	fmt.Fprintf(b, "    public void Serialize(ref MessagePackWriter writer, %s? value, MessagePackSerializerOptions options)\n    {\n", d.Name)
	b.WriteString("        if (value is null)\n        {\n            writer.WriteNil();\n            return;\n        }\n")
	b.WriteString("        writer.WriteArrayHeader(2);\n")
	b.WriteString("        MessagePackSerializer.Serialize(ref writer, value.Kind, options);\n")
	b.WriteString("        switch (value.Kind)\n        {\n")
	for _, a := range d.Arms {
		fmt.Fprintf(b, "            case %s.%s:\n", disc, armName(a.Name))
		switch {
		case a.Type == nil:
			b.WriteString("                writer.WriteNil();\n")
		case a.Type.Name == "raw":
			fmt.Fprintf(b, "                writer.WriteRaw(value.%s.Span);\n", armName(a.Name))
		default:
			fmt.Fprintf(b, "                MessagePackSerializer.Serialize(ref writer, value.%s, options);\n", armName(a.Name))
		}
		b.WriteString("                break;\n")
	}
	b.WriteString("            default:\n                if (value.Raw.IsEmpty)\n                    writer.WriteNil();\n                else\n                    writer.WriteRaw(value.Raw.Span);\n                break;\n        }\n    }\n\n")

	fmt.Fprintf(b, "    public %s? Deserialize(ref MessagePackReader reader, MessagePackSerializerOptions options)\n    {\n", d.Name)
	b.WriteString("        if (reader.TryReadNil())\n            return null;\n")
	b.WriteString("        var count = reader.ReadArrayHeader();\n        if (count < 2)\n")
	fmt.Fprintf(b, "            throw new MessagePackSerializationException(\"%s is [arm, payload]; this array has \" + count + \" elements.\");\n", d.Name)
	fmt.Fprintf(b, "        var value = new %s { Kind = MessagePackSerializer.Deserialize<%s>(ref reader, options) };\n", d.Name, disc)
	b.WriteString("        switch (value.Kind)\n        {\n")
	for _, a := range d.Arms {
		fmt.Fprintf(b, "            case %s.%s:\n", disc, armName(a.Name))
		switch {
		case a.Type == nil:
			b.WriteString("                reader.Skip();\n")
		case a.Type.Name == "raw":
			fmt.Fprintf(b, "                value.%s = reader.ReadRaw().ToArray();\n", armName(a.Name))
		default:
			fmt.Fprintf(b, "                value.%s = MessagePackSerializer.Deserialize<%s>(ref reader, options);\n", armName(a.Name), typeName(*a.Type))
		}
		b.WriteString("                break;\n")
	}
	b.WriteString("            default:\n                value.Raw = reader.ReadRaw().ToArray();\n                break;\n        }\n")
	b.WriteString("        for (var i = 2; i < count; i++)\n            reader.Skip();\n        return value;\n    }\n}\n")
}

// dataCacheKeyAttribute marks the member that carries the declaration's
// identity. It is the one attribute praguec writes that belongs to
// `Prague.Feed.Cache.Core` rather than to MessagePack, and it is written
// because the corpus writes it on every key it has and protop's `key` keyword
// is the only thing that could produce it: 11 sites over the 14 payload types,
// the other three -- Venue, BOVenue and SlimQuote -- having no key at all. Which
// version of that package protop targets is #21 and is open; nothing here pins
// one.
const dataCacheKeyAttribute = "[DataCacheKey]\n"

func writeMember(b *strings.Builder, d *check.Decl, m *check.Member) {
	writeDoc(b, "    ", m.Doc)
	switch m.Kind {
	case check.MemberAlias:
		writeAlias(b, d, m)
	case check.MemberCompositeKey:
		writeCompositeKey(b, d, m)
	default:
		writeField(b, d, m)
	}
}

// writeField is the ordinary case and carries the milestone's central
// arithmetic: a MessagePack key is the tag minus one, so tag 1 is key 0. 339
// corpus sites agree and none disagree.
//
// A view member emits its source's tag, because a view never has one of its
// own. A view member that selects an alias carries no tag and arrives at
// writeAlias instead.
func writeField(b *strings.Builder, d *check.Decl, m *check.Member) {
	writeKey(b, m)
	if d.Key == m && !d.EmbeddedOnly {
		b.WriteString("    ")
		b.WriteString(dataCacheKeyAttribute)
	}
	keep := keepOf(d, m)
	writeEnrichment(b, m, keep)
	writeIndex(b, m)
	writeRelations(b, m)
	writeAnnotations(b, "    ", m.Annotations)
	if m.Interned() == check.InternOff {
		// Prague interns every string it reads; this one opts out. Prague's
		// generator implements the partial property with its plain
		// formatter, so the declaration has no initializer.
		b.WriteString("    [DataCacheStringIntern(false)]\n")
		b.WriteString("    public partial ")
		b.WriteString(fieldType(m))
		b.WriteString(" ")
		b.WriteString(keepName(keep, m.Name))
		b.WriteString(" { get; set; }\n")
		return
	}
	b.WriteString("    public ")
	b.WriteString(fieldType(m))
	b.WriteString(" ")
	b.WriteString(keepName(keep, m.Name))
	if readonlyStruct(d) {
		b.WriteString(" { get; }")
	} else {
		b.WriteString(" { get; set; }")
	}
	if init := defaultOf(m); init != "" {
		b.WriteString(" = ")
		b.WriteString(init)
		b.WriteString(";")
	} else if init := initializer(d, m.Type); init != "" {
		b.WriteString(" = ")
		b.WriteString(init)
		b.WriteString(";")
	}
	b.WriteString("\n")
}

// initializer is the default a non-optional reference member starts at under
// `#nullable enable`: the value nil decodes to, which is what a producer
// writes for an empty one -- "" for a string, empty for a list or bytes, a
// fresh instance for a record, table or union. "" where none is needed: an
// optional member is null, a value type has its own default.
//
// A struct gets none. C# rejects an initialiser on a struct that declares no
// constructor (CS8983), and does not ask for one: a struct's members are not
// CS8618, because its default constructor cannot be made to set them.
func initializer(d *check.Decl, t check.Type) string {
	if t.Optional || emitsStruct(d) {
		return ""
	}
	switch {
	case t.Kind == check.TypeCollection:
		return "[]"
	case t.Kind == check.TypeScalar && t.Name == "string":
		return `""`
	case t.Kind == check.TypeScalar && t.Name == "bytes":
		return "[]"
	case t.Kind == check.TypeDecl && isClass(t.Decl):
		return "new()"
	}
	return ""
}

// isReference reports whether a type is a C# reference type, which is what
// `?` means something on under `#nullable enable`.
func isReference(t check.Type) bool {
	switch t.Kind {
	case check.TypeCollection:
		return true
	case check.TypeScalar:
		return t.Name == "string" || t.Name == "bytes"
	case check.TypeDecl:
		return isClass(t.Decl)
	}
	return false
}

// isClass reports whether a declaration emits a C# class: everything but an
// enum and a struct, with a view taking its source's shape.
func isClass(d *check.Decl) bool {
	if d == nil {
		return false
	}
	return d.Kind != check.DeclEnum && !emitsStruct(d)
}

// emitsStruct reports whether a declaration emits a C# struct: a struct, or a
// view of one.
func emitsStruct(d *check.Decl) bool {
	if d.Kind == check.DeclView && d.Of != nil {
		d = d.Of
	}
	return d.Kind == check.DeclStruct || d.Kind == check.DeclExtern && d.ExternStruct
}

// writeRelations emits each relation a client joins as Prague's foreign key,
// the direct form on the member that holds the target's key, naming the cache
// the client joins it to. A relation no client joins emits nothing: Prague
// registers a cache's whole foreign-key component, and a target no consumer
// feeds would be an empty cache. It is written `global::`, because the target
// is in some namespace this file may not import and its short name may be
// taken. Cardinality is the checker's, derived from the key.
func writeRelations(b *strings.Builder, m *check.Member) {
	for _, r := range m.Relations {
		t := r.Join
		if t == nil {
			continue
		}
		join := "ManyToOne"
		if r.Cardinality == check.OneToOne {
			join = "OneToOne"
		}
		name := t.Name
		if t.File != nil && t.File.Namespace != "" {
			name = t.File.Namespace + "." + name
		}
		fmt.Fprintf(b, "    [DataCacheForeignKey<global::%s>(DataCacheJoinType.%s)]\n", name, join)
	}
}

// writeIndex emits `[index]` as Prague's attribute. Unqualified, as
// [DataCacheKey] is: the consumer's project brings Prague.Core into scope.
func writeIndex(b *strings.Builder, m *check.Member) {
	switch m.Index {
	case check.IndexMany:
		// A ManyToOne foreign key brings its own symmetric index, and an
		// explicit one beside it warns (CACHE042); the checker has said so
		// (PRAGUEC0338).
		if slices.ContainsFunc(m.Relations, func(r *check.Relation) bool { return r.Cardinality == check.ManyToOne }) {
			return
		}
		b.WriteString("    [DataCacheIndex]\n")
	case check.IndexUnique:
		b.WriteString("    [DataCacheIndex(DataCacheIndexType.Unique)]\n")
	case check.IndexRange:
		b.WriteString("    [DataCacheIndex(DataCacheIndexType.Range)]\n")
	}
}

// writeCompositeKey emits `key key = 1 (event_id, ticket_type_id);` as the
// get-only ValueTuple the corpus writes. #20 measured what that costs: the
// member serializes on every message and is Skip()ped on the way back, so four
// of its eight bytes are never read. It is emitted anyway because the corpus's
// wire format already says so, and because writing the tag is what makes the
// duplication visible and the collision checkable.
//
// The tuple's element names are the parts' own names. In a view they are the
// *source's* part names, since a view member selecting a composite key carries
// the source's parts: a view that renamed one of the parts would emit a body
// naming a member it does not have. No corpus view does that -- SlimTicketType
// renames `id` to `ticket_type_id`, which is the name the source's own alias
// already gives it -- and the language does not currently say whether it may.
func writeCompositeKey(b *strings.Builder, d *check.Decl, m *check.Member) {
	writeKey(b, m)
	if d.Key == m && !d.EmbeddedOnly {
		b.WriteString("    ")
		b.WriteString(dataCacheKeyAttribute)
	}
	writeAnnotations(b, "    ", m.Annotations)
	if len(m.Parts) == 1 {
		// C# has no one-element tuple literal: `(ushort Number)` is a
		// parenthesised type, CS8124. ValueTuple<T> is the one-element tuple,
		// and MessagePack writes it as the same one-element array.
		p := m.Parts[0]
		fmt.Fprintf(b, "    public ValueTuple<%s> %s => new(%s);\n",
			TypeName(p.Type), keepName(keepOf(d, m), m.Name), keepName(keepOf(d, p), p.Name))
		return
	}
	b.WriteString("    public (")
	for i, p := range m.Parts {
		if i > 0 {
			b.WriteString(", ")
		}
		b.WriteString(TypeName(p.Type))
		b.WriteString(" ")
		b.WriteString(keepName(keepOf(d, p), p.Name))
	}
	b.WriteString(") ")
	b.WriteString(keepName(keepOf(d, m), m.Name))
	b.WriteString(" => (")
	for i, p := range m.Parts {
		if i > 0 {
			b.WriteString(", ")
		}
		b.WriteString(keepName(keepOf(d, p), p.Name))
	}
	b.WriteString(");\n")
}

// writeAlias emits `alias ticket_type_id = id;` as a get and set passthrough with
// no wire slot. `[IgnoreMember]` is not decoration: #20 measured that `[Key(N)]`
// is not optional on a member MessagePack can see -- MsgPack004 is a hard error
// -- so the only way to say "no slot" is to say it explicitly.
func writeAlias(b *strings.Builder, d *check.Decl, m *check.Member) {
	b.WriteString("    [IgnoreMember]\n")
	writeAnnotations(b, "    ", m.Annotations)
	b.WriteString("    public ")
	b.WriteString(TypeName(emittedType(d, m)))
	b.WriteString(" ")
	b.WriteString(keepName(keepOf(d, m), m.Name))
	b.WriteString("\n    {\n")
	target := keepName(keepOf(d, aliasTarget(d, m)), aliasTargetName(d, m))
	b.WriteString("        get => ")
	b.WriteString(target)
	b.WriteString(";\n        set => ")
	b.WriteString(target)
	b.WriteString(" = value;\n    }\n")
}

// aliasTarget is the member the passthrough reads and writes, resolved against
// the declaration that is doing the emitting rather than against the one the
// alias was written in.
//
// Outside a view those are the same declaration and the member simply *is*
// m.Aliased, so the one lookup serves both. Inside a view the alias is a copy
// whose Aliased still points at the *source's* member
// (internal/check/check.go, expandViewMember), and the view may hold that
// member under another name, at another type, or both -- the body has to name
// it as the view holds it, and declare it at the type the view holds it at, or
// it names a member the emitted file does not declare and does not compile.
//
// Nil is #66 and is unresolved: a view may select an alias and not select the
// alias's target at all, and there is then no member here to find. Whether
// that should be a diagnostic, an implicit selection or something else is a
// design decision this lookup is not entitled to make, so the callers below
// deliberately fall back to the source's name and the source's type -- what
// praguec emitted before this lookup existed -- and leave it to #66 to rule.
// The fallback is not an answer and is not pinned as one.
func aliasTarget(d *check.Decl, m *check.Member) *check.Member {
	if m.Aliased == nil {
		return nil
	}
	for _, c := range d.Members {
		if c == m.Aliased || c.From == m.Aliased {
			return c
		}
	}
	return nil
}

// aliasTargetName is the name the passthrough reads and writes, and the empty
// string when the alias resolves to nothing at all -- which is an alias whose
// target the checker never resolved, a state no schema reaches a backend in.
func aliasTargetName(d *check.Decl, m *check.Member) string {
	if t := aliasTarget(d, m); t != nil {
		return t.Name
	}
	if m.Aliased == nil {
		return ""
	}
	return m.Aliased.Name // #66, unresolved: see aliasTarget.
}

// emittedType is the type a member's emission declares. It is the member's own
// for every kind but an alias, whose declared type has to be the declared type
// of the member it passes through to -- a property cannot return one type and
// assign another. usings reads it for the same reason writeAlias does: the
// namespaces a declaration imports are the namespaces its emitted text names.
func emittedType(d *check.Decl, m *check.Member) check.Type {
	if m.Kind != check.MemberAlias {
		return m.Type
	}
	if t := aliasTarget(d, m); t != nil {
		return t.Type
	}
	return m.Type // #66, unresolved: see aliasTarget.
}

func writeKey(b *strings.Builder, m *check.Member) {
	if !m.HasTag() {
		// A member Prague fills from the message and MessagePack never sees.
		b.WriteString("    [IgnoreMember]\n")
		return
	}
	b.WriteString("    [Key(")
	b.WriteString(strconv.FormatUint(m.Tag-1, 10))
	b.WriteString(")]\n")
	if m.IsBin() {
		// MessagePack-CSharp's own: a Guid as bin 16 of its in-memory layout,
		// which on every platform .NET runs on is Guid.ToByteArray's order.
		b.WriteString("    [MessagePackFormatter(typeof(global::MessagePack.Formatters.NativeGuidFormatter))]\n")
	}
}

// writeEnrichment emits protop's `[header]` and `[from_timestamp]` as Prague's
// attributes. DataCacheHeader without an argument reads the header named as the
// property is, so the name is written only when it differs -- which it does
// for `[header("x")]`, and for a view member that renamed what it selects.
func writeEnrichment(b *strings.Builder, m *check.Member, keep bool) {
	spelled := keepName(keep, m.Name)
	switch {
	case m.Header != nil && m.Header.Name == spelled:
		b.WriteString("    [DataCacheHeader]\n")
	case m.Header != nil:
		fmt.Fprintf(b, "    [DataCacheHeader(%q)]\n", m.Header.Name)
	case m.FromTimestamp:
		b.WriteString("    [DataCacheFromTimestamp]\n")
	}
}

// writeAnnotations copies each annotation's contents out between brackets, in
// source order, neither sorted nor deduplicated.
//
// The whole of section 3's passthrough rule is the absence of anything else in
// this function. praguec does not parse the text, does not know what attribute
// it names, and has no opinion about whether it compiles -- the check that
// matters happens when the generated code does. protop's own annotations carry
// no prefix and are read by the checker, so they reach the backend as resolved
// relations and emit nothing here: `[references(Show)]` is a fact about
// the schema and not a C# attribute. Another backend's annotations are skipped
// the same way.
func writeAnnotations(b *strings.Builder, indent string, anns []*syntax.Annotation) {
	for _, a := range anns {
		if a.Prefix == nil || a.Prefix.Text != Prefix {
			continue
		}
		b.WriteString(indent)
		b.WriteString("[")
		b.WriteString(a.Text)
		b.WriteString("]\n")
	}
}
