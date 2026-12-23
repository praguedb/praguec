package csprague1

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/praguedb/praguec/internal/check"
)

// writeEnum emits the obvious thing, and nothing in the corpus checks it.
// `corpus/prague/SOURCE.md` lists the enum declarations among the types
// deliberately not copied, so there are zero enum declarations corpus-wide and
// this row has no oracle at all -- neither the shape below nor the trailing
// comma is held against anything. Whether an enum is open or closed on the wire
// is #23 and is untouched here: protop's arms carry numbers, and a number is
// what is written.
// backingType is an enum backing as C# spells it after `enum X :`. "" is the
// default, int, which is C#'s own default too -- so the emission omits it,
// the same way it omits nothing else it does not mean.
func backingType(backing string) string {
	if backing == "" {
		return "int"
	}
	if t, ok := scalars[backing]; ok {
		return t
	}
	return backing
}

func writeEnum(b *strings.Builder, d *check.Decl) {
	writeDoc(b, "", d.Doc)
	writeAnnotations(b, "", d.Annotations)
	b.WriteString("public enum ")
	b.WriteString(d.Name)
	// The backing spells the corpus's real widths -- `enum Currency : ushort`
	// emits `public enum Currency : ushort` -- so the shared enum's consumers
	// see the width the C# contracts actually carry. An enum written before
	// widening names none, and an enum with none emits none: C#'s own default
	// is int, which is protop's default backing too.
	if backing := backingType(d.Backing); backing != "int" {
		b.WriteString(" : ")
		b.WriteString(backing)
	}
	b.WriteString("\n{\n")
	keep := check.KeepCase(d.Annotations)
	for _, m := range d.EnumMembers {
		writeDoc(b, "    ", m.Doc)
		writeAnnotations(b, "    ", m.Annotations)
		b.WriteString("    ")
		b.WriteString(keepName(keep, m.Name))
		b.WriteString(" = ")
		b.WriteString(strconv.FormatUint(m.Number, 10))
		b.WriteString(",\n")
	}
	b.WriteString("}\n")
	if d.Names != "" {
		writeNames(b, d)
	}
}

// writeNames emits an enum's `[names("Class")]`: a static partial class of
// that name beside the enum, holding its lookup tables over every arm not
// `[unlisted]` -- the arms in the order the schema declares them, an arm's
// name, and a name's arm.
// An arm's name is its C# identifier, so `[keep_case]` names an arm as
// written. No reflection, no Enum.GetName, no allocation: a switch the
// compiler checks and a span switch over the literals.
//
// The members are private, under fixed names, and the class is partial: the
// public surface -- what the members are called and who sees them -- is the
// consumer's hand-written half, which wraps them. That keeps an existing
// package's API exactly as it was.
func writeNames(b *strings.Builder, d *check.Decl) {
	keep := check.KeepCase(d.Annotations)
	var arms []*check.EnumMember
	for _, m := range d.EnumMembers {
		if !m.Unlisted {
			arms = append(arms, m)
		}
	}
	arm := func(m *check.EnumMember) string { return d.Name + "." + keepName(keep, m.Name) }
	name := func(m *check.EnumMember) string {
		return strconv.Quote(strings.TrimPrefix(keepName(keep, m.Name), "@"))
	}

	// No summary: C# concatenates the summaries of a partial class's parts,
	// so the doc is the hand-written half's to give. CS1591 is held off for
	// the declaration here, in case that half gives none.
	fmt.Fprintf(b, "\n#pragma warning disable CS1591\npublic static partial class %s\n#pragma warning restore CS1591\n{\n", d.Names)
	// Read by the hand-written half; CS0414 would flag a private field
	// nothing in this file reads.
	b.WriteString("#pragma warning disable CS0414\n")
	fmt.Fprintf(b, "    private static readonly %s[] _all =\n    [\n", d.Name)
	for _, m := range arms {
		fmt.Fprintf(b, "        %s,\n", arm(m))
	}
	b.WriteString("    ];\n#pragma warning restore CS0414\n\n")

	fmt.Fprintf(b, "    private static string? ArmName(%s value) => value switch\n    {\n", d.Name)
	for _, m := range arms {
		fmt.Fprintf(b, "        %s => %s,\n", arm(m), name(m))
	}
	b.WriteString("        _ => null,\n    };\n\n")

	fmt.Fprintf(b, "    private static bool TryParseArm(global::System.ReadOnlySpan<char> name, out %s value)\n    {\n", d.Name)
	b.WriteString("        switch (name)\n        {\n")
	for _, m := range arms {
		fmt.Fprintf(b, "            case %s:\n                value = %s;\n                return true;\n", name(m), arm(m))
	}
	b.WriteString("        }\n        value = default;\n        return false;\n    }\n}\n")
}
