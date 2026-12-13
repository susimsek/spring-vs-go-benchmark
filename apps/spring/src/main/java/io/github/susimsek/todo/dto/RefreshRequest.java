package io.github.susimsek.todo.dto;

import io.swagger.v3.oas.annotations.media.Schema;
import jakarta.validation.constraints.NotBlank;
import jakarta.validation.constraints.Pattern;
import jakarta.validation.constraints.Size;

@Schema(
        description = "A single-use opaque refresh token.",
        additionalProperties = Schema.AdditionalPropertiesValue.FALSE)
public record RefreshRequest(
        @Schema(description = "Current refresh token.", requiredMode = Schema.RequiredMode.REQUIRED)
                @NotBlank(message = "{validation.notBlank}")
                @Size(min = 43, max = 43, message = "{validation.refreshToken}")
                @Pattern(regexp = "^[A-Za-z0-9_-]+$", message = "{validation.refreshToken}")
                String refreshToken) {}
