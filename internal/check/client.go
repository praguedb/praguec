package check

import (
	"github.com/praguedb/praguec/internal/diag"
	"github.com/praguedb/praguec/internal/syntax"
)

// resolveClients resolves each `client` of the file, every member in scope the
// way a type is. A consumed member is a table, or a view of a table that
// selects its key, and becomes a cache the consumer loads from its topic; a
// cluster consumes a topic into one cache, so no two consumed members share
// one. A produced member is a table with a key.
//
// It runs after resolveTopics has given every view its table's topic.
func (c *checker) resolveClients(w *fileWork) {
	for _, ast := range w.clients {
		if ast.Name.Text == "" {
			continue // the parser reported it
		}
		cl := &Client{Name: ast.Name.Text, File: w.file, Span: ast.Span, NameSpan: ast.Name.Span}

		qualified := w.file.Namespace + "." + cl.Name
		if first, dup := c.clients[qualified]; dup {
			w.sink.Raise(diag.DuplicateClient, cl.NameSpan,
				"client `%s` is already declared at %s; both would emit the one registration `AddPrague%sCaches`",
				qualified, first.File.Source.Position(first.Span.Start), cl.Name)
			continue
		}
		if c.clients == nil {
			c.clients = map[string]*Client{}
		}
		c.clients[qualified] = cl
		w.file.Clients = append(w.file.Clients, cl)

		if len(ast.Members) == 0 {
			w.sink.Raise(diag.ClientEmpty, cl.NameSpan,
				"client `%s` lists nothing; a client names the tables and views it reads and writes, as in `client %s { consume SlimShow; }`",
				cl.Name, cl.Name)
			continue
		}

		// A member is written once, with every verb it takes.
		lines := map[*Decl]*syntax.ClientMember{}
		// Two consumed members over one topic: by the table under them, and
		// by the topic itself when two tables name the same one.
		byTable := map[*Decl]*Decl{}
		byTopic := map[string]*Decl{}
		for _, m := range ast.Members {
			d, ok := w.file.scope[m.Name.Text]
			if !ok {
				w.sink.Raise(diag.ClientMemberNotFound, m.Name.Span,
					"unknown table or view `%s`; a file sees its own declarations and those of the files it imports, and nothing else",
					m.Name.Text)
				continue
			}
			if prev, twice := lines[d]; twice {
				w.sink.Raise(diag.ClientMemberTwice, m.Name.Span,
					"`%s` is already listed at %s; write it once, as `%s %s;`",
					m.Name.Text, w.file.Source.Position(prev.Span.Start), verbs(prev.Consume || m.Consume, prev.Produce || m.Produce), m.Name.Text)
				continue
			}
			lines[d] = m
			if m.Produce {
				if why := notProducible(d); why != "" {
					w.sink.Raise(diag.ClientCannotProduce, m.Name.Span, "`%s` cannot be produced: %s", m.Name.Text, why)
				} else {
					cl.Produces = append(cl.Produces, d)
				}
			}
			if !m.Consume {
				continue
			}
			if why := notACache(d); why != "" {
				w.sink.Raise(diag.ClientMemberNotACache, m.Name.Span,
					"`%s` cannot be a cache: %s", m.Name.Text, why)
				continue
			}
			table := tableOf(d)
			if prev, twice := byTable[table]; twice {
				w.sink.Raise(diag.ClientTopicTwice, m.Name.Span,
					"`%s` and `%s` would be two caches on one topic, and a cluster consumes a topic into one cache: both read table `%s`",
					prev.Name, d.Name, table.Name)
				continue
			}
			if table.Topic != "" {
				if prev, twice := byTopic[table.Topic]; twice {
					w.sink.Raise(diag.ClientTopicTwice, m.Name.Span,
						"`%s` and `%s` would be two caches on one topic, and a cluster consumes a topic into one cache: both read %q",
						prev.Name, d.Name, table.Topic)
					continue
				}
				byTopic[table.Topic] = d
			}
			byTable[table] = d
			d.Cached = true
			cl.Consumes = append(cl.Consumes, d)
		}
		c.joinClient(w, cl, byTable)
	}
}

// joinClient joins the client's caches to each other: a consumed member that
// holds a foreign key to table T joins the client's cache over T, when it
// has one. One cache per topic makes that cache unique. A relation whose
// target the client does not consume joins nothing here.
//
// The join is on the declaration, so two clients consuming it must join each
// relation to the same cache.
func (c *checker) joinClient(w *fileWork, cl *Client, byTable map[*Decl]*Decl) {
	if c.joinedBy == nil {
		c.joinedBy = map[*Relation]*Client{}
	}
	for _, d := range cl.Consumes {
		for _, m := range d.Members {
			for _, r := range m.Relations {
				target, ok := byTable[r.Target]
				if !ok {
					continue
				}
				if r.Join != nil && r.Join != target {
					first := c.joinedBy[r]
					w.sink.Raise(diag.ClientJoinConflict, cl.NameSpan,
						"client `%s` joins `%s.%s` to `%s`, and client `%s` joins it to `%s`; the join is on `%s`, so it has one target: consume the same cache over `%s` in both",
						cl.Name, d.Name, m.Name, target.Name, first.Name, r.Join.Name, d.Name, r.Target.Name)
					continue
				}
				r.Join = target
				if _, seen := c.joinedBy[r]; !seen {
					c.joinedBy[r] = cl
				}
			}
		}
	}
}

// verbs spells a member line's verbs in their written order.
func verbs(consume, produce bool) string {
	switch {
	case consume && produce:
		return "consume, produce"
	case produce:
		return "produce"
	}
	return "consume"
}

// notProducible says why d cannot be produced, or "" when it can. A producer
// writes a table's rows by their key; a view is what a reader selects from
// them.
func notProducible(d *Decl) string {
	switch d.Kind {
	case DeclTable:
		if d.Key == nil {
			return "table `" + d.Name + "` has no key to write its rows by"
		}
		return ""
	case DeclView:
		if t := tableOf(d); t.Kind == DeclTable {
			return "it is a view, which a reader selects; produce its table, `" + t.Name + "`"
		}
		return "it is a view of record `" + tableOf(d).Name + "`; a client produces tables"
	}
	return "it is a " + d.Kind.String() + "; a client produces tables"
}

// notACache says why d cannot be loaded as a cache, or "" when it can. A cache
// is keyed by identity, and only a table has one: a view has its table's,
// when it selects the key.
func notACache(d *Decl) string {
	switch d.Kind {
	case DeclTable:
		if d.Key == nil {
			return "table `" + d.Name + "` has no key"
		}
		return ""
	case DeclView:
		if tableOf(d).Kind != DeclTable {
			return "it is a view of record `" + tableOf(d).Name + "`, and a record has no identity to cache by"
		}
		if d.Key == nil {
			return "the view leaves out its table's key, and a cache is keyed by it"
		}
		return ""
	}
	return "it is a " + d.Kind.String() + "; a client lists tables and views"
}
