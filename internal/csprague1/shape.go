package csprague1

import (
	"strings"

	"github.com/praguedb/praguec/internal/check"
)

// modifiers is a declaration's C# head. A protop record is a class: a C#
// record's computed members break MessagePack's constructor matching (#20). A
// view has its source's shape.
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

// isCache reports whether d is a Prague cache: a keyed table or view, or one a
// client consumes. A table the run only embeds is a plain record.
func isCache(d *check.Decl) bool {
	return d.Cached || d.Key != nil && !d.EmbeddedOnly && (d.Kind == check.DeclTable || d.Kind == check.DeclView)
}

// readonlyStruct is a `[readonly]` struct, or a view of one.
func readonlyStruct(d *check.Decl) bool {
	if d.Kind == check.DeclView && d.Of != nil {
		d = d.Of
	}
	return d.Kind == check.DeclStruct && d.Readonly
}

// emitsStruct reports whether a declaration emits a C# struct: a struct, or a
// view of one.
func emitsStruct(d *check.Decl) bool {
	if d.Kind == check.DeclView && d.Of != nil {
		d = d.Of
	}
	return d.Kind == check.DeclStruct || d.Kind == check.DeclExtern && d.ExternStruct
}

// isClass reports whether a declaration emits a C# class: everything but an
// enum and a struct, with a view taking its source's shape.
func isClass(d *check.Decl) bool {
	if d == nil {
		return false
	}
	return d.Kind != check.DeclEnum && !emitsStruct(d)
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

// aliasTarget is the member an alias passes through to, as d holds it: a view
// may have renamed or narrowed the source's. It is nil when a view selects an
// alias and not its target, which #66 is to rule on; the callers then use the
// source's name and type.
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
