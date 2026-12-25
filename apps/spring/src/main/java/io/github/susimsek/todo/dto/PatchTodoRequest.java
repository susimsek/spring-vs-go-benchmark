package io.github.susimsek.todo.dto;

import io.swagger.v3.oas.annotations.media.Schema;
import jakarta.validation.constraints.Pattern;
import org.hibernate.validator.constraints.CodePointLength;

@Schema(name = "PatchTodoRequest", description = "Todo fields to update.")
public record PatchTodoRequest(
        @Schema(
                        types = {"string", "null"},
                        description = "Replacement title as supplied; null leaves it unchanged.",
                        minLength = 1,
                        maxLength = 200,
                        example = "Buy groceries")
                @Pattern(regexp = "(?s)(?U).*\\S.*", message = "{validation.notBlank}")
                @CodePointLength(max = 200, message = "{validation.maxLength}")
                @Pattern(regexp = "^[^\\x00]*$", message = "{validation.noNullCharacter}")
                String title,
        @Schema(
                        types = {"boolean", "null"},
                        description = "Completion state; null leaves it unchanged.")
                Boolean completed) {}
