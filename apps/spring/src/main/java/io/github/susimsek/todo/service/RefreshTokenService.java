package io.github.susimsek.todo.service;

import io.github.susimsek.todo.config.JwtProperties;
import io.github.susimsek.todo.entity.RefreshToken;
import io.github.susimsek.todo.entity.User;
import io.github.susimsek.todo.exception.ApiException;
import io.github.susimsek.todo.repository.RefreshTokenRepository;
import io.github.susimsek.todo.repository.UserRepository;
import java.nio.charset.StandardCharsets;
import java.security.MessageDigest;
import java.security.NoSuchAlgorithmException;
import java.security.SecureRandom;
import java.time.Instant;
import java.util.Base64;
import java.util.HexFormat;
import java.util.UUID;
import lombok.RequiredArgsConstructor;
import org.springframework.stereotype.Service;
import org.springframework.transaction.annotation.Transactional;

@Service
@RequiredArgsConstructor
public class RefreshTokenService {
    private static final String INVALID_REFRESH_TOKEN = "Invalid refresh token";
    private static final SecureRandom RANDOM = new SecureRandom();
    private final RefreshTokenRepository tokens;
    private final UserRepository users;
    private final JwtProperties properties;

    @Transactional
    public String issue(UUID userId) {
        String raw = randomToken();
        store(raw, userId, Instant.now());
        return raw;
    }

    @Transactional
    public void revoke(String raw) {
        tokens.deleteByTokenHash(hash(raw));
    }

    @Transactional
    public RotatedRefreshToken rotate(String raw) {
        String oldHash = hash(raw);
        RefreshToken token =
                tokens.findByTokenHashAndExpiresAtAfter(oldHash, Instant.now())
                        .orElseThrow(() -> ApiException.unauthorized(INVALID_REFRESH_TOKEN));
        User user =
                users.findWithAuthoritiesById(token.getUserId())
                        .orElseThrow(() -> ApiException.unauthorized(INVALID_REFRESH_TOKEN));
        String replacement = randomToken();
        Instant now = Instant.now();
        if (tokens.rotate(
                        oldHash,
                        hash(replacement),
                        now,
                        now.plusSeconds(properties.refreshTtlSeconds()))
                != 1) {
            throw ApiException.unauthorized(INVALID_REFRESH_TOKEN);
        }
        return new RotatedRefreshToken(user, replacement);
    }

    private void store(String raw, UUID userId, Instant now) {
        RefreshToken token = new RefreshToken();
        token.setTokenHash(hash(raw));
        token.setUserId(userId);
        token.setCreatedAt(now);
        token.setExpiresAt(now.plusSeconds(properties.refreshTtlSeconds()));
        tokens.save(token);
    }

    private static String randomToken() {
        byte[] bytes = new byte[32];
        RANDOM.nextBytes(bytes);
        return Base64.getUrlEncoder().withoutPadding().encodeToString(bytes);
    }

    private static String hash(String token) {
        try {
            return HexFormat.of()
                    .formatHex(
                            MessageDigest.getInstance("SHA-256")
                                    .digest(token.getBytes(StandardCharsets.UTF_8)));
        } catch (NoSuchAlgorithmException exception) {
            throw new IllegalStateException("SHA-256 unavailable", exception);
        }
    }

    public record RotatedRefreshToken(User user, String refreshToken) {}
}
