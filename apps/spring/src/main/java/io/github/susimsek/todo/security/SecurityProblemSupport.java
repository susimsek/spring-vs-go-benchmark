package io.github.susimsek.todo.security;

import jakarta.servlet.ServletException;
import jakarta.servlet.http.HttpServletRequest;
import jakarta.servlet.http.HttpServletResponse;
import java.io.IOException;
import org.springframework.beans.factory.annotation.Qualifier;
import org.springframework.context.i18n.LocaleContextHolder;
import org.springframework.security.access.AccessDeniedException;
import org.springframework.security.core.AuthenticationException;
import org.springframework.security.oauth2.server.resource.web.BearerTokenAuthenticationEntryPoint;
import org.springframework.security.oauth2.server.resource.web.access.BearerTokenAccessDeniedHandler;
import org.springframework.security.web.AuthenticationEntryPoint;
import org.springframework.security.web.access.AccessDeniedHandler;
import org.springframework.stereotype.Component;
import org.springframework.web.servlet.HandlerExceptionResolver;
import org.springframework.web.servlet.LocaleResolver;

@Component
public class SecurityProblemSupport implements AuthenticationEntryPoint, AccessDeniedHandler {

    private final HandlerExceptionResolver exceptionResolver;
    private final LocaleResolver localeResolver;
    private final BearerTokenAuthenticationEntryPoint bearerAuthenticationEntryPoint =
            new BearerTokenAuthenticationEntryPoint();
    private final BearerTokenAccessDeniedHandler bearerAccessDeniedHandler =
            new BearerTokenAccessDeniedHandler();

    public SecurityProblemSupport(
            @Qualifier("handlerExceptionResolver") HandlerExceptionResolver exceptionResolver,
            LocaleResolver localeResolver) {
        this.exceptionResolver = exceptionResolver;
        this.localeResolver = localeResolver;
    }

    @Override
    public void commence(
            HttpServletRequest request,
            HttpServletResponse response,
            AuthenticationException exception)
            throws IOException, ServletException {
        bearerAuthenticationEntryPoint.commence(request, response, exception);
        resolve(request, response, exception);
    }

    @Override
    public void handle(
            HttpServletRequest request,
            HttpServletResponse response,
            AccessDeniedException exception)
            throws IOException, ServletException {
        bearerAccessDeniedHandler.handle(request, response, exception);
        resolve(request, response, exception);
    }

    private void resolve(
            HttpServletRequest request, HttpServletResponse response, Exception exception) {
        var previous = LocaleContextHolder.getLocaleContext();
        try {
            LocaleContextHolder.setLocale(localeResolver.resolveLocale(request));
            exceptionResolver.resolveException(request, response, null, exception);
        } finally {
            LocaleContextHolder.setLocaleContext(previous);
        }
    }
}
