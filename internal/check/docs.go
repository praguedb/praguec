package check

// resolveDocs gives every declaration, member, enum arm and union arm the `///`
// block written directly above it. A view member without one of its own takes
// its source member's, since it is the same value; a view without one takes
// nothing, since it is the consumer's own type and not its source.
//
// Run sources before views, so a view member's From already carries its Doc.
func (c *checker) resolveDocs(w *fileWork, views bool) {
	docs := w.ast.Docs
	for _, dw := range w.decls {
		d := dw.decl
		if (d.Kind == DeclView) != views {
			continue
		}
		d.Doc = docs[d.Span.Start]
		for _, m := range d.Members {
			m.Doc = docs[m.Span.Start]
			if m.Doc == "" && m.From != nil {
				m.Doc = m.From.Doc
			}
		}
		for _, m := range d.EnumMembers {
			m.Doc = docs[m.Span.Start]
		}
		for _, a := range d.Arms {
			a.Doc = docs[a.Span.Start]
		}
	}
}
