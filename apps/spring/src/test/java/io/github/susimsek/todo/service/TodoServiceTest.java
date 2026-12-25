package io.github.susimsek.todo.service;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertFalse;
import static org.junit.jupiter.api.Assertions.assertThrows;
import static org.junit.jupiter.api.Assertions.assertTrue;
import static org.mockito.ArgumentMatchers.any;
import static org.mockito.Mockito.mock;
import static org.mockito.Mockito.verify;
import static org.mockito.Mockito.when;

import io.github.susimsek.todo.dto.CreateTodoRequest;
import io.github.susimsek.todo.dto.PatchTodoRequest;
import io.github.susimsek.todo.dto.UpdateTodoRequest;
import io.github.susimsek.todo.entity.Todo;
import io.github.susimsek.todo.entity.User;
import io.github.susimsek.todo.exception.TodoNotFoundException;
import io.github.susimsek.todo.mapper.TodoMapper;
import io.github.susimsek.todo.repository.TodoRepository;
import io.github.susimsek.todo.repository.UserRepository;
import java.util.Optional;
import java.util.UUID;
import org.junit.jupiter.api.Test;
import org.mapstruct.factory.Mappers;

class TodoServiceTest {
    private final TodoRepository todos = mock(TodoRepository.class);
    private final UserRepository users = mock(UserRepository.class);
    private final TodoService service =
            new TodoService(todos, users, Mappers.getMapper(TodoMapper.class));
    private final UUID owner = UUID.randomUUID();

    @Test
    void createsTodoForRequestedOwner() {
        var user = new User();
        user.setId(owner);
        when(users.getReferenceById(owner)).thenReturn(user);
        when(todos.save(any(Todo.class))).thenAnswer(invocation -> invocation.getArgument(0));

        var result = service.create(owner, new CreateTodoRequest("  Example  ", false));

        assertEquals("  Example  ", result.title());
        assertFalse(result.completed());
        verify(users).getReferenceById(owner);
    }

    @Test
    void findsUpdatesAndPatchesOnlyOwnedTodo() {
        var todo = new Todo();
        todo.setId(7L);
        todo.setTitle("Old");
        when(todos.findByIdAndOwner_Id(7L, owner)).thenReturn(Optional.of(todo));

        assertEquals("Old", service.findById(owner, 7L).title());
        var updated = service.update(owner, 7L, new UpdateTodoRequest("New", true));
        assertEquals("New", updated.title());
        assertTrue(updated.completed());
        var patched = service.patch(owner, 7L, new PatchTodoRequest(null, false));
        assertEquals("New", patched.title());
        assertFalse(patched.completed());
    }

    @Test
    void missingTodoCannotBeReadOrDeleted() {
        when(todos.findByIdAndOwner_Id(7L, owner)).thenReturn(Optional.empty());
        when(todos.deleteOwned(7L, owner)).thenReturn(0);

        assertThrows(TodoNotFoundException.class, () -> service.findById(owner, 7L));
        assertThrows(TodoNotFoundException.class, () -> service.delete(owner, 7L));
    }

    @Test
    void deletesOwnedTodo() {
        when(todos.deleteOwned(7L, owner)).thenReturn(1);
        service.delete(owner, 7L);
        verify(todos).deleteOwned(7L, owner);
    }
}
