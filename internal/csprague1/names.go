package csprague1

import (
	"strings"

	"github.com/praguedb/praguec/internal/check"
)

// keepName is a member's or an arm's name in C#: Pascal case, or verbatim
// under [keep_case], escaped where that is a C# keyword.
func keepName(keep bool, name string) string {
	switch {
	case !keep:
		return check.Pascal(name)
	case csKeywords[name]:
		return "@" + name
	}
	return name
}

// bare is a name without its escape, to build another name or a text from.
func bare(name string) string { return strings.TrimPrefix(name, "@") }

// keepOf is a member's keep flag: its own [keep_case], or the declaration's.
func keepOf(d *check.Decl, m *check.Member) bool {
	return check.KeepCase(d.Annotations) || m != nil && check.KeepCase(m.Annotations)
}

func propertyName(d *check.Decl, m *check.Member) string { return keepName(keepOf(d, m), m.Name) }

// armName is an enum arm's name, and that of the union arm it selects.
func armName(e *check.Decl, name string) string { return keepName(check.KeepCase(e.Annotations), name) }

// aliasTo is the property an alias reads and writes.
func aliasTo(d *check.Decl, m *check.Member) string {
	return keepName(keepOf(d, aliasTarget(d, m)), aliasTargetName(d, m))
}

func backingField(property string) string {
	property = bare(property)
	return "_" + strings.ToLower(property[:1]) + property[1:]
}

// parameterName is a constructor parameter for a property: camelCase,
// escaped where that is a C# keyword.
func parameterName(property string) string {
	if property == "" {
		return property
	}
	p := strings.ToLower(property[:1]) + property[1:]
	if csKeywords[p] {
		return "@" + p
	}
	return p
}

var csKeywords = map[string]bool{
	"abstract": true, "as": true, "base": true, "bool": true, "break": true, "byte": true, "case": true, "catch": true,
	"char": true, "checked": true, "class": true, "const": true, "continue": true, "decimal": true, "default": true,
	"delegate": true, "do": true, "double": true, "else": true, "enum": true, "event": true, "explicit": true,
	"extern": true, "false": true, "finally": true, "fixed": true, "float": true, "for": true, "foreach": true,
	"goto": true, "if": true, "implicit": true, "in": true, "int": true, "interface": true, "internal": true, "is": true,
	"lock": true, "long": true, "namespace": true, "new": true, "null": true, "object": true, "operator": true,
	"out": true, "override": true, "params": true, "private": true, "protected": true, "public": true,
	"readonly": true, "ref": true, "return": true, "sbyte": true, "sealed": true, "short": true, "sizeof": true,
	"stackalloc": true, "static": true, "string": true, "struct": true, "switch": true, "this": true, "throw": true,
	"true": true, "try": true, "typeof": true, "uint": true, "ulong": true, "unchecked": true, "unsafe": true,
	"ushort": true, "using": true, "virtual": true, "void": true, "volatile": true, "while": true,
}

// qualified is a declaration's C# name, from the global namespace.
func qualified(d *check.Decl) string {
	if cs := d.Spellings["cs"]; cs != "" {
		return cs
	}
	return "global::" + d.File.Namespace + "." + d.Name
}

// or is s, or def where s is empty.
func or(s, def string) string {
	if s != "" {
		return s
	}
	return def
}

// see is a cref that also carries its name as text, so a doc read with its
// tags stripped -- a reflection dump, a plain-text viewer -- still says what
// it names.
func see(name string) string { return `<see cref="` + name + `">` + name + `</see>` }
