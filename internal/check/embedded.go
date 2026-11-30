package check

// markEmbeddedOnly finds the tables the run only ever embeds. A table is a
// record with a key, so another declaration may hold one inline; when that is
// all the run does with it, its key, topic and cache mean nothing and a
// backend emits it as a plain record. A table used as a table anywhere in the
// run -- on a topic, in a client, the target of a relation, the source of a
// view -- keeps all of it, embedded or not. It is one class, so the answer is
// per table and over the whole run.
func (c *checker) markEmbeddedOnly() {
	embedded := map[*Decl]bool{}
	used := map[*Decl]bool{}
	var holds func(t Type)
	holds = func(t Type) {
		if t.Kind == TypeDecl && t.Decl != nil && t.Decl.Kind == DeclTable {
			embedded[t.Decl] = true
		}
		for _, a := range t.Args {
			holds(a)
		}
	}
	for _, w := range c.work {
		for _, cl := range w.file.Clients {
			for _, d := range cl.Consumes {
				used[d] = true
			}
			for _, d := range cl.Produces {
				used[d] = true
			}
		}
		for _, d := range w.file.Decls {
			if d.Topic != "" || d.Cached {
				used[d] = true
			}
			if d.Of != nil {
				used[d.Of] = true
			}
			for _, a := range d.Arms {
				if a.Type != nil {
					holds(*a.Type)
				}
			}
			for _, m := range d.Members {
				if m.From == nil {
					holds(m.Type)
				}
				for _, r := range m.Relations {
					used[r.Target] = true
				}
			}
		}
	}
	for d := range embedded {
		d.EmbeddedOnly = !used[d]
	}
}
