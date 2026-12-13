package io.github.susimsek.todo.config;

import jakarta.validation.constraints.Positive;
import org.springframework.boot.context.properties.ConfigurationProperties;
import org.springframework.validation.annotation.Validated;

@ConfigurationProperties(prefix = "todo.cache")
@Validated
public record CacheProperties(@Positive int ttlSeconds) {}
