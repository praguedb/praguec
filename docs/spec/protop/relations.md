# 6. Relations

`references(T)` names a table. Under the shared-repo model this always resolves: `Show` is the table and its five siblings are views of it, so there is nothing to disambiguate. Relations are annotations on members, so a view inherits the relations of the members it lists — no rule needed forbidding views from declaring their own.

**Cardinality is derived, never declared.** Compare the foreign key against the declaring type's own key:

| | |
|---|---|
| FK *is* the whole key | one-to-one — the key enforces it |
| FK is part of a composite | many-to-one — the rest of the composite distinguishes the many |
| FK is in no key | many-to-one, unconstrained |

One-to-many is the same fact read backwards and needs no declaration. A key that is exactly two foreign keys is a join table; the corpus has none.

Checked against every cached corpus type:

- `TicketType` — key `(event_id, ticket_type_id)`, FK is part → many TicketTypes per Show ✅
- `LiveObject` — key `event_id`, which *is* the FK → exactly one per Show ✅
- `Search` — key `(event_id, channel_id)`, FK is part → many Searches per Show ✅
- `Show.tour_id` — in no key → many Shows per Tour ✅

**Sound, not complete.** Every one-to-one it reports is real, because the key enforces it. A many-to-one it reports may be one-to-one in truth with nothing in the schema saying so — an FK outside the key that happens to be unique. The rule is not wrong about anything it can see; it declines to promise. A declared `one_to_one` errs the other way, asserting uniqueness nothing checks, and an unchecked assertion of uniqueness is worse than a missing one because code will trust it. No `unique` keyword until the corpus shows the escaping case.

**A foreign key holds its target's key.** The member's type is the target's key type: the same scalar, a `list<T>` of it (many keys, many-to-one), or an enum backed by it, since an enum holds its backing scalar (`Currency quote` with `enum Currency : uint16` references a `key uint16 number`). An optional foreign key matches only a key whose type is a reference in C# (`string`), because there `long?` and `long` are two types. A target with a composite key cannot be referenced by one member. Anything else is PRAGUEC0335.

**A `[unique]` foreign key, for `--lang cs-prague1`.** The producer's `[unique]` says that no two rows hold the value, so a key that has it is one-to-one: the join from the target gives one row, not a list. A consumer that wants the list asks for `[index(many)]` on that member of its view, and is many-to-one again. A bare `[index]` there is legal and adds nothing. `[index(range)]` is still `PRAGUEC0339`. A list of keys stays many-to-one, and a foreign key that is the whole key stays one-to-one. The compiler does not check that the data keeps the promise: if two rows hold one value, the target finds the last one written. The other languages derive the cardinality from the key alone, and so do `praguec check` and `praguec breaking`: they still refuse the bare `[index]` with `PRAGUEC0339`, and warn PRAGUEC0338 that the `[index(many)]` is redundant.

**Emission.** A relation is a fact about the tables, and it emits nothing by itself. What it becomes in code is a join, and a join is between two caches one service loads, which a `client` names (section 10): within a client, a consumed member whose relation points at table `T` joins the client's cache over `T`, the table or a view of it, and nothing when the client consumes none. C# writes that join as Prague's foreign key on the member, `[DataCacheForeignKey<global::Ns.Target>(DataCacheJoinType.OneToOne | ManyToOne)]`, the target being the joined cache's type and the join type the derived cardinality; a view member's cardinality is derived again against the view's key. A member that references several tables joins each one its client consumes. A relation no client joins is not written: Prague registers a cache's whole foreign-key component, and a target no consumer feeds would be an empty cache that every join quietly misses. PRAGUEC0336, the warning for a file with two views of the target, is retired: one cache per topic makes a client's cache over `T` unique. A ManyToOne member needs no `[index]`: Prague builds a symmetric Many index from the key itself, the reverse lookup a join walks. `[index]` or `[index(many)]` there is redundant, warns PRAGUEC0338 and emits nothing (an explicit index beside the key would warn CACHE042 in the consumer's build); `[index(range)]`, or an index made unique by `[unique]`, cannot coexist with the key and is PRAGUEC0339 (Prague's CACHE041). Rust writes a client's joins on the client, as lookups and reverse indexes (section 10). Go emits nothing for relations yet.

### What is not a relation

`GenreId`, `CountryId`, `TourId`, `HeadlinerId`, `OpenerId` — 25 members across the corpus — name no cached type, and every one of the 15 pairs among them carries a `StaticDataRef` copy. `EventId` and `TicketTypeId`, 11 members, do name a cached type and carry no copy.

Exactly complementary: the copy exists because the referent does not. Each of these is the id half of an embedded pair whose other half is the `StaticDataRef` beside it. Binding the two was `snapshot_of`, now deferred.

The cost, stated exactly: the one check it bought was that both halves agree about presence, and 3 of the 15 pairs disagree. `SlimShow` has `long? HeadlinerId` beside a non-nullable `StaticDataRef Headliner = null!`. Phase 1 emits that as written and says nothing. Known gap, not an oversight.
