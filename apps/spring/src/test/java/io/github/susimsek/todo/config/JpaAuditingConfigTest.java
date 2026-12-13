package io.github.susimsek.todo.config;

import static org.junit.jupiter.api.Assertions.assertEquals;

import java.time.Instant;
import java.util.List;
import org.junit.jupiter.api.AfterEach;
import org.junit.jupiter.api.Test;
import org.springframework.security.authentication.AnonymousAuthenticationToken;
import org.springframework.security.core.authority.SimpleGrantedAuthority;
import org.springframework.security.core.context.SecurityContextHolder;
import org.springframework.security.oauth2.jwt.Jwt;
import org.springframework.security.oauth2.server.resource.authentication.JwtAuthenticationToken;

class JpaAuditingConfigTest {

    private final JpaAuditingConfig config = new JpaAuditingConfig();

    @AfterEach
    void clearContext() {
        SecurityContextHolder.clearContext();
    }

    @Test
    void usesSystemWithoutAuthenticatedJwt() {
        assertEquals("system", config.auditorAware().getCurrentAuditor().orElseThrow());
        SecurityContextHolder.getContext()
                .setAuthentication(
                        new AnonymousAuthenticationToken(
                                "key",
                                "anonymousUser",
                                List.of(new SimpleGrantedAuthority("ROLE_ANONYMOUS"))));
        assertEquals("system", config.auditorAware().getCurrentAuditor().orElseThrow());
    }

    @Test
    void usesJwtSubjectAsAuditor() {
        var now = Instant.now();
        var jwt =
                Jwt.withTokenValue("token")
                        .header("alg", "HS256")
                        .subject("550e8400-e29b-41d4-a716-446655440000")
                        .issuedAt(now)
                        .expiresAt(now.plusSeconds(60))
                        .build();
        SecurityContextHolder.getContext()
                .setAuthentication(new JwtAuthenticationToken(jwt, List.of()));
        assertEquals(
                "550e8400-e29b-41d4-a716-446655440000",
                config.auditorAware().getCurrentAuditor().orElseThrow());
    }
}
