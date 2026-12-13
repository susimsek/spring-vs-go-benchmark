package io.github.susimsek.todo.exception;

import io.github.susimsek.todo.dto.ApiViolation;
import java.net.URI;
import java.time.Instant;
import java.util.List;
import org.springframework.context.MessageSource;
import org.springframework.context.i18n.LocaleContextHolder;
import org.springframework.http.HttpStatus;
import org.springframework.http.HttpStatusCode;
import org.springframework.http.ProblemDetail;

public final class ApiProblemDetails {

    private static final URI ABOUT_BLANK = URI.create("about:blank");

    private ApiProblemDetails() {}

    public static ProblemDetail create(ApiErrorCode code, MessageSource messages) {
        ProblemDetail problem = ProblemDetail.forStatus(code.status());
        update(problem, code.status());
        applyCatalogError(problem, code, messages);
        return problem;
    }

    public static ProblemDetail create(
            ApiErrorCode code, List<ApiViolation> violations, MessageSource messages) {
        ProblemDetail problem = create(code, messages);
        if (!violations.isEmpty()) {
            problem.setProperty(ProblemDetailProperties.VIOLATIONS, violations);
        }
        return problem;
    }

    public static void applyCatalogError(
            ProblemDetail problem, ApiErrorCode code, MessageSource messages) {
        problem.setTitle(
                messages.getMessage(
                        "error." + code.value() + ".title", null, LocaleContextHolder.getLocale()));
        problem.setDetail(
                messages.getMessage(
                        "error." + code.value() + ".detail",
                        null,
                        LocaleContextHolder.getLocale()));
        problem.setProperty(ProblemDetailProperties.CODE, code.value());
    }

    public static ProblemDetail update(ProblemDetail problem, HttpStatusCode status) {
        problem.setType(ABOUT_BLANK);
        problem.setStatus(status.value());
        HttpStatus httpStatus = HttpStatus.resolve(status.value());
        if (httpStatus != null) {
            problem.setTitle(httpStatus.getReasonPhrase());
        }
        problem.setProperty(ProblemDetailProperties.TIMESTAMP, Instant.now());
        return problem;
    }
}
