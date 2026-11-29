package check

import (
	"strings"

	"github.com/praguedb/praguec/internal/diag"
	"github.com/praguedb/praguec/internal/syntax"
)

// resolveTopics reads protop's `[topic("...")]`. With views false it reads
// what is written, which is legal only on a table; with views true it gives
// each view the topic of the table it is a view of, which may be declared in
// a file that comes later.
func (c *checker) resolveTopics(w *fileWork, views bool) {
	for _, dw := range w.decls {
		d := dw.decl
		if views {
			if d.Kind == DeclView {
				d.Topic, d.TopicDoc, d.TopicConst = tableOf(d).Topic, tableOf(d).TopicDoc, tableOf(d).TopicConst
			}
			continue
		}
		for _, a := range d.Annotations {
			if !isTopic(a) {
				continue
			}
			if d.Kind != DeclTable {
				why := "a " + d.Kind.String() + " has no topic of its own"
				if d.Kind == DeclView {
					why = "a view inherits its table's"
				}
				w.sink.Raise(diag.TopicOutsideTable, a.Span, "`%s` belongs on a table; %s", syntax.TopicAnnotation, why)
				continue
			}
			name, opts, ok := docArg(a, syntax.TopicAnnotation)
			if !ok || name == "" {
				w.sink.Raise(diag.MalformedTopic, a.Span, "`%s` names the Kafka topic, as in `[%s(\"show.cache.v1\")]`",
					syntax.TopicAnnotation, syntax.TopicAnnotation)
				continue
			}
			if d.Topic != "" {
				w.sink.Raise(diag.MalformedTopic, a.Span, "`%s` already has the topic %q", d.Name, d.Topic)
				continue
			}
			d.Topic, d.TopicDoc, d.TopicConst = name, opts.Doc, opts.Const
		}
		for _, m := range d.Members {
			for _, a := range m.Annotations {
				if isTopic(a) {
					w.sink.Raise(diag.TopicOutsideTable, a.Span,
						"`%s` belongs on a table, not on its member `%s`", syntax.TopicAnnotation, m.Name)
				}
			}
		}
	}
}

// tableOf follows a view to the declaration at the bottom of it.
func tableOf(d *Decl) *Decl {
	for d.Kind == DeclView && d.Of != nil {
		d = d.Of
	}
	return d
}

func isTopic(a *syntax.Annotation) bool {
	if a.Prefix != nil {
		return false
	}
	word, _ := splitWord(strings.TrimSpace(a.Text))
	return word == syntax.TopicAnnotation
}
