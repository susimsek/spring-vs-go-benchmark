package io.github.susimsek.todo.entity;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertNotEquals;
import static org.junit.jupiter.api.Assertions.assertTrue;

import java.util.HashSet;
import java.util.Set;
import java.util.UUID;
import org.junit.jupiter.api.Test;

class EntityEqualityTest {

    @Test
    void generatedIdentifiersPreserveEqualityAndHashMembership() {
        Todo todo = new Todo();
        Todo other = new Todo();
        assertNotEquals(todo, other);
        Set<Todo> set = new HashSet<>();
        set.add(todo);
        todo.setId(42L);
        assertTrue(set.contains(todo));
        other.setId(42L);
        assertEquals(todo, other);
        assertEquals(todo.hashCode(), other.hashCode());

        User user = new User();
        User sameUser = new User();
        assertNotEquals(user, sameUser);
        UUID userId = UUID.fromString("550e8400-e29b-41d4-a716-446655440000");
        user.setId(userId);
        sameUser.setId(userId);
        assertEquals(user, sameUser);
        assertEquals(user.hashCode(), sameUser.hashCode());
        assertNotEquals(user, todo);
    }
}
