package check

import (
	"slices"

	"github.com/praguedb/praguec/internal/diag"
	"github.com/praguedb/praguec/internal/doc"
	"github.com/praguedb/praguec/internal/source"
	"github.com/praguedb/praguec/internal/syntax"
)

// resolveDocs gives every declaration, member, enum arm and union arm the doc
// comment written directly above it. A view member without one of its own
// takes its source member's, since it is the same value; a view without one
// takes nothing, since it is the consumer's own type and not its source.
//
// Run sources before views, so a view member's From already carries its Doc.
// The views pass also warns: about a doc in C#'s XML format that does not
// parse, and about one above nothing a doc can describe.
func (c *checker) resolveDocs(w *fileWork, views bool) {
	docs := w.ast.Docs
	take := func(start source.Pos) string {
		d, ok := docs[start]
		if !ok {
			return ""
		}
		if err := doc.WellFormed(d.Text); err != nil {
			w.sink.Raise(diag.MalformedDocComment, d.Span,
				"this doc comment is not well-formed XML (%v); C# would warn and drop it, Go and Rust get its text without the tags. Escape a literal `<` or `&` as `&lt;` or `&amp;`, and write a generic cref as `List{T}`", err)
		}
		w.docUsed[start] = true
		return d.Text
	}
	if w.docUsed == nil {
		w.docUsed = map[source.Pos]bool{}
	}
	for _, dw := range w.decls {
		d := dw.decl
		if (d.Kind == DeclView) != views {
			continue
		}
		d.Doc = take(d.Span.Start)
		for _, m := range d.Members {
			m.Doc = take(m.Span.Start)
			if m.Doc == "" && m.From != nil {
				if _, inherit := isInheritDoc(m.From.Doc); inherit {
					// Resolved later, from the source member's resolved doc.
					m.Doc = "<inheritdoc/>"
					if c.implicitInherit == nil {
						c.implicitInherit = map[*Member]bool{}
					}
					c.implicitInherit[m] = true
				} else {
					m.Doc = rebaseCrefs(m.From.Doc, d, c.qualifiedDecls(), func(t *Decl) *Decl { return soleView(w, t) })
				}
			}
		}
		for _, m := range d.EnumMembers {
			m.Doc = take(m.Span.Start)
		}
		for _, a := range d.Arms {
			a.Doc = take(a.Span.Start)
		}
	}
	if !views {
		for _, cl := range w.file.Clients {
			cl.Doc = take(cl.Span.Start)
		}
		return
	}
	// Every doc that documents nothing, in the order it was written: the ones
	// a blank line or a plain comment cut loose, and the ones above a token no
	// doc describes.
	type orphan struct {
		d     syntax.Doc
		loose bool
	}
	var orphans []orphan
	for _, d := range w.ast.LooseDocs {
		orphans = append(orphans, orphan{d, true})
	}
	for start, d := range docs {
		if !w.docUsed[start] {
			orphans = append(orphans, orphan{d, false})
		}
	}
	slices.SortFunc(orphans, func(a, b orphan) int { return int(a.d.Span.Start) - int(b.d.Span.Start) })
	for _, o := range orphans {
		why := "a doc goes directly above a declaration, a member, an enum arm or a union arm"
		if o.loose {
			why = "a blank line or a plain comment separates it from what follows, and a doc goes directly above what it documents"
		}
		w.sink.Raise(diag.OrphanDocComment, o.d.Span, "this doc comment documents nothing: %s", why)
	}
}
