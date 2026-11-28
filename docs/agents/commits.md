# Commit messages

The release workflow reads commit messages to pick the next version, and the
release notes group commits by their type. A message that skips the convention
still ships, but lands under "Other changes" and counts as a patch.

## Format

```
<type>(<scope>)!: <summary>

<body: what changed and why, wrapped at 72>

BREAKING CHANGE: <what a user has to change>
```

`<scope>` and `!` are optional. The summary is imperative, lower-case after the
colon, no trailing period, under about 70 characters.

## Types

| Type | Use for | Version |
|---|---|---|
| `feat` | something a user can now do: a flag, a scalar, an annotation, a backend | minor |
| `fix` | wrong output or a wrong diagnostic, made right | patch |
| `perf` | faster or smaller, same output | patch |
| `refactor` | restructured, same behaviour | patch |
| `docs` | spec, README, ADRs only | none in notes |
| `test` | tests only | none in notes |
| `ci`, `chore` | workflows, tooling, housekeeping | none in notes |

`docs`, `test`, `ci` and `chore` are left out of the release notes. A release
of nothing but those is still a patch.

## Scopes

The part of praguec the change is in: `syntax`, `check`, `diag`, `cs`, `go`,
`rust`, `cli`, `spec`, `release`. Leave it off when the change spans several.

## Breaking changes

Mark them with `!` after the type, a `BREAKING CHANGE:` footer, or both. For
praguec, breaking means a schema that compiled no longer does, generated code
changes shape so consumers must edit their code, a flag is removed or renamed,
or the wire bytes change. Below 1.0 a breaking change bumps the minor version.

## Examples

```
feat(rust): --emit plain targets prague-serde instead of the prague crate
fix(check): PRAGUEC0328 reports the member, not the enum
feat(syntax)!: enum backings take the uint names, not the C# ones

BREAKING CHANGE: `enum X : ushort` is now `enum X : uint16`.
docs(spec): the integer ladder table
ci(release): attest each archive
```

## Releases

The full flow is in the README under Releasing. Whoever runs a release picks
stable or pre-release and may force the bump (`patch`, `minor`, `major`);
left on `auto`, these messages decide it.
