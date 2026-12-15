package io.github.susimsek.todo.exception;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.mockito.Mockito.mock;
import static org.mockito.Mockito.when;

import java.util.List;
import org.junit.jupiter.api.Test;
import org.springframework.beans.TypeMismatchException;
import org.springframework.context.support.DefaultMessageSourceResolvable;
import org.springframework.context.support.ResourceBundleMessageSource;
import org.springframework.core.MethodParameter;
import org.springframework.http.HttpHeaders;
import org.springframework.http.HttpStatus;
import org.springframework.http.ProblemDetail;
import org.springframework.http.converter.HttpMessageNotReadableException;
import org.springframework.mock.web.MockHttpServletRequest;
import org.springframework.validation.method.ParameterValidationResult;
import org.springframework.web.context.request.ServletWebRequest;
import org.springframework.web.method.annotation.HandlerMethodValidationException;
import tools.jackson.databind.DatabindException;

class ApiExceptionHandlerTest {
    private static ApiExceptionHandler handler() {
        var messages = new ResourceBundleMessageSource();
        messages.setBasename("i18n/messages");
        return new ApiExceptionHandler(messages);
    }

    @Test
    void invalidScalarAndUnknownJsonPathReturnValidationProblems() {
        var handler = handler();
        var request = new ServletWebRequest(new MockHttpServletRequest());
        var typeError = new TypeMismatchException("bad", Integer.class);
        var typeResponse =
                handler.handleTypeMismatch(
                        typeError, HttpHeaders.EMPTY, HttpStatus.BAD_REQUEST, request);
        assertEquals(HttpStatus.UNPROCESSABLE_CONTENT, typeResponse.getStatusCode());

        var unreadable = mock(HttpMessageNotReadableException.class);
        var mapping = mock(DatabindException.class);
        when(unreadable.getMostSpecificCause()).thenReturn(mapping);
        when(mapping.getPath()).thenReturn(List.of());
        var bodyResponse =
                handler.handleHttpMessageNotReadable(
                        unreadable, HttpHeaders.EMPTY, HttpStatus.BAD_REQUEST, request);
        assertEquals(HttpStatus.UNPROCESSABLE_CONTENT, bodyResponse.getStatusCode());
        var body = (ProblemDetail) bodyResponse.getBody();
        assertEquals("VALIDATION_ERROR", body.getProperties().get("code"));
    }

    @Test
    void methodValidationUsesRequestWhenParameterHasNoName() {
        var exception = mock(HandlerMethodValidationException.class);
        var result = mock(ParameterValidationResult.class);
        var parameter = mock(MethodParameter.class);
        when(result.getMethodParameter()).thenReturn(parameter);
        when(result.getResolvableErrors())
                .thenReturn(List.of(new DefaultMessageSourceResolvable("Invalid")));
        when(exception.getParameterValidationResults()).thenReturn(List.of(result));
        var response =
                handler()
                        .handleHandlerMethodValidationException(
                                exception,
                                HttpHeaders.EMPTY,
                                HttpStatus.BAD_REQUEST,
                                new ServletWebRequest(new MockHttpServletRequest()));
        assertEquals(HttpStatus.UNPROCESSABLE_CONTENT, response.getStatusCode());
    }
}
