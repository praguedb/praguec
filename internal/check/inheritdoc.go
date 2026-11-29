package check

import (
	"regexp"
	"strings"

	"github.com/praguedb/praguec/internal/diag"
	"github.com/praguedb/praguec/internal/source"
)

// reInheritDoc is a doc that is one <inheritdoc/>, with or without a cref.
var reInheritDoc = regexp.MustCompile(`^\s*<inheritdoc\s*(?:cref\s*=\s*"([^"]*)"\s*)?/>\s*$`)

// isInheritDoc is whether a doc is one <inheritdoc/>, and its cref.
func isInheritDoc(text string) (cref string, ok bool) {
	m := reInheritDoc.FindStringSubmatch(text)
	if m == nil {
		return "", false
	}
	return m[1], true
}

// resolveInheritDocs replaces each doc that is an <inheritdoc/> with the text
// it names, copied rather than left to C#: a consumer generating with
// generate=none does not compile the source type, so C# would have nothing
// to inherit from, and Go and Rust have no inheritdoc at all.
//
//   - <inheritdoc/> on a view takes its source's doc; on a view member, its
//     source member's. A source without one passes the question on to its
//     own source, so a view of a view reaches the first doc in the chain.
//   - <inheritdoc cref="T"/> takes T's doc, T any declaration in scope,
//     written as a cref is (Name, Ns.Name, or T.Member for a member's).
//
// The text is rebased into the declaration it now documents, as an inherited
// member doc is (rebaseCrefsFrom). One that names nothing warns PRAGUEC0411
// and documents nothing.
func (c *checker) resolveInheritDocs() {
	r := &inheritResolver{c: c, all: c.qualifiedDecls(), state: map[any]int{}}
	for _, w := range c.work {
		for _, dw := range w.decls {
			d := dw.decl
			r.decl(w, d)
			for _, m := range d.Members {
				r.member(w, d, m)
			}
		}
	}
}

type inheritResolver struct {
	c     *checker
	all   map[string]*Decl
	state map[any]int // 1 while resolving, 2 once done: a cycle is a 1 seen again
}

func (r *inheritResolver) work(d *Decl) *fileWork {
	if d.File == nil {
		return nil
	}
	return r.c.byPath[d.File.Path]
}

// decl resolves d's doc and returns it.
func (r *inheritResolver) decl(w *fileWork, d *Decl) string {
	cref, ok := isInheritDoc(d.Doc)
	if !ok || r.state[d] == 2 {
		return d.Doc
	}
	if r.state[d] == 1 {
		w.sink.Raise(diag.InheritDocUnresolved, d.Span, "`%s`'s <inheritdoc/> inherits from itself", d.Name)
		d.Doc, r.state[d] = "", 2
		return ""
	}
	r.state[d] = 1
	text, from := "", (*Decl)(nil)
	if cref == "" {
		for src := d.Of; src != nil && text == ""; src = src.Of {
			text, from = r.decl(r.work(src), src), src
		}
		if d.Of == nil {
			r.fail(w, d.Span, "<inheritdoc/> on `%s` has nothing to inherit from: only a view has a source; name one with cref=\"T\"", d.Name)
		}
	} else if td, tm := r.target(d, cref); td == nil {
		r.fail(w, d.Span, "<inheritdoc cref=%q/> on `%s` names nothing in scope", cref, d.Name)
	} else if tm != nil {
		text, from = r.member(r.work(td), td, tm), td
	} else {
		text, from = r.decl(r.work(td), td), td
	}
	d.Doc = r.into(w, text, from, d)
	if d.Doc == "" && from != nil {
		r.fail(w, d.Span, "<inheritdoc/> on `%s`: `%s` has no doc to inherit", d.Name, from.Name)
	}
	r.state[d] = 2
	return d.Doc
}

// member resolves m's doc, m a member of d, and returns it.
func (r *inheritResolver) member(w *fileWork, d *Decl, m *Member) string {
	cref, ok := isInheritDoc(m.Doc)
	if !ok || r.state[m] == 2 {
		return m.Doc
	}
	implicit := r.c.implicitInherit[m]
	if r.state[m] == 1 {
		w.sink.Raise(diag.InheritDocUnresolved, m.Span, "`%s.%s`'s <inheritdoc/> inherits from itself", d.Name, m.Name)
		m.Doc, r.state[m] = "", 2
		return ""
	}
	r.state[m] = 1
	text, from := "", (*Decl)(nil)
	if cref == "" {
		owner, src := d.Of, m.From
		for src != nil && owner != nil && text == "" {
			text, from = r.member(r.work(owner), owner, src), owner
			owner, src = owner.Of, src.From
		}
		if m.From == nil {
			r.fail(w, m.Span, "<inheritdoc/> on `%s.%s` has nothing to inherit from: only a view's member has a source; name one with cref=\"T.Member\"", d.Name, m.Name)
		}
	} else if td, tm := r.target(d, cref); td == nil {
		r.fail(w, m.Span, "<inheritdoc cref=%q/> on `%s.%s` names nothing in scope", cref, d.Name, m.Name)
	} else if tm != nil {
		text, from = r.member(r.work(td), td, tm), td
	} else {
		text, from = r.decl(r.work(td), td), td
	}
	m.Doc = r.into(w, text, from, d)
	if m.Doc == "" && from != nil && !implicit {
		r.fail(w, m.Span, "<inheritdoc/> on `%s.%s`: what it names has no doc to inherit", d.Name, m.Name)
	}
	r.state[m] = 2
	return m.Doc
}

func (r *inheritResolver) fail(w *fileWork, span source.Span, format string, args ...any) {
	w.sink.Raise(diag.InheritDocUnresolved, span, format+"; nothing is emitted for it", args...)
}

// into rebases text, written on from, into d.
func (r *inheritResolver) into(w *fileWork, text string, from, d *Decl) string {
	if text == "" || from == nil {
		return ""
	}
	return rebaseCrefsFrom(text, from, d, r.all, func(t *Decl) *Decl { return soleView(w, t) })
}

// target is what an inheritdoc's cref names from d: a declaration, and a
// member of it when the cref is T.Member.
func (r *inheritResolver) target(d *Decl, cref string) (*Decl, *Member) {
	if !strings.Contains(cref, ".") {
		if d.File != nil {
			if t, ok := d.File.scope[cref]; ok {
				return t, nil
			}
		}
		return nil, nil
	}
	if d.File != nil {
		if t, ok := d.File.scope[cref]; ok { // a qualified name in scope
			return t, nil
		}
		if i := strings.LastIndex(cref, "."); i > 0 {
			if t, ok := d.File.scope[cref[:i]]; ok {
				if m := memberNamed(t, cref[i+1:]); m != nil {
					return t, m
				}
				return nil, nil
			}
		}
	}
	t, tail := resolveDotted(cref, d, r.all)
	if t == nil || tail == "" {
		return t, nil
	}
	if m := memberNamed(t, tail[1:]); m != nil {
		return t, m
	}
	return nil, nil
}

// memberNamed is d's member a cref spells name: in C#'s casing, or as written.
func memberNamed(d *Decl, name string) *Member {
	if m := memberSpelled(d, name); m != nil {
		return m
	}
	for _, m := range d.Members {
		if m.Name == name {
			return m
		}
	}
	return nil
}
