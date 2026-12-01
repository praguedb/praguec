package check

import (
	"regexp"
	"strings"

	"github.com/praguedb/praguec/internal/doc"
)

// reCrefElement is a <see> or <seealso> naming a cref, self-closed or with
// its own text: the two shapes ECMA-334 Annex D gives them.
var reCrefElement = regexp.MustCompile(`<(see|seealso)\s+cref\s*=\s*"([^"]*)"\s*(?:/>|>(.*?)</(?:see|seealso)>)`)

// rebaseCrefs moves a doc a view member inherits from its source member into
// the view, where a cref written against the source can name the wrong thing
// or nothing (CS1574). The view may live in another namespace, may leave the
// named member out, and may shadow the source's own name, so:
//
//   - a cref to the source declaration names the view, which is the type the
//     doc now sits in;
//   - a cref to another of the source's members stays when the view has a
//     member of that name, and becomes <c>Name</c> when the view leaves it out;
//   - a cref to another declaration names the view's file's one view of it,
//     when there is exactly one -- the type the view's foreign keys join to,
//     so the doc and the attribute name the same thing -- and is otherwise
//     the declaration, fully qualified;
//   - a dotted cref (`Contracts.Currency`, `Currency.USD`) is resolved the way
//     C# resolves it where the source is generated -- inside the source's
//     namespace, then each enclosing one, then the global one -- and written
//     fully qualified, since the view's namespace would resolve it
//     differently or not at all, under the rule above;
//   - anything else -- prefixed (`T:`), generic, or naming nothing praguec
//     declares -- is left as written.
//
// Only an XML doc has crefs; a plain one is returned as it is.
func rebaseCrefs(text string, view *Decl, all map[string]*Decl, viewFor func(*Decl) *Decl) string {
	if view.Of == nil {
		return text
	}
	return rebaseCrefsFrom(text, view.Of, view, all, viewFor)
}

// rebaseCrefsFrom moves a doc written on src into the declaration into. When
// into is a view of src, src's name and members follow rebaseCrefs' rules for
// the view; otherwise src is just another declaration, named like any other.
func rebaseCrefsFrom(text string, src, into *Decl, all map[string]*Decl, viewFor func(*Decl) *Decl) string {
	view := into
	own := into.Kind == DeclView && into.Of == src
	if src == nil || !doc.IsXML(text) || !strings.Contains(text, "cref") {
		return text
	}
	out := reCrefElement.ReplaceAllStringFunc(text, func(el string) string {
		m := reCrefElement.FindStringSubmatch(el)
		tag, ref, inner := m[1], m[2], m[3]
		if ref == "" || strings.ContainsAny(ref, ":{(") {
			return el
		}
		rewrite := func(to string) string { return strings.Replace(el, `"`+ref+`"`, `"`+to+`"`, 1) }
		// other is a cref to d, or to its member tail (".Name"), from the view.
		other := func(d *Decl, tail string) string {
			if v := viewFor(d); v != nil && (tail == "" || memberSpelled(v, tail[1:]) != nil) {
				return rewrite(qualifiedName(v) + tail)
			}
			return rewrite(qualifiedName(d) + tail)
		}
		if strings.Contains(ref, ".") {
			d, tail := resolveDotted(ref, src, all)
			switch {
			case d == nil:
				return el
			case d != src || !own:
				return other(d, tail)
			case tail == "":
				return rewrite(view.Name)
			}
			el = rewrite(tail[1:]) // a member of the source: the undotted rules below
			ref = tail[1:]
		}
		if !own {
			if ref == src.Name {
				return other(src, "")
			}
			if memberSpelled(src, ref) != nil {
				return other(src, "."+ref)
			}
		}
		if ref == src.Name {
			return rewrite(view.Name)
		}
		if member := memberSpelled(src, ref); member != nil {
			if memberSpelled(view, ref) != nil {
				return el
			}
			if inner != "" {
				return inner
			}
			if tag == "seealso" {
				return ""
			}
			return "<c>" + ref + "</c>"
		}
		if src.File != nil {
			if d, ok := src.File.scope[ref]; ok && d.File != nil && d != src {
				return other(d, "")
			}
		}
		return el
	})
	// A dropped <seealso> can leave its line empty.
	return strings.TrimRight(out, " \n")
}

// resolveDotted finds what a dotted cref names from inside src's namespace:
// a declaration, or a member of one (tail is then ".Member"). Candidates are
// tried as C# tries them, the innermost namespace first.
func resolveDotted(ref string, src *Decl, all map[string]*Decl) (d *Decl, tail string) {
	ns := ""
	if src.File != nil {
		ns = src.File.Namespace
	}
	for {
		full := ref
		if ns != "" {
			full = ns + "." + ref
		}
		if d := all[full]; d != nil {
			return d, ""
		}
		if i := strings.LastIndex(full, "."); i > 0 {
			if d := all[full[:i]]; d != nil {
				return d, full[i:]
			}
		}
		if ns == "" {
			return nil, ""
		}
		if i := strings.LastIndex(ns, "."); i >= 0 {
			ns = ns[:i]
		} else {
			ns = ""
		}
	}
}

// qualifiedName is d's name with its file's namespace, as C# spells it.
func qualifiedName(d *Decl) string {
	if d.File != nil && d.File.Namespace != "" {
		return d.File.Namespace + "." + d.Name
	}
	return d.Name
}

// qualifiedDecls indexes every declaration of the set by qualifiedName.
func (c *checker) qualifiedDecls() map[string]*Decl {
	if c.qualified == nil {
		c.qualified = map[string]*Decl{}
		for _, w := range c.work {
			for _, dw := range w.decls {
				c.qualified[qualifiedName(dw.decl)] = dw.decl
			}
		}
	}
	return c.qualified
}

// memberSpelled is d's member whose C# name is name: Pascal-cased unless
// `[keep_case]` keeps it as written.
func memberSpelled(d *Decl, name string) *Member {
	keepAll := KeepCase(d.Annotations)
	for _, m := range d.Members {
		spelled := m.Name
		if !keepAll && !KeepCase(m.Annotations) {
			spelled = Pascal(m.Name)
		}
		if spelled == name {
			return m
		}
	}
	return nil
}

// qualifyForeignCrefs writes out in full each cref, in a doc of the file's
// own declarations, that names a declaration of another namespace by its
// short name: `<see cref="PlatformSettingType"/>`, resolved through the
// file's imports. The emitted file imports a namespace only for the types its
// members use, so a short name resolved through the schema's scope can name
// nothing there (CS1574).
func (c *checker) qualifyForeignCrefs() {
	for _, w := range c.work {
		f := w.file
		fix := func(text string) string {
			if !doc.IsXML(text) || !strings.Contains(text, "cref") {
				return text
			}
			return reCrefElement.ReplaceAllStringFunc(text, func(el string) string {
				ref := reCrefElement.FindStringSubmatch(el)[2]
				if ref == "" || strings.ContainsAny(ref, ":{(") {
					return el
				}
				head, tail, _ := strings.Cut(ref, ".")
				d, ok := f.scope[head]
				if !ok || d.File == nil || d.File.Namespace == f.Namespace {
					return el
				}
				to := qualifiedName(d)
				if tail != "" {
					to += "." + tail
				}
				return strings.Replace(el, `"`+ref+`"`, `"`+to+`"`, 1)
			})
		}
		for _, dw := range w.decls {
			d := dw.decl
			d.Doc = fix(d.Doc)
			for _, m := range d.Members {
				m.Doc = fix(m.Doc)
			}
			for _, m := range d.EnumMembers {
				m.Doc = fix(m.Doc)
			}
			for _, a := range d.Arms {
				a.Doc = fix(a.Doc)
			}
		}
		for _, cl := range f.Clients {
			cl.Doc = fix(cl.Doc)
		}
	}
}
