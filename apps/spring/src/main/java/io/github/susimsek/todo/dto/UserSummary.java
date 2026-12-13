package io.github.susimsek.todo.dto;

import io.swagger.v3.oas.annotations.media.Schema;
import java.util.UUID;

@Schema(
        description = "A user account visible to an administrator.",
        additionalProperties = Schema.AdditionalPropertiesValue.FALSE)
public record UserSummary(
        @Schema(
                        description = "User identifier.",
                        format = "uuid",
                        example = "550e8400-e29b-41d4-a716-446655440000",
                        requiredMode = Schema.RequiredMode.REQUIRED)
                UUID id,
        @Schema(
                        description = "Account username.",
                        example = "jane.doe",
                        requiredMode = Schema.RequiredMode.REQUIRED)
                String username) {}
