package io.github.susimsek.todo.dto;

import io.swagger.v3.oas.annotations.media.Schema;
import jakarta.validation.constraints.NotBlank;
import jakarta.validation.constraints.Pattern;
import org.hibernate.validator.constraints.CodePointLength;

@Schema(
        name = "CreateTodoRequest",
        description =
                "Fields for a new todo. The title is required; completed defaults to false when"
                        + " omitted or null. Unknown fields are rejected.",
        additionalProperties = Schema.AdditionalPropertiesValue.FALSE)
public record CreateTodoRequest(
        @Schema(
                        type = "string",
                        description =
                                "Title is trimmed before validation and storage; it must contain 1"
                                    + " to 200 Unicode code points after trimming; U+0000 is not"
                                    + " allowed.",
                        minLength = 1,
                        example = "Buy groceries",
                        requiredMode = Schema.RequiredMode.REQUIRED)
                @NotBlank(message = "{validation.notBlank}")
                @CodePointLength(max = 200, message = "{validation.maxLength}")
                @Pattern(regexp = "^[^\\x00]*$", message = "{validation.noNullCharacter}")
                String title,
        @Schema(
                        types = {"boolean", "null"},
                        description =
                                "Completion state. Defaults to false; null is treated as false.",
                        defaultValue = "false",
                        requiredMode = Schema.RequiredMode.NOT_REQUIRED)
                Boolean completed) {

    public CreateTodoRequest {
        if (title != null) {
            title = title.strip();
        }
        if (completed == null) {
            completed = false;
        }
    }
}
