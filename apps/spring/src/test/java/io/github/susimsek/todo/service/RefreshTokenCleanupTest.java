package io.github.susimsek.todo.service;

import static org.mockito.ArgumentMatchers.argThat;
import static org.mockito.Mockito.mock;
import static org.mockito.Mockito.verify;

import io.github.susimsek.todo.repository.RefreshTokenRepository;
import java.time.Instant;
import org.junit.jupiter.api.Test;

class RefreshTokenCleanupTest {
    @Test
    void deletesOnlyTokensExpiredAtTheCleanupTime() {
        var repository = mock(RefreshTokenRepository.class);
        var before = Instant.now();

        new RefreshTokenCleanup(repository).cleanup();

        var after = Instant.now();
        verify(repository)
                .deleteExpired(
                        argThat(cutoff -> !cutoff.isBefore(before) && !cutoff.isAfter(after)));
    }
}
