package io.github.susimsek.todo.dto;

import io.swagger.v3.oas.annotations.media.Schema;
import jakarta.validation.constraints.Pattern;
import org.hibernate.validator.constraints.CodePointLength;

@Schema(
        name = "PatchTodoRequest",
        description =
                "Partial update fields. Omitted or null fields stay unchanged; at least one"
                        + " non-null field is required.",
        additionalProperties = Schema.AdditionalPropertiesValue.FALSE)
public record PatchTodoRequest(
        @Schema(
                        types = {"string", "null"},
                        description =
                                "Replacement title, trimmed before validation and storage; null"
                                        + " leaves it unchanged.",
                        minLength = 1,
                        example = "Buy groceries")
                @Pattern(regexp = "(?s).+", message = "{validation.notBlank}")
                @CodePointLength(max = 200, message = "{validation.maxLength}")
                @Pattern(regexp = "^[^\\x00]*$", message = "{validation.noNullCharacter}")
                String title,
        @Schema(
                        types = {"boolean", "null"},
                        description = "Replacement completion state; null leaves it unchanged.")
                Boolean completed) {
    public PatchTodoRequest {
        if (title != null) {
            title = title.strip();
        }
    }
}
