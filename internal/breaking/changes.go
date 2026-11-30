package breaking

import (
	"fmt"
	"slices"
	"strings"

	"github.com/praguedb/praguec/internal/check"
	"github.com/praguedb/praguec/internal/source"
	"github.com/praguedb/praguec/internal/syntax"
)

// ChangeLevel says what a change touches.
type ChangeLevel string

const (
	// SchemaChange is a change to what is declared: what the generated code
	// holds, without breaking anyone.
	SchemaChange ChangeLevel = "schema"
	// DocChange is a change to a doc comment alone. Plain comments and layout
	// never reach the model, so they are not changes at all.
	DocChange ChangeLevel = "doc"
)

// Change is one difference between a baseline and a version that breaks
// nobody: what a release reads to tell a minor bump from a patch.
type Change struct {
	Kind    string
	Level   ChangeLevel
	File    *source.File
	Span    source.Span
	Message string
}

// Changes lists every difference from base to cur that Compare does not
// report as a break, in a stable order: by declaration name, then by member.
// Unlike Compare it covers views, because a view's generated type changes
// with it even though nobody else's does.
func Changes(base, cur *check.Schema) []Change {
	var out []Change
	add := func(kind string, level ChangeLevel, d *check.Decl, span source.Span, format string, args ...any) {
		out = append(out, Change{Kind: kind, Level: level, File: d.File.Source, Span: span, Message: fmt.Sprintf(format, args...)})
	}
	was, now := indexAll(base), indexAll(cur)
	for _, name := range sortedKeys(now) {
		n := now[name]
		o, ok := was[name]
		if !ok {
			add("declaration-added", SchemaChange, n, n.NameSpan, "%s `%s` is new", n.Kind, name)
			continue
		}
		if o.Kind != n.Kind {
			continue // DeclarationKindChanged, a break
		}
		if o.Doc != n.Doc {
			add("doc-changed", DocChange, n, n.NameSpan, "the doc of `%s` changed", n.Name)
		}
		if annotations(o.Annotations) != annotations(n.Annotations) {
			add("annotations-changed", SchemaChange, n, n.NameSpan, "the annotations on `%s` changed", n.Name)
		}
		// `[topic(...)]` is compared by what it says, like the enrichment
		// annotations: the topic and the constant naming it are the
		// schema's, and the doc that constant carries is only a doc.
		// A topic moved from one name to another is TopicChanged, a break;
		// one added or dropped is the schema's.
		if o.Topic != n.Topic && (o.Topic == "" || n.Topic == "") {
			add("topic-changed", SchemaChange, n, n.NameSpan, "the topic of `%s` changed", n.Name)
		}
		if o.TopicConst != n.TopicConst {
			add("topic-constant-changed", SchemaChange, n, n.NameSpan, "the constant naming the topic of `%s` changed", n.Name)
		}
		if optDoc(o.TopicDoc) != optDoc(n.TopicDoc) {
			add("doc-changed", DocChange, n, n.NameSpan, "the doc of the topic of `%s` changed", n.Name)
		}
		switch n.Kind {
		case check.DeclEnum:
			for _, nm := range n.EnumMembers {
				om := enumByName(o, nm.Name)
				switch {
				case om == nil && enumByNumber(o, nm.Number) == nil:
					add("enum-arm-added", SchemaChange, n, nm.Span, "`%s.%s` (%d) is new", n.Name, nm.Name, nm.Number)
				case om != nil && om.Doc != nm.Doc:
					add("doc-changed", DocChange, n, nm.Span, "the doc of `%s.%s` changed", n.Name, nm.Name)
				}
			}
		case check.DeclUnion:
			for _, na := range n.Arms {
				oa := armByName(o, na.Name)
				switch {
				case oa == nil:
					add("union-arm-added", SchemaChange, n, na.Span, "`%s` has a new arm `%s`", n.Name, na.Name)
				case oa.Doc != na.Doc:
					add("doc-changed", DocChange, n, na.Span, "the doc of `%s.%s` changed", n.Name, na.Name)
				}
			}
		case check.DeclView:
			viewChanges(o, n, add)
		default:
			fieldChanges(o, n, add)
		}
	}
	for _, name := range sortedKeys(was) {
		if o := was[name]; o.Kind == check.DeclView && now[name] == nil {
			out = append(out, Change{Kind: "view-removed", Level: SchemaChange, File: o.File.Source, Span: o.NameSpan,
				Message: fmt.Sprintf("view `%s` is gone; it was its consumer's own, so nobody else breaks", name)})
		}
	}
	return out
}

type adder func(kind string, level ChangeLevel, d *check.Decl, span source.Span, format string, args ...any)

func fieldChanges(o, n *check.Decl, add adder) {
	was := map[*check.Member]*check.Member{} // new tagless member -> old
	for om, nm := range pairTagless(o, n) {
		was[nm] = om
	}
	for _, nm := range n.Members {
		var om *check.Member
		switch {
		case nm.Kind == check.MemberAlias:
			om = o.Member(nm.Name)
		case nm.HasTag():
			om = byTag(o, nm.Tag)
		default:
			om = was[nm]
		}
		if om == nil {
			prev := o.Member(nm.Name)
			switch {
			case nm.Kind == check.MemberAlias || prev == nil:
				add("field-added", SchemaChange, n, nm.Span, "`%s.%s` is new", n.Name, nm.Name)
			case !prev.HasTag() && nm.HasTag():
				add("field-gained-tag", SchemaChange, n, nm.Span, "`%s.%s` is on the wire now, at tag %d", n.Name, nm.Name, nm.Tag)
			}
			continue // otherwise moved: FieldTagChanged, a break
		}
		memberChanges(n, om, nm, add)
		if nm.Kind == check.MemberField && om.Kind == check.MemberField && om.Type.Optional && !nm.Type.Optional && typeOf(om) == typeOf(nm) {
			add("presence-narrowed", SchemaChange, n, nm.Span, "`%s.%s` was %s? and is %s", n.Name, nm.Name, typeOf(om), typeOf(nm))
		}
	}
	for _, r := range n.Reserved {
		for tag := r.Lo.Value; tag <= r.Hi.Value && tag-r.Lo.Value < 1<<16; tag++ {
			if !reserves(o, tag) {
				add("reservation-added", SchemaChange, n, r.Span, "tag %d of `%s` is newly reserved", tag, n.Name)
			}
		}
	}
}

// viewChanges compares a view member by member, by the name the view knows
// it by: a view is a list of selections, and a selection added, dropped,
// renamed or re-indexed changes the consumer's generated type.
func viewChanges(o, n *check.Decl, add adder) {
	if qualified(o.Of) != qualified(n.Of) {
		add("view-source-changed", SchemaChange, n, n.NameSpan, "`%s` was a view of `%s` and is one of `%s`", n.Name, qualified(o.Of), qualified(n.Of))
		return
	}
	for _, nm := range n.Members {
		om := o.Member(nm.Name)
		if om == nil {
			add("view-member-added", SchemaChange, n, nm.Span, "`%s` selects `%s`", n.Name, nm.Name)
			continue
		}
		if om.Tag != nm.Tag || typeOf(om) != typeOf(nm) || om.Index != nm.Index {
			add("view-member-changed", SchemaChange, n, nm.Span, "`%s.%s` selects something else", n.Name, nm.Name)
			continue
		}
		memberChanges(n, om, nm, add)
	}
	for _, om := range o.Members {
		if n.Member(om.Name) == nil {
			add("view-member-removed", SchemaChange, n, n.NameSpan, "`%s` no longer selects `%s`", n.Name, om.Name)
		}
	}
}

func memberChanges(n *check.Decl, om, nm *check.Member, add adder) {
	if om.Doc != nm.Doc {
		add("doc-changed", DocChange, n, nm.Span, "the doc of `%s.%s` changed", n.Name, nm.Name)
	}
	if annotations(om.Annotations) != annotations(nm.Annotations) {
		add("annotations-changed", SchemaChange, n, nm.Span, "the annotations on `%s.%s` changed", n.Name, nm.Name)
	}
	// The enrichment annotations are compared by what they say, not by their
	// text: which header or timestamp writes the member is EnrichmentChanged,
	// a break; the constant naming the header is the schema's; and the doc
	// that constant carries is only a doc.
	oh, nh := om.Header, nm.Header
	if oh != nil && nh != nil && oh.Name == nh.Name {
		if oh.Const != nh.Const {
			add("header-constant-changed", SchemaChange, n, nm.Span, "the constant naming the header of `%s.%s` changed", n.Name, nm.Name)
		}
		if optDoc(oh.Doc) != optDoc(nh.Doc) {
			add("doc-changed", DocChange, n, nm.Span, "the doc of the header of `%s.%s` changed", n.Name, nm.Name)
		}
	}
}

// optDoc is an annotation's `doc:` as a comparable string, telling an
// absent doc from an empty one.
func optDoc(doc *string) string {
	if doc == nil {
		return "\x00own"
	}
	return *doc
}

// annotations is a list of annotations as one comparable string, in written
// order, each as `prefix: text` -- what a backend reads, without where it was.
//
// The enrichment annotations, `[header(...)]` and `[from_timestamp]`, and
// `[topic(...)]` are left out: Changes, memberChanges and the breaks compare
// what they say.
func annotations(anns []*syntax.Annotation) string {
	var parts []string
	for _, a := range anns {
		p := ""
		if a.Prefix != nil {
			p = a.Prefix.Text + ":"
		} else if isEnrichment(a) || isTopic(a) {
			continue
		}
		parts = append(parts, p+strings.TrimSpace(a.Text))
	}
	return strings.Join(parts, "\x00")
}

func isTopic(a *syntax.Annotation) bool {
	rest, ok := strings.CutPrefix(strings.TrimSpace(a.Text), syntax.TopicAnnotation)
	return ok && strings.HasPrefix(strings.TrimSpace(rest), "(")
}

func isEnrichment(a *syntax.Annotation) bool {
	text := strings.TrimSpace(a.Text)
	for _, word := range []string{syntax.HeaderAnnotation, syntax.FromTimestampAnnotation} {
		if rest, ok := strings.CutPrefix(text, word); ok && (rest == "" || strings.HasPrefix(strings.TrimSpace(rest), "(")) {
			return true
		}
	}
	return false
}

// indexAll is index with views.
func indexAll(s *check.Schema) map[string]*check.Decl {
	out := map[string]*check.Decl{}
	if s == nil {
		return out
	}
	for _, f := range s.Files {
		for _, d := range f.Decls {
			out[qualified(d)] = d
		}
	}
	return out
}

// SortChanges orders changes by file, then position.
func SortChanges(cs []Change) {
	slices.SortStableFunc(cs, func(a, b Change) int {
		if c := strings.Compare(a.File.Name, b.File.Name); c != 0 {
			return c
		}
		return int(a.Span.Start) - int(b.Span.Start)
	})
}
