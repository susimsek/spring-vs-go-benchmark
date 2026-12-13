package io.github.susimsek.todo.service;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertThrows;

import io.github.susimsek.todo.dto.ApiViolationCode;
import io.github.susimsek.todo.dto.LoginRequest;
import io.github.susimsek.todo.exception.ApiException;
import org.junit.jupiter.api.Test;
import org.springframework.context.support.ResourceBundleMessageSource;

class AuthenticationServiceTest {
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
