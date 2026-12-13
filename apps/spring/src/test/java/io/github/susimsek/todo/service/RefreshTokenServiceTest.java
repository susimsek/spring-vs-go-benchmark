package io.github.susimsek.todo.service;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertNotEquals;
import static org.junit.jupiter.api.Assertions.assertThrows;
import static org.mockito.ArgumentMatchers.any;
import static org.mockito.ArgumentMatchers.anyString;
import static org.mockito.Mockito.mock;
import static org.mockito.Mockito.verify;
import static org.mockito.Mockito.when;

import io.github.susimsek.todo.config.JwtProperties;
import io.github.susimsek.todo.entity.RefreshToken;
import io.github.susimsek.todo.entity.User;
import io.github.susimsek.todo.exception.ApiException;
import io.github.susimsek.todo.repository.RefreshTokenRepository;
import io.github.susimsek.todo.repository.UserRepository;
import java.time.Instant;
import java.util.Optional;
import java.util.UUID;
import org.junit.jupiter.api.Test;
import org.mockito.ArgumentCaptor;

class RefreshTokenServiceTest {
    private final RefreshTokenRepository tokens = mock(RefreshTokenRepository.class);
    private final UserRepository users = mock(UserRepository.class);
    private final JwtProperties properties =
            new JwtProperties("0123456789abcdef0123456789abcdef", "test", 1800, 604800);
    private final RefreshTokenService service = new RefreshTokenService(tokens, users, properties);

    @Test
    void issueStoresOnlyDigestAndUsesConfiguredLifetime() {
        UUID userId = UUID.randomUUID();
        String raw = service.issue(userId);
        var captured = ArgumentCaptor.forClass(RefreshToken.class);
        verify(tokens).save(captured.capture());
        RefreshToken stored = captured.getValue();
        assertEquals(43, raw.length());
        assertEquals(64, stored.getTokenHash().length());
        assertNotEquals(raw, stored.getTokenHash());
        assertEquals(userId, stored.getUserId());
        assertEquals(
                604800,
                stored.getExpiresAt().getEpochSecond() - stored.getCreatedAt().getEpochSecond());
    }

    @Test
    void rotatesValidRefreshToken() {
        UUID userId = UUID.randomUUID();
        RefreshToken token = new RefreshToken();
        token.setUserId(userId);
        User user = new User();
        user.setId(userId);
        when(tokens.findByTokenHashAndExpiresAtAfter(anyString(), any(Instant.class)))
                .thenReturn(Optional.of(token));
        when(users.findWithAuthoritiesById(userId)).thenReturn(Optional.of(user));
        when(tokens.rotate(anyString(), anyString(), any(Instant.class), any(Instant.class)))
                .thenReturn(1);
        var result = service.rotate("refresh-token");
        assertEquals(userId, result.user().getId());
        assertNotEquals("refresh-token", result.refreshToken());
    }

    @Test
    void rejectsUnknownOrExpiredRefreshToken() {
        when(tokens.findByTokenHashAndExpiresAtAfter(anyString(), any(Instant.class)))
                .thenReturn(Optional.empty());
        assertThrows(ApiException.class, () -> service.rotate("unknown"));
    }

    @Test
    void rejectsTokenThatWasAlreadyConsumed() {
        UUID userId = UUID.randomUUID();
        RefreshToken token = new RefreshToken();
        token.setUserId(userId);
        when(tokens.findByTokenHashAndExpiresAtAfter(anyString(), any(Instant.class)))
                .thenReturn(Optional.of(token));
        when(users.findWithAuthoritiesById(userId)).thenReturn(Optional.of(new User()));
        when(tokens.rotate(anyString(), anyString(), any(Instant.class), any(Instant.class)))
                .thenReturn(0);
        assertThrows(ApiException.class, () -> service.rotate("used-token"));
    }

    @Test
    void logoutDeletesTokenByHash() {
        service.revoke("token");
        var digest = ArgumentCaptor.forClass(String.class);
        verify(tokens).deleteByTokenHash(digest.capture());
        assertEquals(64, digest.getValue().length());
        assertNotEquals("token", digest.getValue());
    }
}
