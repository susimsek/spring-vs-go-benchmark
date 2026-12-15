package io.github.susimsek.todo.controller;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertThrows;
import static org.mockito.ArgumentMatchers.any;
import static org.mockito.ArgumentMatchers.eq;
import static org.mockito.Mockito.mock;
import static org.mockito.Mockito.verify;
import static org.mockito.Mockito.when;

import io.github.susimsek.todo.dto.CreateTodoRequest;
import io.github.susimsek.todo.dto.PatchTodoRequest;
import io.github.susimsek.todo.dto.TodoResponse;
import io.github.susimsek.todo.dto.UpdateTodoRequest;
import io.github.susimsek.todo.exception.ApiException;
import io.github.susimsek.todo.service.TodoService;
import java.net.URI;
import java.time.Instant;
import java.util.List;
import java.util.UUID;
import org.junit.jupiter.api.Test;
import org.springframework.context.MessageSource;
import org.springframework.data.domain.PageImpl;
import org.springframework.data.domain.Pageable;
import org.springframework.http.HttpStatus;
import org.springframework.security.oauth2.jwt.Jwt;

class TodoControllerTest {
    private final TodoService service = mock(TodoService.class);
    private final TodoController controller =
            new TodoController(service, mock(MessageSource.class));
    private final UUID owner = UUID.randomUUID();
    private final Jwt jwt =
            Jwt.withTokenValue("token").header("alg", "none").subject(owner.toString()).build();
    private final TodoResponse todo =
            new TodoResponse(7L, "Example", false, Instant.EPOCH, Instant.EPOCH);

    @Test
    void delegatesCrudForAuthenticatedOwner() {
        var create = new CreateTodoRequest("Example", false);
        var update = new UpdateTodoRequest("Example", true);
        var patch = new PatchTodoRequest("Example", null);
        when(service.create(owner, create)).thenReturn(todo);
        when(service.findById(owner, 7)).thenReturn(todo);
        when(service.update(owner, 7, update)).thenReturn(todo);
        when(service.patch(owner, 7, patch)).thenReturn(todo);

        var created = controller.create(jwt, create);
        assertEquals(HttpStatus.CREATED, created.getStatusCode());
        assertEquals(URI.create("/api/todos/7"), created.getHeaders().getLocation());
        assertEquals(todo, controller.get(jwt, 7));
        assertEquals(todo, controller.update(jwt, 7, update));
        assertEquals(todo, controller.patch(jwt, 7, patch));
        controller.delete(jwt, 7);
        verify(service).delete(owner, 7);
    }

    @Test
    void paginatesForAuthenticatedOwner() {
        when(service.findPage(eq(owner), any(Pageable.class), eq(true)))
                .thenReturn(new PageImpl<>(List.of(todo)));
        var result = controller.list(jwt, 0, 20, true);
        assertEquals(List.of(todo), result.getContent());
    }

    @Test
    void patchRequiresAtLeastOneFieldButAcceptsCompletedOnly() {
        var completed = new PatchTodoRequest(null, true);
        when(service.patch(owner, 7, completed)).thenReturn(todo);
        assertEquals(todo, controller.patch(jwt, 7, completed));
        assertThrows(
                ApiException.class,
                () -> controller.patch(jwt, 7, new PatchTodoRequest(null, null)));
    }
}
