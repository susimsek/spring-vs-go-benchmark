package io.github.susimsek.todo.dto;

import io.swagger.v3.oas.annotations.media.Schema;
import java.util.UUID;

@Schema(description = "User.", additionalProperties = Schema.AdditionalPropertiesValue.FALSE)
public record UserSummary(
        @Schema(
                        description = "User ID.",
                        format = "uuid",
                        example = "550e8400-e29b-41d4-a716-446655440000",
                        requiredMode = Schema.RequiredMode.REQUIRED)
                UUID id,
        @Schema(
                        description = "Username.",
                        example = "jane.doe",
                        requiredMode = Schema.RequiredMode.REQUIRED)
                String username) {}
