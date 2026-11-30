package check

import (
	"github.com/praguedb/praguec/internal/diag"
)

// resolveClients resolves each `client` of the file: every member names a
// table, or a view of a table that selects its key, in scope the way a type
// is. Each becomes a cache the consumer loads from the member's topic, and a
// cluster consumes a topic into one cache, so no two members share one.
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
				"client `%s` lists nothing; a client names the tables and views it reads, as in `client %s { SlimShow; }`",
				cl.Name, cl.Name)
			continue
		}

		// Two members over one topic: by the table under them, and by the
		// topic itself when two tables name the same one.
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
			if why := notACache(d); why != "" {
				w.sink.Raise(diag.ClientMemberNotACache, m.Name.Span,
					"`%s` cannot be a cache: %s", m.Name.Text, why)
				continue
			}
			table := tableOf(d)
			if prev, twice := byTable[table]; twice {
				what := "both read table `" + table.Name + "`"
				if prev == d {
					what = "it is listed twice"
				}
				w.sink.Raise(diag.ClientTopicTwice, m.Name.Span,
					"`%s` and `%s` would be two caches on one topic, and a cluster consumes a topic into one cache: %s",
					prev.Name, d.Name, what)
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
			cl.Members = append(cl.Members, d)
		}
	}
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
