package csprague1

import (
	"fmt"
	"slices"
	"strings"

	"github.com/praguedb/praguec/internal/check"
)

// A join is a relation between two caches one client consumes, seen from one
// of them. The cache with the foreign key reads it forward, to the row or rows
// the key names; the other reads it in reverse, to the rows that name it.
type join struct {
	holder  *check.Decl   // the row with the foreign key
	member  *check.Member // the foreign key
	other   *check.Decl   // the joined row: the target forward, the holder in reverse
	name    string        // the methods are JoinWith and this name
	reverse bool
	list    bool // the foreign key is a list
	one     bool // at most one row holds each value of the foreign key
	whole   bool // the foreign key is the holder's whole key, and needs no index forward
}

// foreignKey is the relation m joins by, nil when no client joins it. A member
// with several relations has one index for all of them.
func foreignKey(m *check.Member) *check.Relation {
	for _, r := range m.Relations {
		if r.Join != nil {
			return r
		}
	}
	return nil
}

// joinsOf are the named joins of d's cache: those of its own foreign keys,
// then those of the keys that name it.
func joinsOf(s *check.Schema, d *check.Decl) []join {
	var out []join
	add := func(holder *check.Decl, reverse bool) {
		for _, m := range holder.Members {
			for _, r := range m.Relations {
				if r.Join == nil || reverse && r.Join != d {
					continue
				}
				j := join{holder: holder, member: m, other: r.Join, reverse: reverse,
					list: isList(emittedType(holder, m)), one: r.Cardinality == check.OneToOne, whole: wholeKey(holder, m)}
				if reverse {
					j.other = holder
				}
				j.name = j.other.Name + joinSuffix(holder, m, r.Join)
				// Two enums over one scalar, or an enum and its scalar: the keys
				// are equal, but of two types, and Prague joins key to key by type.
				if j.whole && !reverse && keyType(holder) != keyType(r.Join) {
					continue
				}
				out = append(out, j)
			}
		}
	}
	add(d, false)
	for _, f := range s.Files {
		for _, holder := range f.Decls {
			// A row that references itself has only the forward join.
			if holder != d && isCache(holder) {
				add(holder, true)
			}
		}
	}
	return out
}

// wholeKey reports whether m is all of d's key, also as a composite of one.
func wholeKey(d *check.Decl, m *check.Member) bool {
	k := d.Key
	return k == m || k != nil && k.Kind == check.MemberCompositeKey && len(k.Parts) == 1 &&
		(k.Parts[0] == m || k.Parts[0].Aliased == m)
}

// joinSuffix tells apart the joins of two foreign keys onto one row.
func joinSuffix(holder *check.Decl, m *check.Member, target *check.Decl) string {
	count := 0
	for _, other := range holder.Members {
		for _, r := range other.Relations {
			if r.Join == target {
				count++
			}
		}
	}
	if count > 1 {
		return "By" + indexName(holder, m)
	}
	return ""
}

func indexName(d *check.Decl, m *check.Member) string {
	return strings.TrimPrefix(propertyName(d, m), "@")
}

// foreignKeyIndex is the type of the index over a joined foreign key, and the
// call on the store that builds it. It is keyed by the target's key type, so
// an enum that stands for a number is cast to it.
func foreignKeyIndex(d *check.Decl, m *check.Member) (typ, create string) {
	r := foreignKey(m)
	key, t := keyType(r.Join), emittedType(d, m)
	value := "row.@" + indexName(d, m)
	if isList(t) {
		if t.Optional {
			value += ".GetValueOrDefault()"
		}
		return "CacheCollectionSymmetricKeyValueListIndex<$Key, $Row, " + key + ">",
			"CacheCollectionSymmetricKeyValueListIndex<" + key + ">(static (_, row) => PragueCollectionsMarshal.AsArray(" + value + "))"
	}
	if t.Optional {
		value += "!"
	}
	if keyPart(t) != key && !t.Optional {
		value = "(" + key + ")" + value
	}
	if r.Cardinality == check.OneToOne && !wholeKey(d, m) {
		return "CacheSymmetricUniqueIndex<$Key, $Row, " + key + ">", "AddSymmetricKeyValueIndex(static (_, row) => " + value + ")"
	}
	if r.Cardinality == check.OneToOne {
		return "CacheUniqueIndex<$Key, $Row, " + key + ">", "AddKeyValueIndex(static (_, row) => " + value + ")"
	}
	return "CacheSymmetricKeyValueListIndex<$Key, $Row, " + key + ">", "CacheSymmetricKeyValueListIndex(static (_, row) => " + value + ")"
}

// writeForeignKeyIndexes writes the index property of each joined foreign key
// and the factory the executable's registration calls: like a derived index,
// it exists only when some join or filter uses it.
func writeForeignKeyIndexes(b *strings.Builder, r *strings.Replacer, d *check.Decl) {
	for _, m := range d.Members {
		if foreignKey(m) == nil {
			continue
		}
		name := indexName(d, m)
		typ, create := foreignKeyIndex(d, m)
		r.WriteString(b, fmt.Sprintf(`
    /// <summary>The rows by their %[1]s, which joins and filters use and the executable registers.</summary>
%[2]s    public %[3]s %[1]sIndex
        => field ??= Cache.GetDerivedIndex<%[3]s>("%[1]s", DerivedIndexUse.ForeignKey, "$Cache");

    /// <summary>Builds <see cref="%[1]sIndex"/>.</summary>
%[2]s    public static object CreateDerivedForeignKeyIndex%[1]s(InMemoryDataCache<$Key, $Row> cache)
        => cache.%[4]s;
`, name, hidden, typ, create))
	}
}

// joinedCaches are the rows whose caches js reach, each once.
func joinedCaches(js []join) []*check.Decl {
	var out []*check.Decl
	for _, j := range js {
		if !slices.Contains(out, j.other) {
			out = append(out, j.other)
		}
	}
	return out
}

func cacheType(d *check.Decl) string {
	return "global::" + d.File.Namespace + "." + cacheName(d)
}

func cacheField(d *check.Decl) string { return "Joined" + d.Name }

func writeJoinedCaches(b *strings.Builder, js []join) {
	for _, d := range joinedCaches(js) {
		fmt.Fprintf(b, "\n    /// <summary>The cache the joins with %s read, set when a registry builds this one.</summary>\n    internal %s? %s;\n", d.Name, cacheType(d), cacheField(d))
	}
}

// writeWiring writes the end of Register. This cache is in the context by
// then, so caches that join each other in a circle find it there.
func writeWiring(b *strings.Builder, js []join) {
	caches := joinedCaches(js)
	for _, d := range caches {
		fmt.Fprintf(b, "        context.RegisterDependency<%s>();\n", cacheType(d))
	}
	for _, d := range caches {
		fmt.Fprintf(b, "        context.TryGetCache(out cache.%s);\n", cacheField(d))
	}
}

// slot is what a join adds to a query: the resolver that reads it, the type it
// adds to the result, and the library's method behind each name.
type slot struct {
	prefix, resolver, result, call string
}

// relation is the rest of the attribute on j's methods. It reads from the rows
// that hold the key, so it is the same in both directions.
func (j join) relation() string {
	name := "ManyToOne"
	switch {
	case j.list:
		name = "ManyToMany"
	case j.one:
		name = "OneToOne"
	}
	if j.reverse {
		name += ", Reverse = true"
	}
	return name
}

// The resolvers' type arguments, as the library declares them: $F is the
// filter's type, $L* the cache's own types and $R* the joined cache's.
func (j join) slots() []slot {
	const head = "<$LKey, $LRow, $RCache, $RKey, "
	count := func(buckets, call string) []slot {
		resolver := "JoinCountResolver" + head + "$RRow, " + buckets + ", $F>"
		return []slot{
			{"CountJoinWith", resolver, "JoinCount<$RRow>", "CountJoin" + call},
			{"InnerCountJoinWith", resolver, "JoinCount<$RRow>", "InnerCountJoin" + call},
		}
	}
	pair := func(resolver, result, call string) []slot {
		return []slot{{"JoinWith", resolver, result, call}, {"InnerJoinWith", resolver, result, "Inner" + call}}
	}
	const one, many = "$RRow?", "QueryResults<$RRow>"
	switch {
	case j.list && j.reverse:
		return append(pair("JoinManyCollectionResolver"+head+"$RRow, $RRow, $F>", many, "JoinManyCollection"),
			count("JoinManyCollectionBuckets<$LKey, $RKey, $RRow>", "Collection")...)
	case j.list:
		return append(pair("JoinManyCollectionResolver"+head+"$RRow, $LRow, $F>", many, "JoinManyCollectionForward"),
			count("JoinManyCollectionForwardBuckets<$LKey, $RKey, $LRow>", "CollectionForward")...)
	case j.one && j.reverse:
		return pair("JoinOneRightUniqueIndexResolver"+head+"$LKey, $RRow, $F, IdentitySelector<$LKey>>", one, "JoinOne")
	case j.one && !j.whole:
		return pair("JoinOneLeftUniqueIndexResolver"+head+"$RKey, $RRow, $F, IdentitySelector<$RKey>>", one, "JoinOne")
	case j.one:
		return pair("JoinOneResolver"+head+"$RRow, $F, IdentitySelector<$LKey>>", one, "JoinOne")
	case j.reverse:
		return append(pair("JoinManyRightListIndexResolver"+head+"$LKey, $RRow, $F, IdentitySelector<$LKey>>", many, "JoinMany"),
			count("JoinManyRightListBuckets<$LKey, $RKey, $RRow, $LKey, IdentitySelector<$LKey>>", "")...)
	}
	return pair("JoinOneLeftSymResolver"+head+"$RKey, $RKey, $RRow, $F, IdentitySelector<$RKey>>", one, "JoinOne")
}

// arguments are what the library's join methods take: the joined cache and
// the index, in the order each family has them. The cache's own whole key
// needs no index.
func (j join) arguments() string {
	right := "cache." + cacheField(j.other) + "!"
	index := indexName(j.holder, j.member) + "Index"
	switch {
	case j.reverse:
		return right + ", " + right + "." + index
	case j.list:
		return right + ", cache." + index
	case j.whole:
		return right
	}
	return "cache." + index + ", " + right
}

// The builder a query is, and the ones a join's callbacks take and return.
const (
	joinBuilder  = "CacheQueryBuilderCombined<$D, $E, $LKey, $LRow, $C, $T>"
	liveRight    = "CacheQueryBuilderCombined<$TS.NonExecutableQuery<$RCache>, PairedCacheQueryBuilderCoreCombined<$Left, $RKey, $RRow>, $RKey, $RRow, Resolvers<BaseResolver<$RKey, $RRow>>, $RRow>"
	recordRight  = "CacheQueryBuilderCombined<$TS.PreparedConditionalBranch<$RCache>, PreparedNarrowers<$RKey, $RRow, TArgs, $N>, $RKey, $RRow, Resolvers<BaseResolver<$RKey, $RRow>>, $RRow>"
	nestedSeed   = "CacheQueryBuilderCombined<$TS.ExecutableQuery<$RCache>, CacheQueryBuilderCoreCombined<$RKey, $RRow>, $RKey, $RRow, Resolvers<BaseResolver<$RKey, $RRow>>, $RRow>"
	nestedResult = "CacheQueryBuilderCombined<TInnerQuery, TInnerExecutor, $RKey, $RRow, TInnerChain, TInnerResult>"
	nestedChain  = "JoinManyNestedResolver<$LKey, $LRow, $RCache, $RKey, $RRow, TInnerQuery, TInnerExecutor, TInnerChain, TInnerResult>"
	nestedLimits = `
            where TInnerQuery : struct
            where TInnerExecutor : struct, ICandidatesExecutor<$RKey, $RRow>
            where TInnerChain : struct, IResolvers
            where TInnerResult : struct, IJoinResult<$RRow>`
)

// phase is a kind of query a join can continue. Each is an extension block of
// its own, because the receiver's type or its constraints differ.
type phase struct {
	parameters, query, executor, where, cache string
}

var (
	anyQuery = phase{"TDiscriminator, TExecutor, TResolverChain", "TDiscriminator", "TExecutor", `
        where TDiscriminator : struct, $TS.IBaseJoinable, $TS.ICacheCarrier<$LCache>
        where TExecutor : struct, ICandidatesExecutor<$LKey, $LRow>
        where TResolverChain : struct, IResolvers`, ".Cache"}
	liveQuery = phase{anyQuery.parameters, anyQuery.query, anyQuery.executor,
		strings.Replace(anyQuery.where, "$TS.IBaseJoinable,", "$TS.IBaseJoinable, $TS.ILiveQuery,", 1), ".Cache"}
	sortedQuery = phase{"TInner, TExecutor, TResolverChain", "$TS.SortedQuery<TInner>", "TExecutor",
		strings.Replace(anyQuery.where, "TDiscriminator", "TInner", 1), ".Inner.Cache"}
	preparedQuery = phase{"TArgs, TChain, TResolverChain", "$TS.PreparedQueryDiscriminator<$LCache>", "PreparedNarrowers<$LKey, $LRow, TArgs, TChain>", `
        where TArgs : struct
        where TChain : struct, INarrowerChain<$LKey, $LRow, TArgs>
        where TResolverChain : struct, IResolvers`, ".Cache"}
)

// place is where in a query a join stands. The first one starts the result row,
// a JoinResult of two; every later one wraps the row so far, TRow, so one
// method serves any number of joins.
type place struct {
	parameters, before, where string
	after                     func(slot string) string
}

var places = [...]place{
	{"", "$LRow", "", func(slot string) string { return "JoinResult<$LRow, " + slot + ">" }},
	{", TRow", "TRow", "\n        where TRow : struct, IJoinResult", func(slot string) string { return "Joined<TRow, " + slot + ">" }},
}

// writeJoins writes the named joins of d, a block of extension methods for
// each kind of query at each place.
func writeJoins(b *strings.Builder, d *check.Decl, js []join) {
	if len(js) == 0 {
		return
	}
	left := strings.NewReplacer("$TS", "global::Prague.Core.TypeSystem", "$LCache", cacheName(d), "$LKey", keyType(d), "$LRow", qualified(d))
	for _, at := range places {
		block := func(p phase, methods func(m joinMethods)) {
			receiver := strings.NewReplacer("$D", p.query, "$E", p.executor, "$C", "TResolverChain", "$T", at.before).Replace(joinBuilder)
			left.WriteString(b, "\n    extension<"+p.parameters+at.parameters+">(\n        in "+receiver+" builder)"+p.where+at.where+"\n    {\n")
			methods(joinMethods{b, left, p, at, new(bool)})
			b.WriteString("    }\n")
		}
		block(anyQuery, func(m joinMethods) {
			for _, j := range js {
				for _, s := range j.slots() {
					m.write(j, s, "", "", "", "NoFilter<"+liveRight+">", "", "")
					// The rows of a one-to-many join can be joined themselves.
					if j.reverse && !j.list && !j.one && !strings.Contains(s.prefix, "Count") {
						nested := slot{s.prefix, nestedChain, "QueryResults<TInnerResult>", s.call}
						m.write(j, nested, "<TInnerQuery, TInnerExecutor, TInnerChain, TInnerResult>",
							"Func<"+nestedSeed+", "+nestedResult+"> nested", nestedLimits, "", ", nested", "Each row is joined as <paramref name=\"nested\"/> says.")
					}
				}
			}
		})
		block(liveQuery, func(m joinMethods) {
			for _, j := range js {
				for _, s := range j.slots() {
					m.write(j, s, "", "Func<"+liveRight+", "+liveRight+"> filter", "", "JoinFilter<"+liveRight+">", ", filter",
						"Joins only rows <paramref name=\"filter\"/> keeps.")
					m.write(j, s, "<TArg>", "Func<"+liveRight+", TArg, "+liveRight+"> filter, TArg arg", "", "JoinFilterWithArg<"+liveRight+", TArg>", ", filter, arg",
						"Joins only rows <paramref name=\"filter\"/> keeps, given <paramref name=\"arg\"/>.")
				}
			}
		})
		block(preparedQuery, func(m joinMethods) {
			for _, j := range js {
				for _, s := range j.slots() {
					seed := strings.Replace(recordRight, "$N", "EmptyNarrowers<$RKey, $RRow, TArgs>", 1)
					m.write(j, s, "<TFilterChain>", "Func<"+seed+", "+strings.Replace(recordRight, "$N", "TFilterChain", 1)+"> filter",
						"\n            where TFilterChain : struct, INarrowerChain<$RKey, $RRow, TArgs>", "JoinFilter<"+liveRight+">",
						", PreparedJoinFilters.Record(cache."+cacheField(j.other)+"!, filter).Apply",
						"Joins only rows <paramref name=\"filter\"/> keeps; it runs once, now, and can use the arguments of an execution.")
				}
			}
		})
		block(sortedQuery, func(m joinMethods) {
			for _, j := range js {
				for _, s := range j.slots() {
					if !strings.HasPrefix(s.prefix, "Inner") { // it would drop rows a sort has counted
						m.write(j, s, "", "", "", "NoFilter<"+liveRight+">", "", "The query keeps its order.")
					}
				}
			}
		})
	}
}

type joinMethods struct {
	b       *strings.Builder
	left    *strings.Replacer
	phase   phase
	at      place
	started *bool
}

func (w joinMethods) write(j join, s slot, generics, parameter, where, filter, argument, doc string) {
	if *w.started {
		w.b.WriteString("\n")
	}
	*w.started = true
	returns := strings.NewReplacer("$D", w.phase.query, "$E", w.phase.executor,
		"$C", "Resolvers<TResolverChain, "+strings.Replace(s.resolver, "$F", filter, 1)+">",
		"$T", w.at.after(s.result)).Replace(joinBuilder)
	what := map[string]string{
		"JoinWith":           "Adds the %s this row's %s names, if any.",
		"InnerJoinWith":      "Adds the %s this row's %s names, and drops rows without one.",
		"CountJoinWith":      "Adds how many %s rows this row's %s names.",
		"InnerCountJoinWith": "Adds how many %s rows this row's %s names, and drops rows without one.",
	}
	if j.reverse {
		what = map[string]string{
			"JoinWith":           "Adds the %s whose %s names this row, if any.",
			"InnerJoinWith":      "Adds the %s whose %s names this row, and drops rows without one.",
			"CountJoinWith":      "Adds how many %s rows have a %s that names this row.",
			"InnerCountJoinWith": "Adds how many %s rows have a %s that names this row, and drops rows without one.",
		}
	}
	member := indexName(j.holder, j.member)
	summary := strings.TrimSpace(fmt.Sprintf(what[s.prefix], j.other.Name, member) + " " + doc)
	receiver := strings.NewReplacer("$D", w.phase.query, "$E", w.phase.executor, "$C", "TResolverChain", "$T", w.at.before).Replace(joinBuilder)
	call := fmt.Sprintf("Unsafe.AsRef(in builder).%s(%s%s)", s.call, j.arguments(), argument)
	if w.at.before != "$LRow" {
		call = strings.Replace(call, "Unsafe.AsRef(in builder)", "builder.BeforeJoin()", 1) + ".AfterJoin(builder)"
	}
	// The attribute tells Prague.Codegen which foreign key a call uses, and
	// what the slot it adds is.
	text := fmt.Sprintf(`        /// <summary>%s</summary>
        [PragueGeneratedJoin(typeof(%s), "%s", PragueRelation.%s)]
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public %s %s%s%s(%s)%s
        {
            var cache = %s.GetDiscriminator(ref Unsafe.AsRef(in builder))%s;
            return %s;
        }
`, summary, cacheType(j.holder), member, j.relation(), returns, s.prefix, j.name, generics, parameter, where, receiver, w.phase.cache, call)
	// A many-to-one join looks the right rows up once per set of equal keys.
	leftKey := "$LKey"
	if !j.reverse && !j.list && !j.one {
		leftKey = "LeftKeySetView<$LKey>"
	}
	text = strings.ReplaceAll(text, "$Left", leftKey)
	text = strings.NewReplacer("$RCache", cacheType(j.other), "$RKey", keyType(j.other), "$RRow", qualified(j.other)).Replace(text)
	w.left.WriteString(w.b, text)
}
