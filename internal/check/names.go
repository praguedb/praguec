package check

import (
	"regexp"
	"strings"

	"github.com/praguedb/praguec/internal/diag"
	"github.com/praguedb/praguec/internal/syntax"
)

var reIdent = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

// resolveNames reads protop's `[names("Class")]`, legal only on an enum, and
// `[unlisted]`, legal only on an arm of an enum that has names. Any other
// protop annotation on an enum arm names nothing there and is refused.
func (c *checker) resolveNames(w *fileWork) {
	for _, dw := range w.decls {
		d := dw.decl
		for _, a := range d.Annotations {
			switch annotationWord(a) {
			case syntax.NamesAnnotation:
				c.namesOf(w, d, a)
			case syntax.UnlistedAnnotation:
				w.sink.Raise(diag.NamesOutsideEnum, a.Span, "`%s` belongs on an arm of an enum, which it leaves out of the enum's names", syntax.UnlistedAnnotation)
			}
		}
		for _, m := range d.Members {
			for _, a := range m.Annotations {
				switch annotationWord(a) {
				case syntax.NamesAnnotation, syntax.UnlistedAnnotation:
					w.sink.Raise(diag.NamesOutsideEnum, a.Span, "`%s` belongs on an enum, not on the member `%s`", annotationWord(a), m.Name)
				}
			}
		}
		for _, m := range d.EnumMembers {
			for _, a := range m.Annotations {
				if a.Prefix != nil {
					continue
				}
				switch annotationWord(a) {
				case syntax.UnlistedAnnotation:
					if strings.TrimSpace(a.Text) != syntax.UnlistedAnnotation {
						w.sink.Raise(diag.MalformedNames, a.Span, "`%s` takes no arguments", syntax.UnlistedAnnotation)
						continue
					}
					if d.Names == "" {
						w.sink.Raise(diag.NamesOutsideEnum, a.Span, "`%s` leaves an arm out of the enum's names, and `%s` has none; give it `[%s(\"...\")]`",
							syntax.UnlistedAnnotation, d.Name, syntax.NamesAnnotation)
						continue
					}
					m.Unlisted = true
				default:
					w.sink.Raise(diag.AnnotationNotAllowed, a.Span, "`%s` does not go on an enum arm; an arm takes `%s` and a backend's annotations",
						annotationWord(a), syntax.UnlistedAnnotation)
				}
			}
		}
	}
}

func (c *checker) namesOf(w *fileWork, d *Decl, a *syntax.Annotation) {
	if d.Kind != DeclEnum {
		w.sink.Raise(diag.NamesOutsideEnum, a.Span, "`%s` belongs on an enum; a %s has no arms to name", syntax.NamesAnnotation, d.Kind)
		return
	}
	name, ok := stringArg(a, syntax.NamesAnnotation)
	switch {
	case !ok || !reIdent.MatchString(name):
		w.sink.Raise(diag.MalformedNames, a.Span, "`%s` names the class C# writes the lookup tables into, as in `[%s(\"Currencies\")]`",
			syntax.NamesAnnotation, syntax.NamesAnnotation)
	case d.Names != "":
		w.sink.Raise(diag.MalformedNames, a.Span, "`%s` already writes its names into %s", d.Name, d.Names)
	default:
		for _, other := range c.qualifiedDecls() {
			if other.Name == name && other.File != nil && d.File != nil && other.File.Namespace == d.File.Namespace {
				w.sink.Raise(diag.MalformedNames, a.Span, "%s.%s is already a declaration; name the class something else", d.File.Namespace, name)
				return
			}
		}
		key := d.File.Namespace + "." + name
		if prev := c.namesClasses[key]; prev != nil {
			w.sink.Raise(diag.MalformedNames, a.Span, "`%s` already writes its names into %s", prev.Name, key)
			return
		}
		if c.namesClasses == nil {
			c.namesClasses = map[string]*Decl{}
		}
		c.namesClasses[key] = d
		d.Names = name
	}
}
