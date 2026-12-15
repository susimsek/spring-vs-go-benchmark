package io.github.susimsek.todo.config;

import static org.junit.jupiter.api.Assertions.assertDoesNotThrow;
import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertThrows;

import com.nimbusds.jose.JWSAlgorithm;
import com.nimbusds.jose.JWSHeader;
import com.nimbusds.jose.crypto.MACSigner;
import com.nimbusds.jwt.JWTClaimsSet;
import com.nimbusds.jwt.SignedJWT;
import io.github.susimsek.todo.security.JwtService;
import java.nio.charset.StandardCharsets;
import java.time.Instant;
import java.util.Date;
import java.util.List;
import java.util.UUID;
import org.junit.jupiter.api.Test;
import org.springframework.security.authentication.UsernamePasswordAuthenticationToken;
import org.springframework.security.core.userdetails.User;
import org.springframework.security.oauth2.jose.jws.MacAlgorithm;
import org.springframework.security.oauth2.jwt.JwsHeader;
import org.springframework.security.oauth2.jwt.JwtClaimsSet;
import org.springframework.security.oauth2.jwt.JwtDecoder;
import org.springframework.security.oauth2.jwt.JwtEncoder;
import org.springframework.security.oauth2.jwt.JwtEncoderParameters;
import org.springframework.security.oauth2.jwt.JwtException;
import org.springframework.security.oauth2.server.resource.InvalidBearerTokenException;
import org.springframework.security.oauth2.server.resource.authentication.BearerTokenAuthenticationToken;
import org.springframework.security.oauth2.server.resource.authentication.JwtAuthenticationProvider;

class JwtValidationTest {
    private static final String SECRET = "todo-benchmark-local-secret-at-least-32-bytes";
    private static final String ISSUER = "test-issuer";
    private static final String USER_ID = "550e8400-e29b-41d4-a716-446655440000";
    private final SecurityConfig config = new SecurityConfig();
    private final JwtProperties properties = new JwtProperties(SECRET, ISSUER, 1800, 604800);
    private final JwtDecoder decoder =
            config.jwtDecoder(config.jwtSecretKey(properties), properties);
    private final JwtEncoder encoder = config.jwtEncoder(config.jwtSecretKey(properties));

    @Test
    void rejectsSecretShorterThanThirtyTwoUtf8Bytes() {
        var shortSecret = new JwtProperties("short", ISSUER, 1800, 604800);
        assertThrows(IllegalArgumentException.class, () -> config.jwtSecretKey(shortSecret));
    }

    @Test
    void authenticationManagerValidatesPasswordsUsingConfiguredEncoder() {
        var passwordEncoder = config.passwordEncoder();
        var user =
                User.withUsername("alice")
                        .password(passwordEncoder.encode("password"))
                        .authorities("ROLE_USER")
                        .build();
        var manager = config.authenticationManager(username -> user, passwordEncoder);
        assertDoesNotThrow(
                () ->
                        manager.authenticate(
                                UsernamePasswordAuthenticationToken.unauthenticated(
                                        "alice", "password")));
        assertThrows(
                org.springframework.security.core.AuthenticationException.class,
                () ->
                        manager.authenticate(
                                UsernamePasswordAuthenticationToken.unauthenticated(
                                        "alice", "wrong")));
    }

    @Test
    void validatesExpiryAndValidityWindow() {
        Instant now = Instant.now();
        assertDoesNotThrow(() -> decode(now.minusSeconds(10), now.plusSeconds(60), null));
        assertDoesNotThrow(() -> decode(null, now.plusSeconds(60), null));
        assertThrows(JwtException.class, () -> decode(now.minusSeconds(10), null, null));
        assertDoesNotThrow(() -> decode(now.plusSeconds(900), now.plusSeconds(1800), null));
        assertDoesNotThrow(() -> decode(now.minusSeconds(120), now.minusSeconds(30), null));
        assertThrows(
                JwtException.class,
                () -> decode(now.minusSeconds(180), now.minusSeconds(90), null));
        assertThrows(
                JwtException.class,
                () -> decodeManuallySigned(now.minusSeconds(60), now.minusSeconds(60)));
        assertThrows(
                JwtException.class,
                () -> decodeManuallySigned(now.minusSeconds(10), now.minusSeconds(60)));
        assertDoesNotThrow(
                () -> decode(now.minusSeconds(10), now.plusSeconds(120), now.plusSeconds(30)));
        assertThrows(
                JwtException.class,
                () -> decode(now.minusSeconds(10), now.plusSeconds(60), now.plusSeconds(900)));
    }

    @Test
    void issuedAuthoritiesAreMappedWithoutAnExtraPrefix() {
        String token =
                new JwtService(encoder, properties)
                        .issue(UUID.fromString(USER_ID), List.of("ROLE_ADMIN", "ROLE_USER"));
        var jwt = decoder.decode(token);
        assertEquals(jwt.getIssuedAt(), jwt.getNotBefore());
        assertEquals(
                properties.ttlSeconds(),
                java.time.Duration.between(jwt.getIssuedAt(), jwt.getExpiresAt()).getSeconds());
        assertEquals(USER_ID, jwt.getSubject());
        assertEquals(List.of("ROLE_ADMIN", "ROLE_USER"), jwt.getClaimAsStringList("authorities"));
        var authentication = config.jwtAuthenticationConverter().convert(jwt);
        assertEquals(
                List.of("ROLE_ADMIN", "ROLE_USER"),
                authentication.getAuthorities().stream()
                        .map(authority -> authority.getAuthority())
                        .filter(name -> name.startsWith("ROLE_"))
                        .sorted()
                        .toList());
    }

    @Test
    void rejectsNumericSubject() throws Exception {
        Instant now = Instant.now();
        JWTClaimsSet claims =
                new JWTClaimsSet.Builder()
                        .issuer(ISSUER)
                        .claim("sub", 1)
                        .issueTime(Date.from(now))
                        .expirationTime(Date.from(now.plusSeconds(60)))
                        .build();
        SignedJWT token = new SignedJWT(new JWSHeader(JWSAlgorithm.HS256), claims);
        token.sign(new MACSigner(SECRET.getBytes(StandardCharsets.UTF_8)));
        assertThrows(JwtException.class, () -> decoder.decode(token.serialize()));
    }

    @Test
    void validatesSubjectAsCanonicalUuid() throws Exception {
        for (String subject :
                new String[] {
                    USER_ID,
                    USER_ID.toUpperCase(java.util.Locale.ROOT),
                    "00000000-0000-0000-0000-000000000000"
                }) {
            assertDoesNotThrow(() -> decodeSubject(subject));
        }
        for (String subject :
                new String[] {"", "not-a-uuid", "1-1-1-1-1", "550e8400e29b41d4a716446655440000"}) {
            assertThrows(JwtException.class, () -> decodeSubject(subject));
        }
        assertThrows(JwtException.class, () -> decodeSubject(null));
    }

    @Test
    void authenticationRejectsInvalidSubjectBeforeAuthorization() throws Exception {
        Instant now = Instant.now();
        JWTClaimsSet claims =
                new JWTClaimsSet.Builder()
                        .issuer(ISSUER)
                        .subject("not-a-uuid")
                        .issueTime(Date.from(now))
                        .expirationTime(Date.from(now.plusSeconds(60)))
                        .claim("authorities", List.of("ROLE_ADMIN"))
                        .build();
        SignedJWT token = new SignedJWT(new JWSHeader(JWSAlgorithm.HS256), claims);
        token.sign(new MACSigner(SECRET.getBytes(StandardCharsets.UTF_8)));
        var authentication = new JwtAuthenticationProvider(decoder);
        assertThrows(
                InvalidBearerTokenException.class,
                () ->
                        authentication.authenticate(
                                new BearerTokenAuthenticationToken(token.serialize())));
    }

    private void decodeSubject(String subject) throws Exception {
        Instant now = Instant.now();
        JWTClaimsSet claims =
                new JWTClaimsSet.Builder()
                        .issuer(ISSUER)
                        .subject(subject)
                        .issueTime(Date.from(now))
                        .expirationTime(Date.from(now.plusSeconds(60)))
                        .claim("authorities", List.of("ROLE_ADMIN"))
                        .build();
        SignedJWT token = new SignedJWT(new JWSHeader(JWSAlgorithm.HS256), claims);
        token.sign(new MACSigner(SECRET.getBytes(StandardCharsets.UTF_8)));
        decoder.decode(token.serialize());
    }

    private void decodeManuallySigned(Instant issuedAt, Instant expiresAt) throws Exception {
        JWTClaimsSet claims =
                new JWTClaimsSet.Builder()
                        .issuer(ISSUER)
                        .subject(USER_ID)
                        .issueTime(Date.from(issuedAt))
                        .expirationTime(Date.from(expiresAt))
                        .build();
        SignedJWT token = new SignedJWT(new JWSHeader(JWSAlgorithm.HS256), claims);
        token.sign(new MACSigner(SECRET.getBytes(StandardCharsets.UTF_8)));
        decoder.decode(token.serialize());
    }

    private void decode(Instant issuedAt, Instant expiresAt, Instant notBefore) {
        JwtClaimsSet.Builder claims = JwtClaimsSet.builder().issuer(ISSUER).subject(USER_ID);
        if (issuedAt != null) {
            claims.issuedAt(issuedAt);
        }
        if (expiresAt != null) {
            claims.expiresAt(expiresAt);
        }
        if (notBefore != null) {
            claims.notBefore(notBefore);
        }
        String token =
                encoder.encode(
                                JwtEncoderParameters.from(
                                        JwsHeader.with(MacAlgorithm.HS256).build(), claims.build()))
                        .getTokenValue();
        decoder.decode(token);
    }
}
