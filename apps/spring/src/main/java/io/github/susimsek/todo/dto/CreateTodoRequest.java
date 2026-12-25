package io.github.susimsek.todo.dto;

import io.swagger.v3.oas.annotations.media.Schema;
import jakarta.validation.constraints.NotBlank;
import jakarta.validation.constraints.Pattern;
import org.hibernate.validator.constraints.CodePointLength;

@Schema(name = "CreateTodoRequest", description = "Todo to create.")
public record CreateTodoRequest(
        @Schema(
                        type = "string",
                        description = "Title as supplied.",
                        minLength = 1,
                        maxLength = 200,
                        example = "Buy groceries",
                        requiredMode = Schema.RequiredMode.REQUIRED)
                @NotBlank(message = "{validation.notBlank}")
                @CodePointLength(max = 200, message = "{validation.maxLength}")
                @Pattern(regexp = "^[^\\x00]*$", message = "{validation.noNullCharacter}")
                String title,
        @Schema(
                        types = {"boolean", "null"},
                        description = "Completion state.",
                        defaultValue = "false",
                        requiredMode = Schema.RequiredMode.NOT_REQUIRED)
                Boolean completed) {

    public CreateTodoRequest {
        if (completed == null) {
            completed = false;
        }
    }
}
