# praguec

The compiler for `.prague` schemas: it parses a schema, checks it, and writes
typed code for it. `prague check` does everything but the writing, so a CI
job and a generate run hold the same opinions by construction — they are one
function.

## Install

Releases ship the way protoc's do: one zip per platform on the
[releases page](https://github.com/praguedb/praguec/releases), binary under
`bin/`. Linux and Windows on x86_64 and aarch_64; macOS on both plus a
universal binary.

```sh
unzip praguec-0.1.0-linux-x86_64.zip -d "$HOME/.local"   # bin/praguec
praguec version
```

Or from source: `go install github.com/praguedb/praguec/cmd/praguec@latest`.

## Releasing

Actions → **release** → Run workflow. The version is computed from the tags and
the commit messages since the last stable one (`feat:` minor, `!` or
`BREAKING CHANGE` major, anything else patch; below 1.0 a breaking change is a
minor; see [docs/agents/commits.md](docs/agents/commits.md)). `bump` forces
the part instead; `prerelease` cuts `vX.Y.Z-rc.N` as a GitHub
pre-release; `dry-run` builds everything and publishes nothing. Tests pass on
Linux, macOS and Windows before the tag is pushed, then GoReleaser
(`.goreleaser.yaml`) builds, writes the changelog and publishes, and each
archive gets a build-provenance attestation.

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
praguec affected (--since rev | --changed file...) [--format json] <file.prague | dir>...
```

`-I dir` adds an import root (repeatable, order matters). Exit codes: 0 no
errors, 1 the schema has errors, 2 the command or filesystem does.

`affected` prints what a change reaches: each changed schema and every file
that imports one, transitively, so a release job rebuilds and publishes only
those. What changed comes from git (`--since v1.2.0`, or a range such as
`origin/main...HEAD`, plus untracked files) or from a list (`--changed`,
repeatable, `-` for stdin). A deleted schema still reaches its importers.
Directories are searched for `.prague` files. A schema that fails to parse
stops it with exit 1, since it could hide an import.

```sh
praguec affected -I schemas --since "$(git describe --tags --abbrev=0)" schemas
```
