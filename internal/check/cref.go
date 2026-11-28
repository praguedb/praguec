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
//   - a cref to another declaration the source's file sees is qualified with
//     its namespace;
//   - anything else -- already qualified, prefixed (`T:`), or unknown -- is
//     left as written.
//
// Only an XML doc has crefs; a plain one is returned as it is.
func rebaseCrefs(text string, view *Decl) string {
	src := view.Of
	if src == nil || !doc.IsXML(text) || !strings.Contains(text, "cref") {
		return text
	}
	out := reCrefElement.ReplaceAllStringFunc(text, func(el string) string {
		m := reCrefElement.FindStringSubmatch(el)
		tag, ref, inner := m[1], m[2], m[3]
		if ref == "" || strings.ContainsAny(ref, ".:{") {
			return el
		}
		rewrite := func(to string) string { return strings.Replace(el, `"`+ref+`"`, `"`+to+`"`, 1) }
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
			if d, ok := src.File.scope[ref]; ok && d.File != nil && d.File.Namespace != "" {
				return rewrite(d.File.Namespace + "." + d.Name)
			}
		}
		return el
	})
	// A dropped <seealso> can leave its line empty.
	return strings.TrimRight(out, " \n")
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
