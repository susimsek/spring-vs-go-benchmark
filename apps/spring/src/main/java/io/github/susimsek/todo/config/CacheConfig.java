package io.github.susimsek.todo.config;

import com.github.benmanes.caffeine.cache.Caffeine;
import io.micrometer.core.instrument.Tags;
import io.micrometer.core.instrument.binder.MeterBinder;
import java.time.Duration;
import java.util.List;
import org.springframework.boot.cache.metrics.CaffeineCacheMeterBinderProvider;
import org.springframework.boot.context.properties.EnableConfigurationProperties;
import org.springframework.cache.CacheManager;
import org.springframework.cache.annotation.EnableCaching;
import org.springframework.cache.caffeine.CaffeineCache;
import org.springframework.cache.caffeine.CaffeineCacheManager;
import org.springframework.cache.transaction.TransactionAwareCacheDecorator;
import org.springframework.cache.transaction.TransactionAwareCacheManagerProxy;
import org.springframework.context.annotation.Bean;
import org.springframework.context.annotation.Configuration;

@Configuration
@EnableCaching
@EnableConfigurationProperties(CacheProperties.class)
public class CacheConfig {

    @Bean
    MeterBinder cacheMeterBinder(CacheManager cacheManager) {
        var provider = new CaffeineCacheMeterBinderProvider();
        return registry ->
                cacheManager
                        .getCacheNames()
                        .forEach(
                                name -> {
                                    var tags =
                                            Tags.of(
                                                    "cache", name,
                                                    "cache.manager", "cacheManager",
                                                    "name", name);
                                    if (registry.find("cache.size").tags(tags).gauge() != null) {
                                        return;
                                    }
                                    var wrapper =
                                            (TransactionAwareCacheDecorator)
                                                    cacheManager.getCache(name);
                                    var cache = (CaffeineCache) wrapper.getTargetCache();
                                    provider.getMeterBinder(cache, tags).bindTo(registry);
                                });
    }

    @Bean
    CacheManager cacheManager(CacheProperties properties) {
        var manager = new CaffeineCacheManager();
        manager.setAllowNullValues(false);
        manager.setCaffeine(
                Caffeine.newBuilder()
                        .maximumSize(10_000)
                        .expireAfterWrite(Duration.ofSeconds(properties.ttlSeconds()))
                        .recordStats());
        manager.setCacheNames(List.of("todos", "users"));
        return new TransactionAwareCacheManagerProxy(manager);
    }
}
