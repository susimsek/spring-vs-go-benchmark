package io.github.susimsek.todo.dto;

import io.swagger.v3.oas.annotations.media.ArraySchema;
import io.swagger.v3.oas.annotations.media.Schema;
import java.time.Instant;
import java.util.List;

@Schema(
        name = "ProblemDetails",
        description = "API error.",
        additionalProperties = Schema.AdditionalPropertiesValue.FALSE)
public record ProblemDetails(
        @Schema(
                        description = "Problem type URI.",
                        example = "about:blank",
                        format = "uri-reference",
                        requiredMode = Schema.RequiredMode.REQUIRED)
                String type,
        @Schema(
                        description = "HTTP status title.",
                        example = "Unprocessable Content",
                        requiredMode = Schema.RequiredMode.REQUIRED)
                String title,
        @Schema(
                        description = "HTTP status code.",
                        minimum = "100",
                        maximum = "599",
                        example = "422",
                        requiredMode = Schema.RequiredMode.REQUIRED)
                int status,
        @Schema(
                        description = "Error detail.",
                        example = "One or more fields failed validation.",
                        requiredMode = Schema.RequiredMode.REQUIRED)
                String detail,
        @Schema(
                        description = "Application error code.",
                        pattern = "^[A-Z][A-Z0-9_]*$",
                        example = "VALIDATION_ERROR",
                        requiredMode = Schema.RequiredMode.REQUIRED)
                String code,
        @Schema(
                        description = "UTC response time.",
                        type = "string",
                        format = "date-time",
                        example = "2026-12-10T18:30:00Z",
                        requiredMode = Schema.RequiredMode.REQUIRED)
                Instant timestamp,
        @ArraySchema(
                        minItems = 1,
                        arraySchema =
                                @Schema(
                                        description = "Field validation errors.",
                                        requiredMode = Schema.RequiredMode.NOT_REQUIRED),
                        schema = @Schema(implementation = ApiViolation.class))
                List<ApiViolation> violations) {}
