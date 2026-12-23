package csprague1

import (
	"fmt"
	"slices"
	"strings"

	"github.com/praguedb/praguec/internal/check"
	"github.com/praguedb/praguec/internal/syntax"
)

// comparison writes the member-by-member comparison of one type. A list of
// rows compares through PragueEquality, and a list of lists through a private
// method, collected in helpers and written after the methods that call them.
type comparison struct {
	deep    string // the expression that is forceDeep where the comparison runs
	helpers strings.Builder
}

// nullSafe is `null equals null`, for a reference that may be one.
func (c *comparison) row(a, z string, nullSafe bool) string {
	if nullSafe {
		return fmt.Sprintf("(%s is null ? %s is null : %s.CacheEquals(%s, %s))", a, z, a, z, c.deep)
	}
	return fmt.Sprintf("%s.CacheEquals(%s, %s)", a, z, c.deep)
}

// equal is the C# comparing a and z, two values of type t. name names the
// helper method, when it takes one.
func (c *comparison) equal(t check.Type, a, z, name string, nullSafe bool) string {
	switch {
	case isList(t) || isBytes(t):
		if !t.Optional {
			return c.span(t, a, z, name)
		}
		value := ".GetValueOrDefault()"
		return fmt.Sprintf("%s.HasValue == %s.HasValue && %s", a, z, c.span(t, a+value, z+value, name))
	case isRow(t):
		return c.row(a, z, nullSafe || t.Optional)
	case isExtern(t), t.Kind == check.TypeScalar && t.Name == "double" && t.Optional:
		// An extern's == is not known to exist. A double? compares as
		// Nullable.Equals does, under which NaN is itself, as Prague.Codegen
		// compares it, and without its box.
		return fmt.Sprintf("%s<%s>.Default.Equals(%s, %s)", comparerOf, typeName(t), a, z)
	}
	return a + " == " + z
}

func (c *comparison) span(t check.Type, a, z, name string) string {
	if isBytes(t) || !comparesInParts(t.Args[0]) {
		// The overload with a comparer: the other one needs IEquatable<T>,
		// which an enum is not.
		return fmt.Sprintf("global::System.MemoryExtensions.SequenceEqual(%s.AsSpan(), %s.AsSpan(), null)", a, z)
	}
	item := t.Args[0]
	if isRow(item) {
		return fmt.Sprintf("%s.CacheEquals%s(%s, %s, %s)", pragueEquality, rowArgument(item), rowSpan(item, a), rowSpan(item, z), c.deep)
	}
	method := "__Equal" + name
	cmp := &comparison{deep: "forceDeep"}
	each := cmp.equal(item, "left[i]", "right[i]", name+"Item", true) // one call or in parentheses: `!` binds to all of it
	fmt.Fprintf(&c.helpers, `
    private static bool %s(global::System.ReadOnlySpan<%s> left, global::System.ReadOnlySpan<%s> right, bool forceDeep)
    {
        if (left.Length != right.Length)
            return false;
        if (!forceDeep && left == right)
            return true;
        for (var i = 0; i < left.Length; i++)
        {
            if (!%s)
                return false;
        }
        return true;
    }
`, method, typeName(item), typeName(item), each)
	c.helpers.WriteString(cmp.helpers.String())
	return fmt.Sprintf("%s(%s.AsSpan(), %s.AsSpan(), %s)", method, a, z, c.deep)
}

const pragueEquality = "global::Prague.Core.PragueEquality"

// rowSpan is a list of rows as PragueEquality takes it. It holds a null
// element equal to null, but its type parameter does not admit `Row?`, so
// rowArgument names the row, and the span is converted.
func rowSpan(item check.Type, expr string) string {
	if item.Optional {
		return expr + ".AsSpan()!"
	}
	return expr + ".AsSpan()"
}

func rowArgument(item check.Type) string {
	if !item.Optional {
		return ""
	}
	item.Optional = false
	return "<" + typeName(item) + ">"
}

// comparesInParts is a list element whose own Equals compares references.
func comparesInParts(t check.Type) bool { return isList(t) || isBytes(t) || isRow(t) }

// hash writes the statements adding expr, of type t, to `hash`. Equal values
// add equal hashes: a list adds its elements, and null and empty add nothing.
func hash(b *strings.Builder, t check.Type, expr, indent string, depth int, nullSafe bool) {
	if t.Optional && (isList(t) || isBytes(t)) {
		expr += ".GetValueOrDefault()"
	}
	switch {
	case isBytes(t):
		fmt.Fprintf(b, "%shash.AddBytes(%s.AsSpan());\n", indent, expr)
	case isList(t) && isRow(t.Args[0]):
		fmt.Fprintf(b, "%s%s.AddCacheHash%s(ref hash, %s);\n", indent, pragueEquality, rowArgument(t.Args[0]), rowSpan(t.Args[0], expr))
	case isList(t):
		item := "item"
		if depth > 0 {
			item = fmt.Sprintf("item%d", depth+1)
		}
		fmt.Fprintf(b, "%sforeach (var %s in %s.AsSpan())\n%s{\n", indent, item, expr, indent)
		hash(b, t.Args[0], item, indent+"    ", depth+1, true)
		b.WriteString(indent + "}\n")
	case isRow(t) && (nullSafe || t.Optional):
		fmt.Fprintf(b, "%shash.Add(%s?.CacheGetHashCode() ?? 0);\n", indent, expr)
	case isRow(t):
		fmt.Fprintf(b, "%shash.Add(%s.CacheGetHashCode());\n", indent, expr)
	default:
		fmt.Fprintf(b, "%shash.Add(%s);\n", indent, expr)
	}
}

// compared are the fields equality is over: every one but those marked
// DataCacheIgnoreEquality. An alias and a composite key repeat other fields.
func compared(d *check.Decl) []*check.Member {
	return slices.DeleteFunc(fields(d), func(m *check.Member) bool {
		return slices.ContainsFunc(m.Annotations, func(a *syntax.Annotation) bool {
			if a.Prefix == nil || a.Prefix.Text != prefix {
				return false
			}
			name := strings.TrimSuffix(attributeName(a.Text), "Attribute")
			return name == "DataCacheIgnoreEquality" || name == "PragueCacheIgnoreEquality"
		})
	})
}

func (c *comparison) all(d *check.Decl, ms []*check.Member, nullSafe bool) string {
	if len(ms) == 0 {
		return "true"
	}
	parts := make([]string, len(ms))
	for i, m := range ms {
		name := propertyName(d, m)
		parts[i] = c.equal(m.Type, name, "other."+name, strings.TrimPrefix(name, "@"), nullSafe)
	}
	return strings.Join(parts, "\n            && ")
}

func writeCacheEquality(b *strings.Builder, d *check.Decl) {
	c := &comparison{deep: "forceDeep"}
	ms := compared(d)
	var h strings.Builder
	for _, m := range ms {
		hash(&h, m.Type, propertyName(d, m), "        ", 0, false)
	}
	writeCacheEquatable(b, d.Name, c.all(d, ms, false), h.String())
	b.WriteString(c.helpers.String())
	if isCache(d) {
		writeComparer(b, d.Name)
	}
}

// writeCacheEquatable writes ICacheEquatable<T> as members of the type, not in
// a helper class per assembly as Prague.Codegen does: a type another assembly
// declares then brings its own.
func writeCacheEquatable(b *strings.Builder, name, equal, hashes string) {
	fmt.Fprintf(b, `
    /// <summary>Whether <paramref name="other"/> holds the same values, compared at every depth.</summary>
    public bool CacheEquals(%[1]s? other) => CacheEquals(other, false);

    /// <summary>
    /// Whether <paramref name="other"/> holds the same values. With <paramref name="forceDeep"/>, one instance
    /// is compared with itself member by member too, at every depth.
    /// </summary>
    public bool CacheEquals(%[1]s? other, bool forceDeep)
    {
        if (!forceDeep && ReferenceEquals(this, other))
            return true;
        return other is not null
            && %[2]s;
    }

    /// <summary>A hash that is equal for two rows <see cref="CacheEquals(%[1]s)">CacheEquals</see> calls equal.</summary>
    public int CacheGetHashCode()
    {
        var hash = new %[3]s();
%[4]s        return hash.ToHashCode();
    }
`, name, equal, hashCode, hashes)
}

func writeComparer(b *strings.Builder, name string) {
	const iface = "global::System.Collections.Generic.IEqualityComparer"
	fmt.Fprintf(b, `
    /// <summary>Compares rows with <see cref="CacheEquals(%[1]s)">CacheEquals</see>.</summary>
    public static %[2]s<%[1]s> CacheEqualityComparer { get; } = new RowComparer();

    private sealed class RowComparer : %[2]s<%[1]s>
    {
        public bool Equals(%[1]s? x, %[1]s? y) => x is null ? y is null : x.CacheEquals(y);

        public int GetHashCode(%[1]s obj) => obj.CacheGetHashCode();
    }
`, name, iface)
}

// writeRowStructEquality is writeEquality where the struct holds a collection
// or a row: their own == compares references.
func writeRowStructEquality(b *strings.Builder, d *check.Decl) {
	fs := fields(d)
	if !slices.ContainsFunc(fs, func(m *check.Member) bool { return comparesInParts(m.Type) }) {
		writeEquality(b, d)
		return
	}
	c := &comparison{deep: "false"}
	n := d.Name
	var h strings.Builder
	for _, m := range fs {
		hash(&h, m.Type, propertyName(d, m), "        ", 0, true)
	}
	fmt.Fprintf(b, `
    /// <inheritdoc/>
    public bool Equals(%[1]s other)
        => %[2]s;

    /// <inheritdoc/>
    public override bool Equals(object? obj) => obj is %[1]s other && Equals(other);

    /// <inheritdoc/>
    public override int GetHashCode()
    {
        var hash = new %[3]s();
%[4]s        return hash.ToHashCode();
    }

    /// <summary>Compares two %[5]s values by value: whether they are equal.</summary>
    public static bool operator ==(%[1]s left, %[1]s right) => left.Equals(right);

    /// <summary>Compares two %[5]s values by value: whether they differ.</summary>
    public static bool operator !=(%[1]s left, %[1]s right) => !left.Equals(right);
`, n, c.all(d, fs, true), hashCode, h.String(), see(n))
	b.WriteString(c.helpers.String())
}

// writeEquality gives a struct value equality over its fields. Without it a
// struct compares through ValueType.Equals, which reflects -- slow for a
// cache key, and a struct is a value whichever way it is used.
func writeEquality(b *strings.Builder, d *check.Decl) {
	fs := fields(d)
	n := d.Name
	b.WriteString("\n    /// <inheritdoc/>\n    public bool Equals(" + n + " other) => ")
	if len(fs) == 0 {
		b.WriteString("true")
	}
	for i, m := range fs {
		if i > 0 {
			b.WriteString("\n        && ")
		}
		name := keepName(keepOf(d, m), m.Name)
		if plainEquals(m.Type) {
			fmt.Fprintf(b, "%s == other.%s", name, name)
		} else {
			fmt.Fprintf(b, "global::System.Collections.Generic.EqualityComparer<%s>.Default.Equals(%s, other.%s)", fieldType(m), name, name)
		}
	}
	b.WriteString(";\n")
	fmt.Fprintf(b, "\n    /// <inheritdoc/>\n    public override bool Equals(object? obj) => obj is %s other && Equals(other);\n", n)
	b.WriteString("\n    /// <inheritdoc/>\n    public override int GetHashCode()")
	switch {
	case len(fs) == 0:
		b.WriteString(" => 0;\n")
	case len(fs) <= 8:
		b.WriteString(" => global::System.HashCode.Combine(")
		for i, m := range fs {
			if i > 0 {
				b.WriteString(", ")
			}
			b.WriteString(keepName(keepOf(d, m), m.Name))
		}
		b.WriteString(");\n")
	default:
		b.WriteString("\n    {\n        var hash = new global::System.HashCode();\n")
		for _, m := range fs {
			fmt.Fprintf(b, "        hash.Add(%s);\n", keepName(keepOf(d, m), m.Name))
		}
		b.WriteString("        return hash.ToHashCode();\n    }\n")
	}
	fmt.Fprintf(b, "\n    /// <summary>Compares two %s values by value: whether they are equal.</summary>\n    public static bool operator ==(%s left, %s right) => left.Equals(right);\n", see(n), n, n)
	fmt.Fprintf(b, "\n    /// <summary>Compares two %s values by value: whether they differ.</summary>\n    public static bool operator !=(%s left, %s right) => !left.Equals(right);\n", see(n), n, n)
}

// plainEquals is a type whose C# == is value equality: the integers, bool,
// string, decimal, Guid, the date types and enums. A double's == says NaN is
// not itself, and a reference type's compares references, so those go
// through EqualityComparer.
func plainEquals(t check.Type) bool {
	switch t.Kind {
	case check.TypeScalar:
		switch t.Name {
		case "double", "bytes", "raw":
			return false
		}
		return true
	case check.TypeDecl:
		return t.Decl != nil && t.Decl.Kind == check.DeclEnum
	}
	return false
}
