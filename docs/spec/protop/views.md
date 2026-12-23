# 5. Views

A view is a field subset of a table or record, at that source's tags. Tag, type and presence come from the source; the view line carries the name and an optional rename.

**A view may add untagged members. A view may never add a tag.** Not policy — structure. The producer writes the table, so a tag the table does not declare is never written by anyone and would deserialize to nil forever, while squatting a slot the table might later claim. Only the table extends the tag space. This is the same rule as *no tag, no wire slot*, one level down.

Protobuf's answer to the same pressure is extension ranges: an owner reserves `extensions 100 to 199;` and a foreign file claims tags inside it. That works because a *producer* can populate an extension. In a single-producer topic nobody writes outside the table, so the mechanism would delegate slots that stay empty. The asymmetry of the pipeline is what rules it out.

**A view inherits the topic.** It is a property of the table, so restating it on the view was the last piece of view-as-second-copy — and inheriting it means a view cannot point at the wrong topic. The table writes it as `[topic("...")]` (see [annotations](annotations.md)); a view that writes one is PRAGUEC0337.

**A view may narrow a member to another view.** `SlimQuote quotes;` takes tag 26 and requires `SlimQuote` to be a view of `Quote`. A leading type asks for the narrowing; a bare name takes the source's type unchanged. A view of a view stays pinned to the original tags, so `SlimQuote` cannot quietly renumber and desync tag 26.

**A view may narrow and rename in one member.** `SlimQuote quotes as o;` is still tag 26: the leading type says what the member holds, `as o` says what the consumer calls it, and the tag is the source's as it is on every other view line — neither half is about the tag. The two rules are written apart above only because they are separately motivated; refusing them together would deny a consumer a name for the subset it just took, and would buy nothing back, since the one thing a view must not invent is the number that neither half touches.

**A view's source is a table or a record.** `SlimQuote of Quote` narrows a record, because a view is about tags and members rather than identity.

### Indexes

An index has two owners, and each writes its half where it owns it.

**`[unique]` is the producer's, on the table or record field.** It says no two rows hold the same value. Only the producer writes the data, so only the producer can promise it, and it is written once for every consumer. A view member inherits it from the member it selects. On a view it is `PRAGUEC0333`, and on a list, where a row has many values, `PRAGUEC0334`.

**`[index]` is the consumer's, on the view member.** Which members a consumer looks rows up by depends on how it reads, and two consumers of one table read it differently, so the table carries no index (`PRAGUEC0331`). A bare `[index]` builds a unique index when the source member is `[unique]` and a many index otherwise. `[index(range)]` asks for an ordered index, legal on a number, a string, a time or an enum (`PRAGUEC0334` on anything else). `[index(many)]` asks for a many index over a unique member. A view cannot write `[index(unique)]`: that would be a consumer promising what the producer did not (`PRAGUEC0407`). One member takes one index (`PRAGUEC0332`).

```protop
table Show {
  int64  id     = 1;
  string code   = 2 [unique];
  Status status = 3;
  int64  starts = 4;
}

view ShowCache of Show {
  id;
  code   [index];          // unique: Show promises it
  status [index];          // many
  starts [index(range)];
}
```

The C# backend emits Prague's `[DataCacheIndex]`, with `DataCacheIndexType.Unique` or `Range` where the kind says so, on the view's property, and the file's `using Prague.Core;` with it. Go and Rust emit nothing for indexes yet.

### Computed members

Members that carry no tag and are not aliases — `StatusActual`, `IsAvailableForClient`, `IsDisabled` in the corpus — live in the hand-written partial class, not in protop. They are relocated, not deleted: a member and its attributes travel together, so moving one to the partial takes its annotations with it.

Two classes of computed member remain in the language, neither of them an expression:

- **Composite identity** — `key key = 1 (event_id, ticket_type_id);`. Borrowed from Cap'n Proto's `group`, a name over fields that keep their own ordinals. Cap'n Proto's group consumes no ordinal; this one does, because the corpus wire format already says so — the tuple is `[Key(0)]` and duplicates what tags 2 and 3 carry. Writing the tag makes the duplication visible and the collision checkable. A view that selects a composite key selects every part of it too, under any name (a part written as an alias is kept by selecting the member it aliases): the key is a name over its parts, and C# builds its tuple from them. A view that keeps the key and drops a part is PRAGUEC0351.
- **Alias** — `alias ticket_type_id = id;`. Get and set passthrough, no wire slot. It exists so a table's API matches the view that renames the field.
