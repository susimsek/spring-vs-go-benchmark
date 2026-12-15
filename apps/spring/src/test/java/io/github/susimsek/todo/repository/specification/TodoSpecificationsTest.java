package io.github.susimsek.todo.repository.specification;

import static org.junit.jupiter.api.Assertions.assertNull;
import static org.junit.jupiter.api.Assertions.assertSame;
import static org.mockito.Mockito.mock;
import static org.mockito.Mockito.verify;
import static org.mockito.Mockito.when;

import io.github.susimsek.todo.entity.Todo;
import jakarta.persistence.criteria.CriteriaBuilder;
import jakarta.persistence.criteria.CriteriaQuery;
import jakarta.persistence.criteria.Path;
import jakarta.persistence.criteria.Predicate;
import jakarta.persistence.criteria.Root;
import java.util.UUID;
import org.junit.jupiter.api.Test;

class TodoSpecificationsTest {
    @Test
    @SuppressWarnings("unchecked")
    void filtersByOwnerAndOptionalCompletion() {
        Root<Todo> root = mock(Root.class);
        CriteriaQuery<?> query = mock(CriteriaQuery.class);
        CriteriaBuilder builder = mock(CriteriaBuilder.class);
        Path<Object> owner = mock(Path.class);
        Path<Object> ownerId = mock(Path.class);
        Path<Object> completed = mock(Path.class);
        Predicate predicate = mock(Predicate.class);
        var userId = UUID.randomUUID();
        when(root.get("owner")).thenReturn(owner);
        when(owner.get("id")).thenReturn(ownerId);
        when(root.get("completed")).thenReturn(completed);
        when(builder.equal(ownerId, userId)).thenReturn(predicate);
        when(builder.equal(completed, true)).thenReturn(predicate);

        assertSame(predicate, TodoSpecifications.ownedBy(userId).toPredicate(root, query, builder));
        assertSame(predicate, TodoSpecifications.completed(true).toPredicate(root, query, builder));
        assertNull(TodoSpecifications.completed(null).toPredicate(root, query, builder));
        verify(builder).equal(ownerId, userId);
        verify(builder).equal(completed, true);
    }
}
