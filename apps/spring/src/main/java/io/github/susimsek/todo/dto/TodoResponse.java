package io.github.susimsek.todo.dto;

import io.swagger.v3.oas.annotations.media.Schema;
import java.time.Instant;

@Schema(
        name = "TodoResponse",
        description = "Todo.",
        additionalProperties = Schema.AdditionalPropertiesValue.FALSE)
public record TodoResponse(
        @Schema(
                        description = "Todo ID.",
                        minimum = "1",
                        format = "int64",
                        requiredMode = Schema.RequiredMode.REQUIRED)
                Long id,
        @Schema(
                        description = "Todo title.",
                        minLength = 1,
                        maxLength = 200,
                        requiredMode = Schema.RequiredMode.REQUIRED)
                String title,
        @Schema(requiredMode = Schema.RequiredMode.REQUIRED) boolean completed,
        @Schema(format = "date-time", requiredMode = Schema.RequiredMode.REQUIRED)
                Instant createdAt,
        @Schema(format = "date-time", requiredMode = Schema.RequiredMode.REQUIRED)
                Instant updatedAt) {}
