# praguec

The compiler for `.prague` schemas: it parses a schema, checks it, and writes
typed code for it. `praguec check` does everything but the writing, so a CI
job and a generate run hold the same opinions by construction — they are one
function.

## Install

Releases ship the way protoc's do: one zip per platform on the
[releases page](https://github.com/praguedb/praguec/releases), binary under
`bin/`. Linux and Windows on x86_64 and aarch_64; macOS on both plus a
universal binary. Until 0.1.0 is out, the releases are pre-releases
(`v0.1.0-rc.N`).

```sh
unzip praguec-0.1.0-rc.4-linux-x86_64.zip -d "$HOME/.local"   # bin/praguec
praguec version
```

Or from source: `go install github.com/praguedb/praguec/cmd/praguec@latest`.

In a .NET project, reference the `Prague.Tools` package instead
([praguedb/prague.tools.net](https://github.com/praguedb/prague.tools.net)).
It bundles praguec for every platform and generates the C# before each
build from the schemas the project lists, local files or a repository at a
tag.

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

`praguec generate --lang l` writes code for `cs`, `cs-prague1`, `go` or
`rust`:

- **cs** writes the producer's types: MessagePack-CSharp attributes, the
  enrich machinery that folds Kafka headers into values. Each file is
  `#nullable enable`, so `string` is non-null and `string?` nullable, as the
  schema says. A non-optional reference member starts at the value nil
  decodes to: `= ""` for a string, `= []` for a list or bytes, `= new()` for
  a record, table or union (struct members get none, as C# requires). A
  union's reference-typed arms are nullable, since only the active one holds
  a value. `using Prague.Core;` is added wherever praguec writes one of
  Prague's attributes, so a consumer needs no project-wide `<Using>`. A view's `[index]`
  members get Prague's `[DataCacheIndex]` (unique where the source field is
  `[unique]`, range for `[index(range)]`); **go** and **rust** ignore
  indexes for now.
- **cs-prague1** is the C# backend for Prague 1 and MessagePack 4, and will
  replace **cs**. It writes everything itself: the rows, their equality and
  hash, the Kafka enricher, and a cache class per keyed row with lookups,
  writes, queries, the `WithX` filters and the `JoinWith` methods between
  caches one `client` consumes. A `client` becomes `AddPrague<Name>Caches`, as
  in **cs**, over Prague 1's `AddPragueCaches`. Prague 1 is not released yet.
  Most filters and joins use an index that Prague.Codegen registers in the
  executable, for the calls it finds there; a view's `[index]` builds its own.
  A joined row is read by its table's name, `row.User`, or by the foreign
  key's, `row.Buyer` for `buyer_id`, where several keys lead to one table or a
  row names its own. Rows are immutable: members are `init`, a list is a
  `PragueList<T>`, and `bytes` or an `[array]` list is a `PragueArray<T>`. A
  table that a client produces, or that no client lists, also gets an
  `<Row>Update`, which has setters: `row.ToUpdate()` copies the row, and
  `AddOrUpdate` or `AddOrUpdateAndProduce` stores the edited object. Both take
  a callback that edits it just before it is stored, given the row it replaces,
  which is how a service keeps a version. A project that compiles the output
  turns off two MessagePack warnings, `MsgPack007` for composite keys and
  `MsgPack111` for views. A row with a `[default(...)]` on anything but a
  non-optional string gets its own MessagePack formatter, because MessagePack's
  would lose the default when a message lacks the member. praguec refuses a
  schema whose C# would not compile, such as a member `to_update` on such a
  table, and says on stderr what it leaves out.
- **go** and **rust** write the consumer's decoders, against the `prague.go`
  and `prague` runtimes, plus `Keyed` for the caches those runtimes hold.
- **`--emit plain` (rust)** writes the types and their wire only, against
  `praguedb` with its default features off, so they carry no cache or Kafka
  dependency: every type gets an `Encode` next to its `Decode`, and the
  application moves the bytes however it likes. The bytes are the ones Prague
  (.NET) writes for the same values, keys included (`wire::encode_key`), so a
  Rust producer and a .NET one compact into the same topic. A view is only ever read, so
  it gets a `Decode` and no `Encode`; a producer that wants no views passes
  `--views=false`.

### Doc comments

Comments split the way Rust's do: `//` and `/* */` are plain comments and
go nowhere; `///` and `/** */` directly above a declaration, member, enum arm
or union arm are its doc, and reach every backend.

```protop
// a note for whoever edits the schema
/// <summary>A show on sale at a <see cref="Venue"/>.</summary>
/// <remarks>Cached by <c>id</c>.</remarks>
table Show {
  /// Seats left.
  int32 seats = 2;
}
```

The text is C#'s XML doc format or plain text. C# gets it as written, with
plain text escaped and wrapped in `<summary>`. Rust gets Markdown (`<c>` a
code span, `<code>` a `text` block, a `cref` an intra-doc link). Go gets
plain text in godoc's syntax. In both, the summary comes first, because
rustdoc and godoc read the first line or sentence as the synopsis. A doc
that is not well-formed XML (PRAGUEC0408) or that documents nothing
(PRAGUEC0409) warns and does not stop the build. See
[docs/spec/protop/doc-comments.md](docs/spec/protop/doc-comments.md).

`--views=false` drops every view, any view-only file, and the `use` lines
that named them. Disabling views is rust-only for now, as plain is.

## Layout

`docs/spec/protop.md` is the schema language's index — one file per section,
read only the sections a task names. `docs/agents/` holds how autonomous
sessions run builds, the issue tracker and the triage labels. The runtimes
live in sibling repos: `prague.go` and `prague.rs` (the wire both ways, and
caches fed by Kafka, behind features).

## Remote modules

A repository has one `prague.mod`, at its root. Its `publish` lines are the
folders it publishes, each a module versioned by its own tags; its requires
are the modules it imports from other repositories:

```
# prague.mod
module github.com/acme/bo

prague 1

publish schemas/platform        # module github.com/acme/bo/schemas/platform, tags schemas/platform/vX.Y.Z

require github.com/acme/currency/schemas v1.0.0
```

The import names the module and the file, never the version:

```protop
import "github.com/acme/currency/schemas/exchange-rate.prague";

view ExchangeRate of Contracts.ExchangeRate { id; quote [index]; }
```

`v1.0.0` is the tag `schemas/v1.0.0` of github.com/acme/currency, whose root
`prague.mod` must `publish schemas` at that commit. praguec fetches the
folder's `.prague` files with git into its cache (`$PRAGUE_MODCACHE`, or the
user cache directory) and writes `prague.lock`: the commit each version
resolved to and a hash of its files. Commit the lock. A locked version builds
the locked commit even if the tag has moved; `praguec mod download -update`
follows it. `--offline` (or `PRAGUE_OFFLINE=1`) fails instead of fetching.
Two requires of one module settle on the newer version, by semver.

The repository's own published folders are imported by their module paths too,
and read from the working tree. A published folder may import its own files
and remote modules, not a sibling published folder.

`generate` writes exactly the files it is given: types from other files, of
this repository or another, come from the project or package that generates
them. For a remote module with no package, opt in on its require (`used`
writes what the named files use, `all` everything), or override every import
with `--imports`:

```
require github.com/acme/currency/schemas v1.0.0 generate=used
```

```
praguec mod init [repository]           write prague.mod
praguec mod require <module>@<query>    add or change a require: a version, latest,
                                        or a branch or commit (as a pseudo-version)
praguec mod versions <module>           list a module's versions
praguec mod published [-format json]    list the folders this repository publishes
praguec mod release [--tag] [...]       plan each published folder's next version, and
                                        with --tag create its annotated tag (never pushed)
praguec mod download [-update]          fill the cache, for an offline CI step
praguec mod tidy                        drop requires nothing imports
```

To check against a producer's unpushed checkout, point the module at it in
`prague.mod`; nothing is fetched or locked for it while the line is there:

```
replace github.com/acme/currency/schemas => ../currency/schemas
```

or, for one run, `praguec check --replace github.com/acme/currency/schemas=../currency/schemas schemas`.

Private repositories work through git's own credentials and ssh config, and
`git config url.<base>.insteadOf` points a module at a mirror.

## Commands

```
praguec generate [--lang l] [--emit m] [--views] [--imports mode] [-o dir] <file.prague | dir | glob>...
praguec check <file.prague | dir | glob>...
praguec affected (--since rev | --changed file...) [--format json] <file.prague | dir | glob>...
praguec breaking (--against rev | --against-dir dir) [--level wire] [--format json] <file.prague | dir | glob>...
```

An input is a file, a directory (every `.prague` file under it) or a glob,
which praguec expands itself: `'schemas/**/*.prague'`, with `**` matching
any depth, means the same in every shell. Quote it so the shell does not
expand it first. `breaking` matches it again in the baseline, so a file
only the baseline has is still compared.

`-I dir` adds an import root (repeatable, order matters). `--error-format`
is `gcc` (default, for a terminal), `msvs` (MSBuild) or `github-actions`
(annotations on the pull request's diff). Exit codes: 0 no errors, 1 the
schema has errors, 2 the command or filesystem does, 3 `--offline` needs a
module that is not in `prague.lock` or the cache yet.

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

`breaking` is `buf breaking` for protop. It compares the named schemas with
the same paths at a git revision (`--against v1.2.0`, read with `git archive`,
so the working tree is untouched) or under another directory
(`--against-dir`), and exits 1 if any change breaks someone. `--level source`
(the default) reports everything; `--level wire` reports only what breaks a
running reader, leaving out renames and removals that only break a consumer's
compile.

Members are matched by tag. A member with no tag, one that only holds a Kafka
header or the message timestamp, is matched by its header's key instead, then
by the timestamp, then by name: changing the header string is PRAGUEC1016,
renaming the member over the same header is PRAGUEC1005, and editing a
header's `doc:` is a doc change, so `mod release` cuts a patch for it.

| Code | Change | Level |
|---|---|---|
| PRAGUEC1000 | declaration removed | source |
| PRAGUEC1001 | declaration changed kind (table to record, ...) | wire |
| PRAGUEC1002 | field removed (the message says to reserve the tag) | source |
| PRAGUEC1003 | type at a tag changed | wire |
| PRAGUEC1004 | `T` widened to `T?` | wire |
| PRAGUEC1005 | field renamed | source |
| PRAGUEC1006 | field moved to another tag | wire |
| PRAGUEC1007 | reserved tag no longer reserved | wire |
| PRAGUEC1008 | key changed | wire |
| PRAGUEC1009 / 1010 / 1011 | enum arm removed / renumbered / renamed | wire / wire / source |
| PRAGUEC1012 | enum backing changed | wire |
| PRAGUEC1013 / 1014 / 1015 | union arm removed / arm type changed / discriminant changed | wire |
| PRAGUEC1016 | `header` or `from_timestamp` source changed | wire |
| PRAGUEC1017 | table moved to another `topic`, or its topic dropped | wire |

Additions never break: new tags, declarations, enum arms and reservations,
and `T?` narrowed to `T`. Views are not compared, because a view belongs to
its consumer; a change to a view's source is reported at the source.

`--format json` prints a report on stdout for a release script, with each
break's code, level, position and message, and `"wire": true` when any break
reaches a running reader. The report also lists `"changes"`, the differences
that break nobody, each with a `kind` (`field-added`, `presence-narrowed`,
`doc-changed`, ...) and a `level`: `schema` for a change to what is declared,
views included, and `doc` for a doc comment alone. `"schema": true` when any
change is a schema one. That picks the bump on its own:

| Report | Bump |
|---|---|
| `breaks` not empty | major |
| `"schema": true` | minor |
| otherwise (doc comments, plain comments, layout) | patch |

Plain comments and layout never reach the model, so they are not changes.

Exit 1 means something broke. To report breaks without failing, let CI
ignore the exit code:

```yaml
- name: Breaking changes
  continue-on-error: true
  run: |
    praguec breaking -I schemas --against "$PREV_TAG" --error-format github-actions schemas
    praguec breaking -I schemas --against "$PREV_TAG" --format json schemas > breaking.json
```
