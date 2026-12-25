// Package check turns the parsed files of a program into one schema model.
//
// The frontend produces one AST per file, faithful to what was written and
// resolving nothing: a type is a name, a view's source is a name, and whether
// either names anything is a question about a whole program rather than about
// one file. This package answers those questions once, and every backend sees
// the answer instead of the tree.
//
// The model inverts the AST's shape deliberately. The AST makes its
// declarations four unrelated types and has every reader type-switch, because a
// parser writes what the grammar says and the four bodies have little in
// common. A backend asks the opposite kind of question -- is this a table, what
// is this member's tag, what does this type resolve to -- so here a declaration
// is one struct with a kind, and the kind is a field rather than a Go type.
//
// The conventions are the frontend's, unchanged: diagnostics are collected and
// never thrown, codes are stable, positions come from spans, and a result is
// partial rather than absent. An unresolved type is a type whose kind says so,
// not a nil that every caller has to guard.
package check

import (
	"strings"

	"github.com/praguedb/praguec/internal/source"
	"github.com/praguedb/praguec/internal/syntax"
)

// Schema is every file of one program, resolved.
//
// Files are in the order of the import strings they are known by, sorted, and
// not in the order the caller's map happened to iterate. A compiler that
// reported its diagnostics in a different order on every run would be unusable
// in a build log, and the map the checker is handed has no order at all.
type Schema struct {
	Files []*File
}

// File returns the file known by path, or nil.
func (s *Schema) File(path string) *File {
	for _, f := range s.Files {
		if f.Path == path {
			return f
		}
	}
	return nil
}

// File is one resolved source file.
type File struct {
	// Path is the import string this file is known by within the set -- the
	// key the caller supplied it under, and what another file writes to import
	// it.
	Path string

	// Source is the text spans in this file index into. Every diagnostic about
	// this file is rendered against it, and a message that quotes a position in
	// another file computes it from that file's own.
	Source *source.File

	// Namespace is the file's `namespace A.B.C;`, dotted. Every file has one:
	// a file without is PRAGUEC0104 at the parser, and the checker does not run
	// on a file that failed to parse.
	Namespace string

	// Imports are the files this one imports, in source order, with the ones
	// that resolved to nothing left out. What a file can see is its own
	// declarations and these, and nothing else.
	Imports []*File

	// Decls are this file's declarations in source order.
	Decls []*Decl

	// Clients are this file's `client` declarations in source order. They
	// are not in Decls: a client declares no type, and a backend that emits
	// types never sees one.
	Clients []*Client

	byName map[string]*Decl
	scope  map[string]*Decl
}

// Decl returns the declaration this file declares under name, or nil. It does
// not look through imports: a file's own declarations are what it owns, and
// what it can *see* is a different question, asked at the point a name is
// resolved.
func (f *File) Decl(name string) *Decl { return f.byName[name] }

// DeclKind is which of protop's five declaration keywords a declaration was
// written with. Section 4 gives each of them a different identity, a different
// emission and a different answer to whether it can be referenced, and the
// model carries the keyword so that a backend can ask.
type DeclKind int

const (
	// DeclStruct is `struct Venue { ... }`: value semantics, no identity.
	DeclStruct DeclKind = iota
	// DeclRecord is `record StaticDataRef { ... }`: no identity either, and a
	// C# class rather than a C# struct.
	DeclRecord
	// DeclTable is `table Show { ... }`: the one declaration with a key,
	// and so the only one a relation can name.
	DeclTable
	// DeclView is `view SlimShow of Show { ... }`: a field subset of
	// one source, at that source's tags.
	DeclView
	// DeclEnum is `enum EventStatus { ... }`.
	DeclEnum
	// DeclUnion is `union SettingValue of SettingKind { ... }`: [arm, payload]
	// on the wire, the payload's type chosen by the arm.
	DeclUnion
	// DeclExtern is `extern struct SettingValue;`: a type written by hand,
	// named by schemas and never emitted. praguec cannot see into it.
	DeclExtern
)

func (k DeclKind) String() string {
	switch k {
	case DeclStruct:
		return "struct"
	case DeclRecord:
		return "record"
	case DeclTable:
		return "table"
	case DeclView:
		return "view"
	case DeclEnum:
		return "enum"
	case DeclUnion:
		return "union"
	case DeclExtern:
		return "hand-written type"
	}
	return "declaration"
}

// Decl is one resolved declaration.
type Decl struct {
	Kind DeclKind
	Name string

	// File is where the declaration was written, which is what lets a
	// diagnostic in one file quote a position in another.
	File *File

	// Members are the declaration's members in source order. A view's are
	// expanded: one entry per line of the view body, each carrying the tag,
	// type and presence of the source member it selects.
	Members []*Member

	// Key is the member that carries the declaration's identity, or nil. A
	// table's is the `key` it declares; a view's is whichever member it
	// inherited from its source's key, because section 4 says a view's identity
	// is the source's -- and nil when the view does not select it, which is a
	// view that cannot be cached by key and is not this milestone's to
	// diagnose.
	Key *Member

	// Of is the declaration a view is a view of, and nil on everything else.
	Of *Decl

	// Reserved are the tag ranges `reserved` retires, in source order.
	Reserved []syntax.ReservedRange

	// Doc is the `///` block written above the declaration, "" where none
	// was. It is the text as written, which may be C#'s XML doc format; each
	// backend renders it its own way (see the doc package).
	Doc string

	// Topic is a table's `[topic("...")]`, and on a view the topic of the
	// table it is a view of. Empty where none was written.
	Topic string
	// ExternStruct is an extern's `struct` shape: the hand-written type is a
	// value type. An extern `record` is a class.
	ExternStruct bool
	// Spellings is an extern's name for its type in each backend that
	// gives one, by `cs`, `go` and `rust`. A backend with none spells the
	// extern's own name, in the namespace or package it is declared in.
	Spellings map[string]string
	// TopicDoc is `[topic("x", doc: "...")]`'s text, the doc a backend
	// gives the constant naming the topic; nil for its own, "" for none.
	TopicDoc *string
	// TopicConst is `[topic("x", const: "Name")]`'s name for that
	// constant; empty for the backend's own.
	TopicConst string

	// Names is an enum's `[names("...")]`: the class C# writes its lookup
	// tables into. Empty where none was written.
	Names string
	// Readonly is `[readonly]` on a struct: an immutable value, built through
	// a constructor over its members.
	Readonly bool

	// Cached is set on a table or view some client lists: the consumer loads
	// it into a cache, so a backend emits it as one.
	Cached bool

	// EmbeddedOnly is set on a table that other declarations hold as a
	// member and that nothing in the run uses as a table: no topic, no client
	// consuming or producing it, no relation pointing at it and no view over
	// it. A backend emits it as a plain record, without its cache machinery.
	EmbeddedOnly bool

	// Produced is set on a table some client of the run produces. A cached
	// table no client produces is read-only to the services that load it.
	Produced bool

	// Backing is the integer scalar an enum's `: scalar` named, "" where none
	// was written. The empty default is int32 everywhere the word is spelled,
	// so every schema written before widening checks and emits as it did.
	Backing string

	// EnumMembers are an enum's arms in source order, and nil on everything
	// else. An arm's number is a value on the wire rather than a position in an
	// array, which is why 0 is legal here and is not a tag.
	EnumMembers []*EnumMember

	// Discriminant is the enum a union's arm is an arm of, and Arms are the
	// arms it gives a payload, in source order. Both nil outside a union.
	Discriminant *Decl
	Arms         []*UnionArm

	// Annotations are carried through verbatim, in source order. praguec does
	// not know what a backend's annotation means and is not entitled to an
	// opinion; the backend that reads them is the one that checks them.
	Annotations []*syntax.Annotation

	// Span is the declaration entire, keyword to closing brace, and NameSpan is
	// the name alone.
	//
	// Both, because a diagnostic about a declaration is one of two kinds and
	// they want different underlines. One is about the declaration as a thing
	// -- what it contains, where it sits -- and points at the whole of it. The
	// other is about its NAME: two declarations arguing over one, or a name the
	// language already holds. The whole span there underlines three lines of
	// which one word is at fault, and the caret clamps to the first line, so
	// the render is less wrong than the span and the defect survives a reading.
	Span     source.Span
	NameSpan source.Span

	byName map[string]*Member
}

// Member returns the member this declaration holds under name, or nil. For a
// view the name is the view's -- `event_id as id;` is looked up as `id`,
// because that is what the view calls it and the rename is the view's alone.
func (d *Decl) Member(name string) *Member { return d.byName[name] }

// Intern is whether a string member's decoded values are interned.
type Intern int

const (
	// InternDefault is a member with no `[intern]`: each backend's default.
	InternDefault Intern = iota
	// InternOn is `[intern]`.
	InternOn
	// InternOff is `[intern(false)]`.
	InternOff
)

// OptsOutOfInterning reports a string member, not a list, that is
// `[intern(false)]`: the one form C# can express, on the property.
func (m *Member) OptsOutOfInterning() bool {
	return m.Interned() == InternOff && m.Type.Kind == TypeScalar
}

// Interned is m's `[intern]`, or that of the member a view selects.
func (m *Member) Interned() Intern {
	for ; m != nil; m = m.From {
		if m.Intern != InternDefault {
			return m.Intern
		}
	}
	return InternDefault
}

// IsBin reports `[bin]` on m or on the member a view selects.
func (m *Member) IsBin() bool {
	for ; m != nil; m = m.From {
		if m.Bin {
			return true
		}
	}
	return false
}

// Client is `client BrandReader { consume SlimShow; produce Show; }`: the
// caches a service loads and the tables it writes. A backend emits the
// consumed members as the registration that subscribes to each one's topic.
type Client struct {
	Name string
	Doc  string
	File *File

	// Consumes are the members a `consume` line lists, resolved, in source
	// order: the caches the service loads. Each is a table, or a view of a
	// table that selects its key.
	Consumes []*Decl
	// Produces are the tables a `produce` line lists, in source order. No
	// backend emits anything for them yet; the check holds them to tables.
	Produces []*Decl

	Span     source.Span
	NameSpan source.Span
}

// UnionArm is one arm of a union: an arm of its enum, and the payload's type,
// nil when the payload is MessagePack nil.
type UnionArm struct {
	Name   string
	Number int64
	Type   *Type
	Doc    string
	Span   source.Span
}

// EnumMember is one arm of an enum.
type EnumMember struct {
	Name   string
	Number uint64
	Doc    string
	// Annotations are the arm's, carried through: `[cs: ...]` and protop's
	// own `[unlisted]`.
	Annotations []*syntax.Annotation
	// Unlisted is `[unlisted]`: the arm is left out of the enum's names
	// tables -- not in its arms, no name, never parsed.
	Unlisted bool
	Span     source.Span
}

// MemberKind is which shape of member a line of a body was.
type MemberKind int

const (
	// MemberField is a tagged member, `decimal(4)? live_limit_manual_single = 36;`.
	MemberField MemberKind = iota
	// MemberCompositeKey is `key key = 1 (event_id, ticket_type_id);`: a name over
	// members that keep their own ordinals, which spends an ordinal of its own.
	MemberCompositeKey
	// MemberAlias is `alias ticket_type_id = id;`: get and set passthrough, no
	// wire slot.
	MemberAlias
)

func (k MemberKind) String() string {
	switch k {
	case MemberCompositeKey:
		return "key"
	case MemberAlias:
		return "alias"
	}
	return "field"
}

// Member is one resolved member of a declaration.
type Member struct {
	Kind MemberKind

	// Name is what the declaration holding this member calls it, which for a
	// view member is the rename when there is one.
	Name string

	// Doc is the `///` block written above the member, or, on a view member
	// that wrote none, its source member's.
	Doc string

	// Type is resolved. A composite key has none: it is a name over other
	// members rather than a thing with a type of its own, and its kind is where
	// a backend learns that.
	Type Type

	// Tag is the member's position in the MessagePack array, or 0 for a member
	// that has no wire slot -- an alias, and a view member that selects one. A
	// tag is 1-based because a MessagePack key is tag - 1.
	//
	// A view member's tag is its source's. The view never has one of its own:
	// only the source extends the tag space, which is section 5's whole
	// argument and the reason a tag written in a view body is PRAGUEC0308.
	Tag uint64

	// Parts are the members a composite key names, in the order it names them,
	// and nil on every other kind. They are members rather than names because
	// the corpus's own composite key -- `key key = 1 (event_id, ticket_type_id)`
	// -- names an alias in its second part, and a backend reading the tuple
	// needs to arrive at the field the alias passes through to.
	Parts []*Member

	// Aliased is the member an alias passes through to, and nil on every other
	// kind.
	Aliased *Member

	// Relations are what the member's `[references(T)]` annotations resolved
	// to, with their cardinality derived. A member carries more than one only
	// if it was written more than once.
	Relations []*Relation

	// From is the source member a view member selects, and nil outside a view.
	// It is what a backend follows to answer a question the view does not hold
	// the answer to, and what makes the view's tag traceable to the declaration
	// that owns it.
	From *Member

	// Header is where `[header]` says the member is written from, and nil
	// when it is not. A view member inherits its source's: the producer names
	// the header, and a view renaming the member does not rename what is on
	// the message.
	Header *Header

	// FromTimestamp is `[from_timestamp]`: the member is written from the Kafka
	// message timestamp, in Unix milliseconds. A view member inherits it.
	FromTimestamp bool

	// Unique is `[unique]`: no two rows hold the same value. It is the
	// producer's fact, written on a table or record field, and a view member
	// inherits its source's.
	Unique bool

	// Index is how `[index]` says the view member is looked up, and IndexNone
	// when it is not. Only a view member has one: it is the consumer's. A bare
	// `[index]` is IndexUnique when the member is Unique and IndexMany
	// otherwise.
	Index IndexKind

	// Array is `[array]`: a list a backend spells as an array.
	Array bool
	// Bin is `[bin]`: a uuid whose wire is its 16 bytes, MessagePack bin in
	// Guid.ToByteArray order, not the 36-character string. Unlike [array]
	// it is the wire's fact, so a view member reads it through From; see
	// IsBin.
	Bin bool
	// Intern is `[intern]` or `[intern(false)]` on a string member. A view
	// member reads its source's through From; see Interned.
	Intern Intern
	// Default is `[default(...)]`'s literal as written, "" for none;
	// DefaultArm is the arm it names when the member is an enum.
	Default    string
	DefaultArm *EnumMember

	// Annotations are the member's own, verbatim and in source order. A view
	// member's are its own; the ones it inherits are on From, because section 6
	// has a view inherit the relations of the members it lists.
	Annotations []*syntax.Annotation

	Span source.Span
}

// IndexKind is the kind of lookup `[index]` builds over a view member.
type IndexKind int

const (
	IndexNone IndexKind = iota
	// IndexMany maps a value to every row holding it; `[index]` alone.
	IndexMany
	// IndexUnique maps a value to the one row holding it.
	IndexUnique
	// IndexRange orders rows by the value, for comparisons and ranges.
	IndexRange
)

// indexKinds are the kinds a view may name. Unique is not one: it follows
// from the source's `[unique]`, which a consumer cannot promise on its own.
var indexKinds = map[string]IndexKind{"many": IndexMany, "range": IndexRange}

// Header is a member written from a Kafka header after its value decodes. The
// member keeps its wire slot: a message without the header leaves what the
// value carried.
type Header struct {
	// Name is the header's key. `[header]` alone reads the header named as
	// Prague names the member, its PascalCase spelling; `[header("x")]` reads x.
	Name string
	// Doc is `[header("x", doc: "...")]`'s text, the doc a backend gives
	// the constant naming the header; nil for its own, "" for none.
	Doc *string
	// Const is `[header("x", const: "Name")]`'s name for that constant;
	// empty for the backend's own.
	Const string
	Span  source.Span
}

// Enriched reports whether anything on the Kafka message besides the value
// writes the member.
func (m *Member) Enriched() bool { return m.Header != nil || m.FromTimestamp }

// Pascal is how Prague spells a protop name: split on `_`, title-case each
// part. Every backend names members this way, and `[header]`'s default header
// name is defined by it, so it lives with the model rather than in a backend.
func Pascal(name string) string {
	var b strings.Builder
	b.Grow(len(name))
	for _, part := range strings.Split(name, "_") {
		if part == "" {
			continue
		}
		b.WriteString(strings.ToUpper(part[:1]))
		b.WriteString(strings.ToLower(part[1:]))
	}
	return b.String()
}

// HasTag reports whether the member occupies a slot on the wire. An alias does
// not, and neither does a view member that selects one.
func (m *Member) HasTag() bool { return m.Tag != 0 }

// TypeKind is what a type reference resolved to.
type TypeKind int

const (
	// TypeUnresolved is a type the checker could not resolve. It is a kind
	// rather than an absence so that a partial model is still walkable: a
	// diagnostic has already been raised, and bag.HasErrors is what stops a
	// backend from reading the model at all.
	TypeUnresolved TypeKind = iota
	// TypeScalar is one of protop's scalar keywords.
	TypeScalar
	// TypeDecl is a reference to a declaration in scope.
	TypeDecl
	// TypeCollection is `list<T>` or `map<K, V>` over resolved arguments.
	TypeCollection
)

// Type is a resolved type: a scalar, a declared type, or a collection over
// resolved arguments.
//
// Presence is a property of the type rather than of the field, which is what
// lets it compose: `list<Quote>?` is Optional on the outer type and `list<Quote?>`
// on the inner one.
type Type struct {
	Kind TypeKind

	// Name is the type as written -- the scalar keyword, the collection
	// keyword, or the declaration's name. It is kept on every kind so that a
	// message can quote what the user typed without a type switch.
	Name string

	// Decl is the declaration a TypeDecl resolves to, and nil otherwise.
	Decl *Decl

	// Args are a collection's arguments, resolved: one for a list, two for a
	// map. Arity is the parser's check, PRAGUEC0306.
	Args []Type

	// Precision is the N of `decimal(N)` and 0 on everything else. A decimal
	// without one is PRAGUEC0302 at the parser, so a resolved decimal always
	// carries a precision.
	Precision uint64

	// Optional is the trailing `?`.
	Optional bool

	Span source.Span
}

// Element is the type a narrowing applies to: the type itself, or what a
// collection holds. `SlimQuote quotes;` narrows a `list<Quote>` because what is
// narrowed is what the collection holds -- section 5 gives that member tag 26,
// and tag 26 in the corpus is `list<Quote> quotes`.
//
// A map's element is its value. Nothing reaches that yet: `map` is
// PRAGUEC0900 at the parser, so a file containing one never gets here.
//
// Which is also why taking the last argument rather than the first is
// untestable today. Every collection that arrives here is a `list`, which has
// exactly one argument, so the two read the same value and no fixture can tell
// them apart. It is written the right way round anyway, because the day `map`
// lands the difference between its last argument and its first is the
// difference between narrowing what the map holds and narrowing what it is
// indexed by.
func (t Type) Element() Type {
	if t.Kind == TypeCollection && len(t.Args) > 0 {
		return t.Args[len(t.Args)-1].Element()
	}
	return t
}

// Cardinality is how many of the declaring type relate to one of the target,
// derived from the key rather than declared, or, under
// Options.UniqueForeignKeys, from `[unique]` too. Section 6: a declared cardinality
// asserts a uniqueness nothing checks, and an unchecked assertion is worse than
// a missing one because code will trust it.
type Cardinality int

const (
	// ManyToOne is the answer whenever the key does not force the other one:
	// the foreign key is part of a composite, or in no key at all. It may be
	// one-to-one in truth with nothing in the schema saying so, which is what
	// "sound, not complete" means -- the rule declines to promise.
	ManyToOne Cardinality = iota
	// OneToOne is a foreign key that is the whole of the declaring type's key,
	// so the key itself enforces that there is exactly one, or one that the
	// producer says is unique, under Options.UniqueForeignKeys.
	OneToOne
)

func (c Cardinality) String() string {
	if c == OneToOne {
		return "one-to-one"
	}
	return "many-to-one"
}

// Relation is one `[references(T)]` resolved.
type Relation struct {
	// Target is the table the relation points at. A record has no identity and
	// cannot be one, which is PRAGUEC0318.
	Target *Decl

	// Cardinality is derived; see the type.
	Cardinality Cardinality

	// Join is the cache this relation joins: the member over Target that a
	// client consuming this declaration also consumes, a table or a view of
	// it. Nil when no client consumes both ends, and then a backend emits no
	// join. It is one per relation because a backend puts the join on the
	// type, so every client that consumes the declaration agrees on it.
	Join *Decl

	// Span is the annotation the relation was written as, whole. A relation
	// that resolved is a fact about the annotation rather than about the name
	// inside it -- what a backend asks is which annotation produced this -- so
	// the whole bracket is what is kept. A diagnostic about the TARGET does not
	// use this: it underlines the name, which syntax.Annotation.TextSpan is
	// what makes locatable.
	Span source.Span
}

// KeepCase reports whether annotations carry protop's `[keep_case]`, which
// says the names keep the case they were written with. It reads the
// annotation and nothing else, so a backend spelling a name asks here rather
// than re-parsing the text -- one copy of the rule, like IsScalar.
func KeepCase(annotations []*syntax.Annotation) bool {
	for _, a := range annotations {
		if a.Prefix == nil && strings.TrimSpace(a.Text) == syntax.KeepCaseAnnotation {
			return true
		}
	}
	return false
}
