package csprague1

import (
	"fmt"
	"slices"
	"strings"

	"github.com/praguedb/praguec/internal/check"
)

// cacheName is the cache class of d: the name a schema's own
// `[cs: DataCache("...")]` gives, else the row's name and `Cache`.
func cacheName(d *check.Decl) string {
	for _, a := range d.Annotations {
		if a.Prefix != nil && a.Prefix.Text == prefix && isDataCache(a.Text) {
			if n := dataCacheName(a.Text); n != "" {
				return n
			}
		}
	}
	return d.Name + "Cache"
}

// dataCacheName is the cache class name a DataCache attribute's arguments
// give, or "": the first string literal, or the last name of a `nameof(...)`,
// whether positional or `CacheClassName = ...`.
func dataCacheName(text string) string {
	_, args, _ := strings.Cut(text, "(")
	quote, nameof := strings.IndexByte(args, '"'), strings.Index(args, "nameof(")
	if quote >= 0 && (nameof < 0 || quote < nameof) {
		name, _, closed := strings.Cut(args[quote+1:], `"`)
		if closed {
			return name
		}
	}
	if nameof < 0 {
		return ""
	}
	name, _, closed := strings.Cut(args[nameof+len("nameof("):], ")")
	if !closed {
		return ""
	}
	return strings.TrimSpace(name[strings.LastIndexAny(name, ".:")+1:])
}

// readOnly is a cache no service writes to: a view a client consumes, or a
// table a client of the run consumes and none produces. Only the consumer
// fills it, through the interface. A type no client lists is writable.
func readOnly(d *check.Decl) bool {
	return d.Cached && (d.Kind == check.DeclView || !d.Produced)
}

// parsableKey reports whether the runtime can read d's key from text, which is
// what lets Prague.Api map a route by key.
func parsableKey(d *check.Decl) bool {
	return d.Key.Kind != check.MemberCompositeKey && !d.Key.Type.Optional && (isString(d.Key.Type) || parsed(d.Key.Type))
}

// parsed is a scalar that is an ISpanParsable struct in C#. bytes is not in
// scalars.
func parsed(t check.Type) bool {
	return t.Kind == check.TypeScalar && scalars[t.Name] != "" && t.Name != "string" && t.Name != "raw"
}

func emitCache(s *check.Schema, d *check.Decl, ups updates) string {
	var b strings.Builder
	b.WriteString("#nullable enable\n\n")
	// A cache writes no attribute of MessagePack's, only its row's types.
	namespaces := append(usings(d), "System", "System.Collections.Generic", "System.Diagnostics.CodeAnalysis", "System.Runtime.CompilerServices")
	namespaces = slices.DeleteFunc(namespaces, func(ns string) bool { return ns == "MessagePack" })
	slices.Sort(namespaces)
	for _, ns := range slices.Compact(namespaces) {
		b.WriteString("using " + ns + ";\n")
	}
	b.WriteString("\nnamespace " + d.File.Namespace + ";\n\n")

	r := strings.NewReplacer(
		"$Cache", cacheName(d),
		"$Row", qualified(d),
		"$Name", d.Name,
		"$Update", ups.typeOf(d),
		"$Key", keyType(d),
		"$key", propertyName(d, d.Key),
		"$Topic", or(d.Topic, "Cache."+d.Name),
		"$Parsable", fmt.Sprint(parsableKey(d)),
	)
	filters, joins := filtersOf(d), joinsOf(s, d)
	// Prague.Codegen registers derived indexes only for the caches with the attribute.
	producible := ""
	if readOnly(d) {
		producible = "(Producible = false)"
	}
	head, tail, _ := strings.Cut(strings.Replace(cacheHead, "$Producible", producible, 1), "$Indexes")
	r.WriteString(&b, head)
	writeExplicitIndexes(&b, filters)
	r.WriteString(&b, tail)
	writeIndexProperties(&b, r, filters)
	writeForeignKeyIndexes(&b, r, d)
	writeJoinedCaches(&b, joins)
	if readOnly(d) {
		r.WriteString(&b, cacheInterfaceWrites+cacheKafka+cacheNoProduce)
	} else {
		r.WriteString(&b, cacheWrites+cacheKafka+cacheProduce)
	}
	reads, rest, _ := strings.Cut(cacheReads, "$Joins")
	r.WriteString(&b, reads)
	writeWiring(&b, joins)
	r.WriteString(&b, rest)
	writeQueryParser(&b, r, d)
	b.WriteString("}\n")
	writeFilters(&b, r, d, filters, joins)
	return b.String()
}

const cacheHead = `/// <summary>The cache of <see cref="$Name">$Name</see> rows.</summary>
[PragueCache$Producible]
public sealed partial class $Cache :
    IDataCache<$Key, $Row>,
    IDataCache<$Cache, $Key, $Row>,
    ICacheRegisterable<$Cache>,
    global::Prague.Kafka.IKafkaCache,
    global::Prague.Kafka.IKafkaConfigurable<$Cache>,
    global::Prague.Kafka.IKafkaProducerConfigurable<$Cache>
{
    /// <summary>The topic the rows are read from, unless a registration names another.</summary>
    public const string TopicNameTemplate = "$Topic";

    private readonly DataCacheStatistics _statistics;

    /// <summary>Creates an empty cache that reports to <paramref name="statisticsCollector"/>, if it is given one.</summary>
    public $Cache(DataCacheStatisticsCollector? statisticsCollector = null)
    {
        Cache = statisticsCollector is null
            ? new InMemoryDataCache<$Key, $Row>()
            : new InMemoryDataCache<$Key, $Row>(statisticsCollector);
        _statistics = DataCacheStatistics.Create(Cache);
        QueryParser = new RowQueryParser(this);
$Indexes        DerivedIndexes<$Cache>.Apply(this);
        Cache.AddDerivedIndexStatistics(_statistics);
    }

    /// <summary>Creates an empty cache that counts its writes when <paramref name="collectStatistics"/> is true.</summary>
    public $Cache(bool collectStatistics)
        : this(collectStatistics ? new DataCacheCountersStatisticsCollector() : null) { }

    /// <summary>The store the rows are in.</summary>
    public InMemoryDataCache<$Key, $Row> Cache { get; }

    /// <inheritdoc/>
    public DataCacheStatistics Statistics => _statistics;

    /// <inheritdoc/>
    public string TopicTemplate => TopicNameTemplate;

    /// <inheritdoc/>
    public static bool IsKeyParsable => $Parsable;

    /// <inheritdoc/>
    public IQueryParser<$Row> QueryParser { get; }
`

// Only an update has setters, so the callback of an on-write overload gets one.
// Any row may be an update with open edits, so every write takes them first.
const cacheWrites = `
    /// <summary>Stores a row under its key, as of now.</summary>
    public void AddOrUpdate($Row document)
        => Cache.AddOrUpdate(document.$key, Taken(document), Now());

    /// <summary>Stores a row under its key, as of <paramref name="timestamp"/> in Unix milliseconds.</summary>
    public void AddOrUpdate($Row document, long timestamp)
        => Cache.AddOrUpdate(document.$key, Taken(document), timestamp);

    /// <summary>
    /// Stores a row under its key, as of now, and gives the row it replaced. Returns false, and stores nothing, when
    /// the cache holds an equal row.
    /// </summary>
    public bool AddOrUpdate($Row document, out $Row? oldDocument)
        => Cache.AddOrUpdate(document.$key, Taken(document), Now(), out oldDocument);

    /// <summary>
    /// Stores a row under its key, as of <paramref name="timestamp"/> in Unix milliseconds, and gives the row it
    /// replaced. Returns false, and stores nothing, when the cache holds an equal row.
    /// </summary>
    public bool AddOrUpdate($Row document, long timestamp, out $Row? oldDocument)
        => Cache.AddOrUpdate(document.$key, Taken(document), timestamp, out oldDocument);

    /// <summary>Removes the row under <paramref name="key"/>, as of now.</summary>
    public void Remove($Key key) => Cache.Remove(key, Now());

    /// <summary>Removes the row under <paramref name="key"/>, as of <paramref name="timestamp"/> in Unix milliseconds.</summary>
    public void Remove($Key key, long timestamp) => Cache.Remove(key, timestamp);

    /// <summary>Removes the row under <paramref name="key"/>, as of now, and gives it. Returns false when there is none.</summary>
    public bool Remove($Key key, [MaybeNullWhen(false)] out $Row value) => Cache.Remove(key, Now(), out value);

    /// <summary>
    /// Removes the row under <paramref name="key"/>, as of <paramref name="timestamp"/> in Unix milliseconds, and gives
    /// it. Returns false when there is none.
    /// </summary>
    public bool Remove($Key key, long timestamp, [MaybeNullWhen(false)] out $Row value) => Cache.Remove(key, timestamp, out value);

    /// <summary>
    /// Stores a row under its key, as of now. If the cache holds no equal row, <paramref name="onWrite"/> gets the row
    /// about to be stored, to edit it, and the row it replaces, or null for a new key. It runs at most once, under the
    /// store's lock: it must not use the cache, and a new key or an exception stores nothing. Returns whether the row was
    /// stored.
    /// </summary>
    /// <exception cref="global::System.InvalidOperationException"><paramref name="onWrite"/> changed the key.</exception>
    public bool AddOrUpdate($Update document, Action<$Update, $Row?> onWrite)
        => AddOrUpdate(document, Now(), onWrite, out _);

    /// <summary>
    /// Stores a row as of <paramref name="timestamp"/> in Unix milliseconds, and gives the row it replaced. <paramref
    /// name="onWrite"/> edits it first, as in the overload without a timestamp.
    /// </summary>
    /// <exception cref="global::System.InvalidOperationException"><paramref name="onWrite"/> changed the key.</exception>
    public bool AddOrUpdate($Update document, long timestamp, Action<$Update, $Row?> onWrite, out $Row? oldDocument)
    {
        ArgumentNullException.ThrowIfNull(onWrite);
        return AddOrUpdate(document, timestamp, onWrite, static (next, current, call) => call(next, current), out oldDocument);
    }

    /// <summary>
    /// Stores a row as of now. <paramref name="onWrite"/> edits it first, as in the overload without <paramref
    /// name="state"/>, which it is given so that it need not capture anything.
    /// </summary>
    /// <exception cref="global::System.InvalidOperationException"><paramref name="onWrite"/> changed the key.</exception>
    public bool AddOrUpdate<TState>($Update document, TState state, Action<$Update, $Row?, TState> onWrite)
        => AddOrUpdate(document, Now(), state, onWrite, out _);

    /// <summary>
    /// Stores a row as of <paramref name="timestamp"/> in Unix milliseconds, and gives the row it replaced. <paramref
    /// name="onWrite"/> edits it first, as in the overload without <paramref name="state"/>.
    /// </summary>
    /// <exception cref="global::System.InvalidOperationException"><paramref name="onWrite"/> changed the key.</exception>
    public bool AddOrUpdate<TState>($Update document, long timestamp, TState state, Action<$Update, $Row?, TState> onWrite, out $Row? oldDocument)
    {
        ArgumentNullException.ThrowIfNull(onWrite);
        var key = document.$key;
        return Cache.AddOrUpdate(key, Taken(document), timestamp, (key, onWrite, state), static (next, current, call) =>
        {
            // The store hands back the object it was given.
            var update = Unsafe.As<$Update>(next);
            call.onWrite(update, current, call.state);
            update.__TakeEdits();
            if (!EqualityComparer<$Key>.Default.Equals(update.$key, call.key))
                throw new InvalidOperationException("The onWrite callback changed the key of the $Name it was given. Nothing was stored.");
        }, out oldDocument);
    }

    private static $Row Taken($Row document)
    {
        document.__TakeEdits();
        return document;
    }
`

const cacheInterfaceWrites = `
    // No client produces this row, so only the consumer writes it, through the interface.
    void IDataCache<$Key, $Row>.AddOrUpdate($Row document)
        => Cache.AddOrUpdate(document.$key, document, Now());

    void IDataCache<$Key, $Row>.AddOrUpdate($Row document, long timestamp)
        => Cache.AddOrUpdate(document.$key, document, timestamp);

    bool IDataCache<$Key, $Row>.AddOrUpdate($Row document, out $Row? oldDocument)
        => Cache.AddOrUpdate(document.$key, document, Now(), out oldDocument);

    bool IDataCache<$Key, $Row>.AddOrUpdate($Row document, long timestamp, out $Row? oldDocument)
        => Cache.AddOrUpdate(document.$key, document, timestamp, out oldDocument);

    void IDataCache<$Key, $Row>.Remove($Key key, long timestamp) => Cache.Remove(key, timestamp);

    bool IDataCache<$Key, $Row>.Remove($Key key, long timestamp, [MaybeNullWhen(false)] out $Row value)
        => Cache.Remove(key, timestamp, out value);
`

const cacheReads = `
    /// <summary>Gives the row under <paramref name="key"/>. Returns false when there is none.</summary>
    public bool TryGet($Key key, [MaybeNullWhen(false)] out $Row document) => Cache.TryGet(key, out document);

    /// <summary>Starts a query that runs once.</summary>
    [MethodImpl(MethodImplOptions.AggressiveInlining)]
    public CacheQueryBuilderCombined<
        global::Prague.Core.TypeSystem.ExecutableQuery<$Cache>,
        CacheQueryBuilderCoreCombined<$Key, $Row>,
        $Key, $Row, Resolvers<BaseResolver<$Key, $Row>>, $Row> Query()
        => new(new(this), new(Cache), new(new()), 0);

    /// <summary>Starts a query that is built once and executed many times, with every value bound when it is built.</summary>
    [MethodImpl(MethodImplOptions.AggressiveInlining)]
    public CacheQueryBuilderCombined<
        global::Prague.Core.TypeSystem.PreparedQueryDiscriminator<$Cache>,
        PreparedNarrowers<$Key, $Row, NoArgs, EmptyNarrowers<$Key, $Row, NoArgs>>,
        $Key, $Row, Resolvers<BaseResolver<$Key, $Row>>, $Row> Prepare()
        => Cache.Prepare<$Cache, $Key, $Row, NoArgs>(this);

    /// <summary>Starts a query that is built once and takes a <typeparamref name="TArgs"/> on every execution.</summary>
    [MethodImpl(MethodImplOptions.AggressiveInlining)]
    public CacheQueryBuilderCombined<
        global::Prague.Core.TypeSystem.PreparedQueryDiscriminator<$Cache>,
        PreparedNarrowers<$Key, $Row, TArgs, EmptyNarrowers<$Key, $Row, TArgs>>,
        $Key, $Row, Resolvers<BaseResolver<$Key, $Row>>, $Row> Prepare<TArgs>()
        where TArgs : struct
        => Cache.Prepare<$Cache, $Key, $Row, TArgs>(this);

    static void ICacheRegisterable<$Cache>.Register(DataCacheRegistryBuildContext context)
    {
        if (context.IsRegistered<$Cache>())
            return;
        var cache = new $Cache(context.CollectStatistics);
        context.AddCache<$Cache, $Key, $Row>(cache, new CacheInfo(
            "$Cache",
            typeof($Cache),
            cache.QueryParser.QueryableFields,
            query => cache.QueryParser.StringQueryPooled(query),
            static row => (($Row)row).$key));
$Joins    }

    private static long Now() => global::System.DateTimeOffset.UtcNow.ToUnixTimeMilliseconds();
`

// writeQueryParser writes what reads a query string, `status=open&id.gt=5`,
// for Prague.Api. Only the field list and Filter depend on the row; the rest
// is the same in every cache and can move to the runtime.
func writeQueryParser(b *strings.Builder, r *strings.Replacer, d *check.Decl) {
	r.WriteString(b, `
    private sealed class RowQueryParser($Cache cache) : IQueryParser<$Row>
    {
        private static readonly QueryableFieldInfo[] Fields =
        [
`)
	for _, m := range d.Members {
		typ, display, ops := memberType(d, m)
		f, ok := filterOf(d, m)
		fmt.Fprintf(b, "            new(%q, typeof(%s), %q, %t, %s),\n", strings.TrimPrefix(propertyName(d, m), "@"), typ, display, ok && f.kind != check.IndexNone && !f.list, ops)
	}
	r.WriteString(b, `        ];

        public IReadOnlyList<QueryableFieldInfo> QueryableFields => Fields;

        public QueryResults<$Row> StringQuery(string queryString) => Run(queryString, pooled: false);

        public QueryResults<$Row> StringQueryPooled(string queryString) => Run(queryString, pooled: true);

        private QueryResults<$Row> Run(string queryString, bool pooled)
        {
            var parser = new QueryStringParser(queryString);
            var builder = cache.Query();
            var from = 0;
            var size = 100;
            while (parser.TryGetNext(out var param))
            {
                if (Named(param, "size"))
                    size = int.TryParse(param.Value, out var s) ? s : size;
                else if (Named(param, "from"))
                    from = int.TryParse(param.Value, out var f) ? f : from;
                else if (Filter(param) is { } filter)
                    builder = builder.Where(filter);
            }
            var results = pooled ? builder.ExecutePooled() : builder.Execute();
            if (size > 0 && from + size < results.Count)
                return results.Slice(from, size);
            return from > 0 && from < results.Count ? results.Slice(from, results.Count - from) : results;
        }

        /// <summary>The filter a parameter asks for: null for a field the row has not, or a value that does not parse.</summary>
        private static Predicate<$Row>? Filter(in QueryParam param)
        {
`)
	var used []string
	for _, m := range d.Members {
		if m.Kind == check.MemberCompositeKey {
			continue
		}
		t := emittedType(d, m)
		var helper, arg string
		switch {
		case isString(t):
			helper = "Text"
		case parsed(t):
			helper, arg = "Compare", "<"+scalars[t.Name]+">"
		case t.Kind == check.TypeDecl && t.Decl != nil && t.Decl.Kind == check.DeclEnum:
			helper, arg = "Arm", "<"+qualified(t.Decl)+">"
		default:
			continue
		}
		if !slices.Contains(used, helper) {
			used = append(used, helper)
		}
		p := propertyName(d, m)
		fmt.Fprintf(b, "            if (Named(param, %q))\n                return %s%s(param, static row => row.%s);\n",
			strings.ToLower(strings.TrimPrefix(p, "@")), helper, arg, p)
	}
	b.WriteString(`            return null;
        }

        private static bool Named(in QueryParam param, string name)
            => param.Field.Equals(name, global::System.StringComparison.OrdinalIgnoreCase);
`)
	for _, helper := range used {
		r.WriteString(b, parserHelpers[helper])
	}
	b.WriteString("    }\n")
}

var parserHelpers = map[string]string{
	"Compare": `
        private static Predicate<$Row>? Compare<T>(in QueryParam param, Func<$Row, T?> member)
            where T : struct, global::System.ISpanParsable<T>, global::System.IComparable<T>
        {
            if (!T.TryParse(param.Value, null, out var value))
                return null;
            if (param.IsRange)
            {
                if (!T.TryParse(param.RangeEnd, null, out var end))
                    return null;
                var (above, below) = (param.RangeStartInclusive ? 0 : 1, param.RangeEndInclusive ? 0 : -1);
                return row => member(row) is { } held && held.CompareTo(value) >= above && held.CompareTo(end) <= below;
            }
            return param.Op switch
            {
                QueryComparisonOp.Gt => row => member(row) is { } held && held.CompareTo(value) > 0,
                QueryComparisonOp.Gte => row => member(row) is { } held && held.CompareTo(value) >= 0,
                QueryComparisonOp.Lt => row => member(row) is { } held && held.CompareTo(value) < 0,
                QueryComparisonOp.Lte => row => member(row) is { } held && held.CompareTo(value) <= 0,
                _ => row => member(row) is { } held && held.CompareTo(value) == 0,
            };
        }
`,
	"Text": `
        private static Predicate<$Row> Text(in QueryParam param, Func<$Row, string?> member)
        {
            if (!param.IsArray && !param.Value.Contains(','))
            {
                var value = param.Value.ToString();
                return row => member(row) == value;
            }
            var values = new HashSet<string>();
            foreach (var value in new ArrayValueEnumerator(param.Value))
                values.Add(value.ToString());
            return row => member(row) is { } held && values.Contains(held);
        }
`,
	"Arm": `
        private static Predicate<$Row>? Arm<T>(in QueryParam param, Func<$Row, T?> member)
            where T : struct, global::System.Enum
        {
            if (!global::System.Enum.TryParse<T>(param.Value, ignoreCase: true, out var value))
                return null;
            return row => member(row) is { } held && EqualityComparer<T>.Default.Equals(held, value);
        }
`,
}

// memberType is what a queryable field says of m: its C# type for typeof, the
// name a person reads, and the comparisons it takes.
func memberType(d *check.Decl, m *check.Member) (typ, display, ops string) {
	const equals, ranges = "QueryOperations.Equals", "QueryOperations.Equals | QueryOperations.Range"
	if m.Kind == check.MemberCompositeKey {
		parts := make([]string, len(m.Parts))
		for i, p := range m.Parts {
			parts[i] = displayType(p.Type) + " " + propertyName(d, p)
		}
		return keyType(&check.Decl{Key: m}), "(" + strings.Join(parts, ", ") + ")", equals
	}
	t := emittedType(d, m)
	typ, display, ops = typeName(t), displayType(t), equals
	if m.Kind == check.MemberAlias {
		if target := aliasTarget(d, m); target != nil {
			typ = fieldType(target)
		}
	} else {
		typ = fieldType(m)
	}
	if isReference(t) {
		typ = strings.TrimSuffix(typ, "?") // typeof(string?) is an error
	}
	if isList(t) || isBytes(t) {
		display = typ
	}
	if !t.Optional && (isString(t) || parsed(t) && t.Name != "date" && t.Name != "bool") {
		ops = ranges
	}
	return typ, display, ops
}

func displayType(t check.Type) string {
	name := typeName(t)
	if isReference(t) {
		return strings.TrimSuffix(name, "?")
	}
	return name
}
