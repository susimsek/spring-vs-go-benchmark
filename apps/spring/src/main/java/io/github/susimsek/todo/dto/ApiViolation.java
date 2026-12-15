package io.github.susimsek.todo.dto;

import io.swagger.v3.oas.annotations.media.Schema;
import jakarta.validation.ConstraintViolation;
import jakarta.validation.ElementKind;
import jakarta.validation.Path;
import java.io.Serializable;
import org.springframework.context.MessageSourceResolvable;
import org.springframework.validation.FieldError;

@Schema(
        name = "ApiViolation",
        description = "A single field-level request validation failure.",
        additionalProperties = Schema.AdditionalPropertiesValue.FALSE)
public record ApiViolation(
        @Schema(
                        description =
                                "JSON field name or query/path parameter name that failed"
                                        + " validation.",
                        example = "title",
                        requiredMode = Schema.RequiredMode.REQUIRED)
                String field,
        @Schema(
                        description = "Stable reason for the field violation.",
                        example = "REQUIRED",
                        requiredMode = Schema.RequiredMode.REQUIRED)
                ApiViolationCode code,
        @Schema(
                        description = "Localized validation message; English by default.",
                        example = "This field is required.",
                        requiredMode = Schema.RequiredMode.REQUIRED)
                String message)
        implements Serializable {

    public static ApiViolation from(MessageSourceResolvable error, String defaultField) {
        String field =
                error instanceof FieldError fieldError ? fieldError.getField() : defaultField;
        String[] codes = error.getCodes();
        String constraint = codes == null || codes.length == 0 ? null : codes[codes.length - 1];
        return new ApiViolation(field, violationCode(constraint), error.getDefaultMessage());
    }

    public static ApiViolation from(ConstraintViolation<?> violation) {
        String field = "request";
        for (Path.Node node : violation.getPropertyPath()) {
            if (node.getKind() == ElementKind.PROPERTY || node.getKind() == ElementKind.PARAMETER) {
                field = node.getName();
            }
        }
        String constraint =
                violation
                        .getConstraintDescriptor()
                        .getAnnotation()
                        .annotationType()
                        .getSimpleName();
        return new ApiViolation(field, violationCode(constraint), violation.getMessage());
    }

    private static ApiViolationCode violationCode(String constraint) {
        return switch (constraint) {
            case "NotEmpty" -> ApiViolationCode.EMPTY;
            case "NotBlank", "NotNull" -> ApiViolationCode.REQUIRED;
            case null, default -> ApiViolationCode.INVALID_VALUE;
        };
    }
}
