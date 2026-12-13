package io.github.susimsek.todo.dto;

import io.swagger.v3.oas.annotations.media.Schema;

@Schema(
        name = "LoginResponse",
        description = "Short-lived HS256 bearer token.",
        additionalProperties = Schema.AdditionalPropertiesValue.FALSE)
public record LoginResponse(
        @Schema(
                        description = "Token type.",
                        allowableValues = "Bearer",
                        requiredMode = Schema.RequiredMode.REQUIRED)
                String tokenType,
        @Schema(
                        description = "Signed HS256 JWT; `sub` is the canonical UUID of the user.",
                        requiredMode = Schema.RequiredMode.REQUIRED)
                String accessToken,
        @Schema(
                        description = "Token lifetime in seconds.",
                        requiredMode = Schema.RequiredMode.REQUIRED)
                long expiresIn,
        @Schema(
                        description = "Single-use opaque refresh token.",
                        requiredMode = Schema.RequiredMode.REQUIRED)
                String refreshToken) {}
