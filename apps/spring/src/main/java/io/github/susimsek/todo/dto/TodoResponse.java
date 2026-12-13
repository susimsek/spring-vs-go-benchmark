package io.github.susimsek.todo.dto;

import io.swagger.v3.oas.annotations.media.Schema;
import java.time.Instant;

@Schema(
        name = "TodoResponse",
        description = "A todo owned by the authenticated user.",
        additionalProperties = Schema.AdditionalPropertiesValue.FALSE)
public record TodoResponse(
        @Schema(
                        description = "PostgreSQL todo id.",
                        minimum = "1",
                        format = "int64",
                        requiredMode = Schema.RequiredMode.REQUIRED)
                Long id,
        @Schema(
                        description = "Trimmed title, 1 to 200 Unicode code points.",
                        minLength = 1,
                        maxLength = 200,
                        requiredMode = Schema.RequiredMode.REQUIRED)
                String title,
        @Schema(requiredMode = Schema.RequiredMode.REQUIRED) boolean completed,
        @Schema(format = "date-time", requiredMode = Schema.RequiredMode.REQUIRED)
                Instant createdAt,
        @Schema(format = "date-time", requiredMode = Schema.RequiredMode.REQUIRED)
                Instant updatedAt) {}
