package io.github.susimsek.todo.dto;

import io.swagger.v3.oas.annotations.media.Schema;

@Schema(
        name = "LoginResponse",
        description = "Authentication tokens.",
        additionalProperties = Schema.AdditionalPropertiesValue.FALSE)
public record LoginResponse(
        @Schema(
                        description = "Token type.",
                        allowableValues = "Bearer",
                        requiredMode = Schema.RequiredMode.REQUIRED)
                String tokenType,
        @Schema(description = "Access token.", requiredMode = Schema.RequiredMode.REQUIRED)
                String accessToken,
        @Schema(
                        description = "Token lifetime in seconds.",
                        requiredMode = Schema.RequiredMode.REQUIRED)
                long expiresIn,
        @Schema(description = "Refresh token.", requiredMode = Schema.RequiredMode.REQUIRED)
                String refreshToken) {}
