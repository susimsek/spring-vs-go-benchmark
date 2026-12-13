package io.github.susimsek.todo.security;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertInstanceOf;
import static org.junit.jupiter.api.Assertions.assertNull;
import static org.junit.jupiter.api.Assertions.assertThrows;
import static org.mockito.ArgumentMatchers.anyString;
import static org.mockito.ArgumentMatchers.eq;
import static org.mockito.Mockito.clearInvocations;
import static org.mockito.Mockito.mock;
import static org.mockito.Mockito.spy;
import static org.mockito.Mockito.times;
import static org.mockito.Mockito.verify;
import static org.mockito.Mockito.when;

import io.github.susimsek.todo.config.CacheConfig;
import io.github.susimsek.todo.entity.Authority;
import io.github.susimsek.todo.entity.User;
import io.github.susimsek.todo.repository.UserRepository;
import java.util.Optional;
import java.util.UUID;
import org.junit.jupiter.api.Test;
import org.springframework.boot.test.util.TestPropertyValues;
import org.springframework.context.annotation.AnnotationConfigApplicationContext;
import org.springframework.security.authentication.BadCredentialsException;
import org.springframework.security.authentication.ProviderManager;
import org.springframework.security.authentication.UsernamePasswordAuthenticationToken;
import org.springframework.security.authentication.dao.DaoAuthenticationProvider;
import org.springframework.security.crypto.bcrypt.BCryptPasswordEncoder;

class AuthenticationProviderTest {

    @Test
    void cachesUserLookupWithoutSkippingBCryptOrKeepingCredentialsInPrincipal() {
        var encoder = spy(new BCryptPasswordEncoder(10));
        var user = new User();
        user.setId(UUID.fromString("550e8400-e29b-41d4-a716-446655440000"));
        user.setUsername("alice");
        user.setPasswordHash(encoder.encode("password"));
        var authority = new Authority();
        authority.setName("ROLE_USER");
        user.getAuthorities().add(authority);
        var users = mock(UserRepository.class);
        when(users.findByUsername("alice")).thenReturn(Optional.of(user));
        try (var context = new AnnotationConfigApplicationContext()) {
            TestPropertyValues.of("todo.cache.ttl-seconds=3600").applyTo(context);
            context.register(CacheConfig.class, UserLookupService.class);
            context.registerBean(UserRepository.class, () -> users);
            context.refresh();
            var provider =
                    new DaoAuthenticationProvider(
                            new DatabaseUserDetailsService(
                                    context.getBean(UserLookupService.class)));
            provider.setPasswordEncoder(encoder);
            var manager = new ProviderManager(provider);
            clearInvocations(encoder);
            for (int i = 0; i < 2; i++) {
                var auth =
                        manager.authenticate(
                                UsernamePasswordAuthenticationToken.unauthenticated(
                                        "alice", "password"));
                assertNull(
                        assertInstanceOf(UserPrincipal.class, auth.getPrincipal()).getPassword());
            }
            assertThrows(
                    BadCredentialsException.class,
                    () ->
                            manager.authenticate(
                                    UsernamePasswordAuthenticationToken.unauthenticated(
                                            "alice", "incorrect")));
            verify(users, times(1)).findByUsername("alice");
            verify(encoder, times(2)).matches("password", user.getPasswordHash());
            verify(encoder).matches("incorrect", user.getPasswordHash());
        }
    }

    @Test
    void authenticatesAndChecksBCryptForUnknownUsers() {
        var encoder = spy(new BCryptPasswordEncoder(10));
        var user = new User();
        UUID userId = UUID.fromString("550e8400-e29b-41d4-a716-446655440000");
        user.setId(userId);
        user.setUsername("alice");
        user.setPasswordHash(encoder.encode("password"));
        var authority = new Authority();
        authority.setName("ROLE_USER");
        user.getAuthorities().add(authority);
        var users = mock(UserRepository.class);
        when(users.findByUsername("alice")).thenReturn(Optional.of(user));
        when(users.findByUsername("unknown")).thenReturn(Optional.empty());
        var provider =
                new DaoAuthenticationProvider(
                        new DatabaseUserDetailsService(new UserLookupService(users)));
        provider.setPasswordEncoder(encoder);
        var manager = new ProviderManager(provider);

        var authenticated =
                manager.authenticate(
                        UsernamePasswordAuthenticationToken.unauthenticated("alice", "password"));
        var principal = assertInstanceOf(UserPrincipal.class, authenticated.getPrincipal());
        assertEquals(userId, principal.id());
        assertEquals("alice", principal.getUsername());
        assertEquals("ROLE_USER", authenticated.getAuthorities().iterator().next().getAuthority());

        clearInvocations(encoder);
        assertThrows(
                BadCredentialsException.class,
                () ->
                        manager.authenticate(
                                UsernamePasswordAuthenticationToken.unauthenticated(
                                        "unknown", "password")));
        verify(encoder).matches(eq("password"), anyString());

        clearInvocations(encoder);
        assertThrows(
                BadCredentialsException.class,
                () ->
                        manager.authenticate(
                                UsernamePasswordAuthenticationToken.unauthenticated(
                                        "alice", "incorrect")));
        verify(encoder).matches(eq("incorrect"), eq(user.getPasswordHash()));
    }
}
