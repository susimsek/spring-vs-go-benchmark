package io.github.susimsek.todo.exception;

import io.github.susimsek.todo.dto.ApiViolation;
import io.github.susimsek.todo.dto.ApiViolationCode;
import io.github.susimsek.todo.dto.ProblemDetails;
import jakarta.validation.ConstraintViolationException;
import java.util.ArrayList;
import java.util.List;
import lombok.RequiredArgsConstructor;
import lombok.extern.slf4j.Slf4j;
import org.springframework.aot.hint.annotation.RegisterReflectionForBinding;
import org.springframework.beans.TypeMismatchException;
import org.springframework.context.MessageSource;
import org.springframework.context.MessageSourceResolvable;
import org.springframework.context.i18n.LocaleContextHolder;
import org.springframework.http.HttpHeaders;
import org.springframework.http.HttpStatusCode;
import org.springframework.http.MediaType;
import org.springframework.http.ProblemDetail;
import org.springframework.http.ResponseEntity;
import org.springframework.http.converter.HttpMessageNotReadableException;
import org.springframework.security.access.AccessDeniedException;
import org.springframework.security.authentication.InternalAuthenticationServiceException;
import org.springframework.security.core.AuthenticationException;
import org.springframework.validation.method.ParameterValidationResult;
import org.springframework.web.bind.MethodArgumentNotValidException;
import org.springframework.web.bind.annotation.ExceptionHandler;
import org.springframework.web.bind.annotation.RestControllerAdvice;
import org.springframework.web.context.request.WebRequest;
import org.springframework.web.method.annotation.HandlerMethodValidationException;
import org.springframework.web.method.annotation.MethodArgumentTypeMismatchException;
import org.springframework.web.servlet.mvc.method.annotation.ResponseEntityExceptionHandler;
import tools.jackson.core.JacksonException;
import tools.jackson.databind.DatabindException;
import tools.jackson.databind.exc.UnrecognizedPropertyException;

@RestControllerAdvice
@RegisterReflectionForBinding({ApiViolation.class, ProblemDetails.class})
@RequiredArgsConstructor
@Slf4j
public class ApiExceptionHandler extends ResponseEntityExceptionHandler {

    private static final String REQUEST_FIELD = "request";
    private final MessageSource messageSource;

    @ExceptionHandler(ApiException.class)
    ResponseEntity<Object> handleApiException(ApiException exception) {
        return problem(exception.code(), exception.violations());
    }

    @ExceptionHandler(AuthenticationException.class)
    ResponseEntity<Object> handleAuthenticationFailure(AuthenticationException exception) {
        return problem(ApiErrorCode.UNAUTHORIZED);
    }

    @ExceptionHandler(InternalAuthenticationServiceException.class)
    ResponseEntity<Object> handleAuthenticationServiceFailure(
            InternalAuthenticationServiceException exception) {
        return handleUnexpectedFailure(exception);
    }

    @ExceptionHandler(TodoNotFoundException.class)
    ResponseEntity<Object> handleTodoNotFound(TodoNotFoundException exception) {
        return problem(ApiErrorCode.NOT_FOUND);
    }

    @ExceptionHandler(AccessDeniedException.class)
    ResponseEntity<Object> handleAccessDenied(AccessDeniedException exception) {
        return problem(ApiErrorCode.FORBIDDEN);
    }

    @ExceptionHandler(ConstraintViolationException.class)
    ResponseEntity<Object> handleConstraintViolation(ConstraintViolationException exception) {
        List<ApiViolation> violations =
                exception.getConstraintViolations().stream()
                        .map(ApiViolation::from)
                        .distinct()
                        .toList();
        return problem(ApiErrorCode.VALIDATION_ERROR, violations);
    }

    @ExceptionHandler(Exception.class)
    ResponseEntity<Object> handleUnexpectedFailure(Exception exception) {
        log.error("Unhandled request failure", exception);
        return problem(ApiErrorCode.INTERNAL_ERROR);
    }

    @Override
    protected ResponseEntity<Object> handleMethodArgumentNotValid(
            MethodArgumentNotValidException exception,
            HttpHeaders headers,
            HttpStatusCode status,
            WebRequest request) {
        List<ApiViolation> violations =
                exception.getBindingResult().getAllErrors().stream()
                        .map(error -> ApiViolation.from(error, REQUEST_FIELD))
                        .toList();
        return validationProblem(exception, headers, request, violations);
    }

    @Override
    protected ResponseEntity<Object> handleHandlerMethodValidationException(
            HandlerMethodValidationException exception,
            HttpHeaders headers,
            HttpStatusCode status,
            WebRequest request) {
        if (exception.isForReturnValue()) {
            return super.handleHandlerMethodValidationException(
                    exception, headers, status, request);
        }

        List<ApiViolation> violations = new ArrayList<>();
        for (ParameterValidationResult result : exception.getParameterValidationResults()) {
            String field = result.getMethodParameter().getParameterName();
            if (field == null) {
                field = REQUEST_FIELD;
            }
            for (MessageSourceResolvable error : result.getResolvableErrors()) {
                violations.add(ApiViolation.from(error, field));
            }
        }
        for (MessageSourceResolvable error : exception.getCrossParameterValidationResults()) {
            violations.add(ApiViolation.from(error, REQUEST_FIELD));
        }
        return validationProblem(exception, headers, request, violations);
    }

    @Override
    protected ResponseEntity<Object> handleTypeMismatch(
            TypeMismatchException exception,
            HttpHeaders headers,
            HttpStatusCode status,
            WebRequest request) {
        String field =
                exception instanceof MethodArgumentTypeMismatchException argumentMismatch
                        ? argumentMismatch.getName()
                        : REQUEST_FIELD;
        String message =
                messageSource.getMessage(
                        "validation." + field,
                        null,
                        messageSource.getMessage(
                                "validation.invalid", null, LocaleContextHolder.getLocale()),
                        LocaleContextHolder.getLocale());
        return validationProblem(
                exception,
                headers,
                request,
                List.of(new ApiViolation(field, ApiViolationCode.INVALID_VALUE, message)));
    }

    @Override
    protected ResponseEntity<Object> handleHttpMessageNotReadable(
            HttpMessageNotReadableException exception,
            HttpHeaders headers,
            HttpStatusCode status,
            WebRequest request) {
        if (exception.getMostSpecificCause()
                instanceof UnrecognizedPropertyException unknownProperty) {
            String message =
                    messageSource.getMessage(
                            "validation.unknownField", null, LocaleContextHolder.getLocale());
            return validationProblem(
                    exception,
                    headers,
                    request,
                    List.of(
                            new ApiViolation(
                                    unknownProperty.getPropertyName(),
                                    ApiViolationCode.INVALID_VALUE,
                                    message)));
        }
        if (exception.getMostSpecificCause() instanceof DatabindException mappingException) {
            String field = REQUEST_FIELD;
            for (JacksonException.Reference reference : mappingException.getPath()) {
                if (reference.getPropertyName() != null) {
                    field = reference.getPropertyName();
                }
            }
            return validationProblem(
                    exception,
                    headers,
                    request,
                    List.of(
                            new ApiViolation(
                                    field,
                                    ApiViolationCode.INVALID_VALUE,
                                    messageSource.getMessage(
                                            "validation.invalid",
                                            null,
                                            LocaleContextHolder.getLocale()))));
        }
        return super.handleHttpMessageNotReadable(exception, headers, status, request);
    }

    @Override
    protected ResponseEntity<Object> createResponseEntity(
            Object body, HttpHeaders headers, HttpStatusCode statusCode, WebRequest request) {
        if (body instanceof ProblemDetail problem) {
            body = ApiProblemDetails.update(problem, statusCode);
            ApiErrorCode.forStatus(statusCode)
                    .ifPresentOrElse(
                            code ->
                                    ApiProblemDetails.applyCatalogError(
                                            problem, code, messageSource),
                            () -> applyHttpStatusError(problem, statusCode));
            headers = HttpHeaders.copyOf(headers);
            headers.setContentType(MediaType.APPLICATION_PROBLEM_JSON);
            headers.add(HttpHeaders.VARY, HttpHeaders.ACCEPT_LANGUAGE);
        }
        return super.createResponseEntity(body, headers, statusCode, request);
    }

    private void applyHttpStatusError(ProblemDetail problem, HttpStatusCode status) {
        var httpStatus = org.springframework.http.HttpStatus.resolve(status.value());
        if (httpStatus == null) {
            problem.setTitle(
                    messageSource.getMessage(
                            "error.http.title", null, LocaleContextHolder.getLocale()));
        }
        problem.setDetail(
                messageSource.getMessage(
                        "error.http.detail", null, LocaleContextHolder.getLocale()));
        problem.setProperty(
                ProblemDetailProperties.CODE,
                httpStatus != null ? httpStatus.name() : "HTTP_" + status.value());
    }

    private ResponseEntity<Object> validationProblem(
            Exception exception,
            HttpHeaders headers,
            WebRequest request,
            List<ApiViolation> violations) {
        ProblemDetail problem = ProblemDetail.forStatus(ApiErrorCode.VALIDATION_ERROR.status());
        List<ApiViolation> distinctViolations = violations.stream().distinct().toList();
        if (!distinctViolations.isEmpty()) {
            problem.setProperty(ProblemDetailProperties.VIOLATIONS, distinctViolations);
        }
        return handleExceptionInternal(
                exception, problem, headers, ApiErrorCode.VALIDATION_ERROR.status(), request);
    }

    private ResponseEntity<Object> problem(ApiErrorCode code) {
        return problem(code, List.of());
    }

    private ResponseEntity<Object> problem(ApiErrorCode code, List<ApiViolation> violations) {
        return ResponseEntity.status(code.status())
                .contentType(MediaType.APPLICATION_PROBLEM_JSON)
                .varyBy(HttpHeaders.ACCEPT_LANGUAGE)
                .body(ApiProblemDetails.create(code, violations, messageSource));
    }
}
