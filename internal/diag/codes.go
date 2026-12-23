package diag

import "fmt"

// Code identifies a kind of diagnostic. Codes are part of praguec's interface:
// they are what a changelog cites, what an editor filters on, and what a build
// script greps for. So a code that has shipped keeps its number forever, and a
// retired one is never reused for a different fact.
//
// Numbers are grouped by what the diagnostic is about, with room to grow inside
// each group:
//
//	0001-0099  lexical -- what the lexer alone can see
//	0100-0199  file structure -- revision, namespace
//	0200-0299  declarations
//	0300-0399  fields, types and tags
//	0400-0499  annotations
//	0900-0999  recognised by the spec, not yet implemented by this compiler
//	1000-1099  breaking changes, from `praguec breaking`
//
// The 0900 group is temporary by construction: every code in it is a promise
// that the construct is real, and each one is deleted rather than redefined
// when its milestone lands.
type Code int

// String renders the code in the stable PRAGUEC%04d form that appears in
// messages and in documentation.
//
// The prefix names the compiler, as CS does csc's and TS tsc's: the codes
// are praguec's, and protop is the language they are about. It was PROTOP
// until v0.1.0-rc.5 and changed before 0.1.0, the last point a change was
// free; the numbers did not move, and docs/research and docs/adr keep the
// old spelling as the record of their time.
func (c Code) String() string { return fmt.Sprintf("PRAGUEC%04d", int(c)) }

// Severity says what a diagnostic under this code does to the compile, and it
// is a property of the code rather than of the place that raises it.
//
// The code is the diagnostic's identity -- what a changelog cites, what an
// editor filters on, what a build script greps for, as this file opens by
// saying. A fact that stops the build where one stage reports it and is
// advisory where another does is not one fact, and a user filtering on
// PRAGUEC0303 has no way to say which of the two they meant. So the severity is
// written down once, beside the number: a shipped code keeps its number
// forever, and it keeps this too.
//
// It used to live at the call site, as the choice between Bag.Errorf and
// Bag.Warnf. That made a demotion one word in one file, invisible to every
// test -- and a demoted error means HasErrors reports false and praguec
// ACCEPTS a schema it exists to reject.
func (c Code) Severity() Severity { return severities[c] }

// severities names the codes that do not fail the compile. A code absent from
// it takes the zero Severity, which is Error, and the direction of that default
// is the point: a code added without a line here costs a build that stops when
// it could have carried on, which someone reports within the hour. Defaulting
// the other way would cost a schema accepted that should have been rejected,
// which nobody sees until the wire format is wrong.
//
// Every code praguec has today is an error -- nothing in protop is advisory
// yet, `map` included: the parser reports NotYetImplemented as an error, which
// is what makes the driver stop rather than hand a half-read file to a backend.
// The table is empty and is the place the first warning gets written down.
// KeepCaseSpellingNotKept is a warning: `[keep_case]` on a name whose written
// case Go cannot carry. A field the written case leaves lower-case is an
// unexported Go field, invisible to the decoder, so the Go emission falls
// back to its default spelling rather than drop the member's slot -- the
// schema said one thing, the emission spells another, and the schema's author
// should hear it. C# and Rust keep any case, so the warning names Go and only
// Go. Advisory because the output compiles and decodes; nothing on the wire
// is wrong.
//
// RelationViewAmbiguous is advisory: the relation is still a fact of the
// schema, and only which of a consumer's views the C# join should name is
// undecided, so the attribute is left out rather than the schema refused.
//
// IndexOnForeignKey is advisory: the index the member asked for exists, built
// from its key; only the annotation is idle.
//
// InheritDocUnresolved is advisory for the same reason: the element is
// dropped and the declaration is merely undocumented.
//
// MalformedDocComment and OrphanDocComment are advisory for the reason C#'s
// own compiler gives (ECMA-334 D.3.1): a doc comment that is not well-formed
// XML, or that documents nothing, is a warning there and the build goes on.
// Docs mean nothing on the wire, and refusing a schema over one would be
// stricter than the language whose format they are.
var severities = map[Code]Severity{
	KeepCaseSpellingNotKept: Warning,
	MalformedDocComment:     Warning,
	OrphanDocComment:        Warning,
	InheritDocUnresolved:    Warning,
	RelationViewAmbiguous:   Warning,
	IndexOnForeignKey:       Warning,
}

const (
	// UnterminatedBlockComment is a /* that reaches the end of the file.
	UnterminatedBlockComment Code = 1
	// UnterminatedString is a string literal closed by a newline or by the end
	// of the file rather than by a quote.
	UnterminatedString Code = 2
	// UnexpectedCharacter is a rune that begins no token in the language.
	UnexpectedCharacter Code = 3
	// IntegerOutOfRange is an integer literal too large to hold.
	IntegerOutOfRange Code = 4

	// MissingRevision is a file that does not stamp its dialect.
	MissingRevision Code = 100
	// RevisionNotFirst is a revision stamp that something precedes.
	RevisionNotFirst Code = 101
	// UnsupportedRevision is a dialect this compiler does not implement.
	UnsupportedRevision Code = 102
	// DuplicateRevision is a second revision stamp in one file.
	DuplicateRevision Code = 103
	// MissingNamespace is a file that declares no namespace.
	MissingNamespace Code = 104
	// DuplicateNamespace is a second namespace declaration in one file.
	DuplicateNamespace Code = 105
	// ImportNotInHeader is an import written below a declaration. What a file
	// depends on is a property of the whole file, not of the lines after it, so
	// the imports are grouped under the header where a reader finds them
	// without reading the file entire.
	ImportNotInHeader Code = 106

	// ImportNotFound is an import naming no file in the set the checker was
	// handed. Which files exist and where they came from is the distribution
	// model's question, not this one's: the checker is given a set and reports
	// an import that is not in it.
	ImportNotFound Code = 107

	// ImportAmbiguous is an import string that more than one include root
	// provides. The loader searches the roots in the order the user gave them,
	// so it always has a file it *could* take -- but which root should win when
	// two answer is praguedb/praguec#48 and is unresolved,
	// and a build whose meaning depends on an unresolved rule should say so
	// rather than pick in silence. Reported, not ranked.
	ImportAmbiguous Code = 108

	// ImportOutsidePublished is an import, in a folder the repository
	// publishes, of a file the folder's consumers will not have: another
	// published folder of the same repository, which a consumer could hold
	// at another version, or an unpublished file. A published folder imports
	// its own files and remote modules.
	ImportOutsidePublished Code = 109

	// UnexpectedToken is the generic shape error: the parser wanted one thing
	// and found another.
	UnexpectedToken Code = 200
	// UnknownDeclaration is a top-level word that names no declaration keyword.
	UnknownDeclaration Code = 201
	// KeyNotAllowed is a `key` on a declaration that has no identity. Only a
	// table has one, and only a table can be the target of a relation.
	KeyNotAllowed Code = 202
	// ViewSourceMissing is a view that names nothing to be a view of, either
	// because the `of` is absent or because nothing follows it. A view is a
	// subset of one source and carries none of its own tags, so a view without
	// a source describes nothing.
	ViewSourceMissing Code = 203

	// DuplicateDeclaration is two declarations of one name in one file. Which
	// of them a reference meant is not a question the language answers.
	DuplicateDeclaration Code = 204
	// ViewSourceNotFound is a view whose source names no declaration in scope
	// -- in its own file, or in one it imports.
	ViewSourceNotFound Code = 205
	// ViewSourceNotSelectable is a view of something that has no members to
	// select at that thing's own tags: a struct, an enum, or another view. A
	// view is a subset of a table or a record, which is section 5 in one
	// sentence.
	ViewSourceNotSelectable Code = 206
	// BuiltinTypeDeclared is a declaration whose name is one protop's own type
	// system already holds -- `record list`, `struct string`. protop has no
	// keyword token kinds, so it parses; and then nothing can ever reach it,
	// because a type written `list` or `string` is read as the built-in and the
	// declaration has no second spelling. Held apart from DuplicateDeclaration,
	// which is two declarations arguing over one name: here the name was never
	// the schema's to take, and there is no other declaration to rename.
	BuiltinTypeDeclared Code = 207

	// EnumBackingNotInteger is `enum X : string` -- or any other colon
	// followed by a name that is not one of protop's integer scalars. An
	// enum's members are numbers on the wire, and only the integer scalars
	// give those numbers a width for the emission to spell.
	EnumBackingNotInteger Code = 208
	// EnumValueIsReserved is an enum arm whose number the enum's own
	// `reserved` list has retired: a value an older producer wrote for the
	// retired arm would read as this one.
	EnumValueIsReserved Code = 209
	// MalformedExtern is an `extern` that does not read `extern struct X;`
	// or `extern record X { cs "..."; go "..."; rust "..."; }`: a shape other
	// than struct or record, a backend other than cs, go or rust, or one
	// backend named twice.
	MalformedExtern Code = 210
	// ExternMisused is an extern type where praguec would need to see into
	// it: a key, a view's source, a union's discriminant, a relation's target.
	ExternMisused Code = 211

	// TagOutOfRange is a field tag outside the legal range. A tag is 1-based
	// because a MessagePack key is tag - 1, so tag 0 names no slot.
	TagOutOfRange Code = 300
	// PrecisionNotAllowed is a (N) on a type that takes no precision.
	PrecisionNotAllowed Code = 301
	// PrecisionRequired is a decimal written without its precision.
	PrecisionRequired Code = 302
	// DuplicateTag is one tag on two members of the same declaration. A tag is a
	// position in a MessagePack array, and two members cannot hold one position.
	DuplicateTag Code = 303
	// TagIsReserved is a tag the declaration's own `reserved` list has retired.
	// Catching the reuse is the whole point of writing the reservation down: a
	// reader built against the old schema would decode the new field into the
	// old one and be quietly wrong.
	TagIsReserved Code = 304
	// ReservedRangeReversed is a range whose upper bound is below its lower one,
	// which retires nothing. `14..8` is `8..14` written backwards.
	ReservedRangeReversed Code = 305
	// TypeArgumentCountWrong is a collection given the wrong number of type
	// arguments -- `list<A, B>`, or a bare `list` with none. A collection's
	// arity is fixed by what it is: a list has one element type and a map has a
	// key and a value.
	TypeArgumentCountWrong Code = 306
	// TypeArgumentsNotAllowed is a `<...>` on a type that takes none. Only a
	// collection is generic; `int64<string>` names no type protop has.
	TypeArgumentsNotAllowed Code = 307
	// TagInViewMember is a `= N` on a view member. A view is pinned to its
	// source's tags and only the source extends the tag space: a tag written
	// here is never populated by the producer, so it would deserialize to nil
	// forever while squatting a slot the source might later claim.
	TagInViewMember Code = 308
	// ScalarInViewMember is a scalar in the narrowing position of a view
	// member. The leading name of `SlimQuote quotes;` asks for the member's type to
	// be narrowed to another view, and a scalar is not one -- a member that
	// keeps its source's type is written with no leading name at all.
	ScalarInViewMember Code = 309

	// DuplicateMember is two members of one declaration under one name. Held
	// apart from DuplicateTag on purpose: two members may collide by name
	// without colliding by tag -- an alias carries no tag at all -- and the two
	// facts have different fixes.
	DuplicateMember Code = 310
	// UnknownType is a type naming neither one of protop's scalars nor a
	// declaration in scope. A file sees its own declarations and those of the
	// files it imports, and nothing else, so the fix is a declaration or an
	// import.
	UnknownType Code = 311
	// NoSuchMember is a view member naming nothing its source declares. This is
	// the diagnostic the whole design exists to produce: when the shared repo
	// renames or retires a field, every view that still selects the old name
	// fails to compile, in the repo that drifted, instead of decoding to nil at
	// runtime.
	NoSuchMember Code = 312
	// NarrowingNotAView is a view member narrowed to a declaration that is not
	// a view. The leading name of `SlimQuote quotes;` asks for the member's type to
	// be narrowed, and only a view narrows one; a member that keeps its
	// source's type is written as its name alone.
	NarrowingNotAView Code = 313
	// NarrowingSourceMismatch is a narrowing to a view of some other type than
	// the member's own. It is the check the construct exists for: a narrowing
	// that points elsewhere would hand the member a set of tags belonging to a
	// different declaration.
	NarrowingSourceMismatch Code = 314
	// AliasTargetNotFound is an `alias x = y;` whose y names no other member of
	// the same declaration. An alias is a get and set passthrough and has
	// nothing to pass through to.
	AliasTargetNotFound Code = 315
	// CompositeKeyPartNotFound is a part of `key key = 1 (a, b);` naming no
	// member of the declaration the key belongs to.
	CompositeKeyPartNotFound Code = 316
	// RelationTargetNotFound is a `[references(T)]` whose T names no
	// declaration in scope.
	RelationTargetNotFound Code = 317
	// RelationTargetNotATable is a relation pointing at something that carries
	// no identity. A relation resolves against a key, and only a table has one:
	// a record or a struct is stored inside whatever holds it and there is
	// nothing to point at.
	RelationTargetNotATable Code = 318
	// EnrichmentOutsideTable is `[header]` or `[from_timestamp]` anywhere but
	// on a member of a table or a view. Both say where a cached value's member
	// comes from on the Kafka message, and only a table or a view is cached: a
	// record or a struct is decoded inside whatever holds it and never sees the
	// message at all.
	EnrichmentOutsideTable Code = 319
	// HeaderTypeUnsupported is `[header]` on a member whose type a header
	// cannot carry. A header is one value: a scalar or an enum, never a
	// collection or a declared record.
	HeaderTypeUnsupported Code = 320
	// TimestampTypeUnsupported is `[from_timestamp]` on a member that is not
	// `int64`. The message timestamp is Unix milliseconds, and protop has no
	// temporal type to carry it as anything else.
	TimestampTypeUnsupported Code = 321
	// ConflictingEnrichment is a member written from two places -- two
	// `[header]`s, or a header and the timestamp -- or two members of one
	// declaration reading one header. Each is a copy nobody asked for, and
	// usually a typo in one name.
	ConflictingEnrichment Code = 322
	// FieldWithoutTag is a field written with no `= N` that nothing on the
	// Kafka message writes either. A field without a tag has no slot on the
	// wire, which is right for a member Prague fills from a header and is a
	// forgotten tag anywhere else.
	FieldWithoutTag Code = 323
	// UnionOfNotAnEnum is a union whose `of` names something other than an
	// enum. The arm on the wire is an enum's number, and the enum is what says
	// which numbers there are.
	UnionOfNotAnEnum Code = 324
	// NoSuchArm is a union arm its enum does not have.
	NoSuchArm Code = 325
	// DuplicateArm is one arm given two payloads.
	DuplicateArm Code = 326
	// RawOutsideUnion is `raw` anywhere but a union arm's payload. A raw value
	// is MessagePack passed through undecoded, which C# can only do from a
	// formatter, and a union is the one declaration praguec writes one for.
	RawOutsideUnion Code = 327
	// EnumMemberOutOfRange is a member whose number does not fit the enum's
	// backing scalar -- `= 70000` under a `: ushort`. The number is a value on
	// the wire, and a value the backing cannot hold is a value no producer
	// can write and no reader can decode.
	EnumMemberOutOfRange Code = 328
	// KeepCaseSpellingNotKept is `[keep_case]` on a name the Go emission
	// cannot carry verbatim: its first rune is lower-case, so a field would
	// be unexported and undecodable, and Go spells the default instead.
	KeepCaseSpellingNotKept Code = 330
	// UnionDiscriminantTooWide is a union whose discriminant enum's backing is
	// wider than int32. The union frame writes its arm as an int32 whatever
	// the enum says -- `[kind, payload]` is fixed wire shape -- so a backing
	// the int32 cannot hold has members no frame could ever carry.
	UnionDiscriminantTooWide Code = 329
	// IndexOutsideView is `[index]` anywhere but on a member of a view. An
	// index is how one consumer reads a table, not a fact about the data, so
	// the producer's table carries none and each consumer's view declares its
	// own.
	IndexOutsideView Code = 331
	// DuplicateIndex is a second `[index]` on one member. A member is
	// indexed one way; two kinds on it would be two caches' worth of
	// bookkeeping for one lookup.
	DuplicateIndex Code = 332
	// UniqueOutsideSource is `[unique]` anywhere but on a field of a table or
	// a record. Uniqueness is a fact about the data, which the producer
	// writes, so it is stated once on the source and every view inherits it.
	UniqueOutsideSource Code = 333
	// IndexTypeUnsupported is `[index(range)]` on a member whose type has no
	// order -- a bool, bytes, raw, a collection or a struct -- or `[unique]`
	// on a list, whose row has many values rather than one.
	IndexTypeUnsupported Code = 334
	// RelationTypeMismatch is a foreign key whose type is not its target's
	// key type: `uint16 quote [references(CurrencyInfo)]` beside
	// `key Currency code`. The key is what the member's value is looked up
	// by, so the two are one type -- for a list, its element -- and an
	// optional foreign key is the same type only where the key's type is a
	// reference in C#. Prague's own generator holds C# to the same rule
	// (CACHE009); this reports it at the schema rather than in a consumer's
	// build.
	RelationTypeMismatch Code = 335
	// RelationViewAmbiguous is retired and no longer raised: a join is now
	// the cache a client consumes over the target, which one cache per topic
	// makes unique. The number stays taken.
	RelationViewAmbiguous Code = 336
	// ClientTableReadTwice is one table consumed through two different
	// members across the clients of one run: one client consumes it as one
	// view, another as another view or as the table. Clients may share a
	// cluster, which consumes a topic into one cache, and a join on the type
	// names one cache.
	ClientTableReadTwice Code = 350
	// ViewKeyPartMissing is a view that selects a composite key without
	// every member the key is made of. The key is its parts, so a view that
	// drops one has an identity it cannot spell.
	ViewKeyPartMissing Code = 351
	// TableWithoutKey is a table that declares no key. A table is the
	// declaration with identity: every keyed table is a Prague cache, indexed
	// by its key. A keyless one is a record.
	TableWithoutKey Code = 352
	// ClientMemberNameClash is two members a client consumes that share a
	// name, from two namespaces. The C# registration names each cache after
	// its member, so the client cannot spell both.
	ClientMemberNameClash Code = 353
	// TopicOutsideTable is `[topic(...)]` anywhere but on a table. The topic
	// is where a table's rows arrive; a view inherits its table's, and a
	// record, struct, enum or member has none.
	TopicOutsideTable Code = 337
	// IndexOnForeignKey is a many `[index]` on a member whose foreign key is
	// ManyToOne: Prague builds that index from the key, so the annotation
	// says nothing and nothing is emitted for it.
	IndexOnForeignKey Code = 338
	// IndexConflictsWithForeignKey is a unique or range `[index]` on a
	// member whose foreign key is ManyToOne, which Prague refuses (CACHE041).
	IndexConflictsWithForeignKey Code = 339
	// NamesOutsideEnum is `[names(...)]` anywhere but on an enum, or
	// `[unlisted]` anywhere but on an arm of an enum that has names.
	NamesOutsideEnum Code = 340
	// ClientMemberNotFound is a client member that names nothing in scope.
	ClientMemberNotFound Code = 341
	// ClientMemberNotACache is a client member that cannot be a cache: not a
	// table or a view, a view of a record, or a view that leaves out its
	// source's key.
	ClientMemberNotACache Code = 342
	// ClientTopicTwice is two consumed members of one client over one topic:
	// two views of one table, a table and its view, or two tables writing one
	// topic. A cluster consumes a topic into one cache.
	ClientTopicTwice Code = 343
	// DuplicateClient is two clients of one name in one namespace, which
	// would emit one registration class twice.
	DuplicateClient Code = 344
	// ClientEmpty is a client that lists nothing.
	ClientEmpty Code = 345
	// ClientMemberNoVerb is a client member that says neither `consume` nor
	// `produce`.
	ClientMemberNoVerb Code = 346
	// ClientVerbTwice is one verb written twice on one member line.
	ClientVerbTwice Code = 347
	// ClientCannotProduce is `produce` on anything but a table with a key: a
	// view is a projection a reader selects, and a producer writes the table.
	ClientCannotProduce Code = 348
	// ClientMemberTwice is one declaration on two lines of a client. A member
	// is written once, with every verb it takes.
	ClientMemberTwice Code = 349

	// AnnotationNotAllowed is an annotation written where the grammar has no
	// slot for one. An annotation follows what it describes, and there is no
	// before-slot.
	AnnotationNotAllowed Code = 400
	// UnknownAnnotationPrefix is a prefix naming a backend praguec does not
	// have. An unknown prefix is an error rather than a silent drop, because a
	// typo that vanishes from the output is worse than the rule it replaced.
	UnknownAnnotationPrefix Code = 401
	// UnknownAnnotation is an unprefixed annotation outside protop's own set,
	// which is closed and read.
	UnknownAnnotation Code = 402
	// UnterminatedAnnotation is a `[` with no matching `]`.
	UnterminatedAnnotation Code = 403

	// MalformedRelation is protop's own `references` written in some shape
	// other than `references(T)`. The parser checks an annotation's position
	// and its prefix and nothing else -- a prefixed annotation is a backend's
	// language -- so protop's own closed set is read here, where a name can be
	// looked up.
	MalformedRelation Code = 404
	// MalformedHeader is protop's own `header` written in some shape other than
	// `header` or `header("name")` with a non-empty name.
	MalformedHeader Code = 405
	// MalformedFromTimestamp is `from_timestamp` written with arguments. It
	// names the one timestamp a Kafka message has, so there is nothing to pass.
	MalformedFromTimestamp Code = 406
	// MalformedIndex is `[index(...)]` naming a kind praguec does not have,
	// or `unique` and `[unique]` written with arguments. A view writes
	// `index`, `index(many)` or `index(range)`; unique comes from the source.
	MalformedIndex Code = 407
	// MalformedDocComment is a doc comment written in C#'s XML doc format that
	// is not well-formed XML. C# would warn about it and drop it from the doc
	// file; Go and Rust get its text with the tags taken out.
	MalformedDocComment Code = 408
	// OrphanDocComment is a doc comment above something it cannot document: a
	// `revision`, an `import`, a `reserved` line, a closing brace.
	OrphanDocComment Code = 409
	// InheritDocUnresolved is an <inheritdoc/> that names nothing with a doc:
	// no source, an unknown cref, a target without a doc, or a cycle.
	InheritDocUnresolved Code = 411
	// MalformedTopic is `topic` written in some shape other than
	// `topic("name")` with a non-empty name, or written twice.
	MalformedTopic Code = 410
	// MalformedNames is `names` written in some shape other than
	// `[names("Class")]`, naming something that is not a C# identifier, or
	// naming a declaration the namespace already has.
	MalformedNames Code = 412
	// MalformedDefault is a `[default(...)]` whose literal is not a value of
	// the member's type, or on a member that cannot take one.
	MalformedDefault Code = 413

	// 1000-1099 are `praguec breaking`: a difference between this version and
	// a baseline that breaks someone. Each says in its comment which level
	// reports it: wire, for what breaks a running reader, and source, for
	// what breaks only a consumer's compile; --level source reports both.
	// DeclarationRemoved is a table, record, struct, enum or union the baseline
	// declared and this version does not. Every consumer naming it stops
	// compiling. Level: source.
	DeclarationRemoved Code = 1000
	// DeclarationKindChanged is a declaration rewritten as another kind -- a
	// table become a record, an enum a struct. Identity and wire shape both
	// move. Level: wire.
	DeclarationKindChanged Code = 1001
	// FieldRemoved is a member gone from the version, its tag with it.
	// MessagePack skips the slot, so no running reader breaks, but every view
	// listing it stops compiling. Level: source.
	FieldRemoved Code = 1002
	// FieldTypeChanged is a tag that holds another type than it did. A reader
	// decodes the old bytes as the new type: silent misdecode, the worst case.
	// Level: wire.
	FieldTypeChanged Code = 1003
	// FieldPresenceWidened is `T` become `T?`. A reader that expected a value
	// gets nil. Level: wire.
	FieldPresenceWidened Code = 1004
	// FieldRenamed is a tag whose member has another name. Invisible on the
	// wire, but consumers compile against the name. Level: source.
	FieldRenamed Code = 1005
	// FieldTagChanged is a member that kept its name and moved to another tag. A
	// reader looks where the producer no longer writes. Level: wire.
	FieldTagChanged Code = 1006
	// ReservationRemoved is a tag the baseline reserved and this version does
	// not. It frees the tag for reuse, which is the one unrecoverable mistake.
	// Level: wire.
	ReservationRemoved Code = 1007
	// KeyChanged is a table whose key is other members than it was. Identity
	// changed: cached entries no longer match, and the Kafka message key moves.
	// Level: wire.
	KeyChanged Code = 1008
	// EnumMemberRemoved is an enum arm gone. A value an older producer writes
	// has no arm to read into. Level: wire.
	EnumMemberRemoved Code = 1009
	// EnumMemberRenumbered is an enum arm whose number changed. The number is
	// the value on the wire, so old bytes read as another arm. Level: wire.
	EnumMemberRenumbered Code = 1010
	// EnumMemberRenamed is an enum arm whose number stayed and whose name
	// changed. Level: source.
	EnumMemberRenamed Code = 1011
	// EnumBackingChanged is an enum's `: scalar` changed. A reader of the old
	// width cannot hold the new range, and the generated type changes. Level:
	// wire.
	EnumBackingChanged Code = 1012
	// UnionArmRemoved is a union arm gone. A frame carrying it has no payload
	// type to decode into. Level: wire.
	UnionArmRemoved Code = 1013
	// UnionArmTypeChanged is a union arm whose payload is another type. Level:
	// wire.
	UnionArmTypeChanged Code = 1014
	// UnionDiscriminantChanged is a union of another enum. Every frame's kind
	// means something else. Level: wire.
	UnionDiscriminantChanged Code = 1015
	// EnrichmentChanged is a member read from another Kafka header, or from the
	// message timestamp where it was not. A reader looks where the producer no
	// longer writes. Level: wire.
	EnrichmentChanged Code = 1016
	// TopicChanged is a table read from and written to another Kafka topic.
	// A consumer on one version and a producer on the other stop seeing each
	// other's rows, and nothing fails to say so. Level: wire.
	TopicChanged Code = 1017

	// NotYetImplemented is a construct the spec defines and this milestone does
	// not read. Reporting it as its own code, rather than as a syntax error, is
	// the difference between "praguec cannot do this yet" and "you wrote this
	// wrong".
	NotYetImplemented Code = 900
)
