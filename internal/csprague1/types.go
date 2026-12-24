package csprague1

import (
	"strings"

	"github.com/praguedb/praguec/internal/check"
)

// scalars is C#'s spelling of each protop scalar. `bytes` is not here: it is
// a collection a caller cannot write through (see typeName).
var scalars = map[string]string{
	"int64":     "long",
	"int32":     "int",
	"int16":     "short",
	"int8":      "sbyte",
	"uint64":    "ulong",
	"uint32":    "uint",
	"uint16":    "ushort",
	"uint8":     "byte",
	"string":    "string",
	"double":    "double",
	"bool":      "bool",
	"uuid":      "global::System.Guid",
	"timestamp": "global::System.DateTime",
	"date":      "global::System.DateOnly",
	"raw":       "global::System.ReadOnlyMemory<byte>",
	"decimal":   "decimal",
}

// typeName is a type as C# spells it. A list is a PragueList and bytes are a
// PragueArray, which no caller can write an element of. Presence is `?` at
// every level, so `list<Quote>?` and `list<Quote?>` differ.
func typeName(t check.Type) string {
	var name string
	switch {
	case isList(t):
		name = "PragueList<" + typeName(t.Args[0]) + ">"
	case isBytes(t):
		name = "PragueArray<byte>"
	case t.Kind == check.TypeScalar && scalars[t.Name] != "":
		name = scalars[t.Name]
	case t.Decl != nil && t.Decl.Spellings["cs"] != "":
		name = t.Decl.Spellings["cs"]
	default:
		name = t.Name
	}
	if t.Optional {
		name += "?"
	}
	return name
}

// fieldType is typeName, or under `[array]` the list as a PragueArray, whose
// bytes are the array's.
func fieldType(m *check.Member) string {
	name := typeName(m.Type)
	if arrayOf(m) {
		name = "PragueArray<" + strings.TrimPrefix(name, "PragueList<")
	}
	return name
}

func isList(t check.Type) bool {
	return t.Kind == check.TypeCollection && t.Name == "list" && len(t.Args) == 1
}

func isBytes(t check.Type) bool { return t.Kind == check.TypeScalar && t.Name == "bytes" }

func isDouble(t check.Type) bool { return t.Kind == check.TypeScalar && t.Name == "double" }

func isString(t check.Type) bool { return t.Kind == check.TypeScalar && t.Name == "string" }

// isReference is a type that can be null without a `?`: a string or a class.
// The collections are structs, whose default is the empty one.
func isReference(t check.Type) bool {
	return isString(t) || t.Kind == check.TypeDecl && isClass(t.Decl)
}

func isExtern(t check.Type) bool {
	return t.Kind == check.TypeDecl && t.Decl != nil && t.Decl.Kind == check.DeclExtern
}

// isRow is a class this backend writes, which has CacheEquals. An extern class
// is written by hand and has whatever equality it was given.
func isRow(t check.Type) bool {
	return t.Kind == check.TypeDecl && isClass(t.Decl) && !isExtern(t)
}

// keyType is the type of d's identity, as the runtime takes it: the key
// member's type, or the tuple a composite key is. Its parts are scalars and
// enums, and an enum may be another namespace's.
func keyType(d *check.Decl) string {
	if d.Key.Kind != check.MemberCompositeKey {
		return keyPart(d.Key.Type)
	}
	return tupleType(d.Key)
}

// tupleType is the tuple a composite key is.
func tupleType(key *check.Member) string {
	parts := make([]string, len(key.Parts))
	for i, p := range key.Parts {
		parts[i] = keyPart(p.Type)
	}
	if len(parts) == 1 {
		return "global::System.ValueTuple<" + parts[0] + ">"
	}
	return "(" + strings.Join(parts, ", ") + ")"
}

func keyPart(t check.Type) string {
	if t.Kind != check.TypeDecl || t.Decl == nil {
		return typeName(t)
	}
	name := qualified(t.Decl)
	if t.Optional {
		name += "?"
	}
	return name
}
