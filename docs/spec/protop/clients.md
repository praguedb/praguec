# 10. Clients

A service reads some tables and views as caches and writes some tables. A
consuming service registers each cache by hand: one `AddCache<TCache, TKey,
TValue>` line per view, with the key type and the cache class spelled out
again. A `client` names what the service reads and writes once, and the
backend writes the registration.

```protop
/// The back office: it edits shows and live objects.
client BrandBackoffice {
  consume SlimTicketType;
  produce BPShowCacheItem;
  consume, produce LiveObjectCacheItem;
}
```

Each line opens with its verbs, `consume`, `produce`, or both joined by a
comma in either order, and then names a table or a view, by its name or its
namespace-qualified name, resolved the way a type is (section 2). A client
declares no type and owns no tag; it is not in the type namespace, and nothing
can name it.

A line without a verb is `PRAGUEC0346`, and a verb written twice on one line is
`PRAGUEC0347`. A member is written on one line with every verb it takes:
listing it again, under the same verb or the other, is `PRAGUEC0349`. An
unknown name is `PRAGUEC0341`. A client that lists nothing is `PRAGUEC0345`.
Two clients of one name in one namespace would emit one class: `PRAGUEC0344`.
The C# registration names each cache after its member, so a client that
consumes two members of one name from two namespaces is `PRAGUEC0353`.

## consume

**A table, or a view of a table that selects its key.** A cache is keyed by
identity, and only a table has one. A view has its table's, when it lists the
key member. A record, a view of a record, a struct, an enum and a union are
`PRAGUEC0342`, and so is a view that leaves the key out.

**One cache per topic.** A cluster consumes a topic into one cache. Two
consumed members over one table (two views of it, or the table and a view of
it) are `PRAGUEC0343`, and so are two tables that name one `[topic]`.

**One member per table across a run.** praguec sees every client it compiles
in one run, and any of them may be registered on the same cluster, so across
the run a table is consumed through one member: one client consuming
`SlimShow` and another `TinyShow`, or one the view and another the table, is
`PRAGUEC0350`. Two clients that consume the same member are fine: each is a
registration, and the runtime registers the cache once (below). Clients
compiled in separate runs are beyond the check; Prague fails at startup when
two of them put two caches on one topic of one cluster.

## produce

**A table with a key.** A producer writes a table's rows by their key. A view
is what a reader selects from those rows, so producing one is `PRAGUEC0348`,
whose message names the view's table; so is producing a record, a struct, an
enum, a union, or a table without a key. `consume, produce` holds the member
to both rules, so it names a table.

Producing emits nothing yet, in any backend. The line records what the
service writes, and the check holds it to tables. Two produced tables may
share a topic: nothing is loaded from them, so no cache conflicts.

## Joins

A client joins the caches it consumes. Relations are declared on tables
(section 6), and a view inherits those of the members it lists; within a
client, a consumed member whose relation points at table `T` joins the
client's cache over `T`, whether that is `T` or a view of it:

```protop
table Ticket {
  key key = 1 (show_id, seat);
  int64 show_id = 2 [references(Show)] [references(LiveObject)];
  int32 seat = 3;
}

view SlimShow   of Show   { id; name; }
view SlimTicket of Ticket { key; show_id; seat; }

client BoxOffice {
  consume SlimTicket;   // show_id joins SlimShow
  consume SlimShow;     // LiveObject is not consumed: that relation joins nothing
}
```

Nothing is written to ask for a join. The tables say what can be joined and
the client says what is loaded; a view that leaves the foreign key out cannot
join, and that is how a service opts out. One cache per topic means a client
has at most one cache over `T`, so a join is never ambiguous. A relation whose
target the client does not consume joins nothing, so no join points at a cache
the service does not load. A table consumed directly joins the same way.

The join is on the type in C#, so it must be the same in every client that
consumes the declaration. One member per table across a run guarantees it:
every client that reaches `Show` reaches it as the same cache. What a client
produces joins nothing.

## C#

A client that consumes emits a static class `<Name>Client` with one extension
method, `AddPrague<Name>Caches`:

```csharp
services.AddPragueBrandReaderCaches();                               // cluster "kafkaCaches"
services.AddPragueBrandReaderCaches(o => o.BootstrapServers = "...");
services.AddPragueBrandReaderCaches(cluster: "events");
services.AddPragueBrandReaderCaches(caches: c =>
    c.SlimShow.WithValueFilter(s => s.IsActive).WithAfterHandler<ShowIndexer>());
```

It calls Prague.Kafka's `AddKafkaCaches` with one `AddCache` per consumed
member. The key type is the member's key, or the tuple a composite key is. The
cache class is the one Prague's generator writes: `[DataCache]`'s name when
the declaration gives one, else the declaration's name and `Cache`. A client
that only produces emits nothing: a registration with no caches would start a
consumer that reads nothing.

The only options are the broker's. `configure` sets `KafkaCachesOptions`
(bootstrap servers, client settings, topic-template vars, OAuth), applied over
the configuration section the cluster is named after. `cluster` names that
section and the consumer the caches join. Where a service reads from is a
deployment's choice, so it is a parameter and not part of the schema.

**Options on a cache go through `caches`.** The class also holds a nested
`Caches` class with one property per consumed member, named after it. Each
property is the `KafkaCacheHandlerBuilder<TCache, TKey, TValue>` that
Prague.Kafka's `AddCache` returned for that member, so its key, value and
header filters and its after-handlers chain on it, typed by the member's row
and key. The registration builds a `Caches` and passes it to `caches`, during
the call, so the lambda may capture locals. Every option Prague.Kafka adds
appears there without a new praguec. The class is `ClientCaches` when a
member is itself named `Caches`, which C# would not allow beside it. An option
belongs to the cache, not the client: Prague.Kafka returns the first
registration's builder to every later one, so options set through two clients
that share a cache stack on it, and a filter on a cache another member joins
to leaves that join with nothing to point at for the rows it drops.

**Calling it more than once is safe.** The first registration for a cluster
creates its consumer, and later ones add to it. That holds for the same client
again and for another client on the same cluster, and a cache two clients list
is registered once. This is Prague.Kafka's behaviour from 0.12.1
(nanov/prague.net#141), which the emitted method relies on; before it, a
second registration for a cluster was silently not consumed. A cache
registered on two clusters fails at registration, and two caches on one topic
in one cluster fail when the host starts.

**Every keyed table and view is a `[DataCache]` type.** C# writes
`[DataCache]` on it, so Prague's generator writes its cache, whether or not a
client lists it, unless the run only embeds it (§4). A schema's own `[cs: DataCache(...)]`, which names the cache
class, is kept as written instead. A client only decides which of those caches
a service registers and joins.

**A cache no service writes is `[PragueReadOnly]`**, or
`[PragueCache(Producible = false)]` from `--lang cs-prague1`, which also marks
a view no client lists. A consumed view is only ever selected from its table,
and a consumed table that no client of the run produces is written by someone
else: only the consumer fills either. C# marks both `[PragueReadOnly]`, and
Prague's generator writes them no `Add…` or `Remove…` methods, the
`…AndProduce` ones included. A table some client of the run produces, `consume,
produce` or another client's `produce`, stays writable. A type no client lists
is not marked. The attribute is Prague's, from Prague.Attributes, so the
emitted code needs a Prague that has it.

A client is emitted only from a file the run names. An imported file's client
is that file's consumer's registration, not this one's.

## Rust

A client that consumes emits a struct `<Name>Client` holding an
`Arc<praguedb::Cache<K, V>>` per consumed member, named after it in snake
case, and a struct `<Name>Caches` holding a `praguedb::kafka::Options<K, V>`
per member. `register` takes a `praguedb::kafka::Consumer` and the options,
and returns the client:

```rust
let mut consumer = Consumer::new(Config { brokers, vars, ..Default::default() });
let box_office = BoxOfficeClient::register(&mut consumer, BoxOfficeCaches::default())?;
let reader = BrandReaderClient::register(&mut consumer, BrandReaderCaches {
    slim_show: Options::new().value_filter(|s: &SlimShow| s.is_active, false),
    ..Default::default()
})?;
tokio::spawn(consumer.run(shutdown));
```

Brokers, topic-template vars and client properties are the consumer's
`Config`, so the struct has neither C#'s `configure` nor its `cluster`: a
cluster is a consumer.

**Each cache is registered on its row type's topic.** Every table with a
topic, and every view of one, implements `praguedb::Topic`, and `register`
asks the consumer for `cache_of::<T>()`. The topic is the table's `[topic]`,
else the string literal of a `[cs: DataCacheTopic("...")]` on the member or
its table, which is how schemas transcribed from C# name it. A client that
consumes a member with neither cannot be written in Rust, and praguec says
so.

**Registering twice is safe, and a shared cache is one cache.** The consumer
binds one cache per topic. A later registration of that topic, from the same
client, another one, or code calling `cache` or `cache_of` by hand, gets the
cache already bound, and its options stack on the first: every value filter
must pass, and every after handler runs. That is Prague.Kafka's rule for a
cache two registrations share. A topic bound to a cache of another row type
fails at registration. This needs praguedb 0.2.0, which added
`Consumer::cache_of`.

**Joins are lookups on the client.** The client is the join scope here as in
C#, but a Rust row is plain data with no access to a cache, so a join is
emitted on the client instead of on the type. For each consumed member's
foreign key `fk` that joins a cache the client consumes:

- a method `<member>_<fk>(&self, row) -> Option<Arc<Target>>` looks up the
  row `fk` names. A list of keys gets `Vec<Arc<Target>>` instead, skipping
  keys with no row, in the list's order. A foreign key that joins two of the
  client's caches gets each method suffixed with its target's name.
- a many-to-one key also gets a field `<member>_by_<fk>`, a
  `praguedb::ManyIndex` over the member's cache keyed by the target's key:
  the rows that refer to each target, as Prague's symmetric Many index. It is
  the cache's index named `fk`, so every client sharing the cache shares the
  index. A one-to-one key is the row's own key, which the cache already looks
  up, and a list holds many keys, which a Many index does not; neither gets
  one.

An enum foreign key is converted to its backing scalar, and a string interned
on one side and not on the other is converted through `&str`.

A client is emitted in the module of the file that declares it, and imports
its members' modules. Plain mode and `--views=false` emit no client: neither
is a consumer's emission.

## Go

Nothing yet. A Go consumer registers caches through prague.go's API, and a
client emits no code there.
