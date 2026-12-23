package csprague1

import (
	"fmt"
	"strings"

	"github.com/praguedb/praguec/internal/check"
)

func writeMetadata(b *strings.Builder) {
	fmt.Fprintf(b, `
    private %[1]sPersistenceInfo __pragueMetadata__;

    /// <summary>Where the row came from: its message's timestamp, offset and partition.</summary>
    [IgnoreMember]
    [global::System.Text.Json.Serialization.JsonIgnore]
    public %[1]sPersistenceInfo __PragueMetadata__ => __pragueMetadata__;

    void %[1]sIPragueMetadataSettable.SetPragueMetadata(long timestamp, long offset)
        => __pragueMetadata__ = new %[1]sPersistenceInfo(timestamp, offset);

    void %[1]sIPragueMetadataSettable.SetPragueMetadata(long timestamp, long offset, int partition)
        => __pragueMetadata__ = new %[1]sPersistenceInfo(timestamp, offset, partition);
`, coreNS)
}

// writeEnricher writes IEnrichable<T>: the enricher that fills a consumed row
// from its message's headers and timestamp, and the two Derich that write the
// headers back. The enricher is nested in the row because it writes the row's
// private fields.
func writeEnricher(b *strings.Builder, d *check.Decl) {
	var headers, stamps []*check.Member
	for _, m := range d.Members {
		switch {
		case m.Header != nil:
			headers = append(headers, m)
		case m.FromTimestamp:
			stamps = append(stamps, m)
		}
	}
	instance := noOpEnricher + "<" + d.Name + ">.Instance"
	if len(headers)+len(stamps) > 0 {
		instance = "RowEnricher.Instance"
	}
	fmt.Fprintf(b, "\n    /// <summary>Fills a consumed row from its message's headers and timestamp.</summary>\n    public static %s<%s> GetEnricher() => %s;\n", enricherType, d.Name, instance)
	for _, sink := range []string{kafkaNS + "Headers headers", "ref " + kafkaNS + "KafkaHeaders headers"} {
		fmt.Fprintf(b, "\n    /// <summary>Adds the members read from headers to <paramref name=\"headers\"/>.</summary>\n    public static void Derich(%s entity, %s)\n    {\n", d.Name, sink)
		for _, m := range headers {
			writeDerich(b, d, m)
		}
		b.WriteString("    }\n")
	}
	if len(headers)+len(stamps) == 0 {
		return
	}
	fmt.Fprintf(b, `
    private sealed class RowEnricher : %[1]s<%[2]s>
    {
        public static readonly RowEnricher Instance = new();

        public override void Enrich(%[2]s entity, in %[3]sRawHeaders headers, %[3]sTimestamp timestamp)
        {
`, enricherType, d.Name, kafkaNS)
	if len(headers) > 0 {
		b.WriteString("            foreach (var (name, value) in headers)\n            {\n")
		for i, m := range headers {
			word := "else if"
			if i == 0 {
				word = "if"
			}
			fmt.Fprintf(b, "                %s (global::System.Text.Ascii.Equals(name, %qu8))\n                {\n", word, headerName(d, m))
			writeEnrich(b, d, m)
			b.WriteString("                }\n")
		}
		b.WriteString("            }\n")
	}
	for _, m := range stamps {
		value := "timestamp.UnixTimestampMs"
		if m.Type.Name == "timestamp" {
			value = "timestamp.UtcDateTime"
		}
		fmt.Fprintf(b, "            entity.%s = %s;\n", backingField(propertyName(d, m)), value)
	}
	b.WriteString("        }\n    }\n")
}

func headerName(d *check.Decl, m *check.Member) string { return or(m.Header.Name, propertyName(d, m)) }

// writeEnrich reads one header into its member, in the forms Prague.Codegen
// reads: an int or long as its raw bytes or as MessagePack, a string as UTF-8,
// a uuid as 16 bytes, anything else as MessagePack.
func writeEnrich(b *strings.Builder, d *check.Decl, m *check.Member) {
	const in = "                    "
	field := "entity." + backingField(propertyName(d, m))
	bare := m.Type
	bare.Optional = false
	try := func(word, call string) {
		fmt.Fprintf(b, "%s%s (%s%s)\n%s    %s = ", in, word, headersSerDe, call, in, field)
	}
	switch {
	case isString(m.Type):
		fmt.Fprintf(b, "%s%s = %sDeserializeString(value);\n", in, field, headersSerDe)
	case bare.Name == "int32" && bare.Kind == check.TypeScalar:
		try("if", "TryDeserializeInt(value, out var raw)")
		b.WriteString("raw;\n")
		try("else if", "TryDeserializeMessagePackExact<int>(value, out var packed)")
		b.WriteString("packed;\n")
	case bare.Name == "int64" && bare.Kind == check.TypeScalar:
		try("if", "TryDeserializeLong(value, out var raw)")
		b.WriteString("raw;\n")
		try("else if", "TryDeserializeMessagePackExact<long>(value, out var packed)")
		b.WriteString("packed;\n")
	case bare.Name == "uuid" && bare.Kind == check.TypeScalar:
		try("if", "TryDeserializeGuid(value, out var guid)")
		b.WriteString("guid;\n")
	default:
		try("if", "TryDeserializeMessagePack<"+fieldType(m)+">(value, out var packed)")
		b.WriteString("packed;\n")
	}
}

func writeDerich(b *strings.Builder, d *check.Decl, m *check.Member) {
	value := "entity." + propertyName(d, m)
	serialize := "SerializeMessagePack"
	switch {
	case isString(m.Type):
		serialize = "SerializeString"
	case m.Type.Kind == check.TypeScalar && m.Type.Name == "uuid":
		serialize = "SerializeGuid"
	}
	indent := "        "
	if m.Type.Optional {
		fmt.Fprintf(b, "%sif (%s is { } %s)\n", indent, value, "v"+propertyName(d, m))
		value = "v" + propertyName(d, m)
		indent += "    "
	}
	fmt.Fprintf(b, "%sheaders.Add(%q, %s%s(%s));\n", indent, headerName(d, m), headersSerDe, serialize, value)
}

// cacheKafka is what Prague.Kafka asks of a cache it feeds.
const cacheKafka = `
    private string? _topic;
    private int _partitionCount;

    /// <summary>The topic the rows are read from: the one its registration resolved, else <see cref="TopicNameTemplate"/>.</summary>
    public string Topic => _topic ?? TopicNameTemplate;

    /// <summary>How many partitions the topic has, read when the consumer starts. 0 until then, or when it is not known.</summary>
    public int PartitionCount => _partitionCount;

    static void global::Prague.Kafka.IKafkaConfigurable<$Cache>.ConfigureTopic($Cache cache, string topicName)
        => cache._topic = topicName;

    static void global::Prague.Kafka.IKafkaConfigurable<$Cache>.ConfigurePartitionCount($Cache cache, int partitionCount)
        => cache._partitionCount = partitionCount;

    /// <summary>Writes every row to the file at <paramref name="path"/>, as the Kafka records they would be.</summary>
    public void CreateDump(string path)
    {
        using var rows = Cache.Query().ExecutePooled();
        var records = new List<global::Prague.Kafka.Dump.PragueConsumeResult>(rows.Count);
        for (var i = 0; i < rows.Count; i++)
        {
            var row = rows[i];
            var headers = new global::Nanov.Kafka.Headers();
            $Row.Derich(row, headers);
            var written = new List<global::Prague.Kafka.Dump.PragueHeader>(headers.Count);
            for (var h = 0; h < headers.Count; h++)
                written.Add(new global::Prague.Kafka.Dump.PragueHeader { Key = headers[h].Key, Value = headers[h].GetValueBytes() });
            var origin = row.__PragueMetadata__;
            records.Add(new global::Prague.Kafka.Dump.PragueConsumeResult
            {
                Topic = Topic,
                Partition = origin.Partition,
                Offset = origin.Offset,
                TimestampMs = origin.Timestamp,
                Key = global::Prague.Kafka.Generated.CacheSerde<$Key>.Serialize(row.$key),
                Value = global::Prague.Kafka.Generated.CacheSerde<$Row>.Serialize(row),
                Headers = written,
            });
        }
        var bytes = global::MessagePack.MessagePackSerializer.Serialize(records, global::Prague.Kafka.PragueMessagePack.Options);
        if (global::System.IO.Path.GetDirectoryName(path) is { Length: > 0 } directory)
            global::System.IO.Directory.CreateDirectory(directory);
        global::System.IO.File.WriteAllBytes(path, bytes);
    }
`

// cacheNoProduce is a cache no client produces: Prague.Kafka gives every cache
// a producer, and this one has no use for it.
const cacheNoProduce = `
    static void global::Prague.Kafka.IKafkaProducerConfigurable<$Cache>.ConfigureProducer($Cache cache, global::Prague.Kafka.IO.KafkaCacheProducer producer) { }
`

// cacheProduce is how a service writes rows to the topic.
//
// The partition is resolved before the store is written: a key stays on the
// partition its row is stored on, and a call that asks for another throws and
// changes nothing.
const cacheProduce = `
    private global::Prague.Kafka.IO.KafkaCacheProducer? _producer;

    static void global::Prague.Kafka.IKafkaProducerConfigurable<$Cache>.ConfigureProducer($Cache cache, global::Prague.Kafka.IO.KafkaCacheProducer producer)
        => cache._producer = producer;

    /// <summary>
    /// Stores a row as of now, and produces it when the cache did not hold an equal one. A row that replaces another
    /// goes to that one's partition, and the producer chooses a new key's.
    /// </summary>
    public void AddOrUpdateAndProduce($Row document)
        => AddOrUpdateAndProduce(PersistenceInfo.UnknownPartition, document, false);

    /// <summary>
    /// Stores a row as of now, and produces it. Unless <paramref name="force"/> is true, a row the cache holds an equal
    /// of is not produced.
    /// </summary>
    public void AddOrUpdateAndProduce($Row document, bool force)
        => AddOrUpdateAndProduce(PersistenceInfo.UnknownPartition, document, force);

    /// <summary>
    /// Stores a row as of now, and produces it to <paramref name="partition"/> when the cache did not hold an equal one.
    /// </summary>
    /// <exception cref="global::System.ArgumentOutOfRangeException">The topic has no such partition.</exception>
    /// <exception cref="global::System.InvalidOperationException">The key is stored on another partition.</exception>
    public void AddOrUpdateAndProduce(int partition, $Row document)
        => AddOrUpdateAndProduce(partition, document, false);

    /// <summary>
    /// Stores a row as of now, and produces it to <paramref name="partition"/>. Unless <paramref name="force"/> is true,
    /// a row the cache holds an equal of is not produced.
    /// </summary>
    /// <exception cref="global::System.ArgumentOutOfRangeException">The topic has no such partition.</exception>
    /// <exception cref="global::System.InvalidOperationException">The key is stored on another partition.</exception>
    public void AddOrUpdateAndProduce(int partition, $Row document, bool force)
    {
        var key = document.$key;
        partition = Route(key, partition, document);
        if (Cache.AddOrUpdate(key, Taken(document)) || force)
            Producer.Produce(Topic, partition, key, document);
    }

    /// <summary>
    /// Stores a row as of now, and produces it when the cache did not hold an equal one. <paramref name="onWrite"/> edits
    /// it first, as in AddOrUpdate, and the message carries the edit.
    /// </summary>
    /// <exception cref="global::System.InvalidOperationException"><paramref name="onWrite"/> changed the key.</exception>
    public void AddOrUpdateAndProduce($Update document, Action<$Update, $Row?> onWrite)
        => AddOrUpdateAndProduce(PersistenceInfo.UnknownPartition, document, onWrite);

    /// <summary>
    /// Stores a row as of now, and produces it to <paramref name="partition"/> when the cache did not hold an equal one.
    /// <paramref name="onWrite"/> edits it first, as in AddOrUpdate, and the message carries the edit.
    /// </summary>
    /// <exception cref="global::System.ArgumentOutOfRangeException">The topic has no such partition.</exception>
    /// <exception cref="global::System.InvalidOperationException">The key is stored on another partition, or <paramref name="onWrite"/> changed it.</exception>
    public void AddOrUpdateAndProduce(int partition, $Update document, Action<$Update, $Row?> onWrite)
    {
        var key = document.$key;
        partition = Route(key, partition, document);
        if (AddOrUpdate(document, onWrite))
            Producer.Produce(Topic, partition, key, ($Row)document);
    }

    /// <summary>
    /// Stores a row as of now, and produces it when the cache did not hold an equal one. <paramref name="onWrite"/> edits
    /// it first, given <paramref name="state"/> so that it need not capture anything.
    /// </summary>
    /// <exception cref="global::System.InvalidOperationException"><paramref name="onWrite"/> changed the key.</exception>
    public void AddOrUpdateAndProduce<TState>($Update document, TState state, Action<$Update, $Row?, TState> onWrite)
        => AddOrUpdateAndProduce(PersistenceInfo.UnknownPartition, document, state, onWrite);

    /// <summary>
    /// Stores a row as of now, and produces it to <paramref name="partition"/> when the cache did not hold an equal one.
    /// <paramref name="onWrite"/> edits it first, given <paramref name="state"/> so that it need not capture anything.
    /// </summary>
    /// <exception cref="global::System.ArgumentOutOfRangeException">The topic has no such partition.</exception>
    /// <exception cref="global::System.InvalidOperationException">The key is stored on another partition, or <paramref name="onWrite"/> changed it.</exception>
    public void AddOrUpdateAndProduce<TState>(int partition, $Update document, TState state, Action<$Update, $Row?, TState> onWrite)
    {
        var key = document.$key;
        partition = Route(key, partition, document);
        if (AddOrUpdate(document, state, onWrite))
            Producer.Produce(Topic, partition, key, ($Row)document);
    }

    /// <summary>
    /// Removes the row under <paramref name="key"/> and produces its deletion, which is produced even when the cache
    /// holds no such row. Returns whether it held one.
    /// </summary>
    public bool RemoveAndProduce($Key key) => RemoveAndProduce(PersistenceInfo.UnknownPartition, key);

    /// <summary>
    /// Removes the row under <paramref name="key"/> and produces its deletion to <paramref name="partition"/>, even when
    /// the cache holds no such row. Returns whether it held one.
    /// </summary>
    /// <exception cref="global::System.ArgumentOutOfRangeException">The topic has no such partition.</exception>
    /// <exception cref="global::System.InvalidOperationException">The key is stored on another partition.</exception>
    public bool RemoveAndProduce(int partition, $Key key)
    {
        partition = PartitionOf(key, partition);
        var removed = Cache.Remove(key, out _);
        Producer.Delete(Topic, partition, key);
        return removed;
    }

    /// <summary>
    /// Produces a row and leaves this cache as it is. The consumer drops what its own process produced, so the cache
    /// does not get the row from the topic either.
    /// </summary>
    public void Produce($Row document) => Produce(PersistenceInfo.UnknownPartition, document);

    /// <summary>Produces a row to <paramref name="partition"/>, which is not checked, and leaves this cache as it is.</summary>
    public void Produce(int partition, $Row document) => Producer.Produce(Topic, partition, document.$key, Taken(document));

    /// <summary>
    /// Produces the deletion of <paramref name="key"/> and leaves this cache as it is. The consumer drops what its own
    /// process produced, so the cache keeps the row.
    /// </summary>
    public void ProduceDelete($Key key) => ProduceDelete(PersistenceInfo.UnknownPartition, key);

    /// <summary>
    /// Produces the deletion of <paramref name="key"/> to <paramref name="partition"/>, which is not checked, and leaves
    /// this cache as it is.
    /// </summary>
    public void ProduceDelete(int partition, $Key key) => Producer.Delete(Topic, partition, key);

    /// <summary>
    /// Produces every row the cache holds, and returns how many. It is for repairing a topic: it locks the whole store
    /// while it copies the rows, and does not wait for their delivery.
    /// </summary>
    public int ForceProduceAll()
    {
        var producer = Producer;
        using var rows = Cache.Query().ExecutePooled();
        for (var i = 0; i < rows.Count; i++)
            producer.Produce(Topic, rows[i].__PragueMetadata__.Partition, rows[i].$key, rows[i]);
        return rows.Count;
    }

    private global::Prague.Kafka.IO.KafkaCacheProducer Producer
        => _producer ?? throw new global::System.InvalidOperationException("$Cache has no producer: it is not registered as a cache that Kafka feeds.");

    // The row remembers its partition, so that the next write of its key finds it.
    private int Route($Key key, int partition, $Row document)
    {
        partition = PartitionOf(key, partition);
        var origin = document.__PragueMetadata__;
        ((IPragueMetadataSettable)document).SetPragueMetadata(origin.Timestamp, origin.Offset, partition);
        return partition;
    }

    private int PartitionOf($Key key, int requested)
    {
        var stored = Cache.TryGet(key, out var resident) ? resident.__PragueMetadata__.Partition : PersistenceInfo.UnknownPartition;
        return global::Prague.Kafka.Generated.PartitionRouting.Resolve(requested, stored, _partitionCount, Topic);
    }
`
