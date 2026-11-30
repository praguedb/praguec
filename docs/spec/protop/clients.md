# 10. Clients

A consuming service declares the views it reads, and then registers each of
them as a cache by hand: one `AddCache<TCache, TKey, TValue>` line per view,
with the key type and the cache class spelled out again. A `client` names the
set once, and the backend writes the registration.

```protop
/// What the brand reader loads.
client BrandReader {
  SlimShow;
  SlimTicketType;
  LiveObjectCacheItem;
}
```

Each line is a table or a view, by its name or its namespace-qualified name,
resolved the way a type is (section 2). A client declares no type and owns no
tag; it is not in the type namespace, and nothing can name it.

## What a member may be

**A table, or a view of a table that selects its key.** A cache is keyed by
identity, and only a table has one. A view has its table's, when it lists the
key member. A record, a view of a record, a struct, an enum and a union are
`PRAGUEC0342`, and so is a view that leaves the key out. An unknown name is
`PRAGUEC0341`. A client that lists nothing is `PRAGUEC0345`.

**One cache per topic.** A cluster consumes a topic into one cache. Two
members over one table (the same declaration twice, two views of it, or the
table and a view of it) are `PRAGUEC0343`, and so are two tables that name one
`[topic]`. The check is within one client. Two clients that list the same
member are fine: each is a registration, and the runtime registers the cache
once (below).

**One client of a name per namespace.** Two would emit one class: `PRAGUEC0344`.

## C#

A client emits a static class `<Name>Client` with one extension method,
`AddPrague<Name>Caches`:

```csharp
services.AddPragueBrandReaderCaches();                               // cluster "kafkaCaches"
services.AddPragueBrandReaderCaches(o => o.BootstrapServers = "...");
services.AddPragueBrandReaderCaches(cluster: "events");
```

It calls Prague.Kafka's `AddKafkaCaches` with one `AddCache` per member. The
key type is the member's key, or the tuple a composite key is. The cache class
is the one Prague's generator writes: `[DataCache]`'s name when the declaration
gives one, else the declaration's name and `Cache`.

The only options are the broker's. `configure` sets `KafkaCachesOptions`
(bootstrap servers, client settings, topic-template vars, OAuth), applied over
the configuration section the cluster is named after. `cluster` names that
section and the consumer the caches join. Where a service reads from is a
deployment's choice, so it is a parameter and not part of the schema.

**Calling it more than once is safe.** The first registration for a cluster
creates its consumer, and later ones add to it. That holds for the same client
again and for another client on the same cluster, and a cache two clients list
is registered once. This is Prague.Kafka's behaviour from 0.12.1
(nanov/prague.net#141), which the emitted method relies on; before it, a
second registration for a cluster was silently not consumed. A cache
registered on two clusters fails at registration, and two caches on one topic
in one cluster fail when the host starts.

**Members become `[DataCache]` types.** A view is emitted with `[DataCache]` so
that Prague's generator writes its cache. A table emitted in the same run gets
the attribute too, unless it already writes `[cs: DataCache(...)]`, which is
kept as written. A table emitted elsewhere has to be a cache there already.

A client is emitted only from a file the run names. An imported file's client
is that file's consumer's registration, not this one's.

## Go and Rust

Nothing yet. Their consumers register caches through their own APIs, and a
client emits no code there.
