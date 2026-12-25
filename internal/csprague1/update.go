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
// A struct has none: a getter returns a copy of it, which is changed and set.
// The rows it holds have one, because they can hold an open edit too.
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
	structs := map[*check.Decl]bool{}
	var ofType func(t check.Type)
	ofType = func(t check.Type) {
		for isList(t) {
			t = t.Args[0]
		}
		switch {
		case isRow(t):
			reach(t.Decl)
		case t.Kind == check.TypeDecl && t.Decl != nil && t.Decl.Kind != check.DeclExtern && emitsStruct(t.Decl) && !structs[t.Decl]:
			structs[t.Decl] = true
			for _, m := range fields(t.Decl) {
				ofType(m.Type)
			}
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
func (v stored) open() string  { return "__open" + bare(v.name) }

// writeUpdatable writes what lets a class derived from the row name edit it:
// a constructor that copies its fields, which that class can write, ToUpdate,
// and the calls that move open edits into the fields.
func (ups updates) writeUpdatable(b *strings.Builder, name, update string, values []stored, metadata bool) {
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
        __CloseEdits();
        return new(this);
    }

    /// <summary>For an update: moves the lists and nested rows it has opened into the row, and lets go of them.</summary>
    private protected virtual void __CloseEdits() { }
`, update)
	ups.writeTake(b, values)
}

// writeTake writes the call a cache makes before it stores a row. The row may
// be an update, or hold one that its creator put there, and each may have
// lists open.
func (ups updates) writeTake(b *strings.Builder, values []stored) {
	t := taker{ups: ups}
	b.WriteString(`
    /// <summary>For the cache, before a write: closes the edits of this row and of every row in it.</summary>
    [global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)]
    public void __TakeEdits()
    {
        __CloseEdits();
`)
	for _, v := range values {
		t.take(b, v.typ, v.field(), "        ")
	}
	b.WriteString("    }\n")
	for i := 0; i < len(t.structs); i++ { // a struct's members may reach another
		d := t.structs[i]
		fmt.Fprintf(b, "\n    private static void %s(in %s value)\n    {\n", t.method(d), qualified(d))
		for _, m := range fields(d) {
			t.take(b, m.Type, "value."+propertyName(d, m), "        ")
		}
		b.WriteString("    }\n")
	}
}

// taker writes the walk over what a row holds. A struct has a method of its
// own, because one may hold a list of itself.
type taker struct {
	ups     updates
	locals  int
	structs []*check.Decl
}

func (t *taker) method(d *check.Decl) string {
	return fmt.Sprintf("__Take%s%d", d.Name, slices.Index(t.structs, d))
}

func (t *taker) local() string {
	t.locals++
	return fmt.Sprintf("held%d", t.locals)
}

func (t *taker) take(b *strings.Builder, typ check.Type, expr, indent string) {
	switch {
	case !t.ups.holds(typ):
	case t.ups.editable(typ):
		fmt.Fprintf(b, "%s%s?.__TakeEdits();\n", indent, expr)
	case typ.Optional:
		held := t.local()
		fmt.Fprintf(b, "%sif (%s is { } %s)\n%s{\n", indent, expr, held, indent)
		typ.Optional = false
		t.take(b, typ, held, indent+"    ")
		b.WriteString(indent + "}\n")
	case isList(typ):
		held := t.local()
		fmt.Fprintf(b, "%sforeach (var %s in %s.AsSpan())\n%s{\n", indent, held, expr, indent)
		t.take(b, typ.Args[0], held, indent+"    ")
		b.WriteString(indent + "}\n")
	default:
		if !slices.Contains(t.structs, typ.Decl) {
			t.structs = append(t.structs, typ.Decl)
		}
		fmt.Fprintf(b, "%s%s(%s);\n", indent, t.method(typ.Decl), expr)
	}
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
/// A write or a ToUpdate ends the lists read before it, which then throw: read them again.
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
	var closes strings.Builder
	types := map[string]string{}
	for _, v := range values {
		b.WriteString("\n")
		types[v.name] = ups.writeEdited(&b, &closes, v)
	}
	for _, m := range d.Members {
		if m.Kind != check.MemberAlias {
			continue
		}
		to := aliasTo(d, m)
		if types[to] == "" {
			continue // a composite key, which its parts set
		}
		b.WriteString("\n")
		writeDoc(&b, "    ", m.Doc)
		fmt.Fprintf(&b, "    public new %s %s { get => this.%s; set => this.%s = value; }\n", types[to], propertyName(d, m), to, to)
	}
	if closes.Len() > 0 {
		b.WriteString("\n    /// <inheritdoc/>\n    private protected override void __CloseEdits()\n    {\n" + closes.String() + "    }\n")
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

const marshal = "PragueCollectionsMarshal."

// writeEdited writes the property that edits v and, in closes, what moves the
// edit into the row. It returns the property's type.
//
// What an edit opens is a copy, held in a field of its own. Closing lets go of
// it, so that an edit after a write makes a new copy and does not reach the
// row the cache holds.
func (ups updates) writeEdited(b, closes *strings.Builder, v stored) string {
	field, open, name := v.field(), v.open(), bare(v.name)
	optional := v.typ.Optional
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
		fmt.Fprintf(closes, "        %s = null;\n", open)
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
		edited, copied := item, "new PragueListUpdate<"+item+">(%s.AsSpan())"
		if ups.editable(element) {
			edited, copied = ups.typeOf(element.Decl), "__Edit"+name+"(%s)"
			if element.Optional {
				edited += "?"
			}
		}
		list := "PragueListUpdate<" + edited + ">"
		holder(list)
		if ups.editable(element) {
			fmt.Fprintf(b, `    private static %[1]s __Edit%[2]s(PragueList<%[3]s> from)
    {
        var rows = new %[1]s(from.Count);
        foreach (var row in from.AsSpan())
            rows.Add(row?.ToUpdate()!);
        return rows;
    }

`, list, name, item)
		}
		fmt.Fprintf(closes, `        if (%[1]s is { } edited%[2]s)
        {
            %[3]s = %[4]sAsPragueList<%[5]s>(%[4]sTakeArray(edited%[2]s));
            %[1]s = null;
        }
`, open, name, field, marshal, item)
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
`, field, open, fmt.Sprintf(copied, "held"), item))
		}
		return property(list, fmt.Sprintf(" { get => %[1]s ??= %[2]s; set => %[1]s = value ?? new(); }\n", open, fmt.Sprintf(copied, field)))

	case ups.editable(v.typ):
		typ := ups.typeOf(v.typ.Decl)
		holder(typ)
		fmt.Fprintf(closes, "        %s = null;\n", open)
		// The row's own property gives an empty row where the field is null.
		shown, copied, set := typ, "base."+v.name+".ToUpdate()", "value ?? new()"
		if optional {
			shown, copied, set = typ+"?", field+"?.ToUpdate()", "value"
		}
		return property(shown, fmt.Sprintf(`
    {
        get
        {
            if (%[2]s is null)
                %[1]s = %[2]s = %[3]s;
            return %[2]s;
        }
        set => %[1]s = %[2]s = %[4]s;
    }
`, field, open, copied, set))
	}
	set := "value"
	if v.start != "" {
		set = "value ?? " + v.start
	}
	return property(v.read, fmt.Sprintf(" { get => %s; set => %s = %s; }\n", field, field, set))
}
