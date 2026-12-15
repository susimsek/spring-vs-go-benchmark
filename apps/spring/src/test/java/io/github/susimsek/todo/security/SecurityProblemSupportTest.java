package io.github.susimsek.todo.security;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertTrue;
import static org.mockito.ArgumentMatchers.any;
import static org.mockito.ArgumentMatchers.isNull;
import static org.mockito.Mockito.doAnswer;
import static org.mockito.Mockito.mock;
import static org.mockito.Mockito.verify;
import static org.mockito.Mockito.when;

import java.util.Locale;
import org.junit.jupiter.api.Test;
import org.springframework.context.i18n.LocaleContextHolder;
import org.springframework.http.HttpHeaders;
import org.springframework.mock.web.MockHttpServletRequest;
import org.springframework.mock.web.MockHttpServletResponse;
import org.springframework.security.access.AccessDeniedException;
import org.springframework.security.authentication.BadCredentialsException;
import org.springframework.web.servlet.HandlerExceptionResolver;
import org.springframework.web.servlet.LocaleResolver;

class SecurityProblemSupportTest {
    @Test
    void resolvesAuthenticationFailureWithRequestLocaleAndRestoresPreviousLocale()
            throws Exception {
        var resolver = mock(HandlerExceptionResolver.class);
        var localeResolver = mock(LocaleResolver.class);
        var request = new MockHttpServletRequest();
        var response = new MockHttpServletResponse();
        var failure = new BadCredentialsException("invalid token");
        when(localeResolver.resolveLocale(request)).thenReturn(Locale.forLanguageTag("tr"));
        doAnswer(
                        invocation -> {
                            assertEquals(
                                    Locale.forLanguageTag("tr"), LocaleContextHolder.getLocale());
                            return null;
                        })
                .when(resolver)
                .resolveException(any(), any(), isNull(), any());
        LocaleContextHolder.setLocale(Locale.ENGLISH);
        try {
            new SecurityProblemSupport(resolver, localeResolver)
                    .commence(request, response, failure);
            assertEquals(401, response.getStatus());
            assertTrue(response.getHeader(HttpHeaders.WWW_AUTHENTICATE).startsWith("Bearer"));
            assertEquals(Locale.ENGLISH, LocaleContextHolder.getLocale());
            verify(resolver).resolveException(request, response, null, failure);
        } finally {
            LocaleContextHolder.resetLocaleContext();
        }
    }

    @Test
    void resolvesAccessDeniedAfterSettingStatus() throws Exception {
        var resolver = mock(HandlerExceptionResolver.class);
        var localeResolver = mock(LocaleResolver.class);
        var request = new MockHttpServletRequest();
        var response = new MockHttpServletResponse();
        var failure = new AccessDeniedException("forbidden");
        when(localeResolver.resolveLocale(request)).thenReturn(Locale.ENGLISH);

        new SecurityProblemSupport(resolver, localeResolver).handle(request, response, failure);

        assertEquals(403, response.getStatus());
        verify(resolver).resolveException(request, response, null, failure);
    }
}
