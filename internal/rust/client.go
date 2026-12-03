package rust

import (
	"fmt"
	"strings"
	"unicode"

	"github.com/praguedb/praguec/internal/check"
)

// A client, in Rust, is a struct holding the caches it consumes and the
// reverse indexes its joins walk, built by one `register` against a
// praguedb::kafka::Consumer:
//
//	let shop = ShopClient::register(&mut consumer, ShopCaches::default())?;
//	let offers = shop.offer_by_product_id.lookup(&42);
//
// Each cache comes from Consumer::cache_of, keyed by the row type's Topic, so a
// cache two clients share (or a hand-written registration shares) is one
// cache, and the options given for it stack. Every name the emission spells
// from praguedb is written in full, so a schema type named Cache, Options or
// Error does not shadow it.

// ClientStruct is the struct a client becomes: `client Shop` is `ShopClient`.
func ClientStruct(cl *check.Client) string { return cl.Name + "Client" }

// CachesStruct holds the options of each cache a client registers:
// `client Shop` is `ShopCaches`.
func CachesStruct(cl *check.Client) string { return cl.Name + "Caches" }

// emitsClients reports whether this emission writes clients: prague mode
// with views, the consumer's emission. Plain mode has no Kafka machinery, and
// views off is a producer's emission.
func (e *emitter) emitsClients() bool { return !e.plain && e.views }

// clients is the clients of f this emission writes: those that consume.
// One that only produces registers nothing, as in C#.
func (e *emitter) clients(f *check.File) []*check.Client {
	if !e.emitsClients() {
		return nil
	}
	var out []*check.Client
	for _, cl := range f.Clients {
		if len(cl.Consumes) > 0 {
			out = append(out, cl)
		}
	}
	return out
}

// checkClients says why f's clients cannot be written in Rust, or nil. A
// Rust cache is registered on the topic its row type names, so every
// consumed member needs one.
func (e *emitter) checkClients(f *check.File) error {
	taken := map[string]bool{}
	for _, d := range f.Decls {
		taken[d.Name] = true
	}
	for _, cl := range e.clients(f) {
		for _, name := range []string{ClientStruct(cl), CachesStruct(cl)} {
			if taken[name] {
				return fmt.Errorf("%s: client `%s` is emitted in Rust as `%s`, which this file already declares", f.Path, cl.Name, name)
			}
			taken[name] = true
		}
		for _, d := range cl.Consumes {
			if topicOf(d) == "" {
				t := d
				if r := rootTable(d); r != nil {
					t = r
				}
				return fmt.Errorf("%s: client `%s` consumes `%s`, and table `%s` has no topic; a Rust client registers each cache on its table's topic, so write [topic(\"...\")] on `%s`",
					f.Path, cl.Name, d.Name, t.Name, t.Name)
			}
		}
	}
	return nil
}

// writeTopic emits praguedb::Topic for a table with a topic and each view of
// one, so a cache of it registers without the topic spelled out, by a
// generated client or by hand.
func writeTopic(b *strings.Builder, d *check.Decl) {
	if d.Kind != check.DeclTable && d.Kind != check.DeclView {
		return
	}
	if t := topicOf(d); t != "" {
		fmt.Fprintf(b, "\nimpl praguedb::Topic for %s {\n    const TOPIC: &'static str = %s;\n}\n", d.Name, rustString(t))
	}
}

// topicOf is the topic d's rows arrive on: protop's `[topic]`, which a view
// inherits, else the string literal of a `[cs: DataCacheTopic("...")]` on d
// or on the table it is a view of. Schemas transcribed from C# carry the
// latter and every corpus site passes a literal; one that passes anything
// else (a constant) gives no topic.
func topicOf(d *check.Decl) string {
	if d.Topic != "" {
		return d.Topic
	}
	for x := d; x != nil; x = x.Of {
		for _, a := range x.Annotations {
			if a.Prefix == nil || a.Prefix.Text != "cs" {
				continue
			}
			if t, ok := dataCacheTopic(a.Text); ok {
				return t
			}
		}
		if x.Kind != check.DeclView {
			break
		}
	}
	return ""
}

// dataCacheTopic reads the topic out of the C# attribute text
// `DataCacheTopic("...")`, by any spelling of the name, when its argument is
// one plain string literal.
func dataCacheTopic(text string) (string, bool) {
	text = strings.TrimSpace(text)
	open := strings.IndexByte(text, '(')
	if open < 0 || !strings.HasSuffix(text, ")") {
		return "", false
	}
	name := strings.TrimSpace(text[:open])
	if i := strings.LastIndexAny(name, ".:"); i >= 0 {
		name = name[i+1:]
	}
	if name != "DataCacheTopic" && name != "DataCacheTopicAttribute" {
		return "", false
	}
	arg := strings.TrimSpace(text[open+1 : len(text)-1])
	if len(arg) < 2 || arg[0] != '"' || arg[len(arg)-1] != '"' || strings.ContainsAny(arg[1:len(arg)-1], "\\\"") {
		return "", false
	}
	return arg[1 : len(arg)-1], true
}

// join is one relation a client joins: a consumed member's foreign key to
// another cache the same client consumes.
type join struct {
	src    *check.Decl   // the consumed member holding the foreign key
	fk     *check.Member // the foreign key, as src's field
	target *check.Decl   // the joined cache: the target table, or a view of it
	card   check.Cardinality
	method string // the forward lookup's name
}

// joins is every join cl makes, in member order. A relation whose target the
// client does not consume joins nothing here, whichever cache another client
// joins it to.
func joins(cl *check.Client) []join {
	consumed := map[*check.Decl]bool{}
	for _, d := range cl.Consumes {
		consumed[d] = true
	}
	var out []join
	for _, d := range cl.Consumes {
		for _, m := range fields(d) {
			var mine []join
			for _, r := range m.Relations {
				if r.Join != nil && consumed[r.Join] {
					mine = append(mine, join{src: d, fk: m, target: r.Join, card: r.Cardinality})
				}
			}
			for i := range mine {
				mine[i].method = snake(d.Name) + "_" + m.Name
				if len(mine) > 1 {
					mine[i].method += "_" + snake(mine[i].target.Name)
				}
			}
			out = append(out, mine...)
		}
	}
	return out
}

// reverse is whether a join gets a reverse index: a many-to-one key held one
// per row. A one-to-one key is the row's own key, which the cache already
// looks up; a list holds many keys, which a Many index cannot.
func (j join) reverse() bool {
	return j.card == check.ManyToOne && j.fk.Type.Kind != check.TypeCollection
}

// reverseField is the field holding a join's reverse index, named after the
// foreign key, which is also the index's name in its cache.
func (j join) reverseField() string { return snake(j.src.Name) + "_by_" + j.fk.Name }

func (e *emitter) writeClient(b *strings.Builder, cl *check.Client) {
	js := joins(cl)
	name, caches := ClientStruct(cl), CachesStruct(cl)

	b.WriteString("\n")
	if cl.Doc != "" {
		writeDoc(b, "", cl.Doc)
	} else {
		fmt.Fprintf(b, "/// The caches client `%s` reads, fed from Kafka by a `praguedb::kafka::Consumer`.\n", cl.Name)
	}
	b.WriteString("#[derive(Clone, Debug)]\n")
	fmt.Fprintf(b, "pub struct %s {\n", name)
	for _, d := range cl.Consumes {
		fmt.Fprintf(b, "    /// The cache of [`%s`].\n", d.Name)
		fmt.Fprintf(b, "    pub %s: ::std::sync::Arc<praguedb::Cache<%s, %s>>,\n", Ident(snake(d.Name)), keyOf(d), d.Name)
	}
	seen := map[string]bool{}
	for _, j := range js {
		f := j.reverseField()
		if !j.reverse() || seen[f] {
			continue
		}
		seen[f] = true
		fmt.Fprintf(b, "    /// [`%s`] by `%s`: the rows that refer to each [`%s`].\n", j.src.Name, j.fk.Name, j.target.Name)
		fmt.Fprintf(b, "    pub %s: praguedb::ManyIndex<%s, %s, %s>,\n", Ident(f), keyOf(j.src), j.src.Name, keyOf(j.target))
	}
	b.WriteString("}\n\n")

	fmt.Fprintf(b, "/// Options for each cache [`%s::register`] registers: filters and after handlers.\n", name)
	b.WriteString("/// A cache two registrations share is one cache, and their options stack on it.\n")
	b.WriteString("#[derive(Default, Debug)]\n")
	fmt.Fprintf(b, "pub struct %s {\n", caches)
	for _, d := range cl.Consumes {
		fmt.Fprintf(b, "    pub %s: praguedb::kafka::Options<%s, %s>,\n", Ident(snake(d.Name)), keyOf(d), d.Name)
	}
	b.WriteString("}\n\n")

	fmt.Fprintf(b, "impl %s {\n", name)
	fmt.Fprintf(b, "    /// Registers %s on `consumer`, each on its table's topic.\n", docList(cl.Consumes))
	b.WriteString("    /// A cache already registered there, by this client, another or by hand, is\n")
	b.WriteString("    /// returned as it is, with these options added to its own.\n")
	b.WriteString("    pub fn register(\n")
	b.WriteString("        consumer: &mut praguedb::kafka::Consumer,\n")
	fmt.Fprintf(b, "        caches: %s,\n", caches)
	b.WriteString("    ) -> ::std::result::Result<Self, praguedb::kafka::Error> {\n")
	for _, d := range cl.Consumes {
		f := Ident(snake(d.Name))
		fmt.Fprintf(b, "        let %s = consumer.cache_of::<%s>(caches.%s)?;\n", f, d.Name, f)
	}
	seen = map[string]bool{}
	for _, j := range js {
		f := j.reverseField()
		if !j.reverse() || seen[f] {
			continue
		}
		seen[f] = true
		add, val := "many_index", e.convert(j, "v."+Ident(j.fk.Name))
		if j.fk.Type.Optional {
			add, val = "many_index_opt", "v."+Ident(j.fk.Name)+".as_ref().map(|k| "+e.convert(j, "k")+")"
		}
		fmt.Fprintf(b, "        let %s = %s.%s(%q, |v: &%s| %s);\n", Ident(f), Ident(snake(j.src.Name)), add, j.fk.Name, j.src.Name, val)
	}
	b.WriteString("        Ok(Self {\n")
	for _, d := range cl.Consumes {
		fmt.Fprintf(b, "            %s,\n", Ident(snake(d.Name)))
	}
	for _, j := range js {
		if f := j.reverseField(); j.reverse() && seen[f] {
			fmt.Fprintf(b, "            %s,\n", Ident(f))
			delete(seen, f)
		}
	}
	b.WriteString("        })\n")
	b.WriteString("    }\n")
	for _, j := range js {
		e.writeForward(b, j)
	}
	b.WriteString("}\n")
}

// writeForward emits the lookup from a row to what its foreign key names.
func (e *emitter) writeForward(b *strings.Builder, j join) {
	fk, cache := "row."+Ident(j.fk.Name), "self."+Ident(snake(j.target.Name))
	t := j.fk.Type
	b.WriteString("\n")
	if t.Kind == check.TypeCollection {
		fmt.Fprintf(b, "    /// The [`%s`] rows `row.%s` names, in its order; a key with no row is skipped.\n", j.target.Name, j.fk.Name)
		fmt.Fprintf(b, "    pub fn %s(&self, row: &%s) -> Vec<::std::sync::Arc<%s>> {\n", Ident(j.method), j.src.Name, j.target.Name)
		keys := fk + ".iter()"
		if t.Optional {
			keys = fk + ".iter().flat_map(|l| l.iter())"
		}
		if len(t.Args) == 1 && t.Args[0].Optional {
			keys += ".flatten()"
		}
		if conv := e.convert(j, "k"); conv != "k.clone()" {
			fmt.Fprintf(b, "        let keys: Vec<%s> = %s.map(|k| %s).collect();\n", keyOf(j.target), keys, conv)
			fmt.Fprintf(b, "        %s.get_many(&keys)\n    }\n", cache)
			return
		}
		fmt.Fprintf(b, "        %s.get_many(%s)\n    }\n", cache, keys)
		return
	}
	fmt.Fprintf(b, "    /// The [`%s`] `row.%s` names, if the cache holds it.\n", j.target.Name, j.fk.Name)
	fmt.Fprintf(b, "    pub fn %s(&self, row: &%s) -> Option<::std::sync::Arc<%s>> {\n", Ident(j.method), j.src.Name, j.target.Name)
	switch {
	case t.Optional:
		fmt.Fprintf(b, "        %s.as_ref().and_then(|k| %s.get(&%s))\n", fk, cache, e.convert(j, "k"))
	case e.sameKey(j):
		fmt.Fprintf(b, "        %s.get(&%s)\n", cache, fk)
	default:
		fmt.Fprintf(b, "        %s.get(&%s)\n", cache, e.convert(j, fk))
	}
	b.WriteString("    }\n")
}

// convert is the target's key, owned, from a foreign key value spelled by
// expr (a place or a reference; method calls auto-ref either). An enum holds
// its backing scalar, which is the key; a string interned on one side and not
// on the other converts through &str; anything else is the key's own type.
func (e *emitter) convert(j join, expr string) string {
	elem := j.fk.Type
	if elem.Kind == check.TypeCollection && len(elem.Args) == 1 {
		elem = elem.Args[0]
	}
	if elem.Kind == check.TypeDecl && elem.Decl != nil && elem.Decl.Kind == check.DeclEnum {
		return expr + ".0"
	}
	if fk, key := e.fkElem(j), keyOf(j.target); fk != key && elem.Kind == check.TypeScalar && elem.Name == "string" {
		return key + "::from(" + expr + ".as_str())"
	}
	return expr + ".clone()"
}

// sameKey reports whether a single, present foreign key already has the
// target key's Rust type, so a lookup borrows it as it is.
func (e *emitter) sameKey(j join) bool {
	t := j.fk.Type
	return t.Kind != check.TypeCollection && !t.Optional && e.fkElem(j) == keyOf(j.target) &&
		!(t.Kind == check.TypeDecl && t.Decl != nil && t.Decl.Kind == check.DeclEnum)
}

// fkElem is the Rust type of one key a foreign key holds: the member's type,
// or its element's for a list, without presence.
func (e *emitter) fkElem(j join) string {
	m := j.fk
	t := m.Type
	interned := !e.plain && m.Interned() != check.InternOff && check.IsStringOrStringList(t)
	if t.Kind == check.TypeCollection && len(t.Args) == 1 {
		if interned {
			return "wire::IStr"
		}
		el := t.Args[0]
		el.Optional = false
		return TypeName(el)
	}
	if interned {
		return "wire::IStr"
	}
	t.Optional = false
	return TypeName(t)
}

// keyOf is the Rust type a cache of d is keyed by: Keyed's Key, as
// writeCacheKey spells it.
func keyOf(d *check.Decl) string {
	if d.Key != nil && d.Key.Kind == check.MemberCompositeKey {
		if root := rootTable(d); root != nil {
			return keyTypeName(root)
		}
	}
	e := emitter{}
	return e.fieldType(fieldFor(d, d.Key))
}

// docList names a client's members for its doc comment, as intra-doc links.
func docList(ds []*check.Decl) string {
	names := make([]string, len(ds))
	for i, d := range ds {
		names[i] = "[`" + d.Name + "`]"
	}
	switch len(names) {
	case 1:
		return names[0]
	case 2:
		return names[0] + " and " + names[1]
	}
	return strings.Join(names[:len(names)-1], ", ") + " and " + names[len(names)-1]
}

// snake is a PascalCase declaration name as a Rust field: `BPShowCacheItem`
// is `bp_show_cache_item`. An acronym stays one word until the capital that
// starts the next.
func snake(name string) string {
	rs := []rune(name)
	var b strings.Builder
	for i, r := range rs {
		if unicode.IsUpper(r) && i > 0 {
			prev := rs[i-1]
			nextLower := i+1 < len(rs) && unicode.IsLower(rs[i+1])
			if prev != '_' && (unicode.IsLower(prev) || unicode.IsDigit(prev) || unicode.IsUpper(prev) && nextLower) {
				b.WriteByte('_')
			}
		}
		b.WriteRune(unicode.ToLower(r))
	}
	return b.String()
}

// rustString is s as a Rust string literal. Go's %q would write a non-ASCII
// rune as \uXXXX, which Rust does not read; Rust source is UTF-8, so it is
// written as itself.
func rustString(s string) string {
	var b strings.Builder
	b.WriteByte('"')
	for _, r := range s {
		switch {
		case r == '"' || r == '\\':
			b.WriteByte('\\')
			b.WriteRune(r)
		case r == '\n':
			b.WriteString(`\n`)
		case r == '\t':
			b.WriteString(`\t`)
		case r == '\r':
			b.WriteString(`\r`)
		case r < 0x20 || r == 0x7f:
			fmt.Fprintf(&b, `\u{%x}`, r)
		default:
			b.WriteRune(r)
		}
	}
	b.WriteByte('"')
	return b.String()
}
