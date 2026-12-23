package csprague1

import (
	"fmt"
	"slices"
	"strings"

	"github.com/praguedb/praguec/internal/check"
)

// updates are the rows a service can write, with the name of the class that
// edits each: every writable cache's row, and every class one reaches. That
// class derives from the row, so a write stores the edited object itself. A
// row without one is sealed.
//
// A struct has none: its members have setters, and a getter returns a copy. A
// row in a struct's list is replaced, not edited.
type updates map[*check.Decl]string

func updatesOf(s *check.Schema) updates {
	taken := map[string]bool{}
	for _, f := range s.Files {
		for _, d := range f.Decls {
			taken[f.Namespace+"."+d.Name] = true
		}
	}
	ups := updates{}
	var reach func(d *check.Decl)
	ofType := func(t check.Type) {
		for isList(t) {
			t = t.Args[0]
		}
		if isRow(t) {
			reach(t.Decl)
		}
	}
	reach = func(d *check.Decl) {
		if ups[d] != "" {
			return
		}
		name := d.Name + "Update"
		for taken[d.File.Namespace+"."+name] {
			name += "Model"
		}
		taken[d.File.Namespace+"."+name] = true
		ups[d] = name
		for _, m := range fields(d) {
			ofType(m.Type)
		}
		for _, a := range d.Arms {
			if a.Type != nil {
				ofType(*a.Type)
			}
		}
	}
	for _, f := range s.Files {
		for _, d := range f.Decls {
			if isCache(d) && !readOnly(d) && isClass(d) && d.Kind != check.DeclExtern {
				reach(d)
			}
		}
	}
	return ups
}

// typeOf is the class that edits d, from the global namespace.
func (ups updates) typeOf(d *check.Decl) string {
	return "global::" + d.File.Namespace + "." + ups[d]
}

// editable is t as a row that has an update class.
func (ups updates) editable(t check.Type) bool { return isRow(t) && ups[t.Decl] != "" }

// stored is a value a row holds in a field its update writes: a member, or a
// union's arm.
type stored struct {
	name  string // the property
	read  string // its type on the row
	typ   check.Type
	array bool   // a PragueArray
	start string // what null becomes, "" where null stays null or cannot be
	doc   string
}

func storedOf(d *check.Decl) []stored {
	var out []stored
	for _, m := range d.Members {
		if m.Kind == check.MemberAlias || m.Kind == check.MemberCompositeKey {
			continue
		}
		start := ""
		if nullMeansDefault(m) {
			start = or(defaultOf(m), initializer(d, m.Type))
		}
		out = append(out, stored{propertyName(d, m), fieldType(m), m.Type, isBytes(m.Type) || arrayOf(m), start, m.Doc})
	}
	return out
}

func (v stored) field() string { return backingField(v.name) }
func (v stored) open() string  { return "__open" + strings.TrimPrefix(v.name, "@") }

// writeUpdatable writes what lets a class derived from the row name edit it:
// a constructor that copies its fields, which that class can write, ToUpdate,
// and the call that moves open edits into the fields.
func writeUpdatable(b *strings.Builder, name, update string, values []stored, metadata bool) {
	fmt.Fprintf(b, `
    /// <summary>Creates a row to fill in an initializer.</summary>
    public %[1]s() { }

    private protected %[1]s(%[1]s row)
    {
`, name)
	for _, v := range values {
		fmt.Fprintf(b, "        %s = row.%s;\n", v.field(), v.field())
	}
	if metadata {
		b.WriteString("        __pragueMetadata__ = row.__pragueMetadata__;\n")
	}
	fmt.Fprintf(b, `    }

    /// <summary>A copy of this row to edit and write. A nested row or a list is copied when the edit first reads it.</summary>
    public %s ToUpdate()
    {
        __TakeEdits();
        return new(this);
    }

    /// <summary>For the cache, before a write: moves the lists and nested rows an update has opened into the row.</summary>
    [global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)]
    public virtual void __TakeEdits() { }
`, update)
}

func (ups updates) emit(d *check.Decl) string {
	var b strings.Builder
	b.WriteString("#nullable enable\n\n")
	for _, u := range usings(d) {
		if u != "MessagePack" {
			b.WriteString("using " + u + ";\n")
		}
	}
	fmt.Fprintf(&b, `
namespace %[1]s;

/// <summary>
/// A %[2]s to edit and write, from <see cref="%[3]s.ToUpdate">ToUpdate</see> or new.
/// A write stores this object: do not change it afterwards, and call ToUpdate on the stored row to edit again.
/// </summary>
public sealed partial class %[4]s : %[3]s
{
    /// <summary>Creates a row to fill.</summary>
    public %[4]s() { }

    internal %[4]s(%[3]s row) : base(row) { }
`, d.File.Namespace, see(d.Name), d.Name, ups[d])
	values := storedOf(d)
	if d.Kind == check.DeclUnion {
		values = unionValues(d)
	}
	var take strings.Builder
	types := map[string]string{}
	for _, v := range values {
		b.WriteString("\n")
		types[v.name] = ups.writeEdited(&b, &take, v)
	}
	for _, m := range d.Members {
		if m.Kind != check.MemberAlias {
			continue
		}
		to := keepName(keepOf(d, aliasTarget(d, m)), aliasTargetName(d, m))
		if types[to] == "" {
			continue // a composite key, which its parts set
		}
		b.WriteString("\n")
		writeDoc(&b, "    ", m.Doc)
		fmt.Fprintf(&b, "    public new %s %s { get => %s; set => %s = value; }\n", types[to], propertyName(d, m), to, to)
	}
	if take.Len() > 0 {
		b.WriteString("\n    /// <inheritdoc/>\n    public override void __TakeEdits()\n    {\n" + take.String() + "    }\n")
	}
	b.WriteString("}\n")
	return b.String()
}

// holds reports whether a value of type t can hold a row that is an update.
func (ups updates) holds(t check.Type, within ...*check.Decl) bool {
	switch {
	case isList(t):
		return ups.holds(t.Args[0], within...)
	case ups.editable(t):
		return true
	case t.Kind != check.TypeDecl || t.Decl == nil || t.Decl.Kind == check.DeclExtern || !emitsStruct(t.Decl) || slices.Contains(within, t.Decl):
		return false
	}
	return slices.ContainsFunc(fields(t.Decl), func(m *check.Member) bool {
		return ups.holds(m.Type, append(within, t.Decl)...)
	})
}

// takeWithin writes the statements that take the edits of every update inside
// expr, a value a row holds whole: a list's row, or one in a struct, may be an
// update the caller put there.
func (ups updates) takeWithin(b *strings.Builder, t check.Type, expr, indent string, depth int, within ...*check.Decl) {
	if !ups.holds(t, within...) {
		return
	}
	if ups.editable(t) {
		fmt.Fprintf(b, "%s%s?.__TakeEdits();\n", indent, expr)
		return
	}
	if t.Optional {
		held := fmt.Sprintf("held%d", depth)
		fmt.Fprintf(b, "%sif (%s is { } %s)\n%s{\n", indent, expr, held, indent)
		t.Optional = false
		ups.takeWithin(b, t, held, indent+"    ", depth+1, within...)
		b.WriteString(indent + "}\n")
		return
	}
	if isList(t) {
		item := fmt.Sprintf("item%d", depth)
		fmt.Fprintf(b, "%sforeach (var %s in %s.AsSpan())\n%s{\n", indent, item, expr, indent)
		ups.takeWithin(b, t.Args[0], item, indent+"    ", depth+1, within...)
		b.WriteString(indent + "}\n")
		return
	}
	for _, m := range fields(t.Decl) {
		ups.takeWithin(b, m.Type, expr+"."+propertyName(t.Decl, m), indent, depth, append(within, t.Decl)...)
	}
}

const marshal = "PragueCollectionsMarshal."

// writeEdited writes the property that edits v and, in take, what a write does
// with it. It returns the property's type.
//
// What an edit opens is a copy, held in a field of its own until the write.
// The write lets go of it, so that an edit after the write makes a new copy
// and does not reach the row the cache holds.
func (ups updates) writeEdited(b, take *strings.Builder, v stored) string {
	field, open := v.field(), v.open()
	optional := v.typ.Optional
	mark := ""
	if optional {
		mark = "?"
	}
	property := func(typ, body string) string {
		writeDoc(b, "    ", v.doc)
		fmt.Fprintf(b, "    public new %s %s%s", typ, v.name, body)
		return typ
	}
	holder := func(typ string) { fmt.Fprintf(b, "    private %s? %s;\n\n", typ, open) }

	switch {
	case v.array:
		item := "byte"
		if !isBytes(v.typ) {
			item = typeName(v.typ.Args[0])
		}
		holder(item + "[]")
		fmt.Fprintf(take, "        %s = null;\n", open)
		ups.takeWithin(take, v.typ, field, "        ", 0)
		if optional {
			return property(item+"[]?", fmt.Sprintf(`
    {
        get
        {
            if (%[2]s is null && %[1]s is { } held)
                %[1]s = %[3]sAsPragueArray(%[2]s = held.AsSpan().ToArray());
            return %[2]s;
        }
        set => %[1]s = (%[2]s = value) is { } items ? %[3]sAsPragueArray(items) : null;
    }
`, field, open, marshal))
		}
		return property(item+"[]", fmt.Sprintf(`
    {
        get
        {
            if (%[2]s is null)
                %[1]s = %[3]sAsPragueArray(%[2]s = %[1]s.AsSpan().ToArray());
            return %[2]s;
        }
        set => %[1]s = %[3]sAsPragueArray(%[2]s = value ?? []);
    }
`, field, open, marshal))

	case isList(v.typ):
		element := v.typ.Args[0]
		item := typeName(element)
		rows := ups.editable(element)
		edited, held := item, field
		if optional {
			held = "held"
		}
		opened := "new(" + held + ".AsSpan())"
		if rows {
			edited = ups.typeOf(element.Decl)
			if element.Optional {
				edited += "?"
			}
			opened = "__Edit" + strings.TrimPrefix(v.name, "@") + "(" + held + ")"
		}
		list := "PragueListUpdate<" + edited + ">"
		holder(list)
		if rows {
			fmt.Fprintf(b, `    private static %[1]s %[2]s(PragueList<%[3]s> from)
    {
        var rows = new %[1]s(from.Count);
        foreach (var row in from.AsSpan())
            rows.Add(row?.ToUpdate()!);
        return rows;
    }

`, list, "__Edit"+strings.TrimPrefix(v.name, "@"), item)
		}
		fmt.Fprintf(take, "        if (%s is { } edited%s)\n        {\n", open, strings.TrimPrefix(v.name, "@"))
		local := "edited" + strings.TrimPrefix(v.name, "@")
		edits := v.typ
		edits.Optional = false
		ups.takeWithin(take, edits, local, "            ", 0)
		taken := marshal + "TakeArray(" + local + ")"
		fmt.Fprintf(take, "            %s = %sAsPragueList<%s>(%s);\n            %s = null;\n        }\n", field, marshal, item, taken, open)
		if optional {
			return property(list+"?", fmt.Sprintf(`
    {
        get => %[2]s ??= %[1]s is { } held ? %[3]s : null;
        set
        {
            %[2]s = value;
            %[1]s = value is null ? null : default(PragueList<%[4]s>);
        }
    }
`, field, open, strings.Replace(opened, "new(", "new "+list+"(", 1), item))
		}
		return property(list, fmt.Sprintf(" { get => %s ??= %s; set => %s = value ?? new(); }\n", open, opened, open))

	case ups.editable(v.typ):
		typ := ups.typeOf(v.typ.Decl)
		holder(typ)
		fmt.Fprintf(take, "        %s?.__TakeEdits();\n        %s = null;\n", open, open)
		dot, set := ".", "value ?? new()"
		if optional {
			dot, set = "?.", "value"
		}
		return property(typ+mark, fmt.Sprintf(`
    {
        get
        {
            if (%[2]s is null)
                %[1]s = %[2]s = %[1]s%[3]sToUpdate();
            return %[2]s;
        }
        set => %[1]s = %[2]s = %[4]s;
    }
`, field, open, dot, set))
	}
	ups.takeWithin(take, v.typ, field, "        ", 0)
	set := "value"
	if v.start != "" {
		set = "value ?? " + v.start
	}
	return property(v.read, fmt.Sprintf(" { get => %s; set => %s = %s; }\n", field, field, set))
}
