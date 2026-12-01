package check

import (
	"strconv"
	"strings"

	"github.com/praguedb/praguec/internal/diag"
	"github.com/praguedb/praguec/internal/syntax"
)

// resolveShape reads the annotations that shape a backend's type and leave
// the wire alone: `[readonly]` on a struct, `[array]` on a list member, and
// `[default(...)]` on a member.
func (c *checker) resolveShape(w *fileWork) {
	for _, dw := range w.decls {
		d := dw.decl
		if k := d.Key; k != nil && k.Type.Kind == TypeDecl && k.Type.Decl != nil && k.Type.Decl.Kind == DeclExtern {
			w.sink.Raise(diag.ExternMisused, k.Span,
				"`%s` is the hand-written `%s`, and a key is hashed and compared by every backend; praguec cannot see whether `%s` can be",
				k.Name, k.Type.Decl.Name, k.Type.Decl.Name)
		}
		for _, a := range d.Annotations {
			switch annotationWord(a) {
			case syntax.ReadonlyAnnotation:
				switch {
				case strings.TrimSpace(a.Text) != syntax.ReadonlyAnnotation:
					w.sink.Raise(diag.AnnotationNotAllowed, a.Span, "`%s` takes no arguments", syntax.ReadonlyAnnotation)
				case d.Kind != DeclStruct:
					w.sink.Raise(diag.AnnotationNotAllowed, a.Span, "`%s` goes on a struct, a value; a %s is not one", syntax.ReadonlyAnnotation, d.Kind)
				default:
					d.Readonly = true
				}
			case syntax.ArrayAnnotation, syntax.DefaultAnnotation:
				w.sink.Raise(diag.AnnotationNotAllowed, a.Span, "`%s` goes on a member, not on `%s`", annotationWord(a), d.Name)
			}
		}
		for _, m := range d.Members {
			for _, a := range m.Annotations {
				switch annotationWord(a) {
				case syntax.ReadonlyAnnotation:
					w.sink.Raise(diag.AnnotationNotAllowed, a.Span, "`%s` goes on a struct, not on the member `%s`", syntax.ReadonlyAnnotation, m.Name)
				case syntax.ArrayAnnotation:
					switch {
					case strings.TrimSpace(a.Text) != syntax.ArrayAnnotation:
						w.sink.Raise(diag.AnnotationNotAllowed, a.Span, "`%s` takes no arguments", syntax.ArrayAnnotation)
					case m.Type.Kind != TypeCollection || m.Type.Name != "list":
						w.sink.Raise(diag.AnnotationNotAllowed, a.Span, "`%s` spells a list as an array, and `%s` is not a list", syntax.ArrayAnnotation, m.Name)
					default:
						m.Array = true
					}
				case syntax.DefaultAnnotation:
					c.defaultOf(w, d, m, a)
				case syntax.BinAnnotation:
					switch {
					case strings.TrimSpace(a.Text) != syntax.BinAnnotation:
						w.sink.Raise(diag.AnnotationNotAllowed, a.Span, "`%s` takes no arguments", syntax.BinAnnotation)
					case m.Type.Kind != TypeScalar || m.Type.Name != "uuid":
						w.sink.Raise(diag.AnnotationNotAllowed, a.Span, "`%s` writes a uuid as its 16 bytes, and `%s` is `%s`", syntax.BinAnnotation, m.Name, typeText(m.Type))
					case m.Type.Optional:
						w.sink.Raise(diag.AnnotationNotAllowed, a.Span, "`%s` is on `%s`, which is optional; a `[%s]` uuid is not yet allowed to be nil", syntax.BinAnnotation, m.Name, syntax.BinAnnotation)
					default:
						m.Bin = true
					}
				case syntax.InternAnnotation:
					internOf(w, d, m, a)
				}
			}
			if m.Intern == InternOff && m.Type.Kind == TypeScalar && (m.Default != "" || d.Readonly) {
				w.sink.Raise(diag.AnnotationNotAllowed, m.Span,
					"`%s` is `[%s(false)]`, which C# writes as a partial property Prague implements; it cannot also start at a value or be a readonly struct's",
					m.Name, syntax.InternAnnotation)
			}
		}
	}
}

// IsStringOrStringList is a `string` or `list<string>`, optional or not,
// the types `[intern]` applies to.
func IsStringOrStringList(t Type) bool {
	if t.Kind == TypeCollection && t.Name == "list" && len(t.Args) == 1 {
		t = t.Args[0]
		return t.Kind == TypeScalar && t.Name == "string" && !t.Optional
	}
	return t.Kind == TypeScalar && t.Name == "string"
}

// internOf reads `[intern]` and `[intern(false)]` on a string member of a
// table, record or struct. A view member is its source's: a view and its
// table key the same cache, so they agree on the key's type.
func internOf(w *fileWork, d *Decl, m *Member, a *syntax.Annotation) {
	bad := func(format string, args ...any) { w.sink.Raise(diag.AnnotationNotAllowed, a.Span, format, args...) }
	arg := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(a.Text), syntax.InternAnnotation))
	var mode Intern
	switch strings.ReplaceAll(arg, " ", "") {
	case "", "(true)":
		mode = InternOn
	case "(false)":
		mode = InternOff
	default:
		bad("`%s` is `[%s]` or `[%s(false)]`", syntax.InternAnnotation, syntax.InternAnnotation, syntax.InternAnnotation)
		return
	}
	switch {
	case d.Kind == DeclView:
		bad("`%s` is the source's to intern; write `[%s]` on the member `%s` selects", m.Name, syntax.InternAnnotation, m.Name)
	case m.Kind != MemberField || !IsStringOrStringList(m.Type):
		bad("`%s` interns a string or a list of strings, and `%s` is `%s`", syntax.InternAnnotation, m.Name, typeText(m.Type))
	case m.Intern != InternDefault:
		bad("`%s` already says whether it is interned", m.Name)
	default:
		m.Intern = mode
	}
}

// defaultOf reads `[default(lit)]`: an integer, a number, true or false, a
// quoted string with no quote or backslash in it, or an enum arm's name.
func (c *checker) defaultOf(w *fileWork, d *Decl, m *Member, a *syntax.Annotation) {
	bad := func(format string, args ...any) { w.sink.Raise(diag.MalformedDefault, a.Span, format, args...) }
	rest := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(a.Text), syntax.DefaultAnnotation))
	if !strings.HasPrefix(rest, "(") || !strings.HasSuffix(rest, ")") || strings.TrimSpace(rest[1:len(rest)-1]) == "" {
		bad("`%s` holds the member's starting value, as in `[%s(1)]`", syntax.DefaultAnnotation, syntax.DefaultAnnotation)
		return
	}
	lit := strings.TrimSpace(rest[1 : len(rest)-1])
	src := d
	if d.Kind == DeclView && d.Of != nil {
		src = d.Of
	}
	if m.Kind != MemberField {
		bad("`%s` is computed, so it starts at nothing of its own", m.Name)
		return
	}
	if src.Kind == DeclStruct {
		bad("a struct's members start at their type's default; C# gives a struct no member initializers")
		return
	}
	if m.Default != "" {
		bad("`%s` already has a default", m.Name)
		return
	}
	t := m.Type
	ok := false
	switch {
	case t.Kind == TypeScalar && strings.HasPrefix(t.Name, "int"):
		bits, _ := strconv.Atoi(strings.TrimPrefix(t.Name, "int"))
		_, err := strconv.ParseInt(lit, 10, bits)
		ok = err == nil
	case t.Kind == TypeScalar && strings.HasPrefix(t.Name, "uint"):
		bits, _ := strconv.Atoi(strings.TrimPrefix(t.Name, "uint"))
		_, err := strconv.ParseUint(lit, 10, bits)
		ok = err == nil
	case t.Kind == TypeScalar && (t.Name == "double" || t.Name == "decimal"):
		_, err := strconv.ParseFloat(lit, 64)
		ok = err == nil && !strings.ContainsAny(lit, "xXpP_") && !strings.EqualFold(lit, "inf") && !strings.EqualFold(lit, "nan")
	case t.Kind == TypeScalar && t.Name == "bool":
		ok = lit == "true" || lit == "false"
	case t.Kind == TypeScalar && t.Name == "string":
		ok = len(lit) >= 2 && lit[0] == '"' && lit[len(lit)-1] == '"' && !strings.ContainsAny(lit[1:len(lit)-1], "\"\\\n")
	case t.Kind == TypeDecl && t.Decl != nil && t.Decl.Kind == DeclEnum:
		for _, arm := range t.Decl.EnumMembers {
			if arm.Name == lit {
				m.DefaultArm = arm
				ok = true
			}
		}
		if !ok {
			bad("`%s` has no arm `%s`", t.Decl.Name, lit)
			return
		}
	default:
		bad("a %s takes no default; a default is an integer, a number, a bool, a string or an enum arm", typeLabel(t))
		return
	}
	if !ok {
		bad("`%s` is not a value of %s", lit, typeLabel(t))
		return
	}
	m.Default = lit
}

func typeLabel(t Type) string {
	if t.Name != "" {
		return t.Name
	}
	return "type"
}
