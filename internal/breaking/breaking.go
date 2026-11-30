// Package breaking compares a schema against a baseline and reports every
// change that breaks someone: a running reader (wire) or a consumer's compile
// (source). It is `buf breaking` for protop, with docs/spec/protop/versioning.md's
// verdict table as its rules.
//
// Declarations match by namespace and name, fields by tag, enum arms by name
// and number, union arms by name. Views are left out: a view is the consumer's
// own, pinned to its source's tags, so a change to one breaks nobody else, and
// a change to its source is reported at the source.
//
// Additions are never breaking: a new tag, a new declaration, a new enum arm, a
// new reservation, `T?` narrowed to `T`.
package breaking

import (
	"fmt"
	"slices"
	"strings"

	"github.com/praguedb/praguec/internal/check"
	"github.com/praguedb/praguec/internal/diag"
	"github.com/praguedb/praguec/internal/source"
)

// Level is which breaks to report.
type Level int

const (
	// Source reports everything: what breaks a running reader and what breaks
	// only a consumer's compile. It is the default, as buf's FILE is.
	Source Level = iota
	// Wire reports only what breaks a running reader.
	Wire
)

// ParseLevel reads --level.
func ParseLevel(s string) (Level, bool) {
	switch s {
	case "source":
		return Source, true
	case "wire":
		return Wire, true
	}
	return Source, false
}

// wireCodes are the codes a running reader feels. Everything else is source.
var wireCodes = map[diag.Code]bool{
	diag.DeclarationKindChanged:   true,
	diag.FieldTypeChanged:         true,
	diag.FieldPresenceWidened:     true,
	diag.FieldTagChanged:          true,
	diag.ReservationRemoved:       true,
	diag.KeyChanged:               true,
	diag.EnumMemberRemoved:        true,
	diag.EnumMemberRenumbered:     true,
	diag.EnumBackingChanged:       true,
	diag.UnionArmRemoved:          true,
	diag.UnionArmTypeChanged:      true,
	diag.UnionDiscriminantChanged: true,
	diag.EnrichmentChanged:        true,
	diag.TopicChanged:             true,
}

// IsWire reports whether code is a wire break.
func IsWire(code diag.Code) bool { return wireCodes[code] }

// Compare raises into bag every break from base to cur at level. A change to
// something that still exists is reported where it is now; a removal, where it
// was in the baseline.
func Compare(base, cur *check.Schema, level Level, bag *diag.Bag) {
	c := &comparer{level: level, bag: bag}
	was, now := index(base), index(cur)
	for _, name := range sortedKeys(was) {
		o := was[name]
		n, ok := now[name]
		if !ok {
			c.raise(o.File.Source, diag.DeclarationRemoved, o.NameSpan,
				"%s `%s` is gone; every consumer naming it stops compiling", o.Kind, name)
			continue
		}
		c.decl(o, n)
	}
}

type comparer struct {
	level Level
	bag   *diag.Bag
}

func (c *comparer) raise(f *source.File, code diag.Code, span source.Span, format string, args ...any) {
	if c.level == Wire && !wireCodes[code] {
		return
	}
	c.bag.In(f).Raise(code, span, format, args...)
}

func (c *comparer) decl(o, n *check.Decl) {
	at := n.File.Source
	if o.Kind != n.Kind {
		c.raise(at, diag.DeclarationKindChanged, n.NameSpan,
			"`%s` was a %s and is a %s; its identity and its wire shape both changed", n.Name, o.Kind, n.Kind)
		return
	}
	// A view inherits its table's topic, so the table reports it once.
	// One added where there was none is the schema's: nobody read it before.
	if n.Kind == check.DeclTable && o.Topic != "" && o.Topic != n.Topic {
		is := "on no topic"
		if n.Topic != "" {
			is = fmt.Sprintf("on %q", n.Topic)
		}
		c.raise(at, diag.TopicChanged, n.NameSpan,
			"`%s` was on topic %q and is %s; a consumer and a producer on different versions no longer see each other's rows",
			n.Name, o.Topic, is)
	}
	switch n.Kind {
	case check.DeclEnum:
		c.enum(o, n)
	case check.DeclUnion:
		c.union(o, n)
	default:
		c.fields(o, n)
	}
}

func (c *comparer) enum(o, n *check.Decl) {
	at := n.File.Source
	if backing(o) != backing(n) {
		c.raise(at, diag.EnumBackingChanged, n.NameSpan,
			"`%s` was backed by %s and is backed by %s", n.Name, backing(o), backing(n))
	}
	for _, om := range o.EnumMembers {
		nm := enumByName(n, om.Name)
		switch {
		case nm != nil && nm.Number != om.Number:
			c.raise(at, diag.EnumMemberRenumbered, nm.Span,
				"`%s.%s` was %d and is %d; the number is the value on the wire, so old bytes read as another arm",
				n.Name, om.Name, om.Number, nm.Number)
		case nm != nil:
		case enumByNumber(n, om.Number) != nil:
			nm = enumByNumber(n, om.Number)
			c.raise(at, diag.EnumMemberRenamed, nm.Span,
				"`%s.%s` is now `%s`; the value %d is unchanged on the wire, but consumers name the arm",
				n.Name, om.Name, nm.Name, om.Number)
		default:
			c.raise(o.File.Source, diag.EnumMemberRemoved, om.Span,
				"`%s.%s` (%d) is gone; a value an older producer writes has no arm to read into",
				n.Name, om.Name, om.Number)
		}
	}
	for _, r := range o.Reserved {
		for v := r.Lo.Value; v <= r.Hi.Value && v-r.Lo.Value < 1<<16; v++ {
			if reserves(n, v) {
				continue
			}
			span := n.NameSpan
			if m := enumByNumber(n, v); m != nil {
				span = m.Span
			}
			c.raise(at, diag.ReservationRemoved, span,
				"value %d of `%s` was reserved and is not; a retired value stays retired, or an old producer's value reads as the new arm",
				v, n.Name)
		}
	}
}

func (c *comparer) union(o, n *check.Decl) {
	at := n.File.Source
	if qualified(o.Discriminant) != qualified(n.Discriminant) {
		c.raise(at, diag.UnionDiscriminantChanged, n.NameSpan,
			"`%s` was a union of `%s` and is one of `%s`; every frame's kind means something else",
			n.Name, qualified(o.Discriminant), qualified(n.Discriminant))
		return
	}
	for _, oa := range o.Arms {
		na := armByName(n, oa.Name)
		if na == nil {
			c.raise(o.File.Source, diag.UnionArmRemoved, oa.Span,
				"`%s` lost the arm `%s`; a frame carrying it has nothing to decode into", n.Name, oa.Name)
			continue
		}
		if was, is := optType(oa.Type), optType(na.Type); was != is {
			c.raise(at, diag.UnionArmTypeChanged, na.Span,
				"`%s.%s` carried %s and carries %s", n.Name, oa.Name, was, is)
		}
	}
}

func (c *comparer) fields(o, n *check.Decl) {
	at := n.File.Source
	tagless := pairTagless(o, n)
	for _, om := range o.Members {
		if om.Kind == check.MemberAlias {
			if n.Member(om.Name) == nil {
				c.raise(o.File.Source, diag.FieldRemoved, om.Span,
					"the alias `%s.%s` is gone; consumers compile against it", n.Name, om.Name)
			}
			continue
		}
		var nm *check.Member
		if om.HasTag() {
			nm = byTag(n, om.Tag)
		} else {
			nm = tagless[om]
		}
		if nm == nil {
			c.removed(o, n, om)
			continue
		}
		if om.Kind != nm.Kind || typeOf(om) != typeOf(nm) {
			c.raise(at, diag.FieldTypeChanged, nm.Span,
				"%s of `%s` held %s and holds %s; a reader decodes the old bytes as the new type",
				slot(om), n.Name, typeOf(om), typeOf(nm))
			continue
		}
		if om.Kind == check.MemberField && !om.Type.Optional && nm.Type.Optional {
			c.raise(at, diag.FieldPresenceWidened, nm.Span,
				"`%s.%s` was %s and is %s; a reader that expected a value gets nil",
				n.Name, nm.Name, typeOf(om), typeOf(nm)+"?")
		}
		if om.Name != nm.Name {
			c.raise(at, diag.FieldRenamed, nm.Span,
				"%s of `%s` was `%s` and is `%s`; the wire is unchanged, but consumers compile against the name",
				slot(om), n.Name, om.Name, nm.Name)
		}
		if was, is := enrichment(om), enrichment(nm); was != is {
			c.raise(at, diag.EnrichmentChanged, nm.Span,
				"`%s.%s` was written from %s and is written from %s", n.Name, nm.Name, was, is)
		}
	}

	for _, r := range o.Reserved {
		for tag := r.Lo.Value; tag <= r.Hi.Value && tag-r.Lo.Value < 1<<16; tag++ {
			if reserves(n, tag) {
				continue
			}
			span := n.NameSpan
			if m := byTag(n, tag); m != nil {
				span = m.Span
			}
			c.raise(at, diag.ReservationRemoved, span,
				"tag %d of `%s` was reserved and is not; a reserved tag stays retired, or a reader of old data misreads the new member",
				tag, n.Name)
		}
	}

	if was, is := keyOf(o), keyOf(n); was != is {
		span := n.NameSpan
		if n.Key != nil {
			span = n.Key.Span
		}
		c.raise(at, diag.KeyChanged, span,
			"`%s` was keyed by %s and is keyed by %s; cached entries no longer match and the message key moves",
			n.Name, was, is)
	}
}

// removed reports a member the version no longer holds: moved, if the name
// is still there at another tag; removed, otherwise. A tagless member, one a
// header or the timestamp writes, holds no tag to move or to reserve.
func (c *comparer) removed(o, n *check.Decl, om *check.Member) {
	moved := n.Member(om.Name)
	if moved != nil && moved.Kind == om.Kind && om.HasTag() && moved.HasTag() && moved.Tag != om.Tag {
		c.raise(n.File.Source, diag.FieldTagChanged, moved.Span,
			"`%s.%s` moved from %s to tag %d; a reader looks where the producer no longer writes",
			n.Name, om.Name, slot(om), moved.Tag)
		return
	}
	if !om.HasTag() {
		if moved != nil && moved.Kind == om.Kind && enrichment(moved) == enrichment(om) {
			return // it gained a tag: still written from the message, now on the wire too
		}
		c.raise(o.File.Source, diag.FieldRemoved, om.Span,
			"`%s.%s` (written from %s) is gone; every view listing it stops compiling",
			n.Name, om.Name, enrichment(om))
		return
	}
	hint := fmt.Sprintf("; reserve it with `reserved %d;` so the tag is never reused", om.Tag)
	if reserves(n, om.Tag) {
		hint = ""
	}
	c.raise(o.File.Source, diag.FieldRemoved, om.Span,
		"`%s.%s` (tag %d) is gone; no running reader breaks, but every view listing it stops compiling%s",
		n.Name, om.Name, om.Tag, hint)
}

// slot names where a member lives on the message: its tag, or for a tagless
// member the header or the timestamp that writes it.
func slot(m *check.Member) string {
	if m.HasTag() {
		return fmt.Sprintf("tag %d", m.Tag)
	}
	return "the member written from " + enrichment(m)
}

// pairTagless pairs the tagless members of o and n, the ones that exist only
// to hold a Kafka header or the message timestamp. They have no tag, so they
// cannot be paired by one; a header's identity on the wire is its key. They
// pair by header key, then by the timestamp, then, for a header renamed on
// the same member, by name.
func pairTagless(o, n *check.Decl) map[*check.Member]*check.Member {
	var olds, news []*check.Member
	for _, m := range o.Members {
		if m.Kind != check.MemberAlias && !m.HasTag() {
			olds = append(olds, m)
		}
	}
	for _, m := range n.Members {
		if m.Kind != check.MemberAlias && !m.HasTag() {
			news = append(news, m)
		}
	}
	pairs := map[*check.Member]*check.Member{}
	taken := map[*check.Member]bool{}
	match := func(same func(om, nm *check.Member) bool) {
		for _, om := range olds {
			if pairs[om] != nil {
				continue
			}
			for _, nm := range news {
				if !taken[nm] && same(om, nm) {
					pairs[om], taken[nm] = nm, true
					break
				}
			}
		}
	}
	match(func(om, nm *check.Member) bool {
		return om.Header != nil && nm.Header != nil && om.Header.Name == nm.Header.Name
	})
	match(func(om, nm *check.Member) bool { return om.FromTimestamp && nm.FromTimestamp })
	match(func(om, nm *check.Member) bool { return om.Name == nm.Name })
	return pairs
}

// index is every declaration a break can be about, by qualified name.
func index(s *check.Schema) map[string]*check.Decl {
	out := map[string]*check.Decl{}
	if s == nil {
		return out
	}
	for _, f := range s.Files {
		for _, d := range f.Decls {
			if d.Kind != check.DeclView {
				out[qualified(d)] = d
			}
		}
	}
	return out
}

func qualified(d *check.Decl) string {
	if d == nil {
		return "nothing"
	}
	if d.File == nil || d.File.Namespace == "" {
		return d.Name
	}
	return d.File.Namespace + "." + d.Name
}

func sortedKeys(m map[string]*check.Decl) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	slices.Sort(out)
	return out
}

func backing(d *check.Decl) string {
	if d.Backing == "" {
		return "int32"
	}
	return d.Backing
}

func enumByName(d *check.Decl, name string) *check.EnumMember {
	for _, m := range d.EnumMembers {
		if m.Name == name {
			return m
		}
	}
	return nil
}

func enumByNumber(d *check.Decl, n uint64) *check.EnumMember {
	for _, m := range d.EnumMembers {
		if m.Number == n {
			return m
		}
	}
	return nil
}

func armByName(d *check.Decl, name string) *check.UnionArm {
	for _, a := range d.Arms {
		if a.Name == name {
			return a
		}
	}
	return nil
}

// byTag is the member holding tag. Only a tagged member holds one: the
// tagless members all read 0, and pairing them by it would match them
// arbitrarily; pairTagless pairs those.
func byTag(d *check.Decl, tag uint64) *check.Member {
	if tag == 0 {
		return nil
	}
	for _, m := range d.Members {
		if m.Tag == tag && m.Kind != check.MemberAlias {
			return m
		}
	}
	return nil
}

func reserves(d *check.Decl, tag uint64) bool {
	for _, r := range d.Reserved {
		if r.Contains(tag) {
			return true
		}
	}
	return false
}

// typeOf is a member's wire type, presence aside: a composite key is the tags
// of its parts, everything else its type.
func typeOf(m *check.Member) string {
	if m.Kind == check.MemberCompositeKey {
		// A part is where it lives on the message: its tag, or, untagged,
		// the header or timestamp that writes it, which all read tag 0.
		tags := make([]string, len(m.Parts))
		for i, p := range m.Parts {
			tags[i] = fmt.Sprint(p.Tag)
			if !p.HasTag() {
				tags[i] = enrichment(p)
			}
		}
		return "key(" + strings.Join(tags, ", ") + ")"
	}
	if m.IsBin() {
		// bin 16 and the 36-character string are different bytes.
		return typeText(m.Type) + " [bin]"
	}
	return typeText(m.Type)
}

// typeText is a type's canonical spelling: declarations fully qualified, a
// collection's arguments with their presence, the member's own presence left
// to FieldPresenceWidened.
func typeText(t check.Type) string {
	switch t.Kind {
	case check.TypeDecl:
		return qualified(t.Decl)
	case check.TypeCollection:
		args := make([]string, len(t.Args))
		for i, a := range t.Args {
			args[i] = typeText(a)
			if a.Optional {
				args[i] += "?"
			}
		}
		return t.Name + "<" + strings.Join(args, ", ") + ">"
	}
	if t.Precision != 0 {
		return fmt.Sprintf("%s(%d)", t.Name, t.Precision)
	}
	return t.Name
}

func optType(t *check.Type) string {
	if t == nil {
		return "nil"
	}
	s := typeText(*t)
	if t.Optional {
		s += "?"
	}
	return s
}

// keyOf is a declaration's identity as tags: the order is part of it, because
// the key's bytes are its parts in order.
func keyOf(d *check.Decl) string {
	if d.Key == nil {
		return "nothing"
	}
	if d.Key.Kind == check.MemberCompositeKey {
		return typeOf(d.Key)
	}
	return slot(d.Key)
}

func enrichment(m *check.Member) string {
	switch {
	case m.FromTimestamp:
		return "the message timestamp"
	case m.Header != nil:
		return fmt.Sprintf("the header %q", m.Header.Name)
	}
	return "its value alone"
}
