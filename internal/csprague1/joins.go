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
	link    string        // the type that names what the join adds, "" where the joined table's name does
	reverse bool
	list    bool // the foreign key is a list
	one     bool // at most one row holds each value of the foreign key
	whole   bool // the foreign key is the holder's own key, and needs no index forward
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
					list: isList(emittedType(holder, m)), one: r.Cardinality == check.OneToOne, whole: m == holder.Key}
				if reverse {
					j.other = holder
				}
				j.name = j.other.Name
				if keysTo(holder, r.Join) > 1 || reverse && linksBack(holder, r.Join) {
					j.name += "By" + indexName(holder, m)
				}
				// Keys of one name in two rows that name each other: the one
				// read backwards says whose it is.
				for by := indexName(holder, m); slices.ContainsFunc(out, func(o join) bool { return o.name == j.name }); {
					by = holder.Name + by
					j.name = j.other.Name + "By" + by
				}
				if class := "Links"; needsLink(holder, r.Join, reverse) {
					if reverse {
						class = "ReverseLinks"
					}
					j.link = cacheType(holder) + "." + class + "." + keepName(true, linkName(holder, m))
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

// keysTo is how many foreign keys of holder join target. By name, because the
// methods are named after the table.
func keysTo(holder, target *check.Decl) int {
	count := 0
	for _, m := range holder.Members {
		for _, r := range m.Relations {
			if r.Join != nil && r.Join.Name == target.Name {
				count++
			}
		}
	}
	return count
}

// linksBack reports two rows that name each other: from target, the joins both
// ways lead to holder.
func linksBack(holder, target *check.Decl) bool {
	return holder != target && keysTo(target, holder) > 0
}

// needsLink reports a join whose table does not say which foreign key it went
// through: there are several, or the row names its own table. In reverse, one
// that the table's own join to the holder must be told from.
func needsLink(holder, target *check.Decl, reverse bool) bool {
	return keysTo(holder, target) > 1 || holder == target || reverse && linksBack(holder, target)
}

// linkedKeys are the foreign keys of d that name what a join adds.
func linkedKeys(d *check.Decl, reverse bool) []*check.Member {
	var out []*check.Member
	for _, m := range d.Members {
		if slices.ContainsFunc(m.Relations, func(r *check.Relation) bool {
			// No join goes back from a row to its own table.
			return r.Join != nil && !(reverse && r.Join == d) && needsLink(d, r.Join, reverse)
		}) {
			out = append(out, m)
		}
	}
	return out
}

// linkName is `Buyer` for BuyerId, as Prague.Codegen names it, or the member's
// own name where another linked key has that stem or name. So no two are alike.
func linkName(d *check.Decl, m *check.Member) string {
	const forward, reverse = "Links", "ReverseLinks" // the classes around them
	name := indexName(d, m)
	stem := linkStem(name)
	if stem != forward && stem != reverse && !slices.ContainsFunc(append(linkedKeys(d, false), linkedKeys(d, true)...), func(other *check.Member) bool {
		its := indexName(d, other)
		return other != m && (its == stem || linkStem(its) == stem)
	}) {
		return stem
	}
	if name == forward || name == reverse {
		return name + "_" // C# has no member named like its class
	}
	return name
}

func linkStem(name string) string {
	for _, suffix := range []string{"Ids", "Id", "Keys", "Key"} {
		if short := strings.TrimSuffix(name, suffix); short != name && short != "" {
			return short
		}
	}
	return name
}

// writeLinks writes the types that name what a join adds. Prague.Codegen
// reads the names off a query's result: `row.Buyer`, `row.OrdersByBuyer`.
func writeLinks(b *strings.Builder, d *check.Decl) {
	write := func(class, doc string, keys []*check.Member) {
		if len(keys) == 0 {
			return
		}
		fmt.Fprintf(b, "\n    /// <summary>%s There is nothing to create.</summary>\n    public static class %s\n    {\n", doc, class)
		for _, m := range keys {
			fmt.Fprintf(b, "        /// <summary>%s.</summary>\n        public readonly struct %s;\n", indexName(d, m), keepName(true, linkName(d, m)))
		}
		b.WriteString("    }\n")
	}
	write("Links", "Names what a join adds after the foreign key it went through, where the table's name does not tell.", linkedKeys(d, false))
	write("ReverseLinks", "Names what a join from the other table adds after the foreign key it went through.", linkedKeys(d, true))
}

func indexName(d *check.Decl, m *check.Member) string {
	return bare(propertyName(d, m))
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
		value = "PragueCollectionsMarshal.AsArray(" + value + ")"
		if isEnum(t.Args[0]) {
			// An array of an enum is one of its number type to the runtime,
			// though not to the compiler.
			value = "(" + key + "[]?)(object?)" + value + " ?? []"
		}
		return "CacheCollectionSymmetricKeyValueListIndex<$Key, $Row, " + key + ">",
			"CacheCollectionSymmetricKeyValueListIndex<" + key + ">(static (_, row) => " + value + ")"
	}
	if t.Optional {
		value += "!"
	}
	if keyPart(t) != key && !t.Optional {
		value = "(" + key + ")" + value
	}
	if r.Cardinality == check.OneToOne && m != d.Key {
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
            where TInnerResult : struct, IJoinResult`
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
// method serves any number of joins. A link is a third type argument, and the
// first join by one starts from a JoinRoot.
type place struct {
	parameters, before, where string
	after                     func(slot, link string) string
}

var places = [...]place{
	{"", "$LRow", "", func(slot, link string) string {
		if link != "" {
			return "Joined<JoinRoot<$LRow>, " + slot + ", " + link + ">"
		}
		return "JoinResult<$LRow, " + slot + ">"
	}},
	{", TRow", "TRow", "\n        where TRow : struct, IJoinResult", func(slot, link string) string {
		if link != "" {
			slot += ", " + link
		}
		return "Joined<TRow, " + slot + ">"
	}},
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
		"$T", w.at.after(s.result, j.link)).Replace(joinBuilder)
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
	switch later := w.at.before != "$LRow"; {
	case later && j.link != "":
		call = strings.Replace(call, "Unsafe.AsRef(in builder)", "builder.BeforeJoin()", 1) + ".AfterJoin(builder, default(" + j.link + "))"
	case later:
		call = strings.Replace(call, "Unsafe.AsRef(in builder)", "builder.BeforeJoin()", 1) + ".AfterJoin(builder)"
	case j.link != "":
		call += ".AfterFirstJoin(default(" + j.link + "))"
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
