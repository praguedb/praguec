#nullable enable

using System;

namespace Shop;

/// <summary>The caches client <c>Reader</c> reads, registered with Prague.Kafka.</summary>
public static class ReaderClient
{
    /// <summary>The caches <see cref="AddPragueReaderCaches"/> registers, each as Prague.Kafka's builder for it.</summary>
    public sealed class Caches
    {
        internal Caches(global::Prague.Kafka.KafkaCacheHandlersBuilder builder)
        {
            OrderRow = builder.AddCache<global::Shop.OrderRowCache, long, global::Shop.OrderRow>();
        }

        /// <summary>The registration of <see cref="Shop.OrderRow">OrderRow</see>.</summary>
        public global::Prague.Kafka.KafkaCacheHandlerBuilder<global::Shop.OrderRowCache, long, global::Shop.OrderRow> OrderRow { get; }
    }

    /// <summary>
    /// Loads <see cref="OrderRow">OrderRow</see> from Kafka into Prague caches, on the consumer of <paramref name="cluster"/>.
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
    public static global::Microsoft.Extensions.DependencyInjection.IServiceCollection AddPragueReaderCaches(
        this global::Microsoft.Extensions.DependencyInjection.IServiceCollection services,
        global::System.Action<global::Prague.Kafka.Options.KafkaCachesOptions>? configure = null,
        string cluster = global::Microsoft.Extensions.DependencyInjection.PragueKafkaCachesBuilderExtensions.DefaultConfigsSectionName,
        global::System.Action<Caches>? caches = null)
        => global::Microsoft.Extensions.DependencyInjection.PragueServiceCollectionExtensions.AddPragueCaches(services, prague =>
            global::Microsoft.Extensions.DependencyInjection.PragueKafkaCachesBuilderExtensions.AddKafka(prague, cluster, configure ?? (static _ => { }), kafka =>
            {
                var registered = new Caches(kafka);
                caches?.Invoke(registered);
            }));
}
