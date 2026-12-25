package io.github.susimsek.todo.mapper;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertFalse;
import static org.junit.jupiter.api.Assertions.assertTrue;

import io.github.susimsek.todo.dto.CreateTodoRequest;
import io.github.susimsek.todo.dto.PatchTodoRequest;
import io.github.susimsek.todo.dto.UpdateTodoRequest;
import io.github.susimsek.todo.entity.Todo;
import org.junit.jupiter.api.Test;
import org.mapstruct.factory.Mappers;

class TodoMapperTest {
    private final TodoMapper mapper = Mappers.getMapper(TodoMapper.class);

    @Test
    void patchRetainsOmittedFieldsAndAppliesFalse() {
        var todo = new Todo();
        todo.setTitle("Existing");
        todo.setCompleted(true);

        mapper.applyPatch(new PatchTodoRequest(null, false), todo);

        assertEquals("Existing", todo.getTitle());
        assertFalse(todo.isCompleted());
    }

    @Test
    void patchUpdatesTitleWithoutChangingCompletion() {
        var todo = new Todo();
        todo.setTitle("Existing");
        todo.setCompleted(true);

        mapper.applyPatch(new PatchTodoRequest("  Updated  ", null), todo);

        assertEquals("  Updated  ", todo.getTitle());
        assertTrue(todo.isCompleted());
    }

    @Test
    void requestTitlesKeepBoundaryWhitespace() {
        var title = "  New  ";
        assertEquals(title, new CreateTodoRequest(title, false).title());
        assertEquals(title, new UpdateTodoRequest(title, true).title());
        assertEquals(title, new PatchTodoRequest(title, null).title());
    }

    @Test
    void responseContainsTodoFields() {
        var todo = new Todo();
        todo.setId(42L);
        todo.setTitle("Example");
        todo.setCompleted(true);

        var response = mapper.toResponse(todo);

        assertEquals(42L, response.id());
        assertEquals("Example", response.title());
        assertTrue(response.completed());
    }
}
