# Unions and opaque scalars

## `uuid`, `bytes`, `raw`

Three scalars join the set:

| protop | C# | Go | Rust | On the wire |
|---|---|---|---|---|
| `uuid` | `Guid` | `wire.UUID` | `wire::Uuid` | a 36-character string, as MessagePack-CSharp writes a `Guid` member |
| `bytes` | `byte[]` | `[]byte` | `wire::Bytes` | MessagePack bin |
| `raw` | `ReadOnlyMemory<byte>` | `msgpack.RawMessage` | `wire::Raw` | any one MessagePack value, kept undecoded |

A `uuid` header is different from a `uuid` member. Prague's `HeadersSerDe` writes a header `Guid` as its 16 `ToByteArray` bytes, and the Go and Rust runtimes read it that way.

`[bin]` on a `uuid` member puts that layout on the wire as well: MessagePack bin 16, in `Guid.ToByteArray` order. C# writes it with MessagePack-CSharp's `NativeGuidFormatter`, the Rust plain emission writes `to_dotnet()`'s bytes, and every runtime's reader takes either form, because a str and a bin marker never collide. A view member of it follows it. Adding `[bin]` to a member, or dropping it, changes the member's bytes, and `breaking` reports it as a type change (PRAGUEC1003). It is not yet allowed on an optional uuid or a list of them (PRAGUEC0400).

`raw` is only allowed as a union arm's payload (PRAGUEC0327). On a plain member it would be a hole in the contract that nothing checks.

## `extern`: a type written by hand

`extern struct SettingValue;` declares a type praguec does not write. Schemas name it like any declaration, as a member, a list's element, an optional, or a union arm's payload, and no backend emits it. Its formatter, equality and everything else are the hand-written type's own. The word after `extern` is the C# shape: `struct` for a value type, `record` for a class, which a non-optional member initialises with `new()`.

A body names it in each backend, when its own name in the declaring file's namespace or package is not where it lives:

```protop
extern struct SettingValue {
  cs   "global::B2Tech.Platform.Settings.SettingValue";
  go   "example.com/platform/settings.SettingValue";
  rust "crate::settings::SettingValue";
}
```

C# spells the text as written. Go imports the package and spells its last element (`settings.SettingValue`). Rust spells the path. A backend the body leaves out spells the bare name. A shape other than `struct` or `record`, a backend other than these three, one named twice, or an empty name is PRAGUEC0210.

praguec cannot see into an extern, so it is never a key (PRAGUEC0211), a view's source, a union's discriminant, a relation's target, or a header, and takes no `[default]`. `breaking` treats it as fixed: it compares where an extern is used, never what it holds.

## The integer ladder

Widened from the currency/tenancy transcription (#32): the corpus carries
`ushort` and `uint` members and keys them. MessagePack encodes an integer by
magnitude, not nominal width, so these spell the same wire bytes the
int32/int64 substitutions did -- what the widening buys is the honest width in
the emitted types, not a different wire.

**Where Prague writes an integer at its full width.** A reader takes any
integer form, so the width never matters to a decoder. It matters to a second
producer, because Kafka compacts a topic by key bytes. Prague's resolver
(MessagePack-CSharp's `TypelessContractlessStandardResolver`) writes a
primitive integer at its declared width (`42L` is `d3 00…2a`) wherever the
resolver reaches it, and compactly where a class's generated formatter writes
it inline:

| Position | Written |
|---|---|
| a Kafka key, and each part of a composite key's tuple (in the key and in the value's key slot) | full width |
| the value of a nullable member, or of a nullable list item | full width |
| a union arm's payload | full width |
| a plain member, a list item, an enum (nullable too) | smallest form |

Rust's plain emission writes the same bytes: the full-width positions go
through `Encode::encode_wide`, and a key through `wire::encode_key`.

**A composite key past seven parts nests.** A C# tuple holds seven parts and
puts the rest in its eighth, so `(a, ..., h)` is written as eight elements,
the last an array of the rest. Every backend reads and writes it that way.

| protop | C# | Go | Rust | On the wire |
|---|---|---|---|---|
| `int8` | `sbyte` | `int8` | `i8` | any MessagePack integer; one that overflows the width is an error, not a truncation |
| `int16` | `short` | `int16` | `i16` | any MessagePack integer of the value |
| `uint8` | `byte` | `uint8` | `u8` | any MessagePack integer of the value; a negative form is an error |
| `uint16` | `ushort` | `uint16` | `u16` | any MessagePack integer of the value |
| `uint32` | `uint` | `uint32` | `u32` | any MessagePack integer of the value |
| `uint64` | `ulong` | `uint64` | `u64` | any MessagePack integer of the value, past `i64.MAX` included |

An enum may name its backing: `enum Currency : uint16`. The backing must be
one of the ladder's eight; the default, where no colon is written, is `int32`,
and that is what every enum written before widening has. A member whose number
does not fit the backing is PRAGUEC0328. On the wire a backed enum is its
number, exactly as before -- the backing is a fact about the emitted types and
the widths they key with (`IDataCacheItem<ushort, ...>`), not about the bytes.

## Time: `timestamp`, `date`

| protop | C# | Go | Rust | On the wire |
|---|---|---|---|---|
| `timestamp` | `DateTime` | `wire.Timestamp` | `wire::Timestamp` | the int64 of `DateTime.ToBinary()`, as Prague writes a `DateTime`; a reader also takes MessagePack's timestamp extension |
| `date` | `DateOnly` | `wire.Date` | `wire::Date` | the day number, days since 0001-01-01 |

`ToBinary()` carries no offset: the ticks sit in the low 62 bits and the `DateTimeKind` in the top two. A `Utc` value is an instant, and so is a `Local` one, whose ticks .NET shifts to UTC before writing. An `Unspecified` value is a wall-clock time with no zone and is read as UTC. A `timestamp` is therefore an instant, and the kind is not kept. Prague writes it as a full-width int64, and Rust's plain emission writes an instant with the `Utc` kind, as `DateTime.UtcNow` carries it; tick 0 is `default(DateTime)` and has no kind.

Both read as integers in Go and Rust -- `Timestamp` is UTC ticks, `Date` the day number -- so they compare, sort and key a range index as the time they are.

## `union`

A union is a value that is one of several kinds, with a kind-specific payload, discriminated by an enum:

```protop
enum SettingKind {
  NIL = 0;
  INT = 1;
  STRING = 2;
  OBJECT = 3;
}

union SettingValue of SettingKind {
  NIL;              // no payload
  INT int64;
  STRING string;
  OBJECT raw;       // kept as bytes; the consumer decodes it if it cares
}
```

On the wire it is a two-element array, `[kind, payload]`. That is the shape svc-bo-api's hand-written `SettingValue` formatter writes, and the shape a custom MessagePack-CSharp formatter writes for any tagged union. An arm without a payload writes nil in the second slot.

Rules:
- `of` names an enum: PRAGUEC0324.
- Each arm names a member of that enum (PRAGUEC0325), at most once (PRAGUEC0326). The enum may have members that are not arms.
- A union is referenced like a record, optionally (`SettingValue? value = 3;`), in lists, and so on.

Emission:
- **C#:** a class carrying `Kind`, one property per arm and `Raw`, plus a `[MessagePackFormatter]` that writes and reads the pair. It reads a nil union, and skips elements past the second.
- **Go:** a struct with the same fields, and a `DecodeMsgpack`. A kind with no arm in the reader's schema keeps its payload in `Raw` instead of failing, so a producer can add a kind before its consumers learn it.
- **Rust:** an `enum` with a variant per arm (a unit variant for an arm with no payload) and a fallback `Unknown(Kind, wire::Raw)` that keeps an unknown kind and its payload, named `UnknownArm` when an arm is already called `UNKNOWN`. It reads a nil union as the first arm.

An arm named `KIND` or `RAW` collides with the generated fields. This is not checked yet.
