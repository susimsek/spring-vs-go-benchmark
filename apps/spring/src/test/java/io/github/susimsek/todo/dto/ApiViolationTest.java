package io.github.susimsek.todo.dto;

import static org.junit.jupiter.api.Assertions.assertEquals;

import org.junit.jupiter.api.Test;
import org.springframework.context.support.DefaultMessageSourceResolvable;
import org.springframework.validation.FieldError;

class ApiViolationTest {

    @Test
    void usesTheDefaultConstraintCodeForFieldAndMethodErrors() {
        var field =
                new FieldError(
                        "request",
                        "username",
                        "",
                        false,
                        new String[] {"NotBlank.request.username", "NotBlank.username", "NotBlank"},
                        null,
                        "Required");
        var method =
                new DefaultMessageSourceResolvable(
                        new String[] {"NotNull.controller.id", "NotNull.id", "NotNull"},
                        "Required");

        assertEquals(
                new ApiViolation("username", ApiViolationCode.REQUIRED, "Required"),
                ApiViolation.from(field, "request"));
        assertEquals(
                new ApiViolation("id", ApiViolationCode.REQUIRED, "Required"),
                ApiViolation.from(method, "id"));
    }

    @Test
    void patternFailuresUseInvalidValue() {
        var blank =
                new FieldError(
                        "request", "title", "", false, new String[] {"Pattern"}, null, "Required");
        var invalid =
                new FieldError(
                        "request",
                        "title",
                        "\u0000",
                        false,
                        new String[] {"Pattern"},
                        null,
                        "Invalid");
        var unknown = new DefaultMessageSourceResolvable(new String[0], "Invalid");

        assertEquals(ApiViolationCode.INVALID_VALUE, ApiViolation.from(blank, "request").code());
        assertEquals(ApiViolationCode.INVALID_VALUE, ApiViolation.from(invalid, "request").code());
        assertEquals(ApiViolationCode.INVALID_VALUE, ApiViolation.from(unknown, "request").code());
    }

    @Test
    void notEmptyUsesTheEmptyCode() {
        for (Object value : new Object[] {null, ""}) {
            var error =
                    new FieldError(
                            "request",
                            "password",
                            value,
                            false,
                            new String[] {"NotEmpty.request.password", "NotEmpty"},
                            null,
                            "This field is required.");
            assertEquals(ApiViolationCode.EMPTY, ApiViolation.from(error, "request").code());
        }
    }
}
