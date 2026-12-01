# Where an import resolves from

Part of §2 of the [protop specification](../protop.md).

`import "prague.prague";` names a file, not a location — and the two files in
this document live in two different repositories. Resolution *is* the
distribution model, so it has to be stated rather than assumed.

**Direction: git, by tag, the way Go does it.** A dependency is a git repository
pinned to an immutable tag, fetched and cached by the toolchain. Not a package
registry, not a vendored copy, not a submodule. The shared schema is already a
repo owned by one team; a tag on it is already how that team says *this is
published*. Nothing new has to be stood up for a consumer to depend on a version
of it.

This is the piece the strict-Protobuf spelling could never have had cheaply.
Under that model the import path problem was `protoc`'s to solve and protop was
a guest in it — which is exactly what the retired options-distribution question
was about. Owning the language means owning resolution, and owning resolution
means it can be the one thing Protobuf never shipped.

**Decided:** git, immutable tag, toolchain-fetched, lock file. Implemented as
follows (praguedb/praguec#31).

**`prague.mod`** sits at the root of a repository, one per repository, and is
found by walking up from each input, as `go.mod` is. A `prague.mod` with
another above it is an error, not a second module:

```
module github.com/acme/bo     // names the repository

prague 1

publish (
	schemas/platform
	schemas/settings
)

require github.com/acme/currency/schemas v1.0.0
```

**Modules are published folders.** `publish <dir>` makes the folder `<dir>` of
the repository the module `<module>/<dir>`, versioned on its own by the git
tags `<dir>/vX.Y.Z` (Go's rule for a module in a subdirectory); `publish .`
is the repository's root, tagged `vX.Y.Z`. Published folders do not nest. A
module path is a git repository and a folder in it: on github.com, gitlab.com
and bitbucket.org the repository is `host/owner/repo`, elsewhere a `.git`
segment ends it, `git.example.com/team/shared.git/core`. There is no `/vN`
suffix: a graph holds one version of a module, and a new major replaces the old
one under MVS. The file's requires are every published module's dependencies.

**Versions.** A require names a semantic version, prereleases included,
`v1.0.0-rc.3`, and praguec fetches the module's tag for it. At the tagged
commit the repository's root `prague.mod` must say `module <repository>` and
`publish <dir>`, or the version is refused, as Go refuses a `go.mod` whose
module line names another path. A commit no version tag names is a
pseudo-version: `vX.Y.(Z+1)-0.<yyyymmddhhmmss>-<12 hex>` after the newest
release tag below it, `vX.Y.Z-pre.0.<time>-<hex>` after a prerelease, and
`v0.0.0-<time>-<hex>` with none, so it sorts after what it builds on and
before the next release. `praguec mod require <module>@<query>` writes the
version a query names: a version, `latest` (the newest release, a prerelease
only when there is no release), or a branch, tag or commit id, written as its
pseudo-version (or as the version, when a version tag is on that commit).
`praguec mod versions <module>` lists the versions, oldest first, and
`praguec mod published -format json` lists `{dir, module, tagPrefix}` for each
published folder. A require may still name any other git ref; it is read as
it is, and cannot be compared by MVS.

**`praguec mod release` plans the next version of each published folder**, in
`publish` order. A folder that does not check stops the run, and nothing is
tagged (exit 1). Each one is measured against its last stable tag,
`<dir>/vX.Y.Z` with rcs ignored, or against `--since <ref>`:

| What changed since the tag | Release |
|---|---|
| nothing in the folder, and nothing it affects | none (with `--force`, a patch) |
| new files, doc comments, comments or layout | patch |
| an existing file's declarations | minor |
| a break at `--level` (`source`, the default, or `wire`) | major |

"Changed" means what git says changed in the folder, untracked files
included. A file that only imports a changed one is affected and released
with it, but decides nothing. Which kind of change a file holds comes from
`breaking`'s full source-level report. A file holding a break changed its
declarations, even where `--level wire` drops the break, so a rename is a
minor there. A new file alone is a patch.

A folder with no stable tag is released at `--first` (1.0.0). `--prerelease`
appends `-rc.N`, continuing that version's highest rc. `--only` narrows the
run to the folders it names.

`--format json` reports
`{version, released, releases: [{dir, module, tag, version, bump, last, new, declarations, doc, other, affected, breaks, message}], skipped: [{dir, module, reason}]}`,
with files sorted. `markdown`, the default, writes the report as a step
summary. `github` writes the same summary and puts each break on stderr as a
GitHub annotation. `--tag` creates each release's annotated tag, whose
message is the tag followed by its report. Nothing is ever pushed.

**The module path lives in the import line, the version in `prague.mod`.** An
import names the module and the file, never the version, so a bump touches one
line:

```protop
import "github.com/acme/currency/schemas/exchange-rate.prague";
```

An import resolves inside the importing file's own module first, then inside
the module its string starts with (the longest such path) -- a required one,
or one of the repository's own published folders, which is read from the
working tree, never fetched or locked -- and, for unpublished files only,
under an include root. A fetched module never sees the consumer's include
roots. A file in a module importing its sibling `currency-info.prague` and a
consumer importing it by its full path reach one file: a file of a published
folder is keyed by its module path however it is reached.
An unpublished file that finds such a file under an include root -- a
service's `clients.prague` importing `currency-info.prague` with `-I schemas`
-- reaches that same file. An import string is resolved against the include
roots, never against the importing file's folder, so `../../schemas/x.prague`
is found only if a root reaches it; PRAGUEC0107 then names the module path a
published file can be imported by.

A published folder imports its own files and remote modules, nothing else
(PRAGUEC0109): not another published folder of the repository, which a
consumer could hold at another version and so get its types twice, and not an
unpublished file, which a consumer does not get. Unpublished files -- a
service's own views -- may import anything.

**`prague.lock`** beside `prague.mod`, checked in, pins each ref:
`<module> <ref> <commit> sha256:<hash>`, the hash over the module's files. A
ref in the lock builds the locked commit, so a moved tag is never followed
silently; `praguec mod download -update` follows it on purpose. Files that do
not hash to the lock's hash are refused. A require not yet in the lock is
resolved and added by any command, unless `--offline`. The lock records what
was resolved and nothing else; the per-table publish record of the versioning
sketch, if it lands, is a separate file.

**Replace.** `replace <module> => <dir>` points a required module at a
directory on this machine, written absolute or starting with `./` or `../`
(relative to the `prague.mod`), so a consumer can be checked against a
producer's unpushed checkout:

```
replace github.com/acme/currency/schemas => ../currency/schemas
```

A replaced module is read from that directory as it stands: nothing is
fetched, even without `--offline`, nothing about it is written to
`prague.lock` (an entry already there is kept for when the replace goes), and
diagnostics name the checkout's own files. As with Go, only the root
`prague.mod`'s replaces apply; a fetched module's are ignored.
`--replace <module>=<dir>`, repeatable, does the same for one run, over
`prague.mod`'s own. `breaking`'s baseline ignores every replace: a local
checkout belongs to the working tree, not to the revision compared against.

**Transitive requires.** A fetched module's requires are its repository's
root `prague.mod`; a replaced one's are the `prague.mod` above its directory.
Two requirements of one module select the newer version (Go's MVS), by semver
precedence: `v1.0.0-rc.3` is after `v1.0.0-rc.2` and before `v1.0.0`, and
build metadata is ignored. Two refs that are not versions under one prefix
cannot be compared, and are an error.

**One run is one graph.** Every input with a `prague.mod` above it must have
the same one. Inputs under two are refused ("the inputs belong to two
repositories"), since one's imports would otherwise resolve against the
other's requires: run each separately.

**The cache** is `$PRAGUE_MODCACHE`, or `praguec/mod` under the user's cache
directory, keyed by module path and commit. praguec fetches with git at depth 1
(in full only to find a pseudo-version's commit) and extracts only the
folder's `*.prague` files, with the repository's `prague.mod` beside them;
the lock's hash covers exactly those. Authentication, ssh and
`url.<base>.insteadOf` are git's own. Concurrent praguec processes share the
cache safely, as a parallel build starts them: each repository's fetches and
extractions run under an OS file lock that the OS releases if the process
dies, a version is extracted beside the cache and renamed into place, and a
process that waited for the lock reuses what the holder fetched. A locked
commit already in the cache is used with no fetch at all. `prague.lock` is
written whole, through a rename.

**What is generated.** `generate` writes every declaration of the files named
on the command line, and of what they import whatever each imported file's mode
allows. Under a `prague.mod` every imported file defaults to `none`: a run
generates exactly the files it was given, and the rest -- another file of the
same folder, another published folder, a remote module -- comes from the
project or package that generates it, so each type is generated once. Without
a `prague.mod` the default is `used`:

| Mode | Writes |
|---|---|
| `used` | what a named file reaches: its members' types (enums, records, structs, unions and their discriminants), the targets its foreign keys name, and what those reach in turn. A view's source only when something else needs it. |
| `none` | nothing: the consumer has the types already, from a package |
| `all` | every declaration of the file |

A root require sets its module's mode, `require <module> <ver> generate=used`
for a remote module that has no package;
`generate --imports <mode>` overrides every import, local ones included. C#
writes the selected declarations one by one; Go and Rust write each file that
holds one, whole, since a Go package and Rust's sibling modules are files.

**The version collision** the sketch flags stands: a git ref is a third thing
called a version, beside `revision 1;` and the per-table major/minor.
