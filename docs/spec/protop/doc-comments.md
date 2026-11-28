# Doc comments

`///` lines directly above a declaration, a member, an enum arm or a union arm are its doc. A plain `//` comment, a `/* */` comment or a blank line between them and what follows detaches them, so a doc is only ever the one written directly above. `////` is a plain comment.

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
| C# | the block as written; plain text is escaped and wrapped in `<summary>` |
| Go, Rust | plain text: tags read out (`<c>x</c>` and `<see cref="T:A.X"/>` read as `x` and `X`, `<para>` and each block tag start a paragraph, `<br/>` breaks a line), entities decoded |

A view member with no doc of its own takes its source member's, since it is the same value. A view does not take its source's doc: it is the consumer's own type.

Docs mean nothing on the wire, and `praguec breaking` ignores them.
