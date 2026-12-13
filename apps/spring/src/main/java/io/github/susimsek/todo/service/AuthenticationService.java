package io.github.susimsek.todo.service;

import io.github.susimsek.todo.config.JwtProperties;
import io.github.susimsek.todo.dto.LoginRequest;
import io.github.susimsek.todo.dto.LoginResponse;
import io.github.susimsek.todo.dto.RefreshRequest;
import io.github.susimsek.todo.exception.ApiException;
import io.github.susimsek.todo.security.JwtService;
import io.github.susimsek.todo.security.UserPrincipal;
import java.nio.charset.StandardCharsets;
import lombok.RequiredArgsConstructor;
import org.springframework.context.MessageSource;
import org.springframework.context.i18n.LocaleContextHolder;
import org.springframework.security.authentication.AuthenticationManager;
import org.springframework.security.authentication.UsernamePasswordAuthenticationToken;
import org.springframework.security.core.GrantedAuthority;
import org.springframework.stereotype.Service;

@Service
@RequiredArgsConstructor
public class AuthenticationService {

    private final AuthenticationManager authenticationManager;
    private final JwtService jwtService;
    private final RefreshTokenService refreshTokens;
    private final JwtProperties properties;
    private final MessageSource messages;

    public LoginResponse login(LoginRequest request) {
        if (request.password().getBytes(StandardCharsets.UTF_8).length > 72) {
            throw ApiException.validation(
                    "password",
                    messages.getMessage(
                            "validation.passwordBytes", null, LocaleContextHolder.getLocale()));
        }
        var authentication =
                authenticationManager.authenticate(
                        UsernamePasswordAuthenticationToken.unauthenticated(
                                request.username(), request.password()));
        var principal = (UserPrincipal) authentication.getPrincipal();
        String access =
                jwtService.issue(
                        principal.id(),
                        principal.getAuthorities().stream()
                                .map(GrantedAuthority::getAuthority)
                                .sorted()
                                .toList());
        return new LoginResponse(
                "Bearer", access, properties.ttlSeconds(), refreshTokens.issue(principal.id()));
    }

    public LoginResponse refresh(RefreshRequest request) {
        var rotated = refreshTokens.rotate(request.refreshToken());
        var user = rotated.user();
        String access =
                jwtService.issue(
                        user.getId(),
                        user.getAuthorities().stream()
                                .map(authority -> authority.getName())
                                .sorted()
                                .toList());
        return new LoginResponse("Bearer", access, properties.ttlSeconds(), rotated.refreshToken());
    }

    public void logout(RefreshRequest request) {
        refreshTokens.revoke(request.refreshToken());
    }
}
