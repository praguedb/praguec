package csprague1

import (
	"fmt"
	"slices"
	"strings"

	"github.com/praguedb/praguec/internal/check"
)

// Prague's registration entry points, written from the global namespace so the
// emission needs no implicit usings in the consuming project.
const (
	services      = "global::Microsoft.Extensions.DependencyInjection.IServiceCollection"
	addCaches     = "global::Microsoft.Extensions.DependencyInjection.PragueServiceCollectionExtensions.AddPragueCaches"
	kafkaBuilder  = "global::Microsoft.Extensions.DependencyInjection.PragueKafkaCachesBuilderExtensions"
	kafkaHandlers = "global::Prague.Kafka.KafkaCacheHandlersBuilder"
	kafkaHandler  = "global::Prague.Kafka.KafkaCacheHandlerBuilder"
	kafkaOptions  = "global::Prague.Kafka.Options.KafkaCachesOptions"
)

// clientClass is the static class a client's registration is written into.
func clientClass(cl *check.Client) string { return cl.Name + "Client" }

// clientMethod registers a client's caches: `client BrandReader` is
// `AddPragueBrandReaderCaches`.
func clientMethod(cl *check.Client) string { return "AddPrague" + cl.Name + "Caches" }

// emitClient writes a client as a static class with one extension method,
// which registers a cache per consumed member on a cluster's consumer.
//
// Prague keeps one consumer per cluster and one handler per cache, so calling
// it twice, or calling two clients that share a member, registers each cache
// once.
func emitClient(cl *check.Client) string {
	var b strings.Builder
	b.WriteString("#nullable enable\n\nnamespace " + cl.File.Namespace + ";\n\n")
	if cl.Doc != "" {
		writeDoc(&b, "", cl.Doc)
	} else {
		fmt.Fprintf(&b, "/// <summary>The caches client <c>%s</c> reads, registered with Prague.Kafka.</summary>\n", cl.Name)
	}
	fmt.Fprintf(&b, "public static class %s\n{\n", clientClass(cl))
	caches := cachesClass(cl)
	fmt.Fprintf(&b, "    /// <summary>The caches <see cref=\"%s\"/> registers, each as Prague.Kafka's builder for it.</summary>\n", clientMethod(cl))
	fmt.Fprintf(&b, "    public sealed class %s\n    {\n        internal %[1]s(%s builder)\n        {\n", caches, kafkaHandlers)
	for _, d := range cl.Consumes {
		fmt.Fprintf(&b, "            %s = builder.AddCache<%s>();\n", d.Name, cacheTypes(d))
	}
	b.WriteString("        }\n")
	for _, d := range cl.Consumes {
		// Inside this class a bare name is the property, so the cref names
		// the type from its namespace.
		fmt.Fprintf(&b, "\n        /// <summary>The registration of <see cref=\"%s\">%s</see>.</summary>\n", strings.TrimPrefix(qualified(d), "global::"), d.Name)
		fmt.Fprintf(&b, "        public %s<%s> %s { get; }\n", kafkaHandler, cacheTypes(d), d.Name)
	}
	fmt.Fprintf(&b, `    }

    /// <summary>
    /// Loads %[1]s from Kafka into Prague caches, on the consumer of <paramref name="cluster"/>.
    /// The first registration for a cluster creates its consumer. Every later one, of this client or another, adds to
    /// it, and a cache that two of them list is registered once.
    /// </summary>
    /// <param name="services">The service collection.</param>
    /// <param name="configure">Broker options for the cluster, applied over its configuration section.</param>
    /// <param name="cluster">The cluster: its configuration section, and the consumer the caches join.</param>
    /// <param name="caches">
    /// Options on the caches, through Prague.Kafka's builder of each: key, value and header filters, after-handlers. A
    /// cache two clients register is one cache, so its options stack.
    /// </param>
    public static %[2]s %[3]s(
        this %[2]s services,
        global::System.Action<%[4]s>? configure = null,
        string cluster = %[5]s.DefaultConfigsSectionName,
        global::System.Action<%[6]s>? caches = null)
        => %[7]s(services, prague =>
            %[5]s.AddKafka(prague, cluster, configure ?? (static _ => { }), kafka =>
            {
                var registered = new %[6]s(kafka);
                caches?.Invoke(registered);
            }));
}
`, memberList(cl), services, clientMethod(cl), kafkaOptions, kafkaBuilder, caches, addCaches)
	return b.String()
}

// cachesClass is the nested class holding the builder of each cache a client
// registers. C# forbids a member named like its enclosing type, so a client
// that consumes a member named Caches gets ClientCaches.
func cachesClass(cl *check.Client) string {
	name := "Caches"
	for slices.ContainsFunc(cl.Consumes, func(d *check.Decl) bool { return d.Name == name }) {
		name = "Client" + name
	}
	return name
}

// cacheTypes are the type arguments Prague.Kafka names a cache by.
func cacheTypes(d *check.Decl) string {
	return fmt.Sprintf("global::%s.%s, %s, %s", d.File.Namespace, cacheName(d), keyType(d), qualified(d))
}

// memberList names the client's members for its doc comment, each from its own
// namespace where that is not the client's: C# cannot resolve a cref across
// the two (CS1574).
func memberList(cl *check.Client) string {
	names := make([]string, len(cl.Consumes))
	for i, d := range cl.Consumes {
		ref := d.Name
		if d.File.Namespace != cl.File.Namespace {
			ref = d.File.Namespace + "." + d.Name
		}
		names[i] = fmt.Sprintf(`<see cref="%s">%s</see>`, ref, d.Name)
	}
	last := len(names) - 1
	if last == 0 {
		return names[0]
	}
	return strings.Join(names[:last], ", ") + " and " + names[last]
}
