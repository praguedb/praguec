package csprague1

import (
	"fmt"
	"slices"

	"github.com/praguedb/praguec/internal/check"
)

// Problem is what keeps a schema from becoming C# that compiles: a name C#
// cannot have beside the ones this backend adds, or a key the runtime cannot
// hold. Another backend may take the schema, so the checker says nothing.
type Problem struct {
	Decl *check.Decl
	Text string
}

// clash is a name that is taken. member is the member or arm, "" for the
// declaration itself.
func clash(d *check.Decl, member, name, with string) Problem {
	at := d.Name
	if member != "" {
		at += "." + member
	}
	return Problem{d, fmt.Sprintf("%s: C# cannot have it as `%s`, which is already %s; rename it", at, name, with)}
}

// Problems are what s must change before Emit's output compiles.
func Problems(s *check.Schema) []Problem {
	var out []Problem
	ups := updatesOf(s)

	types := map[string]string{} // a type's full name, to what has it
	for _, f := range s.Files {
		for _, d := range f.Decls {
			types[f.Namespace+"."+d.Name] = "the declaration `" + d.Name + "`"
		}
		for _, cl := range f.Clients {
			if len(cl.Consumes) == 0 {
				continue
			}
			for _, other := range s.Files {
				for _, d := range other.Decls {
					if other.Namespace == f.Namespace && d.Name == clientClass(cl) {
						out = append(out, clash(d, "", d.Name, "the class of the client `"+cl.Name+"`"))
					}
				}
			}
		}
	}
	for _, f := range s.Files {
		for _, d := range f.Decls {
			add := func(name, what string) {
				full := f.Namespace + "." + name
				if with, taken := types[full]; taken {
					out = append(out, clash(d, "", name, with))
				}
				types[full] = what
			}
			if isCache(d) {
				add(cacheName(d), "the cache of `"+d.Name+"`")
				for _, class := range filterClasses(d) {
					add(class, "the filters of `"+d.Name+"`")
				}
				out = append(out, cacheProblems(d)...)
			}
			if d.Kind == check.DeclUnion || ownFormatter(d) {
				add(d.Name+"Formatter", "the formatter of `"+d.Name+"`")
			}
			if d.Kind != check.DeclEnum && d.Kind != check.DeclExtern {
				out = append(out, memberProblems(d, ups)...)
				out = append(out, endless(d)...)
			}
		}
	}
	return out
}

func memberProblems(d *check.Decl, ups updates) []Problem {
	const added = "a member praguec writes or every C# type has"
	names := map[string]string{d.Name: "the type's own name"}
	for _, name := range []string{"Equals", "GetHashCode", "ToString", "GetType", "MemberwiseClone", "ReferenceEquals", "Finalize"} {
		names[name] = added
	}
	if !emitsStruct(d) {
		names["CacheEquals"], names["CacheGetHashCode"] = added, added
	}
	if ups[d] != "" {
		names["ToUpdate"] = added
		names[ups[d]] = "the class that edits it"
	}
	if isCache(d) {
		for _, name := range []string{"CacheEqualityComparer", "RowComparer", "RowEnricher", "GetEnricher", "Derich"} {
			names[name] = added
		}
	}
	var out []Problem
	add := func(name, as, what string) {
		if with, taken := names[as]; taken {
			out = append(out, clash(d, name, as, with))
		}
		names[as] = what
	}
	if d.Kind == check.DeclUnion {
		names["Kind"], names["Raw"] = "the union's own member", "the union's own member"
		numbers := map[int64]string{}
		for _, a := range d.Arms {
			if with := numbers[a.Number]; with != "" {
				out = append(out, Problem{d, fmt.Sprintf("%s.%s: `%s` has its number, %d, and a message says no more than that; keep one of the two", d.Name, a.Name, with, a.Number)})
			}
			numbers[a.Number] = a.Name
			if a.Type != nil {
				add(a.Name, bare(armName(d.Discriminant, a.Name)), "the arm `"+a.Name+"`")
			}
		}
		return out
	}
	fields := map[string]string{} // under [keep_case], `id` and `Id` have one field
	for _, m := range d.Members {
		name := bare(propertyName(d, m))
		add(m.Name, name, "the member `"+m.Name+"`")
		field := backingField(name)
		if with := fields[field]; with != "" && !emitsStruct(d) {
			out = append(out, clash(d, m.Name, field, "the field of `"+with+"`"))
		}
		fields[field] = m.Name
	}
	if d.Topic != "" {
		add("", or(d.TopicConst, "TopicName"), "the topic's constant")
	}
	for _, m := range d.Members {
		if m.Header != nil {
			add(m.Name, or(m.Header.Const, bare(propertyName(d, m))+"Header"), "the constant of `"+m.Name+"`'s header")
		}
	}
	return out
}

// endless is a value that always holds another of its own type: no message can
// carry one. C# also refuses a struct that holds itself in place through
// structs alone, even as an optional one.
func endless(d *check.Decl) []Problem {
	returns := func(follow func(m *check.Member, next *check.Decl) bool) bool {
		seen := map[*check.Decl]bool{}
		var from func(at *check.Decl) bool
		from = func(at *check.Decl) bool {
			return slices.ContainsFunc(fields(at), func(m *check.Member) bool {
				next := m.Type.Decl
				if m.Type.Kind != check.TypeDecl || next == nil || next.Kind == check.DeclUnion || next.Kind == check.DeclExtern || !follow(m, next) {
					return false
				}
				if next == d {
					return true
				}
				if seen[next] {
					return false
				}
				seen[next] = true
				return from(next)
			})
		}
		return from(d)
	}
	required := returns(func(m *check.Member, _ *check.Decl) bool { return !m.Type.Optional })
	inPlace := emitsStruct(d) && returns(func(_ *check.Member, next *check.Decl) bool { return emitsStruct(next) })
	switch {
	case required:
		return []Problem{{d, fmt.Sprintf("%s: each holds another %[1]s, without end; make a member on the way back to it optional or a list", d.Name)}}
	case inPlace:
		return []Problem{{d, fmt.Sprintf("%s: a struct holds what is in it in place, so it cannot hold itself, not even as an optional member; use a list or a record on the way back to it", d.Name)}}
	}
	return nil
}

func cacheProblems(d *check.Decl) []Problem {
	var out []Problem
	const byReference = ", which Prague compares by reference, so no key would find its row"
	if key := d.Key; key.Kind == check.MemberCompositeKey {
		for _, p := range key.Parts {
			if isList(p.Type) || isBytes(p.Type) {
				out = append(out, Problem{d, fmt.Sprintf("%s.%s: a part of the key is `%s`%s", d.Name, p.Name, p.Type.Name, byReference)})
			}
		}
	} else {
		what := ""
		switch {
		case key.Type.Optional:
			what = "is optional, and Prague has no row without a key"
		case isEnum(key.Type):
			what = "is an enum, which Prague cannot look rows up by; give it the enum's number type"
		case isList(key.Type) || isBytes(key.Type):
			what = "is `" + key.Type.Name + "`" + byReference
		case isRow(key.Type):
			what = "is a " + key.Type.Decl.Kind.String() + ", which Prague cannot look rows up by; use a scalar, a struct or a key of parts"
		}
		if what != "" {
			out = append(out, Problem{d, fmt.Sprintf("%s.%s: the key %s", d.Name, key.Name, what)})
		}
	}
	// `rate_derived [index]` has its index where `rate`'s derived one is.
	filters := filtersOf(d)
	derived := map[string]string{}
	for _, f := range filters {
		if f.kind == check.IndexNone && !f.foreign {
			for _, use := range []string{"", "Range", "HasValue", "NoValue"} {
				derived[f.name+"Derived"+use] = f.name
			}
		}
	}
	for _, f := range filters {
		if of := derived[f.name]; of != "" && (f.kind != check.IndexNone || f.foreign) {
			out = append(out, clash(d, f.name, f.name+"Index", "an index of `"+of+"`"))
		}
	}
	return out
}
