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

**`prague.mod`** sits beside a module's schemas and is found by walking up from
each input, as `go.mod` is:

```
module github.com/acme/bo/caches     // optional: this module's own path

prague 1

require github.com/acme/currency/schemas currency-manager-schemas/v1.0.0
```

A module path is a git repository and, optionally, a directory in it. On
github.com, gitlab.com and bitbucket.org the repository is `host/owner/repo`;
elsewhere a `.git` segment ends it, `git.example.com/team/shared.git/core`. The
ref is any git ref: a tag (prefixed tags like `name/v1.2.0` included), a branch
or a commit id.

**The module path lives in the import line, the version in `prague.mod`.** An
import names the module and the file, never the version, so a bump touches one
line:

```protop
import "github.com/acme/currency/schemas/exchange-rate.prague";
```

An import resolves inside the importing file's own module first, then inside
the required module its string starts with (the longest such path), and, for
the schemas' own files only, under an include root. A fetched module never sees
the consumer's include roots. A file in a module importing its sibling
`currency-info.prague` and a consumer importing it by its full path reach one
file.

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

**Transitive requires.** A fetched or replaced module may have its own
`prague.mod`. Two requirements of one module select the newer ref (Go's rule):
both must end in a semantic version under the same prefix (`name/v1.2.0`, or
`v1.2.0`), ordered by semver precedence, so `v1.0.0-rc.3` is after
`v1.0.0-rc.2` and before `v1.0.0`, and build metadata is ignored. A branch, a
commit id or a version under another prefix cannot be compared, and two such
refs are an error.

**Workspaces.** A repository that publishes some modules and consumes others
lists its local modules with `use` in the root `prague.mod`:

```
prague 1

use (
	./schemas/platform
	./src/Funds/Schemas
)

require github.com/acme/currency/schemas currency-manager-schemas/v1.0.0
```

- Each used directory is a local module. One with a `prague.mod` naming a
  `module` path is imported by that path and read from the directory, never
  fetched; its own requires are what a consumer reads once it is published. A
  used directory without one is local files, reached by include roots.
- The workspace is one version graph: the root's requires and every used
  module's, settled by MVS, with one `prague.lock` at the root. A used
  module's own `prague.lock` is ignored there, and nothing local is locked.
- A schema file belongs to the innermost used module holding it, else to the
  root, and is keyed by that module's path however it is reached. The root's
  `module` line, when it has one, makes it a module of the workspace too.
- `use` counts in the root `prague.mod` only, the nearest one above an input
  that has a `use`; a fetched module's is ignored.
- One run may take inputs from several modules of one workspace.
- `generate` in a workspace writes exactly the files it was given. A
  declaration of any other file -- the same module, another used one, or a
  required one -- is not written by default: it comes from the project or
  package that generates it. `generate=used|all` on a root require opts a
  remote module without a package in, and `--imports` overrides.
- `praguec mod` commands edit the nearest `prague.mod` and resolve and lock at
  the workspace root.

**One run is one graph.** Outside a workspace, every input with a `prague.mod`
above it must have the same one. Inputs under two are refused ("the inputs
belong to two modules"), since one module's imports would otherwise resolve
against the other's requires: run each module separately, or `use` both from a
root.

**The cache** is `$PRAGUE_MODCACHE`, or `praguec/mod` under the user's cache
directory, keyed by module path and commit. praguec fetches with git at depth 1
and extracts only the module's directory, so authentication, ssh and
`url.<base>.insteadOf` are git's own.

**What is generated.** `generate` writes every declaration of the files named
on the command line, and of what they import whatever each imported file's mode
allows:

| Mode | Writes |
|---|---|
| `used` (default) | what a named file reaches: its members' types (enums, records, structs, unions and their discriminants), the targets its foreign keys name, and what those reach in turn. A view's source only when something else needs it. |
| `none` | nothing: the consumer has the types already, from a package |
| `all` | every declaration of the file |

A require sets its module's mode, `require <module> <ref> generate=none`;
`generate --imports <mode>` overrides every import, local ones included. C#
writes the selected declarations one by one; Go and Rust write each file that
holds one, whole, since a Go package and Rust's sibling modules are files.

**The version collision** the sketch flags stands: a git ref is a third thing
called a version, beside `revision 1;` and the per-table major/minor.
