package io.github.susimsek.todo.exception;

import io.github.susimsek.todo.dto.ApiViolation;
import io.github.susimsek.todo.dto.ApiViolationCode;
import java.util.List;

public final class ApiException extends RuntimeException {

    private final ApiErrorCode code;
    private final List<ApiViolation> violations;

    public ApiException(ApiErrorCode code, String message) {
        this(code, message, List.of());
    }

    private ApiException(ApiErrorCode code, String message, List<ApiViolation> violations) {
        super(message);
        this.code = code;
        this.violations = List.copyOf(violations);
    }

    public ApiErrorCode code() {
        return code;
    }

    public List<ApiViolation> violations() {
        return violations;
    }

    public static ApiException validation(String field, String message) {
        return new ApiException(
                ApiErrorCode.VALIDATION_ERROR,
                ApiErrorCode.VALIDATION_ERROR.value(),
                List.of(new ApiViolation(field, ApiViolationCode.INVALID_VALUE, message)));
    }

    public static ApiException unauthorized(String message) {
        return new ApiException(ApiErrorCode.UNAUTHORIZED, message);
    }
}
