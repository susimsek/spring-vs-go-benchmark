package io.github.susimsek.todo.exception;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.mockito.Mockito.mock;
import static org.mockito.Mockito.when;

import jakarta.validation.ConstraintViolationException;
import jakarta.validation.Validation;
import jakarta.validation.constraints.NotBlank;
import java.util.List;
import org.junit.jupiter.api.Test;
import org.springframework.beans.TypeMismatchException;
import org.springframework.context.support.DefaultMessageSourceResolvable;
import org.springframework.context.support.ResourceBundleMessageSource;
import org.springframework.core.MethodParameter;
import org.springframework.http.HttpHeaders;
import org.springframework.http.HttpStatus;
import org.springframework.http.HttpStatusCode;
import org.springframework.http.ProblemDetail;
import org.springframework.http.converter.HttpMessageNotReadableException;
import org.springframework.mock.web.MockHttpServletRequest;
import org.springframework.security.access.AccessDeniedException;
import org.springframework.security.authentication.BadCredentialsException;
import org.springframework.security.authentication.InternalAuthenticationServiceException;
import org.springframework.validation.method.ParameterValidationResult;
import org.springframework.web.context.request.ServletWebRequest;
import org.springframework.web.method.annotation.HandlerMethodValidationException;
import tools.jackson.core.JacksonException;
import tools.jackson.databind.DatabindException;
import tools.jackson.databind.exc.UnrecognizedPropertyException;

class ApiExceptionHandlerTest {
    private static ApiExceptionHandler handler() {
        var messages = new ResourceBundleMessageSource();
        messages.setBasename("i18n/messages");
        return new ApiExceptionHandler(messages);
    }

    @Test
    void translatesSecurityAndApplicationExceptions() {
        var handler = handler();
        var invalid = handler.handleApiException(ApiException.validation("title", "Invalid title"));
        assertEquals(HttpStatus.UNPROCESSABLE_CONTENT, invalid.getStatusCode());
        var body = (ProblemDetail) invalid.getBody();
        assertEquals("VALIDATION_ERROR", body.getProperties().get("code"));
        assertEquals(1, ((List<?>) body.getProperties().get("violations")).size());

        assertEquals(
                HttpStatus.NOT_FOUND,
                handler.handleTodoNotFound(new TodoNotFoundException()).getStatusCode());
        assertEquals(
                HttpStatus.UNAUTHORIZED,
                handler.handleAuthenticationFailure(new BadCredentialsException("bad"))
                        .getStatusCode());
        assertEquals(
                HttpStatus.FORBIDDEN,
                handler.handleAccessDenied(new AccessDeniedException("denied")).getStatusCode());
        assertEquals(
                HttpStatus.INTERNAL_SERVER_ERROR,
                handler.handleAuthenticationServiceFailure(
                                new InternalAuthenticationServiceException("unavailable"))
                        .getStatusCode());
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
    void jsonMappingFailuresIdentifyTheInvalidField() {
        var handler = handler();
        var request = new ServletWebRequest(new MockHttpServletRequest());
        var unreadable = mock(HttpMessageNotReadableException.class);
        var unknown = mock(UnrecognizedPropertyException.class);
        when(unreadable.getMostSpecificCause()).thenReturn(unknown);
        when(unknown.getPropertyName()).thenReturn("extra");
        var response =
                handler.handleHttpMessageNotReadable(
                        unreadable, HttpHeaders.EMPTY, HttpStatus.BAD_REQUEST, request);
        var problem = (ProblemDetail) response.getBody();
        var violation =
                (io.github.susimsek.todo.dto.ApiViolation)
                        ((List<?>) problem.getProperties().get("violations")).getFirst();
        assertEquals("extra", violation.field());

        var mapping = mock(DatabindException.class);
        when(unreadable.getMostSpecificCause()).thenReturn(mapping);
        when(mapping.getPath())
                .thenReturn(List.of(new JacksonException.Reference(new Object(), "completed")));
        response =
                handler.handleHttpMessageNotReadable(
                        unreadable, HttpHeaders.EMPTY, HttpStatus.BAD_REQUEST, request);
        problem = (ProblemDetail) response.getBody();
        violation =
                (io.github.susimsek.todo.dto.ApiViolation)
                        ((List<?>) problem.getProperties().get("violations")).getFirst();
        assertEquals("completed", violation.field());
        assertEquals(HttpStatus.UNPROCESSABLE_CONTENT, response.getStatusCode());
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

    @Test
    void returnValueValidationRemainsAServerError() {
        var exception = mock(HandlerMethodValidationException.class);
        when(exception.isForReturnValue()).thenReturn(true);
        when(exception.updateAndGetBody(
                        org.mockito.ArgumentMatchers.any(), org.mockito.ArgumentMatchers.any()))
                .thenReturn(ProblemDetail.forStatus(HttpStatus.INTERNAL_SERVER_ERROR));
        var response =
                handler()
                        .handleHandlerMethodValidationException(
                                exception,
                                HttpHeaders.EMPTY,
                                HttpStatus.INTERNAL_SERVER_ERROR,
                                new ServletWebRequest(new MockHttpServletRequest()));
        assertEquals(HttpStatus.INTERNAL_SERVER_ERROR, response.getStatusCode());
    }

    @Test
    void unknownHttpStatusesReceiveStableProblemCodes() {
        var handler = handler();
        var request = new ServletWebRequest(new MockHttpServletRequest());
        for (var testCase : List.of(HttpStatusCode.valueOf(409), HttpStatusCode.valueOf(499))) {
            var response =
                    handler.createResponseEntity(
                            ProblemDetail.forStatus(testCase),
                            HttpHeaders.EMPTY,
                            testCase,
                            request);
            var problem = (ProblemDetail) response.getBody();
            assertEquals(testCase, response.getStatusCode());
            assertEquals(
                    testCase.value() == 409 ? "CONFLICT" : "HTTP_499",
                    problem.getProperties().get("code"));
            assertEquals(
                    "application/problem+json", response.getHeaders().getContentType().toString());
        }
    }

    @Test
    void constraintViolationsUseFieldAndRequiredCode() {
        try (var factory = Validation.buildDefaultValidatorFactory()) {
            var violations = factory.getValidator().validate(new ValidatedInput(""));
            var response =
                    handler()
                            .handleConstraintViolation(
                                    new ConstraintViolationException(violations));
            var body = (ProblemDetail) response.getBody();
            assertEquals(HttpStatus.UNPROCESSABLE_CONTENT, response.getStatusCode());
            var violation =
                    (io.github.susimsek.todo.dto.ApiViolation)
                            ((List<?>) body.getProperties().get("violations")).getFirst();
            assertEquals("title", violation.field());
            assertEquals(io.github.susimsek.todo.dto.ApiViolationCode.REQUIRED, violation.code());
        }
    }

    private record ValidatedInput(@NotBlank String title) {}
}
