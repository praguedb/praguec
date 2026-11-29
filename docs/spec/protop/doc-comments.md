# Doc comments

A doc comment is C#'s: `///` lines or a `/** */` block, directly above a declaration, a member, an enum arm or a union arm. The lexical rules are C#'s too (ECMA-334, Annex D.3.1):

- One whitespace character after `///` is not part of the text when every line has one. A bare `///`, a paragraph break, is not counted.
- In `/** */`, a `*` that opens every line after the first is a margin, and goes with one space after it. `/**/` is an empty plain comment, and `////` a plain one.
- A blank line or a plain comment between the doc and what follows detaches it.

The text is C#'s XML doc format, because C# is the one consumer whose tools read nothing else: IntelliSense shows a doc comment only from its `<summary>`. Plain text is accepted too.

```protop
/// <summary>A show on sale at a <see cref="Venue"/>.</summary>
/// <remarks>Cached by <c>id</c>.</remarks>
table Show {
  /// Seats left.
  int32 seats = 2;
}
```

| Backend | Emits |
|---|---|
| C# | the comment as written; plain text is escaped and wrapped in `<summary>` |
| Rust | Markdown, which rustdoc renders: `<c>` a code span, `<code>` a ```` ```text ```` block (so no doctest runs it), a `cref` an intra-doc link, `<see href>` a link, `<list>` a list, `<term>` bold |
| Go | plain text in godoc's syntax: references read as their names, lists indented `  - `, code tab-indented |

Rustdoc and godoc both take the first line or sentence as the synopsis, the job C#'s `<summary>` does, so in both the summary comes first wherever it was written. The other parts follow in written order, an `<example>` under the `# Examples` heading both render. A `cref` loses its ID prefix, namespace and type arguments (`T:Shop.List{T}` reads as `List`).

A view member with no doc of its own takes its source member's, since it is the same value. A view does not take its source's doc: it is the consumer's own type.

An inherited doc is moved into the view, whose namespace and members may differ from its source's. A cref to the source declaration names the view; a cref to a member the view leaves out becomes `<c>Name</c>` (a `<seealso>` is dropped, a `<see>` with its own text keeps the text); a cref to another declaration names the view's file's one view of it when there is exactly one, as its foreign key does (a member of it stays on the view when the view selects that member), and otherwise the declaration, fully qualified, so several views of it name none, as PRAGUEC0336 declines to pick. A dotted cref (`Contracts.Currency`, `Currency.USD`) is resolved as C# would resolve it in the source's namespace (that namespace, then each enclosing one, then the global one) and written fully qualified. A prefixed cref (`T:`), a generic one, one naming nothing in the schemas, and a doc the consumer wrote itself are left as written.

A file's own docs keep their crefs, with one exception: a short cref to a declaration of another namespace, reached through an import (`<see cref="PlatformSettingType"/>`, or `PlatformSettingKey.TenantId`), is written fully qualified. The emitted file imports a namespace only for its members' types, so the short name could otherwise name nothing there (CS1574).

`<inheritdoc/>` asks for a doc explicitly, and praguec resolves it rather than emitting it, because a consumer generating with `generate=none` does not compile the source type and C# would have nothing to inherit from (Go and Rust have no inheritdoc). A doc that is exactly one `<inheritdoc/>`:

- on a view takes its source's doc, and on a view member its source member's;
- with `cref="T"` takes the doc of `T`, any declaration in scope, and with `cref="T.Member"` that member's. It may sit on any declaration or member.

The text is rebased into where it now sits by the rules above. A view member whose source member's doc is an `<inheritdoc/>` gets what that resolves to. An `<inheritdoc/>` that names nothing with a doc (no source, an unknown cref, a target without a doc, or a cycle) warns `PRAGUEC0411` and documents nothing. An `<inheritdoc/>` mixed with other text, or on an enum arm or union arm, is left for C# as written.

Two warnings, which do not stop the schema, as they do not stop C#'s compiler:

- `PRAGUEC0408`: the comment uses tags and is not well-formed XML. C# drops it from its doc file; Go and Rust get its text with the tags removed. Escape `<` and `&` as `&lt;` and `&amp;`, and write a generic `cref` as `List{T}`.
- `PRAGUEC0409`: the comment documents nothing. It sits above a `revision`, a `namespace`, an `import`, a `reserved` line or a closing brace, or something detaches it from what follows.

Docs mean nothing on the wire, and `praguec breaking` ignores them.
