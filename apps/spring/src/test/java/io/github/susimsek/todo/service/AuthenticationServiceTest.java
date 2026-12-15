package io.github.susimsek.todo.service;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertThrows;
import static org.mockito.ArgumentMatchers.any;
import static org.mockito.Mockito.mock;
import static org.mockito.Mockito.verify;
import static org.mockito.Mockito.when;

import io.github.susimsek.todo.config.JwtProperties;
import io.github.susimsek.todo.dto.ApiViolationCode;
import io.github.susimsek.todo.dto.LoginRequest;
import io.github.susimsek.todo.dto.RefreshRequest;
import io.github.susimsek.todo.entity.Authority;
import io.github.susimsek.todo.entity.User;
import io.github.susimsek.todo.exception.ApiException;
import io.github.susimsek.todo.security.JwtService;
import io.github.susimsek.todo.security.UserPrincipal;
import java.util.List;
import java.util.Set;
import java.util.UUID;
import org.junit.jupiter.api.Test;
import org.springframework.context.support.ResourceBundleMessageSource;
import org.springframework.security.authentication.AuthenticationManager;
import org.springframework.security.authentication.UsernamePasswordAuthenticationToken;

class AuthenticationServiceTest {
    @Test
    void loginIssuesAccessAndRefreshTokensForAuthenticatedUser() {
        var user = user();
        var manager = mock(AuthenticationManager.class);
        var jwt = mock(JwtService.class);
        var refresh = mock(RefreshTokenService.class);
        var principal = new UserPrincipal(user);
        when(manager.authenticate(any()))
                .thenReturn(
                        UsernamePasswordAuthenticationToken.authenticated(
                                principal, null, List.of()));
        when(jwt.issue(user.getId(), List.of("ROLE_ADMIN", "ROLE_USER"))).thenReturn("access");
        when(refresh.issue(user.getId())).thenReturn("refresh");
        var service = service(manager, jwt, refresh);

        var result = service.login(new LoginRequest("user", "password"));

        assertEquals("Bearer", result.tokenType());
        assertEquals("access", result.accessToken());
        assertEquals("refresh", result.refreshToken());
        assertEquals(1800, result.expiresIn());
    }

    @Test
    void refreshRotatesTokenAndLogoutRevokesIt() {
        var user = user();
        var jwt = mock(JwtService.class);
        var refresh = mock(RefreshTokenService.class);
        when(refresh.rotate("old"))
                .thenReturn(new RefreshTokenService.RotatedRefreshToken(user, "new"));
        when(jwt.issue(user.getId(), List.of("ROLE_ADMIN", "ROLE_USER"))).thenReturn("access");
        var service = service(mock(AuthenticationManager.class), jwt, refresh);

        var result = service.refresh(new RefreshRequest("old"));
        service.logout(new RefreshRequest("new"));

        assertEquals("access", result.accessToken());
        assertEquals("new", result.refreshToken());
        verify(refresh).revoke("new");
    }

    private static AuthenticationService service(
            AuthenticationManager manager, JwtService jwt, RefreshTokenService refresh) {
        return new AuthenticationService(
                manager, jwt, refresh, new JwtProperties("secret", "issuer", 1800, 3600), null);
    }

    private static User user() {
        var admin = new Authority();
        admin.setName("ROLE_ADMIN");
        var roleUser = new Authority();
        roleUser.setName("ROLE_USER");
        var user = new User();
        user.setId(UUID.randomUUID());
        user.setUsername("user");
        user.setPasswordHash("hash");
        user.setAuthorities(Set.of(roleUser, admin));
        return user;
    }

    @Test
    void passwordLimitUsesUtf8BytesBeforeDatabaseLookup() {
        var messages = new ResourceBundleMessageSource();
        messages.setBasename("i18n/messages");
        var service = new AuthenticationService(null, null, null, null, messages);
        var exception =
                assertThrows(
                        ApiException.class,
                        () -> service.login(new LoginRequest("user", "é".repeat(37))));
        assertEquals("password", exception.violations().getFirst().field());
        assertEquals(ApiViolationCode.INVALID_VALUE, exception.violations().getFirst().code());
        assertEquals(
                "This field must contain at most 72 UTF-8 bytes.",
                exception.violations().getFirst().message());
    }
}
