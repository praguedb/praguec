package csprague1

import (
	"fmt"
	"strings"

	"github.com/praguedb/praguec/internal/check"
	"github.com/praguedb/praguec/internal/doc"
	"github.com/praguedb/praguec/internal/syntax"
)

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
		if a.Prefix == nil || a.Prefix.Text != prefix {
			continue
		}
		b.WriteString(indent)
		b.WriteString("[")
		b.WriteString(a.Text)
		b.WriteString("]\n")
	}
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
		name := propertyName(d, m)
		header := m.Header.Name
		if header == "" {
			header = bare(name)
		}
		if wrote {
			b.WriteString("\n")
		}
		writeConst(b, m.Header.Doc, fmt.Sprintf("<summary>The Kafka header %s is read from.</summary>", see(name)),
			fmt.Sprintf("public const string %s = %q;", or(m.Header.Const, bare(name)+"Header"), header))
		wrote = true
	}
	return wrote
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

// prefix marks the annotations this backend copies: `[cs: X]` becomes `[X]`.
const prefix = "cs"
