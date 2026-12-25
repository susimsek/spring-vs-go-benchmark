package io.github.susimsek.todo.dto;

import io.swagger.v3.oas.annotations.media.Schema;
import jakarta.validation.constraints.NotBlank;
import jakarta.validation.constraints.NotEmpty;
import jakarta.validation.constraints.Pattern;
import jakarta.validation.constraints.Size;
import org.hibernate.validator.constraints.CodePointLength;

@Schema(name = "LoginRequest", description = "Credentials.")
public record LoginRequest(
        @Schema(
                        type = "string",
                        description = "Username.",
                        minLength = 1,
                        maxLength = 64,
                        example = "jane.doe",
                        requiredMode = Schema.RequiredMode.REQUIRED)
                @NotBlank(message = "{validation.notBlank}")
                @CodePointLength(max = 64, message = "{validation.maxLength}")
                @Pattern(regexp = "^[^\\x00]*$", message = "{validation.noNullCharacter}")
                String username,
        @Schema(
                        type = "string",
                        description = "Password; maximum 72 UTF-8 bytes.",
                        minLength = 1,
                        example = "example-password",
                        requiredMode = Schema.RequiredMode.REQUIRED)
                @NotEmpty(message = "{validation.notEmpty}")
                @Size(max = 64, message = "{validation.maxLength}")
                String password) {}
