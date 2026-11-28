# praguec

## Agent skills

### Issue tracker

Issues live as GitHub issues on `praguedb/praguec`, managed via the `gh` CLI. See `docs/agents/issue-tracker.md`.

### Triage labels

The five canonical roles, each label string equal to its name. See `docs/agents/triage-labels.md`.

### Commits

Conventional Commits; the release workflow derives the version from them. See
`docs/agents/commits.md`.

### Build loop

How an autonomous session runs a `M<n>:` build ticket end to end, and the
frontend conventions it must not break. See `docs/agents/build-loop.md`.

### Domain docs

Single-context: `CONTEXT.md` + `docs/adr/` at the repo root. See `docs/agents/domain.md`.

### Language spec

`docs/spec/protop.md` is an **index**, not the spec. Its table names one file per
section and says which task needs which. Read the sections the task names and
stop; the whole spec is four times the size of any one job in it.
