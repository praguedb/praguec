# 3. Annotations — one position, one form

An annotation follows what it describes. There is no second position and no before-slot.

```protop
table Show [cs: DataCacheTopic("...")] { }      // after the declaration head
int64 timestamp = 25 [from_timestamp];               // after the tag
alias ticket_type_id = id [cs: JsonIgnore];             // after the alias
```

Legal on a table, record, struct, view, field, view member, or alias. Same rule everywhere.

**One bracket, one annotation. Stack by juxtaposition.** No commas between annotations, because annotation contents already contain commas — `DataCacheIndex(nameof(ListingIdIndex), nameof(ListingId), DataCacheIndexType.Many)`, which the pin carries — and a separator that competes with them buys nothing. Whitespace between brackets is insignificant, so a head carrying four annotations wraps freely across lines. praguec emits them in source order and never sorts or deduplicates.

**A prefix names the target language. No prefix means protop's own.**

| Form | Meaning |
|---|---|
| `[references(Show)]` | protop's own closed set. Read, checked, unknown is an error. |
| `[header]`, `[header("x-region")]`, `[from_timestamp]` | protop's own: the member is written from the Kafka message. See [enrichment](enrichment.md). C# also names each header: `public const string <Member>Header = "x-region";`, documented "The Kafka header Member is read from." unless `[header("x-region", doc: "...")]` gives its doc. |
| `[keep_case]` | protop's own: the spelled names keep the case they were written with. See below. |
| `[unique]` | protop's own, on a table or record field: no two rows hold the same value. See [views](views.md#indexes). |
| `[index]`, `[index(range)]`, `[index(many)]` | protop's own, on a view member: the consumer looks rows up by it. See [views](views.md#indexes). |
| `[topic("show.cache.v1")]` | protop's own, on a table: the Kafka topic its rows arrive on. Every view of the table inherits it, and writing one on a view is an error. C# emits `[DataCacheTopic("...")]` on the table and on each view, and `public const string TopicName = "...";` in each, documented "The Kafka topic T rows arrive on." unless `[topic("x", doc: "...")]` gives its doc. The doc may hold `\"` and `\\`, so it can write `cref=\"T\"`; plain text is wrapped in `<summary>`; `doc: ""` writes the constant with no doc at all, CS1591 held off around it. `[header("x", doc: "...")]` reads the same way. `const: "Name"` renames the constant, `TopicName` or `<Member>Header`, where that name is taken or the corpus spells it otherwise: `[header("entity-type", const: "EntityTypeHeader", doc: "")]`. It is an identifier; `doc:` and `const:` come in either order, each once. Rust implements `praguedb::Topic` on the table and each view, its `TOPIC` the topic; a client registers its caches through it (section 10). |
| `[names("Currencies")]` | protop's own, on an enum: C# also writes `public static partial class Currencies` beside the enum, holding its lookup tables over every arm not `[unlisted]` -- `private static readonly Currency[] _all` (declaration order, so the schema decides), `private static string? ArmName(Currency)` (an exhaustive switch; `null` otherwise) and `private static bool TryParseArm(ReadOnlySpan<char>, out Currency)` (an ordinal span switch; `false` and `default` otherwise). An arm's name is its C# identifier, so with `[keep_case]` it is the arm as written. The members are private under fixed names: the hand-written half of the partial class sets the public surface and wraps them. No reflection, no `Enum.GetName`. An arm's doc stays on the arm, and the class gets no summary of its own (C# concatenates a partial class's summaries; CS1591 is suppressed on the generated declaration instead). Go and Rust emit nothing for it yet. PRAGUEC0340 off an enum; PRAGUEC0412 for a malformed name, a name the namespace already declares, or two enums naming one class. |
| `[readonly]` | protop's own, on a struct: C# emits `readonly partial struct` with get-only properties and a constructor over the fields in tag order, marked `[SerializationConstructor]` and System.Text.Json's `[JsonConstructor]`. A view of the struct follows it. The wire is unchanged. Go and Rust emit as before. Anywhere else PRAGUEC0400. |
| `[array]` | protop's own, on a `list<T>` member: C# spells it `T[]`, initialised `= []`, where a list is `List<T>`. A view member of it follows it. The wire is unchanged. On a non-list PRAGUEC0400. |
| `[default(1)]` | protop's own, on a field of a table or record: the value a new instance starts at, C#'s property initializer. The literal is of the member's type: a non-negative integer that fits it, a number for `double` or `decimal`, `true`/`false`, a quoted string without quotes or backslashes in it, or an enum's arm by name (`[default(SESSION)]`). A view member of it follows it. Not on a struct's members (C# gives a struct no initializers), a computed member, or other types: PRAGUEC0413. The wire is unchanged; Go and Rust do not emit it yet. |
| `[bin]` | protop's own, on a `uuid` member: the wire holds its 16 bytes as MessagePack bin in `Guid.ToByteArray` order, not the 36-character string. See [unions](unions.md). Anywhere else, or on an optional uuid, PRAGUEC0400. |
| `[intern]`, `[intern(false)]` | protop's own, on a `string` or `list<string>` member (optional or not) of a table, record or struct: whether a reader shares one instance among equal decoded values. A view member takes its source's. Prague .NET interns every string by default; `[intern(false)]` opts a member out, for ids and free text that would only churn the pool, and C# writes it `[DataCacheStringIntern(false)]` on a `partial` property Prague implements, so it takes no `[default]` and is not on a `[readonly]` struct. Rust matches .NET: a string member is `praguedb::wire::IStr` (`Arc<str>`, decoded through the cache's interner) and a `list<string>` `praguedb::wire::IList` (`Arc<[IStr]>`), unless it is `[intern(false)]`, which keeps `String` and `Vec<String>`. C# has no per-list opt-out, so `[intern(false)]` on a list is Rust's alone; plain mode and Go ignore it. Anywhere else, PRAGUEC0400. |
| `[unlisted]` | protop's own, on an arm of an enum with `[names]`, written after the number: `None = 0 [unlisted];`. The arm is left out of the tables: not in `_all`, no name, never parsed. Anywhere else PRAGUEC0340. An arm takes `[unlisted]` and backend annotations (`[cs: ...]`, written before the arm in C#); any other protop annotation there is PRAGUEC0400. |
| `[cs: DataCacheTopic("...")]` | Verbatim C# attribute text. Copied out, never inspected. Not inherited by views; prefer `[topic]`, and do not write both. |
| `[go: json:"show"]` | On a member: verbatim Go struct-tag text. On a declaration: a doc-comment line. |

The legal prefix set is exactly the backends praguec has. An unknown prefix is an error rather than a silent drop, because a typo that vanishes from the output is worse than the lexical rule this replaced. The set is `cs` and `go`; each backend copies only its own prefix.

**`[keep_case]` says the names stay as written.** Legal on a declaration or a member. The default spells names in each backend's conventional case — C# PascalCase properties and enum arms, Go exported fields — which re-cases what the schema wrote: the corpus's `enum Currency : uint16` carries arms the shared consumers know as `USD`, and the default arrives as `Usd`. With the annotation the emission spells the name verbatim: C# arms, properties, tuple parts and aliases; Go constants and fields; Rust, whose default is already verbatim, changes nothing.

On an enum it covers the arms; on a member it covers that member and every spelling that names it, a composite key's tuple parts included; on a declaration it covers everything the declaration spells. One boundary is Go's, not protop's: a field the written case leaves lower-case would be an unexported Go field, invisible to the decoder, so Go falls back to the default spelling there. C# and Rust carry any case.

Everything after the prefix is raw text up to the matching close bracket, with nesting counted and string literals respected. This is the one place praguec parses something it does not understand, so the grammar states it explicitly.

### What this costs

protop does not validate annotation contents. Protobuf does — custom options are typed values declared by extending the descriptor messages, with globally coordinated extension numbers. protop checks position and prefix only.

That trade is right here and would not be right for Protobuf. An annotation targeting a code generator is written in that generator's language and emitted verbatim; the check that matters happens when the generated code compiles. Protobuf cannot make that trade because anyone may generate anything from a `.proto`, which is also why spelling A has to smuggle C# attributes as string literals that nothing validates.

### Why one position and not Protobuf's two

Protobuf puts field options in a bracket after the tag and type options in a body statement — `option x = y;` — which is two syntaxes for the same kind of fact, chosen by whether it describes a type or a field. The reason is parser economy: `message Foo [x] {` needs lookahead past the bracket to find the brace, and a body statement does not.

praguec is recursive-descent, where that lookahead is free. Adopting the split would mean inheriting a consequence without its cause.

The rule works here because the scope is narrow. protop targets one pipeline with known backends, which is what makes opaque namespaced passthrough safe. Protobuf's heavier machinery is not a mistake; it is what a cross-ecosystem format needs.
