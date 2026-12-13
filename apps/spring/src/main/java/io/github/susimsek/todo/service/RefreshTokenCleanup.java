package io.github.susimsek.todo.service;

import io.github.susimsek.todo.repository.RefreshTokenRepository;
import java.time.Instant;
import java.util.concurrent.TimeUnit;
import lombok.RequiredArgsConstructor;
import org.springframework.scheduling.annotation.Scheduled;
import org.springframework.stereotype.Service;
import org.springframework.transaction.annotation.Transactional;

@Service
@RequiredArgsConstructor
public class RefreshTokenCleanup {
    private final RefreshTokenRepository tokens;

    @Scheduled(
            fixedDelayString = "${todo.security.jwt.cleanup-interval-seconds}",
            initialDelayString = "${todo.security.jwt.cleanup-interval-seconds}",
            timeUnit = TimeUnit.SECONDS)
    @Transactional
    public void cleanup() {
        tokens.deleteExpired(Instant.now());
    }
}
