# Editor support for `.prague` and `prague.mod` files

Syntax highlighting for Prague schema files (`*.prague`) and module files
(`prague.mod`). Each has two grammars, one per editor family:

| Directory | Format | Editors |
|---|---|---|
| [`vscode/`](vscode/) | TextMate (`source.prague`, `source.praguemod`) | VS Code, Cursor, JetBrains IDEs, Sublime Text, and GitHub Linguist once the language is registered there |
| [`vim/`](vim/) | Vim syntax + ftdetect | Neovim, Vim |

Prague reserves no words. `key key = 1 (a, b);` is legal, and a field may be named
`date`, `list` or `key`. Both grammars therefore match a keyword by the position it
sits in, the same way the parser reads it, and not from a flat keyword list.

[`testdata/forms.prague`](testdata/forms.prague) holds one of every schema form, and
[`testdata/prague.mod`](testdata/prague.mod) one of every module-file form. Open
them after changing a grammar.

## VS Code

Build the extension and install it:

```sh
cd editors/vscode
npx @vscode/vsce package --no-dependencies --allow-missing-repository --skip-license
code --install-extension prague-0.1.0.vsix
```

The extension also highlights ` ```prague ` fences inside Markdown.

## JetBrains (Rider, GoLand, IntelliJ, RustRover)

**Settings → Editor → TextMate Bundles → +**, then pick `editors/vscode`. JetBrains
reads the VS Code extension layout directly.

## Neovim

With lazy.nvim:

```lua
{ dir = "/path/to/praguec/editors/vim" }
```

Without a plugin manager, put the directory on the runtime path in `init.lua`:

```lua
vim.opt.rtp:append("/path/to/praguec/editors/vim")
```

`*.prague` files get `filetype=prague`, the syntax highlighting, and
`commentstring=// %s`, so `gc` comments lines.

A `prague.mod` gets `filetype=praguemod`, with the same `commentstring`. Neovim
would otherwise read it as `modsim3` by its extension, so
`ftdetect/praguemod.lua` registers the filename, which outranks that rule; Vim
gets the same from `ftdetect/praguemod.vim`. A `go.mod` keeps its own type.

## Vim

```vim
set runtimepath+=/path/to/praguec/editors/vim
```

## GitHub

GitHub highlights a file only when its language is registered in
[Linguist](https://github.com/github-linguist/linguist). Linguist accepts a new
extension once it is in use in roughly 200 unique `user/repo` repositories, which
`.prague` is not yet. The TextMate grammar in `vscode/` is the file a Linguist
pull request would submit.

Until then, a repository can borrow a related grammar via `.gitattributes`, as
this one does:

```gitattributes
*.prague linguist-language=protobuf
```

This gets comments, strings, numbers and the scalar names (`int64`, `string`,
`enum`) coloured, but GitHub's language statistics will then count `.prague`
files as Protocol Buffer. It does not help ` ```prague ` fences in Markdown.

## Keeping the grammars in step

The scalar types, collections, unprefixed annotations and backend prefixes are
closed sets in `internal/syntax/parser.go`. `internal/syntax/grammar_test.go` reads
both grammars and fails when either drifts from the parser. Adding a scalar or an
annotation therefore means editing both grammars as well.

The same holds for `prague.mod`: its directives and a require's `generate=` modes
are `Directives` and `GenerateModes` in `internal/mod/modfile.go`, and
`internal/mod/grammar_test.go` checks both module-file grammars against them.
