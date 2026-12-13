package io.github.susimsek.todo.controller;

import static org.junit.jupiter.api.Assertions.assertFalse;
import static org.mockito.Mockito.mock;

import io.github.susimsek.todo.dto.UpdateTodoRequest;
import io.github.susimsek.todo.service.TodoService;
import jakarta.validation.Validation;
import org.junit.jupiter.api.Test;
import org.springframework.context.MessageSource;
import org.springframework.security.oauth2.jwt.Jwt;

class TodoControllerValidationTest {
    @Test
    void controllerValidatesParametersAndBody() throws Exception {
        var controller = new TodoController(mock(TodoService.class), mock(MessageSource.class));
        try (var factory = Validation.buildDefaultValidatorFactory()) {
            var validator = factory.getValidator().forExecutables();
            var list =
                    TodoController.class.getMethod(
                            "list", Jwt.class, int.class, int.class, Boolean.class);
            assertFalse(
                    validator
                            .validateParameters(
                                    controller, list, new Object[] {null, 1000, 20, null})
                            .isEmpty());

            var update =
                    TodoController.class.getMethod(
                            "update", Jwt.class, long.class, UpdateTodoRequest.class);
            assertFalse(
                    validator
                            .validateParameters(
                                    controller,
                                    update,
                                    new Object[] {null, 1L, new UpdateTodoRequest("", null)})
                            .isEmpty());
        }
    }
}
