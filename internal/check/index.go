package check

import (
	"strings"

	"github.com/praguedb/praguec/internal/diag"
	"github.com/praguedb/praguec/internal/syntax"
)

// resolveIndexes reads protop's `[unique]` and `[index]`, which split one
// lookup between its two owners.
//
// `[unique]` is a fact about the data: no two rows hold the same value. The
// producer writes the data, so the fact goes on the table or record, once, and
// every view inherits it. `[index]` is how one consumer reads the table, so it
// goes on that consumer's view. A bare `[index]` is unique exactly when its
// source member is, and many otherwise; a view may ask for range, or for many
// over a unique member, but never for unique on its own, because a consumer
// cannot promise what the producer does not.
//
// Run after views expand, and sources before views, so a view member's From
// already carries its Unique.
func (c *checker) resolveIndexes(w *fileWork, views bool) {
	for _, dw := range w.decls {
		d := dw.decl
		if (d.Kind == DeclView) != views {
			continue
		}
		for _, a := range d.Annotations {
			switch annotationWord(a) {
			case syntax.IndexAnnotation:
				w.sink.Raise(diag.IndexOutsideView, a.Span,
					"`%s` belongs on a member of a view; on a declaration it names nothing to look up",
					syntax.IndexAnnotation)
			case syntax.UniqueAnnotation:
				w.sink.Raise(diag.UniqueOutsideSource, a.Span,
					"`%s` belongs on a field, which it says no two rows share; on a declaration it names no field",
					syntax.UniqueAnnotation)
			}
		}
		for _, m := range d.Members {
			if m.From != nil {
				m.Unique = m.From.Unique
			}
			for _, a := range m.Annotations {
				switch annotationWord(a) {
				case syntax.UniqueAnnotation:
					c.uniqueMember(w, d, m, a)
				case syntax.IndexAnnotation:
					c.indexMember(w, d, m, a)
					c.indexOnForeignKey(w, m, a)
				}
			}
			if c.uniqueForeignKey(m) && m.Index != IndexMany {
				for _, r := range m.Relations {
					r.Cardinality = OneToOne
				}
			}
		}
	}
}

// indexOnForeignKey reports an [index] on a member whose ManyToOne foreign
// key already has one: Prague builds a symmetric Many index for every such
// key, the reverse lookup a join walks. A Many index there is redundant and
// is not emitted; any other kind cannot coexist with the key (Prague's
// CACHE041), and is refused here rather than in the consumer's build.
func (c *checker) indexOnForeignKey(w *fileWork, m *Member, a *syntax.Annotation) {
	if m.Index == IndexNone || !manyToOneKey(m) {
		return
	}
	if c.uniqueForeignKey(m) {
		// A bare index is the one the key has, and many chooses the other.
		if m.Index == IndexRange {
			w.sink.Raise(diag.IndexConflictsWithForeignKey, a.Span,
				"%s is a foreign key, whose index Prague builds; a range index cannot sit beside it. Drop the index, or make it many",
				m.Name)
		}
		return
	}
	if m.Index == IndexMany {
		w.sink.Raise(diag.IndexOnForeignKey, a.Span,
			"`%s` is redundant on %s: its foreign key is ManyToOne, and Prague builds that key's index itself; nothing is emitted for it",
			syntax.IndexAnnotation, m.Name)
		return
	}
	w.sink.Raise(diag.IndexConflictsWithForeignKey, a.Span,
		"%s has a ManyToOne foreign key, whose index Prague builds as a symmetric Many index; a %s index cannot sit beside it (Prague's CACHE041). Drop the index, or make it many",
		m.Name, indexKindName(m.Index))
}

// uniqueForeignKey is whether m is a foreign key that no two rows share by the
// producer's word.
func (c *checker) uniqueForeignKey(m *Member) bool {
	return c.options.UniqueForeignKeys && m.Unique && len(m.Relations) > 0
}

// manyToOneKey is whether m holds a ManyToOne foreign key.
func manyToOneKey(m *Member) bool {
	for _, r := range m.Relations {
		if r.Cardinality == ManyToOne {
			return true
		}
	}
	return false
}

func indexKindName(k IndexKind) string {
	switch k {
	case IndexUnique:
		return "unique"
	case IndexRange:
		return "range"
	}
	return "many"
}

func (c *checker) uniqueMember(w *fileWork, d *Decl, m *Member, a *syntax.Annotation) {
	switch {
	case d.Kind == DeclView:
		w.sink.Raise(diag.UniqueOutsideSource, a.Span,
			"`%s` is on a member of the view `%s`; uniqueness is the producer's fact, so it goes on the field in %s, and this view inherits it",
			syntax.UniqueAnnotation, d.Name, viewSourceName(d))
	case d.Kind != DeclTable && d.Kind != DeclRecord:
		w.sink.Raise(diag.UniqueOutsideSource, a.Span,
			"`%s` is on a member of the %s `%s`; only a table's or a record's rows are looked up",
			syntax.UniqueAnnotation, d.Kind, d.Name)
	case m.Kind != MemberField:
		w.sink.Raise(diag.UniqueOutsideSource, a.Span,
			"`%s` is on the %s `%s`; put it on a field", syntax.UniqueAnnotation, m.Kind, m.Name)
	case strings.TrimSpace(a.Text) != syntax.UniqueAnnotation:
		w.sink.Raise(diag.MalformedIndex, a.Span, "`%s` takes no arguments", syntax.UniqueAnnotation)
	case m.Type.Kind == TypeCollection:
		if c.options.Baseline {
			return
		}
		w.sink.Raise(diag.IndexTypeUnsupported, a.Span,
			"`%s` is a list, and `[%s]` is about one value per row; nothing would hold its elements to it",
			m.Name, syntax.UniqueAnnotation)
	default:
		m.Unique = true
	}
}

func (c *checker) indexMember(w *fileWork, d *Decl, m *Member, a *syntax.Annotation) {
	if d.Kind != DeclView {
		w.sink.Raise(diag.IndexOutsideView, a.Span,
			"`%s` is on a member of the %s `%s`; an index is a consumer's, so it goes on that member in the consumer's view (a fact about the data, such as `[%s]`, stays here)",
			syntax.IndexAnnotation, d.Kind, d.Name, syntax.UniqueAnnotation)
		return
	}
	arg, ok := annotationArg(a, syntax.IndexAnnotation)
	kind := IndexMany
	switch {
	case !ok:
		w.sink.Raise(diag.MalformedIndex, a.Span,
			"`%s` takes no argument, `many` or `range`, as in `[%s(range)]`", syntax.IndexAnnotation, syntax.IndexAnnotation)
		return
	case arg == "unique":
		w.sink.Raise(diag.MalformedIndex, a.Span,
			"a view cannot ask for a unique index; write `[%s]` and mark the field `[%s]` in %s, which is where uniqueness is promised",
			syntax.IndexAnnotation, syntax.UniqueAnnotation, viewSourceName(d))
		return
	case arg == "" && m.Unique:
		kind = IndexUnique
	case arg != "":
		k, known := indexKinds[arg]
		if !known {
			w.sink.Raise(diag.MalformedIndex, a.Span,
				"`%s(%s)` is not a kind; a view writes `%s`, `%s(many)` or `%s(range)`",
				syntax.IndexAnnotation, arg, syntax.IndexAnnotation, syntax.IndexAnnotation, syntax.IndexAnnotation)
			return
		}
		kind = k
	}
	if m.Kind != MemberField {
		w.sink.Raise(diag.IndexOutsideView, a.Span,
			"`%s` is on the %s `%s`; index a field", syntax.IndexAnnotation, m.Kind, m.Name)
		return
	}
	if kind == IndexRange && !ordered(m.Type) {
		w.sink.Raise(diag.IndexTypeUnsupported, a.Span,
			"`%s` is `%s`, which has no order to range over", m.Name, typeText(m.Type))
		return
	}
	if m.Index != IndexNone {
		w.sink.Raise(diag.DuplicateIndex, a.Span, "`%s` is already indexed; a member is looked up one way", m.Name)
		return
	}
	m.Index = kind
}

// ordered reports whether a range index can sort by t: a number, a string, a
// time, or an enum.
func ordered(t Type) bool {
	switch t.Kind {
	case TypeScalar:
		switch t.Name {
		case "bool", "bytes", "raw", "uuid":
			return false
		}
		return true
	case TypeDecl:
		return t.Decl != nil && t.Decl.Kind == DeclEnum
	}
	return false
}

// annotationWord is an unprefixed annotation's leading word, and empty for a
// backend's.
func annotationWord(a *syntax.Annotation) string {
	if a.Prefix != nil {
		return ""
	}
	word, _ := splitWord(strings.TrimSpace(a.Text))
	return word
}

// annotationArg reads `word` (arg "") or `word(arg)`.
func annotationArg(a *syntax.Annotation, word string) (string, bool) {
	rest := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(a.Text), word))
	if rest == "" {
		return "", true
	}
	if !strings.HasPrefix(rest, "(") || !strings.HasSuffix(rest, ")") {
		return "", false
	}
	arg := strings.TrimSpace(rest[1 : len(rest)-1])
	return arg, arg != ""
}

// viewSourceName is the declaration a view is of, for a message; a view whose
// source did not resolve has already been reported.
func viewSourceName(d *Decl) string {
	if d.Of == nil {
		return "its source"
	}
	return "`" + d.Of.Name + "`"
}
