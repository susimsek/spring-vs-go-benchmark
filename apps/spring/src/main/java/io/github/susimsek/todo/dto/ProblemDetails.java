package io.github.susimsek.todo.dto;

import io.swagger.v3.oas.annotations.media.ArraySchema;
import io.swagger.v3.oas.annotations.media.Schema;
import java.time.Instant;
import java.util.List;

@Schema(
        name = "ProblemDetails",
        description = "RFC 9457 problem details returned for API errors.",
        additionalProperties = Schema.AdditionalPropertiesValue.FALSE)
public record ProblemDetails(
        @Schema(
                        description =
                                "URI reference identifying the problem type. about:blank indicates"
                                    + " that the problem has no semantics beyond its HTTP status.",
                        example = "about:blank",
                        format = "uri-reference",
                        requiredMode = Schema.RequiredMode.REQUIRED)
                String type,
        @Schema(
                        description = "Localized HTTP status phrase; English by default.",
                        example = "Unprocessable Content",
                        requiredMode = Schema.RequiredMode.REQUIRED)
                String title,
        @Schema(
                        description =
                                "HTTP response status code; it matches the actual response status.",
                        minimum = "100",
                        maximum = "599",
                        example = "422",
                        requiredMode = Schema.RequiredMode.REQUIRED)
                int status,
        @Schema(
                        description = "Localized human-readable explanation; English by default.",
                        example = "One or more fields failed validation.",
                        requiredMode = Schema.RequiredMode.REQUIRED)
                String detail,
        @Schema(
                        description =
                                "Stable UPPER_SNAKE_CASE application code; unknown HTTP statuses"
                                        + " use HTTP_<status>.",
                        pattern = "^[A-Z][A-Z0-9_]*$",
                        example = "VALIDATION_ERROR",
                        requiredMode = Schema.RequiredMode.REQUIRED)
                String code,
        @Schema(
                        description =
                                "UTC time when the problem response was generated. This is an API"
                                        + " extension, not an RFC 9457 member.",
                        type = "string",
                        format = "date-time",
                        example = "2026-12-10T18:30:00Z",
                        requiredMode = Schema.RequiredMode.REQUIRED)
                Instant timestamp,
        @ArraySchema(
                        minItems = 1,
                        arraySchema =
                                @Schema(
                                        description =
                                                "Optional API extension with field-level validation"
                                                    + " failures. Present for HTTP 422 responses.",
                                        requiredMode = Schema.RequiredMode.NOT_REQUIRED),
                        schema = @Schema(implementation = ApiViolation.class))
                List<ApiViolation> violations) {}
