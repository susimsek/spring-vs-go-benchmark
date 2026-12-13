package io.github.susimsek.todo.exception;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertTrue;

import ch.qos.logback.classic.Logger;
import ch.qos.logback.classic.spi.ILoggingEvent;
import ch.qos.logback.core.read.ListAppender;
import org.junit.jupiter.api.Test;
import org.slf4j.LoggerFactory;
import org.springframework.http.HttpStatus;
import org.springframework.security.authentication.InternalAuthenticationServiceException;

class UnexpectedFailureTest {
    private static org.springframework.context.support.ResourceBundleMessageSource messages() {
        var source = new org.springframework.context.support.ResourceBundleMessageSource();
        source.setBasename("i18n/messages");
        return source;
    }

    @Test
    void unexpectedFailuresAreLoggedAndReturnInternalServerError() {
        var logger = (Logger) LoggerFactory.getLogger(ApiExceptionHandler.class);
        var appender = new ListAppender<ILoggingEvent>();
        appender.start();
        boolean additive = logger.isAdditive();
        logger.setAdditive(false);
        logger.addAppender(appender);
        try {
            var failure = new InternalAuthenticationServiceException("database unavailable");
            var response =
                    new ApiExceptionHandler(messages()).handleAuthenticationServiceFailure(failure);
            assertEquals(HttpStatus.INTERNAL_SERVER_ERROR, response.getStatusCode());
            assertTrue(
                    appender.list.stream()
                            .anyMatch(
                                    event ->
                                            event.getFormattedMessage()
                                                            .equals("Unhandled request failure")
                                                    && event.getThrowableProxy() != null));
        } finally {
            logger.detachAppender(appender);
            logger.setAdditive(additive);
            appender.stop();
        }
    }
}
