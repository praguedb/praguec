package csprague1

import (
	"strings"

	"github.com/praguedb/praguec/internal/check"
)

// keepName is the name an emission spells under [keep_case]: verbatim when
// keep is on, Pascal's default when not.
func keepName(keep bool, name string) string {
	if keep {
		return name
	}
	return pascal(name)
}

// keepOf is a member's keep flag: its own [keep_case], or the declaration's.
func keepOf(d *check.Decl, m *check.Member) bool {
	if m == nil {
		return check.KeepCase(d.Annotations)
	}
	return check.KeepCase(d.Annotations) || check.KeepCase(m.Annotations)
}

// pascal is protop's member spelling in C#'s.
//
// One rule, applied to members and to enum arms alike: split on `_`, upper-case
// the first rune of each part and lower-case the rest, concatenate. Section 1
// writes members `snake_case` and enum arms `SCREAMING_SNAKE`, and title-casing
// each part is the single rule that turns `provider_source_key` into
// `ProviderSourceKey` and `NOT_STARTED` into `NotStarted`. Two rules, chosen by
// which side of the language a name is on, would be two places to disagree.
//
// It follows that a name written in some third convention round-trips badly --
// `eventId` becomes `Eventid`. That is a consequence of the language having one
// convention rather than a defect in the conversion, and every one of the
// corpus's 339 member names is reachable from a `snake_case` spelling.
func pascal(name string) string { return check.Pascal(name) }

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
