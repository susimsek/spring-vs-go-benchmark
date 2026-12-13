package io.github.susimsek.todo.config;

import static org.assertj.core.api.Assertions.assertThat;
import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertNotNull;
import static org.junit.jupiter.api.Assertions.assertNull;
import static org.junit.jupiter.api.Assertions.assertSame;
import static org.junit.jupiter.api.Assertions.assertThrows;
import static org.junit.jupiter.api.Assertions.assertTrue;
import static org.mockito.ArgumentMatchers.any;
import static org.mockito.Mockito.mock;
import static org.mockito.Mockito.times;
import static org.mockito.Mockito.verify;
import static org.mockito.Mockito.when;

import io.github.susimsek.todo.dto.PatchTodoRequest;
import io.github.susimsek.todo.dto.TodoResponse;
import io.github.susimsek.todo.dto.UpdateTodoRequest;
import io.github.susimsek.todo.entity.Todo;
import io.github.susimsek.todo.exception.TodoNotFoundException;
import io.github.susimsek.todo.mapper.TodoMapper;
import io.github.susimsek.todo.repository.TodoRepository;
import io.github.susimsek.todo.repository.UserRepository;
import io.github.susimsek.todo.service.TodoService;
import io.micrometer.core.instrument.MeterRegistry;
import io.micrometer.core.instrument.binder.MeterBinder;
import io.micrometer.core.instrument.simple.SimpleMeterRegistry;
import java.time.Instant;
import java.util.Optional;
import java.util.UUID;
import java.util.concurrent.CountDownLatch;
import java.util.concurrent.Executors;
import java.util.concurrent.TimeUnit;
import org.junit.jupiter.api.Test;
import org.springframework.boot.cache.autoconfigure.metrics.CacheMetricsAutoConfiguration;
import org.springframework.boot.test.context.runner.ApplicationContextRunner;
import org.springframework.boot.test.util.TestPropertyValues;
import org.springframework.cache.Cache;
import org.springframework.cache.CacheManager;
import org.springframework.context.annotation.AnnotationConfigApplicationContext;
import org.springframework.transaction.support.TransactionSynchronization;
import org.springframework.transaction.support.TransactionSynchronizationManager;

class CacheConfigTest {
    private static final UUID OWNER = UUID.fromString("11111111-1111-4111-8111-111111111111");
    private static final UUID OTHER = UUID.fromString("22222222-2222-4222-8222-222222222222");

    @Test
    void cachesOwnedReadsAndEvictsAfterUpdates() {
        var repository = mock(TodoRepository.class);
        var mapper = mock(TodoMapper.class);
        var entity = new Todo();
        var response = new TodoResponse(1L, "first", false, Instant.EPOCH, Instant.EPOCH);
        when(repository.findByIdAndOwner_Id(1L, OWNER)).thenReturn(Optional.of(entity));
        when(repository.findByIdAndOwner_Id(1L, OTHER)).thenReturn(Optional.empty());
        when(mapper.toResponse(any(Todo.class))).thenReturn(response);
        when(repository.deleteOwned(1L, OWNER)).thenReturn(1);
        try (var context = new AnnotationConfigApplicationContext()) {
            context.register(CacheConfig.class);
            TestPropertyValues.of("todo.cache.ttl-seconds=3600").applyTo(context);
            context.registerBean(TodoRepository.class, () -> repository);
            context.registerBean(UserRepository.class, () -> mock(UserRepository.class));
            context.registerBean(TodoMapper.class, () -> mapper);
            context.registerBean(TodoService.class);
            context.refresh();
            var service = context.getBean(TodoService.class);
            assertSame(response, service.findById(OWNER, 1));
            assertSame(response, service.findById(OWNER, 1));
            assertThrows(TodoNotFoundException.class, () -> service.findById(OTHER, 1));
            verify(repository, times(1)).findByIdAndOwner_Id(1L, OWNER);

            service.update(OWNER, 1, new UpdateTodoRequest("updated", true));
            service.findById(OWNER, 1);
            service.patch(OWNER, 1, new PatchTodoRequest("patched", null));
            service.findById(OWNER, 1);
            service.delete(OWNER, 1);
            service.findById(OWNER, 1);
            verify(repository, times(6)).findByIdAndOwner_Id(1L, OWNER);
        }
    }

    @Test
    void defersEvictionUntilCommitAndKeepsEntryOnRollback() {
        Cache cache = new CacheConfig().cacheManager(new CacheProperties(3600)).getCache("todos");
        assertNotNull(cache);
        cache.put("key", "value");
        TransactionSynchronizationManager.initSynchronization();
        try {
            cache.evict("key");
            assertNotNull(cache.get("key"));
            for (TransactionSynchronization synchronization :
                    TransactionSynchronizationManager.getSynchronizations()) {
                synchronization.afterCompletion(TransactionSynchronization.STATUS_ROLLED_BACK);
            }
        } finally {
            TransactionSynchronizationManager.clearSynchronization();
        }
        assertNotNull(cache.get("key"));

        TransactionSynchronizationManager.initSynchronization();
        try {
            cache.evict("key");
            assertNotNull(cache.get("key"));
            for (TransactionSynchronization synchronization :
                    TransactionSynchronizationManager.getSynchronizations()) {
                synchronization.afterCommit();
            }
        } finally {
            TransactionSynchronizationManager.clearSynchronization();
        }
        assertNull(cache.get("key"));
    }

    @Test
    void invalidationRemovesAValueBeingLoadedConcurrently() throws Exception {
        var repository = mock(TodoRepository.class);
        var mapper = mock(TodoMapper.class);
        var loading = new CountDownLatch(1);
        var finishLoading = new CountDownLatch(1);
        var deleting = new CountDownLatch(1);
        var response = new TodoResponse(1L, "first", false, Instant.EPOCH, Instant.EPOCH);
        when(repository.findByIdAndOwner_Id(1L, OWNER))
                .thenAnswer(
                        invocation -> {
                            loading.countDown();
                            assertTrue(finishLoading.await(5, TimeUnit.SECONDS));
                            return Optional.of(new Todo());
                        })
                .thenReturn(Optional.empty());
        when(repository.deleteOwned(1L, OWNER))
                .thenAnswer(
                        invocation -> {
                            deleting.countDown();
                            return 1;
                        });
        when(mapper.toResponse(any(Todo.class))).thenReturn(response);
        try (var context = new AnnotationConfigApplicationContext();
                var executor = Executors.newFixedThreadPool(2)) {
            context.register(CacheConfig.class);
            TestPropertyValues.of("todo.cache.ttl-seconds=3600").applyTo(context);
            context.registerBean(TodoRepository.class, () -> repository);
            context.registerBean(UserRepository.class, () -> mock(UserRepository.class));
            context.registerBean(TodoMapper.class, () -> mapper);
            context.registerBean(TodoService.class);
            context.refresh();
            var service = context.getBean(TodoService.class);
            var read = executor.submit(() -> service.findById(OWNER, 1));
            assertTrue(loading.await(5, TimeUnit.SECONDS));
            var delete = executor.submit(() -> service.delete(OWNER, 1));
            try {
                assertTrue(deleting.await(5, TimeUnit.SECONDS));
            } finally {
                finishLoading.countDown();
            }
            assertSame(response, read.get(5, TimeUnit.SECONDS));
            delete.get(5, TimeUnit.SECONDS);
            assertThrows(TodoNotFoundException.class, () -> service.findById(OWNER, 1));
        }
    }

    @Test
    void bootBindsCaffeineCacheMetricsAtStartup() {
        try (var context = new AnnotationConfigApplicationContext()) {
            context.register(CacheConfig.class, CacheMetricsAutoConfiguration.class);
            TestPropertyValues.of("todo.cache.ttl-seconds=3600").applyTo(context);
            context.registerBean(MeterRegistry.class, SimpleMeterRegistry::new);
            context.refresh();
            Cache cache = context.getBean(CacheManager.class).getCache("todos");
            assertNotNull(cache);
            cache.get("missing");
            cache.put("key", "value");
            assertEquals("value", cache.get("key", String.class));
            var registry = context.getBean(MeterRegistry.class);
            var existingGauge = registry.find("cache.size").tag("cache", "todos").gauge();
            assertNotNull(existingGauge);
            context.getBean(MeterBinder.class).bindTo(registry);
            assertSame(existingGauge, registry.find("cache.size").tag("cache", "todos").gauge());
            assertEquals(2, registry.find("cache.gets").tag("cache", "todos").meters().size());
            assertEquals(2, registry.find("cache.gets").tag("cache", "users").meters().size());
            assertTrue(
                    registry.get("cache.gets")
                                    .tag("cache", "todos")
                                    .tag("result", "hit")
                                    .functionCounter()
                                    .count()
                            >= 1);
            assertTrue(
                    registry.get("cache.gets")
                                    .tag("cache", "todos")
                                    .tag("result", "miss")
                                    .functionCounter()
                                    .count()
                            >= 1);
        }
    }

    @Test
    void bindsCacheMetricsWhenAutomaticRegistrationIsUnavailable() {
        try (var context = new AnnotationConfigApplicationContext()) {
            var registry = new SimpleMeterRegistry();
            context.register(CacheConfig.class);
            TestPropertyValues.of("todo.cache.ttl-seconds=3600").applyTo(context);
            context.refresh();
            context.getBean(MeterBinder.class).bindTo(registry);
            for (String name : new String[] {"todos", "users"}) {
                assertNotNull(registry.find("cache.size").tag("cache", name).gauge());
                assertEquals(2, registry.find("cache.gets").tag("cache", name).meters().size());
            }
        }
    }

    @Test
    void validatesCacheTtlAtStartup() {
        var runner = new ApplicationContextRunner().withUserConfiguration(CacheConfig.class);
        runner.withPropertyValues("todo.cache.ttl-seconds=3600")
                .run(context -> assertThat(context).hasNotFailed());
        for (String value : new String[] {"0", "-1", "invalid", "2147483648", ""}) {
            runner.withPropertyValues("todo.cache.ttl-seconds=" + value)
                    .run(context -> assertThat(context).hasFailed());
        }
    }
}
