package io.github.susimsek.todo.dto;

import io.swagger.v3.oas.annotations.media.Schema;
import jakarta.validation.constraints.NotBlank;
import jakarta.validation.constraints.NotNull;
import jakarta.validation.constraints.Pattern;
import org.hibernate.validator.constraints.CodePointLength;

@Schema(description = "Todo fields to replace.")
public record UpdateTodoRequest(
        @Schema(
                        description = "Title as supplied.",
                        minLength = 1,
                        maxLength = 200,
                        example = "Buy groceries",
                        requiredMode = Schema.RequiredMode.REQUIRED)
                @NotBlank(message = "{validation.notBlank}")
                @CodePointLength(max = 200, message = "{validation.maxLength}")
                @Pattern(regexp = "^[^\\x00]*$", message = "{validation.noNullCharacter}")
                String title,
        @Schema(description = "Completion state.", requiredMode = Schema.RequiredMode.REQUIRED)
                @NotNull(message = "{validation.notBlank}")
                Boolean completed) {}
