# praguec

The compiler for `.prague` schemas: it parses a schema, checks it, and writes
typed code for it. `prague check` does everything but the writing, so a CI
job and a generate run hold the same opinions by construction — they are one
function.

## The wire

Prague's wire is MessagePack with conventions, not a private format: a
declaration is an array and a member with tag N sits at index N−1; a decoder
skips every slot it does not know, so `reserved` gaps and a newer producer's
extra slots read as nothing, not errors. Nil decodes as the default value.
`uuid` is its 36-character string, `timestamp` is .NET ticks, `date` is a day
number, `decimal` is an invariant-culture string, a union is `[kind,
payload]`. Anything that speaks MessagePack can produce or consume these
bytes.

## Backends and modes

`praguec generate --lang l` writes code for `cs`, `go` or `rust`:

- **cs** writes the producer's types: MessagePack-CSharp attributes, the
  enrich machinery that folds Kafka headers into values.
- **go** and **rust** write the consumer's decoders, against the `prague.go`
  and `prague` runtimes, plus `Keyed` for the caches those runtimes hold.
- **`--emit plain` (rust)** writes generic MessagePack code against the
  `prague-serde` crate instead: every type gets an `Encode` next to its
  `Decode`, and nothing Kafka-shaped is emitted. Plain is a producer's
  emission, so it has no views unless `--views` says otherwise.

`--views=false` drops every view, any view-only file, and the `use` lines
that named them. Disabling views is rust-only for now, as plain is.

## Layout

`docs/spec/protop.md` is the schema language's index — one file per section,
read only the sections a task names. `docs/agents/` holds how autonomous
sessions run builds, the issue tracker and the triage labels. The runtimes
live in sibling repos: `prague.go`, `prague.rs` (consumer, Kafka, caches) and
`prague.serde.rs` (plain mode's encode/decode, no Prague machinery).

## Commands

```
praguec generate [--lang l] [--emit m] [--views] [-o dir] <file.prague>...
praguec check <file.prague>...
```

`-I dir` adds an import root (repeatable, order matters). Exit codes: 0 no
errors, 1 the schema has errors, 2 the command or filesystem does.
