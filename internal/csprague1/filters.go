package csprague1

import (
	"fmt"
	"slices"
	"strings"

	"github.com/praguedb/praguec/internal/check"
)

// filter is a member the queries of a cache narrow by: WithX and WithoutX.
//
// The index behind it is explicit, `[index]` on a view member, or derived. A
// derived one is built only when some query in the executable uses it:
// Prague.Codegen reads the WithX calls there and registers the indexes, and the
// cache looks one up when the first query over it is built. The names, the use
// kinds and the index types below are that contract, so they follow
// Prague.Codegen's exactly.
type filter struct {
	name     string // the C# property, unescaped
	key      string // the type a query passes: never nullable, a list's element
	kind     check.IndexKind
	list     bool // the index maps each element to the rows that hold it
	optional bool
	text     bool // key is string, the one reference type
	unique   bool
	ordered  bool // has a range index
	foreign  bool // a client joins by it, and its index serves the filters too
	constant bool // its values can be C# constants, which WithoutX(value) needs
}

// derived are the scalars Prague.Codegen derives an index for, and whether a
// range index too. A double, date, uint16 or int8 member has no filter of its
// own unless a view asks with `[index]`.
var derived = map[string]struct{ ordered, constant bool }{
	"string": {true, true}, "int16": {true, true}, "int32": {true, true}, "int64": {true, true},
	"uint8": {true, true}, "uint32": {true, true}, "uint64": {true, true}, "bool": {false, true},
	"decimal": {true, false}, "timestamp": {true, false}, "uuid": {true, false},
}

func isEnum(t check.Type) bool {
	return t.Kind == check.TypeDecl && t.Decl != nil && t.Decl.Kind == check.DeclEnum
}

// filtersOf are the members of d with a filter, in the row's order. The key
// has WithKey, over the store itself, so an index on it adds something only
// when it is a range.
func filtersOf(d *check.Decl) []filter {
	var out []filter
	for _, m := range d.Members {
		if f, ok := filterOf(d, m); ok {
			out = append(out, f)
		}
	}
	return out
}

func filterOf(d *check.Decl, m *check.Member) (filter, bool) {
	if r := foreignKey(m); r != nil && m != d.Key {
		return filter{name: indexName(d, m), key: keyType(r.Join), list: isList(emittedType(d, m)), foreign: true, unique: r.Cardinality == check.OneToOne}, true
	}
	if m.Kind == check.MemberCompositeKey || m == d.Key && m.Index != check.IndexRange {
		return filter{}, false
	}
	t := emittedType(d, m)
	f := filter{name: indexName(d, m), kind: m.Index, optional: t.Optional}
	if isList(t) {
		f.list, t = true, t.Args[0]
	}
	if f.list && t.Optional {
		return filter{}, false
	}
	t.Optional = false
	f.key, f.text = keyPart(t), isString(t)
	if m.Index != check.IndexNone {
		if !indexable(m, t, f.list) {
			return filter{}, false
		}
		f.unique = m.Index == check.IndexUnique && !isEnum(t)
		return f, true
	}
	if isEnum(t) {
		f.constant = !f.list
		return f, true
	}
	kind, ok := derived[t.Name]
	if t.Kind != check.TypeScalar || !ok {
		return filter{}, false
	}
	f.unique = isUnique(m) && !f.list
	f.ordered, f.constant = kind.ordered && !f.list, kind.constant && !f.list
	return f, true
}

// indexable reports whether the runtime can build the index `[index]` on m
// asks for over a t: a class or a buffer has no value to look up, and the
// range index needs an IComparable<T>, which no enum is.
func indexable(m *check.Member, t check.Type, list bool) bool {
	if m.Index == check.IndexRange && (list || isEnum(t)) {
		return false
	}
	return isEnum(t) || isString(t) || parsed(t) || t.Kind == check.TypeDecl && t.Decl != nil && !isClass(t.Decl)
}

// isUnique is the producer's `[unique]`, which a view member and an alias take
// from the member they stand for.
func isUnique(m *check.Member) bool {
	for ; m != nil; m = m.From {
		if m.Unique || m.Aliased != nil && isUnique(m.Aliased) {
			return true
		}
	}
	return false
}

// SkippedIndexes are the members of d whose `[index]` the runtime has no index
// for.
func SkippedIndexes(d *check.Decl) []*check.Member {
	if !isCache(d) {
		return nil
	}
	return slices.DeleteFunc(slices.Clone(d.Members), func(m *check.Member) bool {
		_, ok := filterOf(d, m)
		return ok || m.Index == check.IndexNone || m == d.Key
	})
}

func (f filter) indexType(use string) string {
	switch {
	case use == "Range":
		return "CacheRangeIndex<$Key, $Row, " + f.key + ">"
	case use != "Equality":
		return "CacheKeySetIndex<$Key, $Row>"
	case f.list:
		return "CacheCollectionSymmetricKeyValueListIndex<$Key, $Row, " + f.key + ">"
	case f.unique:
		return "CacheUniqueIndex<$Key, $Row, " + f.key + ">"
	}
	return "CacheKeyValueListIndex<$Key, $Row, " + f.key + ">"
}

// explicitUse is the use an explicit index serves.
func (f filter) explicitUse() string {
	if f.kind == check.IndexRange {
		return "Range"
	}
	return "Equality"
}

// create builds an explicit index: a call on the store. A null is in no index
// over an optional member.
func (f filter) create() string {
	factory := map[bool]string{false: "CacheKeyValueListIndex", true: "AddKeyValueIndex"}[f.unique]
	if f.kind == check.IndexRange {
		factory = "CacheRangeIndex"
	}
	member := "row.@" + f.name
	if f.list {
		if f.optional {
			member += ".GetValueOrDefault()"
		}
		return fmt.Sprintf("Cache.CacheCollectionSymmetricKeyValueListIndex<%s>(static (_, row) => PragueCollectionsMarshal.AsArray(%s))", f.key, member)
	}
	if !f.optional {
		return fmt.Sprintf("Cache.%s(static (_, row) => %s)", factory, member)
	}
	optional := map[string]string{"CacheKeyValueListIndex": "OptionalKeyValueListIndex", "AddKeyValueIndex": "OptionalKeyValueIndex", "CacheRangeIndex": "OptionalRangeIndex"}[factory]
	value := member + ".GetValueOrDefault()"
	if f.text {
		value = member + "!"
	}
	return fmt.Sprintf("Cache.%s(static (_, row) => %s, static (_, row) => %s is not null)", optional, value, member)
}

// writeExplicitIndexes writes the constructor's lines for the explicit indexes.
func writeExplicitIndexes(b *strings.Builder, fs []filter) {
	for _, f := range fs {
		if f.kind == check.IndexNone {
			continue
		}
		kind := "Many"
		if f.kind == check.IndexRange {
			kind = "Range"
		} else if f.unique {
			kind = "Unique"
		}
		fmt.Fprintf(b, "        %[1]sIndex = %[2]s;\n        DataCacheStatisticsMarshall.AddIndex(_statistics, \"%[1]sIndex\", DataCacheIndexType.%[3]s, %[1]sIndex);\n", f.name, f.create(), kind)
	}
}

const hidden = "    [global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)]\n"

// writeIndexProperties writes a property per index a filter reads.
func writeIndexProperties(b *strings.Builder, r *strings.Replacer, fs []filter) {
	for _, f := range fs {
		if f.foreign {
			continue
		}
		if f.kind != check.IndexNone {
			r.WriteString(b, fmt.Sprintf("\n    /// <summary>The rows by their %s.</summary>\n    public %s %sIndex { get; }\n", f.name, f.indexType(f.explicitUse()), f.name))
			continue
		}
		property := func(name, use string) {
			typ := f.indexType(use)
			r.WriteString(b, fmt.Sprintf(`
    /// <summary>An index the filters by %[1]s use, which the executable registers.</summary>
%[2]s    public %[3]s %[4]s
        => field ??= Cache.GetDerivedIndex<%[3]s>("%[1]s", DerivedIndexUse.%[5]s, "$Cache");
`, f.name, hidden, typ, f.name+name, use))
		}
		property("DerivedIndex", "Equality")
		if f.ordered {
			property("DerivedRangeIndex", "Range")
			// Fixed bounds: the key set registered for exactly those bounds if
			// there is one, else the range index. A prepared query is given both,
			// because its bounds may change between executions.
			r.WriteString(b, fmt.Sprintf(`
    /// <summary>The index With%[1]s uses for the bounds <paramref name="bounds"/> gives.</summary>
%[2]s    public DerivedRangeIndex<$Key, $Row, %[3]s> %[1]sDerivedRangeIndexFor<TBounds>(Func<RangeQueryBuilder<%[3]s>, TBounds> bounds)
        where TBounds : struct, IRangeQueryBuilder<%[3]s>
        => Cache.FindDerivedWindow("%[1]s", bounds) is { } window
            ? new(window, Cache.HasDerivedIndex("%[1]s", DerivedIndexUse.Range) ? %[1]sDerivedRangeIndex : null)
            : new(null, %[1]sDerivedRangeIndex);
`, f.name, hidden, f.key))
		}
		if f.constant {
			r.WriteString(b, fmt.Sprintf(`
    /// <summary>The index Without%[1]s uses for <paramref name="value"/>.</summary>
%[2]s    public CacheKeySetIndex<$Key, $Row> %[1]sDerivedNotEqualIndexFor(%[3]s value)
        => Cache.GetDerivedNotEqual("%[1]s", value, "$Cache");
`, f.name, hidden, f.key))
		}
		if f.optional && !f.list {
			property("DerivedHasValueIndex", "HasValue")
			property("DerivedNoValueIndex", "NoValue")
		}
	}
}

// writeFilters writes the extension classes with the WithX methods. The class
// names are part of the contract: Prague.Codegen finds the cache of a derived
// WithX call by the class that holds it.
func writeFilters(b *strings.Builder, r *strings.Replacer, d *check.Decl, fs []filter, js []join) {
	var explicit, implicit []filter
	for _, f := range fs {
		if f.kind != check.IndexNone || f.foreign {
			explicit = append(explicit, f)
		} else {
			implicit = append(implicit, f)
		}
	}
	// A member named key that is not the key takes the name WithKey.
	var keys []string
	if !slices.ContainsFunc(d.Members, func(m *check.Member) bool {
		return m != d.Key && indexName(d, m) == "Key"
	}) {
		keys = append(keys, "Key")
	}
	if name := indexName(d, d.Key); name != "Key" {
		keys = append(keys, name)
	}
	class := func(suffix, doc, head string, body func(w methods), joins ...join) {
		r.WriteString(b, "\n/// <summary>"+doc+"</summary>\npublic static class $Cache"+suffix+"\n{\n"+head)
		body(methods{b, r, strings.HasSuffix(suffix, "PreparedQueryExtensions")})
		b.WriteString("    }\n")
		writeJoins(b, d, joins)
		b.WriteString(strings.NewReplacer("$Cache", cacheName(d), "$Row", qualified(d), "$Key", keyType(d)).Replace(cacheOf) + "}\n")
	}
	own := func(w methods) {
		for i, name := range keys {
			if i > 0 {
				b.WriteString("\n")
			}
			w.equality(name, "Cache.KeyIndex", keyType(d), true)
		}
		for _, f := range explicit {
			b.WriteString("\n")
			if f.kind == check.IndexRange {
				w.ranges(f, f.name+"Index", false)
			} else {
				w.equality(f.name, f.access(f.name+"Index"), f.key, f.unique)
			}
		}
	}
	class("QueryExtensions", "The filters of a $Cache query, over its key and its own indexes, and its joins.", eagerHead, own, js...)
	class("PreparedQueryExtensions", "The filters of a prepared $Cache query, over its key and its own indexes.", preparedHead, own)
	if len(implicit) == 0 {
		return
	}
	rest := func(w methods) {
		for i, f := range implicit {
			if i > 0 {
				b.WriteString("\n")
			}
			w.equality(f.name, f.access(f.name+"DerivedIndex"), f.key, f.unique)
			if f.ordered {
				b.WriteString("\n")
				w.ranges(f, f.name+"DerivedRangeIndex", true)
			}
			if f.optional && !f.list {
				w.keySet("With"+f.name, "", f.name+"DerivedHasValueIndex", "Keeps the rows that have a "+f.name+".")
				w.keySet("Without"+f.name, "", f.name+"DerivedNoValueIndex", "Keeps the rows that have no "+f.name+".")
			}
			if f.constant {
				w.keySet("Without"+f.name, f.key+" value", f.name+"DerivedNotEqualIndexFor(value)",
					"Keeps the rows whose "+f.name+" is not <paramref name=\"value\"/>, which must be a constant.")
			}
		}
	}
	class("DerivedQueryExtensions", "The filters of a $Cache query over the indexes the executable registers.", eagerHead, rest)
	class("DerivedPreparedQueryExtensions", "The filters of a prepared $Cache query over the indexes the executable registers.", preparedHead, rest)
}

// filterClasses are the classes writeFilters writes for d.
func filterClasses(d *check.Decl) []string {
	names := []string{cacheName(d) + "QueryExtensions", cacheName(d) + "PreparedQueryExtensions"}
	if slices.ContainsFunc(filtersOf(d), func(f filter) bool { return f.kind == check.IndexNone && !f.foreign }) {
		names = append(names, cacheName(d)+"DerivedQueryExtensions", cacheName(d)+"DerivedPreparedQueryExtensions")
	}
	return names
}

// access is where an equality filter looks up a value: a list's index is a
// pair, and its forward half goes from an element to the rows.
func (f filter) access(index string) string {
	if f.list {
		return index + ".Forward"
	}
	return index
}

const eagerHead = `    extension<TDiscriminator, TExecutor, TResolverChain, TResult>(
        in CacheQueryBuilderCombined<TDiscriminator, TExecutor, $Key, $Row, TResolverChain, TResult> builder)
        where TDiscriminator : struct, global::Prague.Core.TypeSystem.IIndexNarrower, global::Prague.Core.TypeSystem.ICacheCarrier<$Cache>
        where TExecutor : struct, ICandidatesExecutor<$Key, $Row>, ICandidatesFilterer<$Key, $Row>
        where TResolverChain : struct, IResolvers
    {
`

const preparedHead = `    extension<TDiscriminator, TArgs, TChain, TResolverChain, TResult>(
        in CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<$Key, $Row, TArgs, TChain>, $Key, $Row, TResolverChain, TResult> builder)
        where TDiscriminator : struct, global::Prague.Core.TypeSystem.IIndexNarrower, global::Prague.Core.TypeSystem.ICacheCarrier<$Cache>
        where TChain : struct, INarrowerChain<$Key, $Row, TArgs>
        where TResolverChain : struct, IResolvers
        where TArgs : struct
    {
`

// cacheOf is written into each class: the cache a builder queries.
const cacheOf = `
    [MethodImpl(MethodImplOptions.AggressiveInlining)]
    private static $Cache CacheOf<TDiscriminator, TExecutor, TResolverChain, TResult>(
        in CacheQueryBuilderCombined<TDiscriminator, TExecutor, $Key, $Row, TResolverChain, TResult> builder)
        where TDiscriminator : struct, global::Prague.Core.TypeSystem.ICacheCarrier<$Cache>
        where TExecutor : struct, ICandidatesExecutor<$Key, $Row>
        where TResolverChain : struct, IResolvers
        => CacheQueryBuilderCombined<TDiscriminator, TExecutor, $Key, $Row, TResolverChain, TResult>
            .GetDiscriminator(ref Unsafe.AsRef(in builder)).Cache;
`

// methods writes the filters of one extension block: a Query()'s, or a
// Prepare()'s.
type methods struct {
	b        *strings.Builder
	r        *strings.Replacer
	prepared bool
}

const (
	eagerBuilder = "CacheQueryBuilderCombined<TDiscriminator, TExecutor, $Key, $Row, TResolverChain, TResult>"
	inlined1     = "        [MethodImpl(MethodImplOptions.AggressiveInlining)]\n"
	// WithX([a, b]) could be a span, a list or a collection: it is the span.
	afterSpan  = "        [OverloadResolutionPriority(-1)]\n"
	lastResort = "        [OverloadResolutionPriority(-2)]\n"
)

// preparedBuilder is a prepared query with one more narrower.
func preparedBuilder(narrower string) string {
	return "CacheQueryBuilderCombined<TDiscriminator, PreparedNarrowers<$Key, $Row, TArgs, NarrowerLink<TChain, " + narrower + ", $Key, $Row, TArgs>>, $Key, $Row, TResolverChain, TResult>"
}

func (w methods) method(doc, attributes, returns, signature, body string) {
	w.r.WriteString(w.b, "        /// <summary>"+doc+"</summary>\n"+attributes+inlined1+"        public "+returns+" "+signature+"\n            => "+body+";\n")
}

// equality writes WithX by a value and by any of several.
func (w methods) equality(name, index, key string, unique bool) {
	at := "CacheOf(in builder)." + index
	with := "With" + name
	if !w.prepared {
		eager := func(doc, attributes, parameter, some, argument string) {
			w.method(doc, attributes, eagerBuilder, with+"("+parameter+")", fmt.Sprintf("%s ? Unsafe.AsRef(in builder).UseIndex(%s, %s) : builder", some, at, argument))
			if attributes != lastResort {
				w.b.WriteString("\n")
			}
		}
		eager("Keeps the rows whose "+name+" is <paramref name=\"value\"/>; null keeps every row.", "", key+"? value", "value is { } some", "some")
		eager("Keeps the rows whose "+name+" is one of <paramref name=\"values\"/>; none keeps every row.", "", "ReadOnlySpan<"+key+"> values", "values.Length > 0", "values")
		eager("Keeps the rows whose "+name+" is one of <paramref name=\"values\"/>; null or none keeps every row.", afterSpan, "List<"+key+">? values", "values?.Count > 0", "global::System.Runtime.InteropServices.CollectionsMarshal.AsSpan(values)")
		eager("Keeps the rows whose "+name+" is one of <paramref name=\"values\"/>, read once, now; null or none keeps every row.", lastResort, "IReadOnlyCollection<"+key+">? values", "values?.Count > 0", "values")
		return
	}
	family, empty := "ListIndex", "keeps every row"
	if unique {
		family, empty = "UniqueIndex", "keeps no row"
	}
	narrowed := func(kind string) string {
		return preparedBuilder(family + kind + "<$Key, $Row, " + key + ", TArgs>")
	}
	doc := "Keeps the rows whose " + name + " is "
	w.method(doc+"<paramref name=\"value\"/>.", "", narrowed("Eq"), with+"("+key+" value)", "builder.UseIndex("+at+", value)")
	w.b.WriteString("\n")
	w.method(doc+"the value <paramref name=\"selector\"/> takes from the arguments of an execution.", "", narrowed("EqArg"), with+"(Func<TArgs, "+key+"> selector)", "builder.UseIndex("+at+", selector)")
	w.b.WriteString("\n")
	w.method(doc+"one of <paramref name=\"values\"/>; an empty set "+empty+".", "", narrowed("In"), with+"(ReadOnlyMemory<"+key+"> values)", "builder.UseIndex("+at+", values)")
	w.b.WriteString("\n")
	w.method(doc+"one of <paramref name=\"values\"/>; an empty array "+empty+".", "", narrowed("In"), with+"("+key+"[] values)", "builder.UseIndex("+at+", values)")
	w.b.WriteString("\n")
	w.method(doc+"one of the values <paramref name=\"selector\"/> takes from the arguments of an execution.", "", narrowed("InArg"), with+"(Func<TArgs, ReadOnlyMemory<"+key+">> selector)", "builder.UseIndex("+at+", selector)")
	w.b.WriteString("\n")
	w.method(doc+"one of <paramref name=\"values\"/>, copied now; an empty collection "+empty+".", lastResort, narrowed("In"), with+"(IReadOnlyCollection<"+key+"> values)", "builder.UseIndex("+at+", values)")
}

// ranges writes WithX by bounds. A derived range with fixed bounds may have a
// key set of its own, a window, in place of the range index.
func (w methods) ranges(f filter, index string, window bool) {
	at := "CacheOf(in builder)." + index
	with, limit := "With"+f.name, "\n            where TBounds : struct, IRangeQueryBuilder<"+f.key+">"
	doc := "Keeps the rows whose " + f.name + " is within "
	example := ", <c>bounds =&gt; bounds.Gte(from).Lt(to)</c>."
	if !w.prepared {
		if window {
			w.r.WriteString(w.b, fmt.Sprintf(`        /// <summary>%s<paramref name="bounds"/>%s</summary>
%s        public %s %s<TBounds>(Func<RangeQueryBuilder<%s>, TBounds> bounds)%s
        {
            var index = %sFor(bounds);
            return index.Window is { } window ? Unsafe.AsRef(in builder).UseIndex(window) : Unsafe.AsRef(in builder).UseIndex(index.Range!, bounds);
        }
`, doc, example, inlined1, eagerBuilder, with, f.key, limit, at))
		} else {
			w.method(doc+"<paramref name=\"bounds\"/>"+example, "", eagerBuilder, with+"<TBounds>(Func<RangeQueryBuilder<"+f.key+">, TBounds> bounds)"+limit, "Unsafe.AsRef(in builder).UseIndex("+at+", bounds)")
		}
		w.b.WriteString("\n")
		w.method(doc+"the bounds <paramref name=\"bounds\"/> makes from <paramref name=\"args\"/>.", "", eagerBuilder, with+"<TBounds, TArgs>(Func<RangeQueryBuilder<"+f.key+">, TArgs, TBounds> bounds, TArgs args)"+limit, "Unsafe.AsRef(in builder).UseIndex("+at+", bounds, args)")
		return
	}
	fixed, fixedAt := "RangeNarrower", at
	if window {
		fixed, fixedAt = "DerivedRangeNarrower", at+"For(bounds)"
	}
	optional := "RangeOptionalArgNarrower"
	if f.text {
		optional = "RangeOptionalRefArgNarrower"
	}
	either := "A null bound is open; two keep every row."
	w.method(doc+"<paramref name=\"bounds\"/>"+example, "", preparedBuilder(fixed+"<$Key, $Row, "+f.key+", TBounds, TArgs>"), with+"<TBounds>(Func<RangeQueryBuilder<"+f.key+">, TBounds> bounds)"+limit, "builder.UseIndex("+fixedAt+", bounds)")
	w.b.WriteString("\n")
	w.method(doc+"the bounds <paramref name=\"bounds\"/> makes from the arguments of an execution.", "", preparedBuilder("RangeArgNarrower<$Key, $Row, "+f.key+", TBounds, TArgs>"), with+"<TBounds>(Func<RangeQueryBuilder<"+f.key+">, TArgs, TBounds> bounds)"+limit, "builder.UseIndex("+at+", bounds)")
	w.b.WriteString("\n")
	w.method(doc+"two bounds taken from the arguments of an execution. "+either, "", preparedBuilder(optional+"<$Key, $Row, "+f.key+", TArgs>"), fmt.Sprintf("%s(Func<TArgs, %[2]s?> from, Func<TArgs, %[2]s?> to, bool fromInclusive = true, bool toInclusive = true)", with, f.key), "builder.UseIndex("+at+", from, to, fromInclusive, toInclusive)")
	w.b.WriteString("\n")
	w.method(doc+"two bounds. "+either, "", preparedBuilder("RangeOptionalNarrower<$Key, $Row, "+f.key+", TArgs>"), fmt.Sprintf("%s(%[2]s? from, %[2]s? to, bool fromInclusive = true, bool toInclusive = true)", with, f.key), "builder.UseIndex("+at+", from, to, fromInclusive, toInclusive)")
}

func (w methods) keySet(name, parameter, index, doc string) {
	w.b.WriteString("\n")
	if w.prepared {
		w.method(doc, "", preparedBuilder("KeySetNarrower<$Key, $Row, TArgs>"), name+"("+parameter+")", "builder.UseIndex(CacheOf(in builder)."+index+")")
		return
	}
	w.method(doc, "", eagerBuilder, name+"("+parameter+")", "Unsafe.AsRef(in builder).UseIndex(CacheOf(in builder)."+index+")")
}
